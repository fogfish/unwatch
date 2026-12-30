//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"cmp"
	"context"
	stderrors "errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/sink/direct"
	"github.com/fogfish/unwatch/store/mem"
)

type (
	Depth struct{}

	Queues struct {
		Inbox  unwatch.Gauge
		Outbox unwatch.Gauge
	}

	Widened struct {
		Read  unwatch.Counter
		Write unwatch.Counter
		Purge unwatch.Counter
	}
)

const (
	numDepth = numUnlisted + 1 + iota
)

var depth = gateway.GaugeBy[Depth, Queues](numDepth, unwatch.Item)

// carriedSchema has the streams of recordedSchema and a labelled gauge.
func carriedSchema() (unwatch.Schema, error) {
	return unwatch.NewSchema(requests, errors, latency, storage, calls, depth)
}

// payloadAt returns the payload of a carrier recorder that records each record
// at its time and is drained at the time of the last one.
func payloadAt(t *testing.T, records ...record) []byte {
	t.Helper()

	timer := &testClock{}
	recorder := isolated(t, unwatch.Config{}, timer)
	for _, r := range records {
		timer.set(r.at)
		recorder.Record(context.Background(), r.sample)
	}

	return recorder.Drain()
}

// payloadOf returns the payload of the samples, recorded at exampleTime.
func payloadOf(t *testing.T, samples ...unwatch.Sample) []byte {
	t.Helper()

	return payloadAt(t, recordsAt(exampleTime, samples...)...)
}

// directOf returns a Recorder of carriedSchema over a store in memory, and a
// Reader of that store.
func directOf(t *testing.T, timer *testClock) (*unwatch.Recorder, *unwatch.Reader) {
	t.Helper()

	config := unwatch.Config{Clock: timer.now}
	schema, errSchema := carriedSchema()
	store, errStore := mem.New(config)
	sink, errSink := direct.New(store, "env-1", config)
	recorder, errRecorder := unwatch.NewRecorder(config, schema, sink)
	reader, errReader := unwatch.NewReader(config, schema, store)
	it.Then(t).Must(it.Nil(stderrors.Join(errSchema, errStore, errSink, errRecorder, errReader)))

	return recorder, reader
}

// recordedKinds records every stream and label of carriedSchema in two minutes.
func recordedKinds(ctx context.Context, recorder *unwatch.Recorder, timer *testClock) {
	recorder.Record(ctx,
		requests.Add(1), requests.Add(2), errors.Add(4), calls.Add(1), calls.By.Read.Add(2), calls.By.Write.Add(3),
		storage.Observe(10), storage.Observe(-3), storage.Observe(4), depth.Observe(2), depth.By.Inbox.Observe(7), depth.By.Outbox.Observe(9),
		latency.Observe(40), latency.By.Query.Observe(98), latency.By.Mutate.Observe(410),
	)
	timer.advance(time.Minute)
	recorder.Record(ctx,
		requests.Add(5), errors.Add(1), calls.Add(2), calls.By.Read.Add(1), calls.By.Write.Add(1),
		storage.Observe(20), depth.Observe(5), depth.By.Inbox.Observe(8), depth.By.Outbox.Observe(11),
		latency.Observe(41), latency.By.Query.Observe(120), latency.By.Mutate.Observe(7),
	)
}

// readerOfRecorded reads what a Recorder that recorded every stream has written.
func readerOfRecorded(t *testing.T) *unwatch.Reader {
	t.Helper()

	timer := &testClock{at: exampleTime}
	recorder, reader := directOf(t, timer)
	recordedKinds(bound(acme()), recorder, timer)
	it.Then(t).Must(it.Nil(recorder.Flush(context.Background())))

	return reader
}

// readerOfAbsorbed reads what a Recorder that absorbed the same samples has
// written.
func readerOfAbsorbed(t *testing.T) *unwatch.Reader {
	t.Helper()

	timer := &testClock{at: exampleTime}
	schema, errSchema := carriedSchema()
	it.Then(t).Must(it.Nil(errSchema))
	source := carrying(t, schema, unwatch.Config{}, timer)
	recordedKinds(context.Background(), source, timer)
	recorder, reader := directOf(t, timer)
	recorder.Absorb(acme(), source.Drain())
	it.Then(t).Must(it.Nil(recorder.Flush(context.Background())))

	return reader
}

// askedFor is one query of each of the functions for each of the streams.
func askedFor(functions []unwatch.Func, streams ...unwatch.Query) []unwatch.Query {
	queries := []unwatch.Query{}
	for _, query := range streams {
		query.From, query.To = clock(9, 5, 0), clock(9, 7, 0)
		queries = append(queries, asking(query, functions)...)
	}

	return queries
}

