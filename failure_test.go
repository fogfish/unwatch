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
	"maps"
	"testing"
	"testing/quick"
	"testing/synctest"
	"time"

	"github.com/fogfish/faults"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/storetest"
)

const errStoreFailed = faults.Type("store failed")

// failing returns a plan that fails every update, after applying it or without.
func failing(apply bool) storetest.Plan {
	return func(context.Context, storetest.Update) (bool, error) {
		return apply, errStoreFailed
	}
}

// failingFor returns a plan that fails the updates of one database only.
func failingFor(db unwatch.Database, apply bool) storetest.Plan {
	return func(_ context.Context, update storetest.Update) (bool, error) {
		if update.Key.Database() != db {
			return true, nil
		}

		return apply, errStoreFailed
	}
}

func updatesOf(updates []storetest.Update, db unwatch.Database) []storetest.Update {
	found := []storetest.Update{}
	for _, update := range updates {
		if update.Key.Database() == db {
			found = append(found, update)
		}
	}

	return found
}

func byID(updates []storetest.Update, id unwatch.SegmentID) (same, other []storetest.Update) {
	for _, update := range updates {
		if update.ID == id {
			same = append(same, update)
		} else {
			other = append(other, update)
		}
	}

	return same, other
}

func linesFor(databases []unwatch.Database, sum int) []string {
	lines := []string{}
	for _, db := range databases {
		lines = append(lines, fmt.Sprintf("%s 09:05 1 %d 0 0", db, sum))
	}

	return lines
}

func threeDatabases() []unwatch.Database {
	return []unwatch.Database{acme(), globex(), tenant("initech")}
}

// Scenario 3.1 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderResendsOnlyTheFailedUpdate(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	f.recorder.Record(bound(threeDatabases()...), requests.Add(1))
	f.store.Script(failingFor(globex(), true))
	err := f.recorder.Flush(context.Background())
	f.store.Script(nil)
	again := f.recorder.Flush(context.Background())

	updates := f.store.Updates()
	failed := updatesOf(updates, globex())
	it.Then(t).Must(it.Equal(len(updates), 4), it.Equal(len(failed), 2))
	it.Then(t).Should(
		it.True(stderrors.Is(err, errStoreFailed)),
		it.Nil(again),
		it.Equiv(updates[3], failed[0]),
		it.Seq(f.stored(t, threeDatabases()...)).Equal(linesFor(threeDatabases(), 1)...),
	)
}

// keptAndNewer fails the flush of one sample and then records a newer one of the
// same page, which is not due yet.
func keptAndNewer(ctx context.Context, f fixture) {
	f.store.Script(failing(false))
	f.recorder.Record(ctx, requests.Add(1))
	f.clock.advance(2 * time.Minute)
	f.recorder.FlushIfDue(ctx)()

	f.store.Script(nil)
	f.recorder.Record(ctx, requests.Add(2))
}

// Scenario 3.2 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderSendsNewerSamplesBesideTheKeptSegment(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	ctx := bound(acme())
	keptAndNewer(ctx, f)
	f.clock.advance(2 * time.Minute)

	f.recorder.FlushIfDue(ctx)()

	updates := f.store.Updates()
	it.Then(t).Must(it.Equal(len(updates), 3))
	resent, newer := byID(updates[1:], updates[0].ID)
	it.Then(t).Must(it.Equal(len(resent), 1), it.Equal(len(newer), 1))
	it.Then(t).Should(
		it.Equiv(resent[0], updates[0]),
		it.Equal(newer[0].Key, updates[0].Key),
		it.Seq(f.stored(t, acme())).Equal("tenant:acme 09:05 1 1 0 0", "tenant:acme 09:07 1 2 0 0"),
	)
}

// Scenario 3.3 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderResendsBeforeNewerSamplesAreDue(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	ctx := bound(acme())
	keptAndNewer(ctx, f)

	f.recorder.FlushIfDue(ctx)()

	updates := f.store.Updates()
	it.Then(t).Must(it.Equal(len(updates), 2))
	it.Then(t).Should(
		it.Equiv(updates[1], updates[0]),
		it.Seq(f.stored(t, acme())).Equal("tenant:acme 09:05 1 1 0 0"),
	)
}

// Scenario 3.4 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderFlushEndsWithinTheTimeout(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f, databases := recording(t, unwatch.Config{}), tenants(40)
		f.store.Script(holding(nil))
		f.recorder.Record(bound(databases...), requests.Add(1))

		start := time.Now()
		err := f.recorder.Flush(context.Background())
		took, attempted := time.Since(start), len(f.store.Updates())
		f.store.Script(nil)
		later := f.recorder.Flush(context.Background())

		it.Then(t).Should(
			it.Equal(took, time.Second),
			it.True(stderrors.Is(err, context.DeadlineExceeded)),
			it.True(attempted >= 1 && attempted <= 16),
			it.Nil(later),
			it.Seq(f.stored(t, databases...)).Equal(linesFor(databases, 1)...),
		)
	})
}

func failsThenRecovers(t *testing.T, interval time.Duration) {
	f, ctx := recording(t, unwatch.Config{FlushInterval: interval}), bound(acme())
	f.store.Script(failing(false))
	f.recorder.Record(ctx, requests.Add(1))
	f.clock.advance(2 * time.Minute)

	f.recorder.FlushIfDue(ctx)()
	f.recorder.FlushIfEveryCall(ctx)
	err := f.recorder.Flush(ctx)
	tried := len(f.store.Updates())
	f.store.Script(nil)
	f.recorder.Record(ctx, requests.Add(2))
	after := f.recorder.Flush(ctx)

	it.Then(t).Should(
		it.True(stderrors.Is(err, errStoreFailed)),
		it.Equal(tried, 2),
		it.Nil(after),
		it.Seq(f.stored(t, acme())).Equal("tenant:acme 09:05 1 1 0 0", "tenant:acme 09:07 1 2 0 0"),
	)
}

