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
	"slices"
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

// dashboard is a setup with samples of counters, gauges and histograms, where
// storage and queued were last observed before 08:00.
func dashboard(t *testing.T) readerSetup {
	t.Helper()

	at := clock(8, 0, 10)

	return observedAt(t,
		record{requests.Add(1), at}, record{errors.Add(1), at}, record{calls.With("read").Add(2), at},
		record{latency.Observe(10), at}, record{latency.With("query").Observe(20), at},
		record{transactions.Observe(40), at}, record{transactions.Observe(45), clock(8, 30, 0)},
		record{storage.Observe(100), clock(8, 0, 0).Add(-22 * time.Hour)},
		record{storage.Observe(130), clock(8, 30, 0)}, record{queued.Observe(3), clock(7, 57, 0)},
	)
}

// everyQuery is every function of every declared stream and label.
func everyQuery() []unwatch.Query {
	found := [][]unwatch.Query{}
	for _, query := range []unwatch.Query{
		{Stream: requests}, {Stream: errors}, {Stream: calls},
		{Stream: calls.With("read")}, {Stream: calls.With("write")},
	} {
		found = append(found, asking(query, counterFunctions()))
	}
	for _, query := range []unwatch.Query{{Stream: storage}, {Stream: queued}, {Stream: transactions}} {
		found = append(found, asking(query, gaugeFunctions()))
	}
	for _, query := range []unwatch.Query{
		{Stream: latency}, {Stream: latency.With("query")},
		{Stream: latency.With("mutate")}, {Stream: latency.With("other")},
	} {
		found = append(found, asking(query, histogramFunctions()))
	}

	return slices.Concat(found...)
}

func readOnce(t *testing.T, setup readerSetup, from, to time.Time) unwatch.Snapshot {
	t.Helper()

	snapshot, err := setup.reader.FetchAll(context.Background(), acme(), from, to, 500)
	it.Then(t).Should(it.Nil(err))

	return snapshot
}

// Scenario 5.1 from specs/007-reader/spec.md
func TestReaderSnapshotGivesEverySeriesFromOneRead(t *testing.T) {
	t.Parallel()

	setup := dashboard(t)
	snapshot := readOnce(t, setup, exampleTime.Add(-7*day), exampleTime)
	read := setup.store.noted()
	for _, query := range everyQuery() {
		series, err := snapshot.Series(query.Stream, query.Func)

		it.Then(t).Must(it.Nil(err), it.Equal(len(series), 43))
	}

	it.Then(t).Should(
		it.Seq(read).Equal("begin 0", "end 0", "begin 1", "end 1", "begin 2", "end 2"),
		it.Seq(setup.store.noted()).Equal(read...),
	)
}

// Scenario 5.2 from specs/007-reader/spec.md
func TestReaderSnapshotSeriesEqualThoseOfFetch(t *testing.T) {
	t.Parallel()

	setup, from, to := dashboard(t), clock(8, 0, 0), clock(9, 0, 0)
	snapshot := readOnce(t, setup, from, to)
	for _, query := range everyQuery() {
		want := rendered(fetched(t, setup, between(query, from, to)))
		series, err := snapshot.Series(query.Stream, query.Func)

		it.Then(t).Must(it.Nil(err), it.Equal(len(want), 60))
		it.Then(t).Should(it.Seq(rendered(series)).Equal(want...))
	}

	carried, err := snapshot.Series(storage, unwatch.Last)
	it.Then(t).Must(it.Nil(err), it.Equal(len(carried), 60))
	it.Then(t).Should(it.Equal(carried[0].Value, 100), it.True(carried[0].Known))
}

// Scenario 5.3 from specs/007-reader/spec.md
func TestReaderSnapshotStepIsTheDistanceOfItsPoints(t *testing.T) {
	t.Parallel()

	setup := recent(t)
	for back, step := range map[time.Duration]time.Duration{time.Hour: time.Minute, 7 * day: 4 * time.Hour} {
		snapshot := readOnce(t, setup, exampleTime.Add(-back), exampleTime)
		series, err := snapshot.Series(requests, unwatch.Sum)

		it.Then(t).Must(it.Nil(err), it.True(len(series) > 1))
		it.Then(t).Should(
			it.Equal(snapshot.Step(), step),
			it.Equal(series[1].Time.Sub(series[0].Time), step),
		)
	}
}

func holdsNoStream(t *testing.T, snapshot unwatch.Snapshot) {
	t.Helper()

	series, err := snapshot.Series(requests, unwatch.Sum)

	it.Then(t).Should(
		it.Equal(snapshot.Step(), 0),
		it.True(series == nil),
		it.True(stderrors.Is(err, unwatch.ErrUnknownStream)),
	)
}

func TestReaderZeroSnapshotHasNoStreams(t *testing.T) {
	t.Parallel()

	holdsNoStream(t, unwatch.Snapshot{})
}

func TestReaderSnapshotOfAnEmptyRange(t *testing.T) {
	t.Parallel()

	snapshot := readOnce(t, recent(t), exampleTime, exampleTime)
	series, err := snapshot.Series(requests, unwatch.Sum)

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(len(series), 0),
		it.Equal(snapshot.Step(), time.Minute),
	)
}

func TestReaderSnapshotIsZeroWithAnError(t *testing.T) {
	t.Parallel()

	setup, from := recent(t), exampleTime.Add(-time.Hour)
	negative, errNegative := setup.reader.FetchAll(context.Background(), acme(), from, exampleTime, -1)
	setup.store.failure = errStoreFailed
	failed, errFailed := setup.reader.FetchAll(context.Background(), acme(), from, exampleTime, 500)

	it.Then(t).Should(
		it.True(stderrors.Is(errNegative, unwatch.ErrInvalidQuery)),
		it.True(stderrors.Is(errFailed, errStoreFailed)),
	)
	holdsNoStream(t, negative)
	holdsNoStream(t, failed)
}

func TestReaderSnapshotIsNotChangedThroughASeries(t *testing.T) {
	t.Parallel()

	snapshot := readOnce(t, recent(t), exampleTime.Add(-time.Hour), exampleTime)
	first, errFirst := snapshot.Series(requests, unwatch.Sum)
	it.Then(t).Must(it.Nil(errFirst), it.True(len(first) > 0))

	want := rendered(first)
	first[0].Value = 100
	again, errAgain := snapshot.Series(requests, unwatch.Sum)

	it.Then(t).Should(
		it.Nil(errAgain),
		it.Seq(rendered(again)).Equal(want...),
	)
}

func TestReaderSnapshotFromManyGoroutines(t *testing.T) {
	t.Parallel()

	snapshot := readOnce(t, recent(t), exampleTime.Add(-time.Hour), exampleTime)
	results := make(chan []string, 8)
	for range cap(results) {
		go func() {
			series, _ := snapshot.Series(requests, unwatch.Rate)
			results <- rendered(series)
		}()
	}

	first := <-results
	it.Then(t).Should(it.True(len(first) > 0))
	for range cap(results) - 1 {
		it.Then(t).Should(it.Seq(<-results).Equal(first...))
	}
}