// queriesOfEverything asks for every function of every stream and label of
// carriedSchema.
func queriesOfEverything() []unwatch.Query {
	return slices.Concat(
		askedFor(counterFunctions(),
			unwatch.Query{Stream: requests}, unwatch.Query{Stream: errors}, unwatch.Query{Stream: calls},
			unwatch.Query{Stream: calls.By.Read}, unwatch.Query{Stream: calls.By.Write},
		),
		askedFor(gaugeFunctions(),
			unwatch.Query{Stream: storage}, unwatch.Query{Stream: depth},
			unwatch.Query{Stream: depth.By.Inbox}, unwatch.Query{Stream: depth.By.Outbox},
		),
		askedFor(histogramFunctions(),
			unwatch.Query{Stream: latency}, unwatch.Query{Stream: latency.By.Query},
			unwatch.Query{Stream: latency.By.Mutate},
		),
	)
}

// seriesRead returns one line for each point of each query, and the number of
// queries whose points are all unknown.
func seriesRead(t *testing.T, reader *unwatch.Reader, queries []unwatch.Query) (lines []string, blank int) {
	t.Helper()

	for i, query := range queries {
		series, err := reader.Fetch(context.Background(), acme(), query)
		it.Then(t).Must(it.Nil(err))
		for _, line := range rendered(series) {
			lines = append(lines, fmt.Sprintf("%d %s", i, line))
		}
		if !slices.ContainsFunc(series, func(p unwatch.Point) bool { return p.Known }) {
			blank++
		}
	}

	return lines, blank
}

// Scenario 1.1 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbedMetricsReadAsRecordedOnes(t *testing.T) {
	t.Parallel()

	queries := queriesOfEverything()

	want, blank := seriesRead(t, readerOfRecorded(t), queries)
	got, _ := seriesRead(t, readerOfAbsorbed(t), queries)

	it.Then(t).Should(
		it.Equal(blank, 0),
		it.Seq(got).Equal(want...),
	)
}

// Scenario 1.2 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbedRowsCombineWithThoseOfTheCaller(t *testing.T) {
	t.Parallel()

	payload := payloadOf(t, requests.Add(2), errors.Add(1))
	f := recording(t, unwatch.Config{})
	f.recorder.Record(bound(acme()), requests.Add(1))

	f.recorder.Absorb(acme(), payload)

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:05 1 3 0 0", "tenant:acme 09:05 2 1 0 0"),
		it.Equal(len(f.store.Updates()), 1),
	)
}

// Scenario 1.3 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbedRowsKeepTheTimeOfTheMeasurement(t *testing.T) {
	t.Parallel()

	payload := payloadOf(t, requests.Add(1))
	f := recording(t, unwatch.Config{})
	f.clock.advance(5 * time.Minute)

	f.recorder.Absorb(acme(), payload)

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:05 1 1 0 0"),
	)
}

// Scenario 1.4 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestEachPayloadReachesItsDatabaseOnly(t *testing.T) {
	t.Parallel()

	first, second := payloadOf(t, requests.Add(1)), payloadOf(t, requests.Add(2))
	f := recording(t, unwatch.Config{})

	f.recorder.Absorb(acme(), first)
	f.recorder.Absorb(globex(), second)

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, acme(), globex())).Equal("tenant:acme 09:05 1 1 0 0", "tenant:globex 09:05 1 2 0 0"),
	)
}

// Edge case of the zero database with a default one, from
// specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbWithoutADatabaseUsesTheDefault(t *testing.T) {
	t.Parallel()

	payload := payloadOf(t, requests.Add(1), errors.Add(1))
	f := recording(t, unwatch.Config{DefaultDatabase: globex()})

	f.recorder.Absorb(unwatch.Database{}, payload)

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, globex())).Equal("tenant:globex 09:05 1 1 0 0", "tenant:globex 09:05 2 1 0 0"),
	)
}

// Edge case of the zero database without a default one, from
// specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbWithoutAnyDatabaseCountsTheRowsAsUnbound(t *testing.T) {
	t.Parallel()

	payload := payloadOf(t, requests.Add(1), requests.Add(1), errors.Add(1))
	f := recording(t, unwatch.Config{})

	f.recorder.Absorb(unwatch.Database{}, payload)
	err := f.recorder.Flush(context.Background())

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(f.recorder.Drops(), unwatch.Drops{Unbound: 2}),
		it.Equal(len(f.store.Updates()), 0),
	)
}

// Edge case of a payload absorbed twice, from
// specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbCountsAPayloadEachTime(t *testing.T) {
	t.Parallel()

	payload := payloadOf(t, requests.Add(1))
	f := recording(t, unwatch.Config{})

	f.recorder.Absorb(acme(), payload)
	f.recorder.Absorb(acme(), payload)

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:05 1 2 0 0"),
	)
}

