//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"context"
	stderrors "errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/fogfish/gold"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/storetest"
	"github.com/fogfish/unwatch/sink/direct"
	"github.com/fogfish/unwatch/store/mem"
)

type (
	Calls    struct{}
	Unlisted struct{}

	Access struct {
		Read  unwatch.Counter
		Write unwatch.Counter
	}
)

const (
	numCalls = numStorage + 1 + iota
	numUnlisted
)

var (
	calls    = gateway.CounterBy[Calls, Access](numCalls)
	unlisted = gateway.Counter[Unlisted](numUnlisted)
)

func recordedSchema() (unwatch.Schema, error) {
	return unwatch.NewSchema(requests, errors, latency, storage, calls)
}

func tenant(name string) unwatch.Database {
	return unwatch.DB(gold.ToIRI[Tenant](name))
}

func globex() unwatch.Database {
	return tenant("globex")
}

func tenants(n int) []unwatch.Database {
	databases := make([]unwatch.Database, n)
	for i := range databases {
		databases[i] = tenant(fmt.Sprintf("t-%02d", i))
	}

	return databases
}

func bound(databases ...unwatch.Database) context.Context {
	return unwatch.WithDatabase(context.Background(), databases...)
}

type testClock struct {
	mutex sync.Mutex
	at    time.Time
}

func (c *testClock) now() time.Time {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return c.at
}

func (c *testClock) advance(d time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.at = c.at.Add(d)
}

func (c *testClock) set(at time.Time) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.at = at
}

type fixture struct {
	clock    *testClock
	store    *storetest.Observer
	recorder *unwatch.Recorder
}

func assembled(config unwatch.Config) (*storetest.Observer, *unwatch.Recorder, error) {
	memory, errMemory := mem.New(config)
	schema, errSchema := recordedSchema()
	store := storetest.Observe(memory)
	sink, errSink := direct.New(store, "env-1", config)
	recorder, errRecorder := unwatch.NewRecorder(config, schema, sink)

	return store, recorder, stderrors.Join(errMemory, errSchema, errSink, errRecorder)
}

func recording(t *testing.T, config unwatch.Config) fixture {
	t.Helper()

	timer := &testClock{at: exampleTime}
	config.Clock = timer.now
	store, recorder, err := assembled(config)
	it.Then(t).Must(it.Nil(err))

	return fixture{clock: timer, store: store, recorder: recorder}
}

func (f fixture) stored(t *testing.T, databases ...unwatch.Database) []string {
	t.Helper()

	lines, err := linesOf(f.store, databases...)
	it.Then(t).Must(it.Nil(err))

	return lines
}

// linesOf renders each stored cell as database, minute, stream number with its
// label, sum, count and last value.
func linesOf(store unwatch.Store, databases ...unwatch.Database) ([]string, error) {
	lines := []string{}
	for _, db := range databases {
		rows, err := rowsStored(store, db)
		if err != nil {
			return nil, err
		}

		for cell := range rows.Cells() {
			lines = append(lines, lineOf(db, cell))
		}
	}

	return lines, nil
}

func lineOf(db unwatch.Database, cell unwatch.Cell) string {
	name := fmt.Sprint(cell.Number())
	if label, labelled := cell.Label(); labelled {
		name = fmt.Sprintf("%d/%d", cell.Number(), label)
	}
	last, _ := cell.Last()

	return fmt.Sprintf("%s %s %s %d %d %d", db, cell.Row().Format("15:04"), name, cell.Sum(), cell.Count(), last)
}

func rowsStored(store unwatch.Store, db unwatch.Database) (*unwatch.Rows, error) {
	return rowsBetween(store, db, time.Unix(0, 0), exampleTime.Add(1000*time.Hour))
}

// rowsBetween returns the rows of the database in the pages of the finest
// archive from one time to another.
func rowsBetween(store unwatch.Store, db unwatch.Database, from, to time.Time) (*unwatch.Rows, error) {
	schema, errSchema := recordedSchema()
	rows, errRows := unwatch.NewRows(time.Minute)
	if err := stderrors.Join(errSchema, errRows); err != nil {
		return nil, err
	}

	for chunk, err := range store.Range(context.Background(), db, 0, from, to) {
		if err != nil {
			return nil, err
		}
		if err := mergeChunk(schema, rows, chunk); err != nil {
			return nil, err
		}
	}

	return rows, nil
}

func mergeChunk(schema unwatch.Schema, into *unwatch.Rows, chunk unwatch.Chunk) error {
	page := time.Unix(chunk.Page()*3600, 0)
	for _, segment := range chunk.Segments() {
		rows, err := schema.Decode(segment, page, time.Minute)
		if err != nil {
			return err
		}
		if err := into.Merge(rows); err != nil {
			return err
		}
	}

	return nil
}