// Scenario 3.5 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderNeverFailsTheRequestForAFailingStore(t *testing.T) {
	t.Parallel()

	for _, interval := range []time.Duration{time.Minute, unwatch.EveryInvocation} {
		synctest.Test(t, func(t *testing.T) {
			failsThenRecovers(t, interval)
		})
	}
}

// Scenario 3.6 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderFlushEndsAtTheDeadlineOfTheCaller(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := recording(t, unwatch.Config{})
		f.store.Script(holding(nil))
		f.recorder.Record(bound(acme()), requests.Add(1))
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()

		start := time.Now()
		err := f.recorder.Flush(ctx)
		took := time.Since(start)
		f.store.Script(nil)
		later := f.recorder.Flush(context.Background())

		it.Then(t).Should(
			it.Equal(took, 200*time.Millisecond),
			it.True(stderrors.Is(err, context.DeadlineExceeded)),
			it.Nil(later),
			it.Seq(f.stored(t, acme())).Equal("tenant:acme 09:05 1 1 0 0"),
		)
	})
}

// move is one drawn step of a run against a failing store.
type move struct{ Kind, Tenant, Value uint8 }

func played(f fixture, m move, recorded map[unwatch.Database]int64) {
	db := threeDatabases()[m.Tenant%3]
	switch m.Kind % 7 {
	case 0, 1:
		value := int64(m.Value%9) + 1
		f.recorder.Record(bound(db), requests.Add(value))
		recorded[db] += value
	case 2:
		f.clock.advance(time.Duration(m.Value%120) * time.Second)
	case 3:
		f.store.Script(failingFor(db, m.Value%2 == 0))
	case 4:
		f.store.Script(nil)
	case 5:
		f.recorder.FlushIfDue(context.Background())()
	default:
		_ = f.recorder.Flush(context.Background())
	}
}

func totals(store unwatch.Store) (map[unwatch.Database]int64, error) {
	sums := map[unwatch.Database]int64{}
	for _, db := range threeDatabases() {
		rows, err := rowsStored(store, db)
		if err != nil {
			return nil, err
		}
		for cell := range rows.Cells() {
			sums[db] += cell.Sum()
		}
	}

	return sums, nil
}

func countedAtMostOnce(store unwatch.Store, recorded map[unwatch.Database]int64) bool {
	stored, err := totals(store)
	for db, sum := range stored {
		if sum > recorded[db] {
			return false
		}
	}

	return err == nil
}

func countsExactlyOnce(f fixture, moves []move) bool {
	recorded := map[unwatch.Database]int64{}
	for _, m := range moves {
		played(f, m, recorded)
		if !countedAtMostOnce(f.store, recorded) {
			return false
		}
	}

	f.store.Script(nil)
	errFlush := f.recorder.Flush(context.Background())
	stored, errStored := totals(f.store)

	return errFlush == nil && errStored == nil && maps.Equal(stored, recorded)
}

func TestRecorderCountsEverySampleExactlyOnceAfterFailures(t *testing.T) {
	t.Parallel()

	property := func(moves []move) bool {
		return countsExactlyOnce(recording(t, unwatch.Config{}), moves)
	}

	it.Then(t).Should(it.Nil(quick.Check(property, quickly())))
}

const smallCap = 5

// tally counts what a run recorded.
type tally struct {
	rows, refused uint64
	flushes       []int
}

func (n tally) recordedOrDropped(f fixture) bool {
	lines, err := linesOf(f.store, threeDatabases()...)
	drops := f.recorder.Drops()

	return err == nil &&
		uint64(len(lines))+drops.Overflow == n.rows &&
		drops.Invalid+drops.Unbound == n.refused
}

func (n tally) play(f fixture, m move) tally {
	switch m.Kind % 4 {
	case 0:
		databases := threeDatabases()[:1+m.Tenant%3]
		f.clock.advance(time.Minute)
		f.recorder.Record(bound(databases...), requests.Add(int64(m.Value)))
		n.rows += uint64(len(databases))
	case 1:
		f.recorder.Record(context.Background(), requests.Add(1))
		n.refused++
	case 2:
		f.recorder.Record(bound(acme()), requests.Add(-1))
		n.refused++
	default:
		return n.flush(f)
	}

	return n
}

// flush notes how many rows a flush added to the store.
func (n tally) flush(f fixture) tally {
	before, _ := linesOf(f.store, threeDatabases()...)
	_ = f.recorder.Flush(context.Background())
	after, _ := linesOf(f.store, threeDatabases()...)
	n.flushes = append(n.flushes, len(after)-len(before))

	return n
}

func accountsForEverySample(f fixture, moves []move) bool {
	var n tally
	for _, m := range moves {
		n = n.play(f, m)
	}
	n = n.flush(f)

	for _, sent := range n.flushes {
		if sent > smallCap {
			return false
		}
	}

	return n.recordedOrDropped(f)
}

func TestRecorderAccountsForEveryDroppedSampleAndRow(t *testing.T) {
	t.Parallel()

	property := func(moves []move) bool {
		return accountsForEverySample(recording(t, unwatch.Config{MemoryCap: smallCap}), moves)
	}

	it.Then(t).Should(it.Nil(quick.Check(property, quickly())))
}