// Edge case of clocks that differ, from
// specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbKeepsRowsLaterThanTheClock(t *testing.T) {
	t.Parallel()

	payload := payloadAt(t, record{requests.Add(1), exampleTime.Add(time.Hour)})
	f := recording(t, unwatch.Config{})

	f.recorder.Absorb(acme(), payload)

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 10:05 1 1 0 0"),
	)
}

// Edge case of a label that the caller does not know, from
// specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbKeepsAnUnknownLabel(t *testing.T) {
	t.Parallel()

	widened := gateway.CounterBy[Calls, Widened](numCalls)
	schema, err := unwatch.NewSchema(requests, errors, latency, storage, widened)
	it.Then(t).Must(it.Nil(err))
	source := carrying(t, schema, unwatch.Config{}, &testClock{at: exampleTime})

	source.Record(context.Background(), widened.By.Purge.Add(1))

	it.Then(t).Should(
		it.Seq(absorbed(t, source.Drain())).Equal("tenant:acme 09:05 5/3 1 0 0"),
	)
}

// Edge case of a caller in carrier mode, from
// specs/010-carrier-payload-drain-and-absorb/spec.md
func TestCarrierCallerDrainsWhatItAbsorbed(t *testing.T) {
	t.Parallel()

	payload := payloadOf(t, errors.Add(2))
	caller := isolated(t, unwatch.Config{}, &testClock{at: exampleTime})
	caller.Record(context.Background(), requests.Add(1))

	caller.Absorb(globex(), payload)

	it.Then(t).Should(
		it.Seq(absorbed(t, caller.Drain())).Equal("tenant:acme 09:05 1 1 0 0", "tenant:acme 09:05 2 2 0 0"),
	)
}

// Edge case of a payload absorbed while a flush sends, from
// specs/010-carrier-payload-drain-and-absorb/spec.md
func TestPayloadAbsorbedDuringAFlushWaitsForTheNext(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f, ctx, release := dueAndHeld(t)
		payload := payloadOf(t, errors.Add(2))
		wait := f.recorder.FlushIfDue(ctx)
		synctest.Wait()

		f.recorder.Absorb(acme(), payload)
		close(release)
		wait()
		during := len(f.store.Updates())

		it.Then(t).Should(
			it.Equal(during, 1),
			it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:05 1 1 0 0", "tenant:acme 09:05 2 2 0 0"),
			it.Equal(len(f.store.Updates()), 2),
		)
	})
}

// Edge case of the ownership of a payload, from
// specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbDoesNotKeepThePayload(t *testing.T) {
	t.Parallel()

	payload := payloadOf(t, requests.Add(3))
	f := recording(t, unwatch.Config{})

	f.recorder.Absorb(acme(), payload)
	clear(payload)

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:05 1 3 0 0"),
	)
}

// Scenario 5.1 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbDropsRowsOlderThanTheLateLimit(t *testing.T) {
	t.Parallel()

	payload := payloadAt(t,
		record{requests.Add(1), exampleTime.Add(-2 * time.Hour)}, record{requests.Add(2), exampleTime},
	)
	f := recording(t, unwatch.Config{LateLimit: time.Hour})

	f.recorder.Absorb(acme(), payload)

	it.Then(t).Should(
		it.Equal(f.recorder.Drops(), unwatch.Drops{Late: 1}),
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:05 1 2 0 0"),
	)
}

// Scenario 5.1 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbKeepsARowExactlyTheLateLimitOld(t *testing.T) {
	t.Parallel()

	payload := payloadOf(t, requests.Add(1))
	f := recording(t, unwatch.Config{LateLimit: time.Hour})
	f.clock.set(clock(10, 5, 0))

	f.recorder.Absorb(acme(), payload)

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:05 1 1 0 0"),
		it.Equal(f.recorder.Drops(), unwatch.Drops{}),
	)
}

// Scenario 5.2 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbKeepsTheMemoryCap(t *testing.T) {
	t.Parallel()

	payload := payloadAt(t,
		record{requests.Add(2), clock(9, 3, 0)},
		record{requests.Add(3), clock(9, 6, 0)},
		record{errors.Add(4), clock(9, 6, 0)},
	)
	f := recording(t, unwatch.Config{MemoryCap: 2})
	f.recorder.Record(bound(acme()), requests.Add(1))

	f.recorder.Absorb(acme(), payload)

	it.Then(t).Should(
		it.Equal(f.recorder.Drops(), unwatch.Drops{Overflow: 2}),
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:06 1 3 0 0", "tenant:acme 09:06 2 4 0 0"),
	)
}