// addresses returns the database and sort key of every update, in order.
func addresses(updates []storetest.Update) []string {
	found := []string{}
	for _, update := range updates {
		found = append(found, update.Key.Database().String()+" "+update.Key.SortKey())
	}
	slices.Sort(found)

	return found
}

func holding(release <-chan struct{}) storetest.Plan {
	return func(ctx context.Context, _ storetest.Update) (bool, error) {
		select {
		case <-release:
			return true, nil
		case <-ctx.Done():
			return false, ctx.Err()
		}
	}
}

// Scenario 1.1 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderWritesNothingBeforeTheIntervalPassed(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	ctx := bound(acme())
	f.recorder.Record(ctx, requests.Add(1), requests.Add(2))

	f.clock.advance(59 * time.Second)
	f.recorder.FlushIfDue(ctx)()
	early := len(f.store.Updates())

	f.clock.advance(2 * time.Second)
	f.recorder.FlushIfDue(ctx)()

	it.Then(t).Should(
		it.Equal(early, 0),
		it.Equal(len(f.store.Updates()), 1),
		it.Seq(f.stored(t, acme())).Equal("tenant:acme 09:05 1 3 0 0"),
	)
}

func recordedInTwoPages(f fixture) {
	f.clock.set(clock(9, 59, 30))
	f.recorder.Record(bound(acme()), requests.Add(1), storage.Observe(10), latency.By.Query.Observe(98))
	f.recorder.Record(bound(globex()), requests.Add(5), calls.By.Write.Add(3))

	f.clock.set(clock(10, 0, 10))
	f.recorder.Record(bound(acme()), requests.Add(2), storage.Observe(7))
}

// Scenario 1.2 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderWritesOneUpdateForEachDatabaseAndPage(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	recordedInTwoPages(f)

	f.clock.set(clock(10, 0, 35))
	f.recorder.FlushIfDue(context.Background())()

	it.Then(t).Should(
		it.Seq(addresses(f.store.Updates())).Equal(
			"tenant:acme 00apgx00", "tenant:acme 00apgy00", "tenant:globex 00apgx00",
		),
		it.Seq(f.stored(t, acme(), globex())).Equal(
			"tenant:acme 09:59 1 1 0 0",
			"tenant:acme 09:59 3/1 98 1 0",
			"tenant:acme 09:59 4 10 1 10",
			"tenant:acme 10:00 1 2 0 0",
			"tenant:acme 10:00 4 7 1 7",
			"tenant:globex 09:59 1 5 0 0",
			"tenant:globex 09:59 5/2 3 0 0",
		),
	)
}

// Scenario 1.3 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderSendsNothingWhenNothingWasRecorded(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	ctx := bound(acme())
	f.recorder.Record(ctx, requests.Add(1))
	f.clock.advance(2 * time.Minute)
	f.recorder.FlushIfDue(ctx)()
	first := len(f.store.Updates())

	f.clock.advance(2 * time.Minute)
	f.recorder.FlushIfDue(ctx)()

	it.Then(t).Should(
		it.Equal(first, 1),
		it.Equal(len(f.store.Updates()), 1),
	)
}

// updatesOfSteadyTraffic records one sample a second, with a due flush before
// each, and returns the number of updates of every flush that wrote.
func updatesOfSteadyTraffic(ctx context.Context, f fixture, seconds int) []int {
	written := []int{}
	for range seconds {
		before := len(f.store.Updates())
		f.recorder.FlushIfDue(ctx)()
		if sent := len(f.store.Updates()) - before; sent > 0 {
			written = append(written, sent)
		}

		f.recorder.Record(ctx, requests.Add(1))
		f.clock.advance(time.Second)
	}

	return written
}

func TestRecorderSendsOneUpdateAMinuteOfSteadyTraffic(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	f.clock.set(clock(9, 58, 30))

	written := updatesOfSteadyTraffic(bound(acme()), f, 185)

	it.Then(t).Should(
		it.Seq(written).Equal(1, 2, 1),
	)
}

// Scenario 1.4 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderFlushesEveryInvocationAtItsEnd(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{FlushInterval: unwatch.EveryInvocation})
	ctx := bound(acme())
	f.recorder.Record(ctx, requests.Add(1))
	f.clock.advance(2 * time.Minute)

	f.recorder.FlushIfDue(ctx)()
	due := len(f.store.Updates())
	f.recorder.FlushIfEveryCall(ctx)

	it.Then(t).Should(
		it.Equal(due, 0),
		it.Seq(f.stored(t, acme())).Equal("tenant:acme 09:05 1 1 0 0"),
	)
}

// Scenario 1.5 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderWithAnIntervalDoesNotFlushEveryCall(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	ctx := bound(acme())
	f.recorder.Record(ctx, requests.Add(1))
	f.clock.advance(2 * time.Minute)

	f.recorder.FlushIfEveryCall(ctx)
	after := len(f.store.Updates())
	err := f.recorder.Flush(ctx)

	it.Then(t).Should(
		it.Equal(after, 0),
		it.Nil(err),
		it.Equal(len(f.store.Updates()), 1),
	)
}

// Scenario 1.6 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderFlushWritesYoungSamples(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	ctx := bound(acme())
	f.recorder.Record(ctx, requests.Add(1))

	err := f.recorder.Flush(ctx)

	it.Then(t).Should(
		it.Nil(err),
		it.Seq(f.stored(t, acme())).Equal("tenant:acme 09:05 1 1 0 0"),
	)
}

// dueAndHeld records one sample, makes it due and scripts a store that holds
// every update until release is closed.
func dueAndHeld(t *testing.T) (f fixture, ctx context.Context, release chan struct{}) {
	t.Helper()

	f, ctx, release = recording(t, unwatch.Config{}), bound(acme()), make(chan struct{})
	f.store.Script(holding(release))
	f.recorder.Record(ctx, requests.Add(1))
	f.clock.advance(2 * time.Minute)

	return f, ctx, release
}

// Scenario 1.7 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderRecordsWhileADueFlushRuns(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f, ctx, release := dueAndHeld(t)

		wait := f.recorder.FlushIfDue(ctx)
		synctest.Wait()
		blocked := len(f.store.Updates())
		f.recorder.Record(ctx, requests.Add(2))
		close(release)
		wait()
		wait()
		err := f.recorder.Flush(ctx)

		it.Then(t).Should(
			it.Equal(blocked, 1),
			it.Nil(err),
			it.Equal(len(f.store.Updates()), 2),
			it.Seq(f.stored(t, acme())).Equal("tenant:acme 09:05 1 1 0 0", "tenant:acme 09:07 1 2 0 0"),
		)
	})
}

// Scenario 1.8 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderRunsSixteenUpdatesAtOnce(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f, databases, release := recording(t, unwatch.Config{}), tenants(40), make(chan struct{})
		f.store.Script(holding(release))
		f.recorder.Record(bound(databases...), requests.Add(1))
		f.clock.advance(2 * time.Minute)

		wait := f.recorder.FlushIfDue(context.Background())
		synctest.Wait()
		peak := f.store.Peak()
		close(release)
		wait()

		it.Then(t).Should(
			it.Equal(peak, 16),
			it.Equal(f.store.Peak(), 16),
			it.Equal(len(f.store.Updates()), 40),
			it.Equal(len(f.stored(t, databases...)), 40),
		)
	})
}

func TestRecorderSampleExactlyTheIntervalOldIsNotDue(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	ctx := bound(acme())
	f.recorder.Record(ctx, requests.Add(1))

	f.clock.advance(time.Minute)
	f.recorder.FlushIfDue(ctx)()
	exact := len(f.store.Updates())
	f.clock.advance(time.Nanosecond)
	f.recorder.FlushIfDue(ctx)()

	it.Then(t).Should(
		it.Equal(exact, 0),
		it.Equal(len(f.store.Updates()), 1),
	)
}

func TestRecorderRecordsWithACancelledOrNilContext(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{DefaultDatabase: globex()})
	cancelled, cancel := context.WithCancel(bound(acme()))
	cancel()
	var none context.Context

	f.recorder.Record(cancelled, requests.Add(1))
	f.recorder.Record(none, requests.Add(2))
	err := f.recorder.Flush(context.Background())

	it.Then(t).Should(
		it.Nil(err),
		it.Seq(f.stored(t, acme(), globex())).Equal(
			"tenant:acme 09:05 1 1 0 0", "tenant:globex 09:05 1 2 0 0",
		),
	)
}

func TestRecorderFlushWithACancelledContextKeepsTheData(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	f.recorder.Record(bound(acme()), requests.Add(1))
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	err := f.recorder.Flush(cancelled)
	written := len(f.store.Updates())
	later := f.recorder.Flush(context.Background())

	it.Then(t).Should(
		it.True(stderrors.Is(err, context.Canceled)),
		it.Equal(written, 0),
		it.Nil(later),
		it.Seq(f.stored(t, acme())).Equal("tenant:acme 09:05 1 1 0 0"),
	)
}

func flushed(recorder *unwatch.Recorder) <-chan error {
	done := make(chan error, 1)
	go func() { done <- recorder.Flush(context.Background()) }()

	return done
}