// Scenario 5.3 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbedRowsAreDueAfterTheFlushInterval(t *testing.T) {
	t.Parallel()

	payload := payloadAt(t, record{requests.Add(1), exampleTime.Add(-10 * time.Minute)})
	f, ctx := recording(t, unwatch.Config{}), context.Background()

	f.recorder.Absorb(acme(), payload)
	f.recorder.FlushIfDue(ctx)()
	arrived := len(f.store.Updates())
	f.clock.advance(time.Minute)
	f.recorder.FlushIfDue(ctx)()
	exact := len(f.store.Updates())
	f.clock.advance(time.Second)
	f.recorder.FlushIfDue(ctx)()

	it.Then(t).Should(
		it.Equal(arrived, 0),
		it.Equal(exact, 0),
		it.Seq(f.stored(t, acme())).Equal("tenant:acme 08:55 1 1 0 0"),
	)
}

// Scenario 5.4 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbedRowsDoNotPostponeTheFlush(t *testing.T) {
	t.Parallel()

	payload := payloadAt(t, record{errors.Add(2), exampleTime.Add(-10 * time.Minute)})
	f, ctx := recording(t, unwatch.Config{}), context.Background()
	f.recorder.Record(bound(acme()), requests.Add(1))
	f.clock.advance(50 * time.Second)

	f.recorder.Absorb(acme(), payload)
	f.recorder.FlushIfDue(ctx)()
	early := len(f.store.Updates())
	f.clock.advance(11 * time.Second)
	f.recorder.FlushIfDue(ctx)()

	it.Then(t).Should(
		it.Equal(early, 0),
		it.Seq(f.stored(t, acme())).Equal("tenant:acme 08:55 2 2 0 0", "tenant:acme 09:05 1 1 0 0"),
	)
}

// storedRequests returns the total of requests that the database holds.
func storedRequests(t *testing.T, f fixture, db unwatch.Database) int64 {
	t.Helper()

	rows, err := rowsStored(f.store, db)
	it.Then(t).Must(it.Nil(err))

	total := int64(0)
	for cell := range rows.Cells() {
		if cell.Number() == numRequests {
			total += cell.Sum()
		}
	}

	return total
}

// concurrently runs the function in n goroutines and waits for all of them.
func concurrently(n int, run func()) {
	var group sync.WaitGroup
	for range n {
		group.Go(run)
	}
	group.Wait()
}

// flushingUntil flushes and reads the drops until done is closed, and then
// sends the first error of its flushes.
func flushingUntil(recorder *unwatch.Recorder, done <-chan struct{}) <-chan error {
	result := make(chan error, 1)
	go func() {
		var first error
		for {
			select {
			case <-done:
				result <- first
				return
			default:
				first = cmp.Or(first, recorder.Flush(context.Background()))
				recorder.Drops()
			}
		}
	}()

	return result
}

// Scenario 6.1 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestConcurrentRecordAndAbsorbLoseNothing(t *testing.T) {
	t.Parallel()

	payload := payloadOf(t, requests.Add(1))
	f := recording(t, unwatch.Config{MemoryCap: 1_000_000})
	done := make(chan struct{})
	flushing := flushingUntil(f.recorder, done)

	concurrently(8, func() {
		for range 100 {
			f.recorder.Record(bound(acme()), requests.Add(1))
			f.recorder.Absorb(acme(), payload)
		}
	})
	close(done)

	it.Then(t).Should(
		it.Nil(<-flushing),
		it.Nil(f.recorder.Flush(context.Background())),
		it.Equal(storedRequests(t, f, acme()), 1600),
		it.Equal(f.recorder.Drops(), unwatch.Drops{}),
	)
}

// drainedUntil drains the recorder until done is closed, and then sends every
// payload that it got.
func drainedUntil(recorder *unwatch.Recorder, done <-chan struct{}) <-chan [][]byte {
	result := make(chan [][]byte, 1)
	go func() {
		payloads := [][]byte{}
		for {
			select {
			case <-done:
				result <- payloads
				return
			default:
				if payload := recorder.Drain(); payload != nil {
					payloads = append(payloads, payload)
				}
			}
		}
	}()

	return result
}

// Scenario 6.2 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestConcurrentDrainsKeepEachSampleOnce(t *testing.T) {
	t.Parallel()

	recorder := isolated(t, unwatch.Config{}, &testClock{at: exampleTime})
	done := make(chan struct{})
	one, two := drainedUntil(recorder, done), drainedUntil(recorder, done)
	concurrently(8, func() {
		for range 100 {
			recorder.Record(context.Background(), requests.Add(1))
		}
	})
	close(done)

	f := recording(t, unwatch.Config{})
	for _, payload := range slices.Concat(<-one, <-two, [][]byte{recorder.Drain()}) {
		f.recorder.Absorb(acme(), payload)
	}
	err := f.recorder.Flush(context.Background())

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(storedRequests(t, f, acme()), 800),
		it.Equal(recorder.Drops(), unwatch.Drops{}),
	)
}