func TestRecorderFlushDuringADueFlushSendsTheRest(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f, ctx, release := dueAndHeld(t)
		wait := f.recorder.FlushIfDue(ctx)
		synctest.Wait()
		f.recorder.Record(ctx, requests.Add(2))

		done := flushed(f.recorder)
		synctest.Wait()
		during := len(f.store.Updates())
		close(release)
		err := <-done
		wait()

		updates := f.store.Updates()
		it.Then(t).Must(it.Nil(err), it.Equal(during, 1), it.Equal(len(updates), 2))
		it.Then(t).Should(
			it.True(updates[0].ID != updates[1].ID),
			it.Seq(f.stored(t, acme())).Equal("tenant:acme 09:05 1 1 0 0", "tenant:acme 09:07 1 2 0 0"),
		)
	})
}

// flushedWithin calls Flush with a deadline of the limit and returns its error
// and how long it took.
func flushedWithin(recorder *unwatch.Recorder, limit time.Duration) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()

	start := time.Now()
	err := recorder.Flush(ctx)

	return time.Since(start), err
}

func TestRecorderFlushEndsAtItsDeadlineWhileItWaitsForItsTurn(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f, ctx, release := dueAndHeld(t)
		wait := f.recorder.FlushIfDue(ctx)
		synctest.Wait()
		f.recorder.Record(ctx, requests.Add(2))

		took, err := flushedWithin(f.recorder, 200*time.Millisecond)
		during := len(f.store.Updates())
		close(release)
		wait()
		later := f.recorder.Flush(context.Background())

		it.Then(t).Should(
			it.Equal(took, 200*time.Millisecond),
			it.True(stderrors.Is(err, context.DeadlineExceeded)),
			it.Equal(during, 1),
			it.Nil(later),
			it.Equal(len(f.store.Updates()), 2),
			it.Seq(f.stored(t, acme())).Equal("tenant:acme 09:05 1 1 0 0", "tenant:acme 09:07 1 2 0 0"),
		)
	})
}

func TestRecorderFlushesWithANilContext(t *testing.T) {
	t.Parallel()

	var none context.Context
	f := recording(t, unwatch.Config{})
	f.recorder.Record(bound(acme()), requests.Add(1))
	f.clock.advance(2 * time.Minute)
	f.recorder.FlushIfDue(none)()
	due := f.stored(t, acme())
	f.recorder.Record(bound(acme()), requests.Add(2))
	err := f.recorder.Flush(none)

	each := recording(t, unwatch.Config{FlushInterval: unwatch.EveryInvocation})
	each.recorder.Record(bound(globex()), requests.Add(3))
	each.recorder.FlushIfEveryCall(none)

	it.Then(t).Should(
		it.Seq(due).Equal("tenant:acme 09:05 1 1 0 0"),
		it.Nil(err),
		it.Seq(f.stored(t, acme())).Equal("tenant:acme 09:05 1 1 0 0", "tenant:acme 09:07 1 2 0 0"),
		it.Seq(each.stored(t, globex())).Equal("tenant:globex 09:05 1 3 0 0"),
	)
}

// rowTimes returns the time of the row of every cell.
func rowTimes(rows *unwatch.Rows) []time.Time {
	times := []time.Time{}
	for cell := range rows.Cells() {
		times = append(times, cell.Row())
	}

	return times
}

func TestRecorderWithoutAClockRecordsAtTheTimeOfNow(t *testing.T) {
	t.Parallel()

	store, recorder, errMade := assembled(unwatch.Config{})
	it.Then(t).Must(it.Nil(errMade))

	before := time.Now()
	recorder.Record(bound(acme()), requests.Add(1))
	after := time.Now()
	errFlush := recorder.Flush(context.Background())
	rows, errRead := rowsBetween(store, acme(), before, after)
	it.Then(t).Must(it.Nil(errFlush), it.Nil(errRead))

	times := rowTimes(rows)
	it.Then(t).Must(it.Equal(len(times), 1))
	it.Then(t).Should(
		it.True(!times[0].Before(before.Truncate(time.Minute))),
		it.True(!times[0].After(after)),
	)
}

func TestRecorderFlushIfDueAlwaysReturnsAWait(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	ctx := bound(acme())

	idle := f.recorder.FlushIfDue(ctx)
	it.Then(t).Must(it.True(idle != nil))
	idle()

	f.recorder.Record(ctx, requests.Add(1))
	f.clock.advance(2 * time.Minute)
	f.recorder.FlushIfDue(ctx)()

	it.Then(t).Should(it.Equal(len(f.store.Updates()), 1))
}
