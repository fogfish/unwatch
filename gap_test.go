//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

func aligned(at time.Time, step time.Duration) time.Time {
	return time.Unix(at.Unix()/seconds(step)*seconds(step), 0).UTC()
}

// carry marks the points from first to last as known, with the value and no
// sample of their own.
func carry(points []unwatch.Point, first, last int, value float64) {
	for i := first; i <= last; i++ {
		points[i] = knownAt(points[i].Time, value, 0)
	}
}

func matches(t *testing.T, setup readerSetup, query unwatch.Query, want []unwatch.Point) {
	t.Helper()

	series := fetched(t, setup, query)

	it.Then(t).Should(it.Seq(rendered(series)).Equal(rendered(want)...))
}

func oneMinuteOfSamples(t *testing.T) readerSetup {
	t.Helper()

	return observedAt(t, recordsAt(clock(8, 0, 10), requests.Add(1), latency.Observe(10))...)
}

// Scenario 4.1 from specs/007-reader/spec.md
func TestReaderGivesZeroForAMinuteWithoutSamples(t *testing.T) {
	t.Parallel()

	setup := oneMinuteOfSamples(t)
	for _, row := range []struct {
		query unwatch.Query
		first unwatch.Point
	}{
		{unwatch.Query{Stream: requests, Func: unwatch.Sum}, knownAt(clock(8, 0, 0), 1, 0)},
		{unwatch.Query{Stream: requests, Func: unwatch.Rate}, knownAt(clock(8, 0, 0), 1.0/60, 0)},
		{unwatch.Query{Stream: latency, Func: unwatch.Sum}, knownAt(clock(8, 0, 0), 10, 1)},
		{unwatch.Query{Stream: latency, Func: unwatch.Rate}, knownAt(clock(8, 0, 0), 1.0/60, 1)},
	} {
		want := []unwatch.Point{row.first, knownAt(clock(8, 1, 0), 0, 0)}
		matches(t, setup, between(row.query, clock(8, 0, 0), clock(8, 2, 0)), want)
	}
}

// Scenario 4.2 from specs/007-reader/spec.md
func TestReaderGivesNoPercentileForAMinuteWithoutSamples(t *testing.T) {
	t.Parallel()

	setup := oneMinuteOfSamples(t)
	query := between(unwatch.Query{Stream: latency}, clock(8, 0, 0), clock(8, 2, 0))
	for _, asked := range asking(query, []unwatch.Func{unwatch.P99, unwatch.Average, unwatch.Min, unwatch.Max}) {
		matches(t, setup, asked, []unwatch.Point{knownAt(clock(8, 0, 0), 10, 1), unknownAt(clock(8, 1, 0))})
	}
}

// Scenario 4.3 from specs/007-reader/spec.md
func TestReaderCarriesAGaugeUpToItsHeartbeat(t *testing.T) {
	t.Parallel()

	setup := observedAt(t, record{queued.Observe(7), clock(8, 0, 30)})
	want := unknowns(clock(8, 0, 0), time.Minute, 7)
	carry(want, 1, 5, 7)
	want[0] = knownAt(clock(8, 0, 0), 7, 1)

	query := between(unwatch.Query{Stream: queued}, clock(8, 0, 0), clock(8, 7, 0))
	for _, asked := range asking(query, []unwatch.Func{unwatch.Last, unwatch.Average, unwatch.Min, unwatch.Max}) {
		matches(t, setup, asked, want)
	}
}

// Scenario 4.4 from specs/007-reader/spec.md
func TestReaderCarriesAGaugeIntoTheRange(t *testing.T) {
	t.Parallel()

	setup := observedAt(t, record{queued.Observe(7), clock(7, 58, 30)})
	want := unknowns(clock(8, 0, 0), time.Minute, 5)
	carry(want, 0, 3, 7)

	query := unwatch.Query{Stream: queued, Func: unwatch.Last}
	matches(t, setup, between(query, clock(8, 0, 0), clock(8, 5, 0)), want)
}

// Scenario 4.5 from specs/007-reader/spec.md
func TestReaderCarriesNothingWithoutAHeartbeat(t *testing.T) {
	t.Parallel()

	setup := observedAt(t, record{transactions.Observe(5), clock(8, 0, 30)})
	want := unknowns(clock(8, 0, 0), time.Minute, 3)
	want[0] = knownAt(clock(8, 0, 0), 5, 1)

	query := unwatch.Query{Stream: transactions, Func: unwatch.Last}
	matches(t, setup, between(query, clock(8, 0, 0), clock(8, 3, 0)), want)
}

// longAgo is the query over the range from 410 to 390 days ago, which the
// retention of the coarsest archive splits after 60 points of 4 hours.
func longAgo(query unwatch.Query) unwatch.Query {
	return between(query, exampleTime.Add(-410*day), exampleTime.Add(-390*day))
}

// Scenario 4.6 from specs/007-reader/spec.md
func TestReaderDoesNotKnowWhatIsBeforeRetention(t *testing.T) {
	t.Parallel()

	setup := reading(t, unwatch.Config{})
	put(t, setup.store, coarsest(), 0, "aaaaaaaa",
		recordsAt(exampleTime.Add(-399*day), requests.Add(1), storage.Observe(5), latency.Observe(10))...)
	first := aligned(exampleTime.Add(-410*day), 4*time.Hour)

	added, observed := zeros(first, 4*time.Hour, 121), zeros(first, 4*time.Hour, 121)
	copy(added, unknowns(first, 4*time.Hour, 60))
	copy(observed, unknowns(first, 4*time.Hour, 60))
	added[66].Value, observed[66] = 1, knownAt(observed[66].Time, 10, 1)
	levels := unknowns(first, 4*time.Hour, 121)
	carry(levels, 67, 72, 5)
	levels[66] = knownAt(levels[66].Time, 5, 1)

	matches(t, setup, longAgo(unwatch.Query{Stream: requests, Func: unwatch.Sum}), added)
	matches(t, setup, longAgo(unwatch.Query{Stream: latency, Func: unwatch.Sum}), observed)
	matches(t, setup, longAgo(unwatch.Query{Stream: storage, Func: unwatch.Last}), levels)
}

// Scenario 4.7 from specs/007-reader/spec.md
func TestReaderDoesNotKnowAPointWithTooManyUnknownRows(t *testing.T) {
	t.Parallel()

	from := aligned(exampleTime.Add(-100*day), 16*time.Hour)
	query := between(unwatch.Query{Stream: transactions, Func: unwatch.Last}, from, from.Add(12*16*time.Hour))
	query.MaxPoints = 12
	strict := unknowns(from, 16*time.Hour, 12)
	strict[1] = knownAt(strict[1].Time, 30, 2)
	lenient := unknowns(from, 16*time.Hour, 12)
	lenient[0], lenient[1] = knownAt(lenient[0].Time, 10, 1), strict[1]

	for xff, want := range map[float64][]unwatch.Point{0: strict, 0.75: lenient} {
		setup := reading(t, unwatch.Config{XFF: xff})
		put(t, setup.store, coarsest(), 0, "aaaaaaaa",
			record{transactions.Observe(10), from.Add(time.Hour)},
			record{transactions.Observe(20), from.Add(17 * time.Hour)},
			record{transactions.Observe(30), from.Add(21 * time.Hour)},
		)
		matches(t, setup, query, want)
	}
}

// Scenario 4.7 from specs/007-reader/spec.md
func TestReaderKnowsAPointWhoseShareOfUnknownRowsIsTheLimit(t *testing.T) {
	t.Parallel()

	from := aligned(exampleTime.Add(-100*day), 400*time.Hour)
	query := between(unwatch.Query{Stream: transactions, Func: unwatch.Last}, from, from.Add(400*time.Hour))
	query.MaxPoints = 1

	for sampled, want := range map[int]unwatch.Point{71: knownAt(from, 71, 71), 70: unknownAt(from)} {
		setup := reading(t, unwatch.Config{XFF: 0.29})
		records := make([]record, sampled)
		for i := range records {
			at := from.Add(time.Duration(4*i+1) * time.Hour)
			records[i] = record{transactions.Observe(int64(i + 1)), at}
		}
		put(t, setup.store, coarsest(), 0, "aaaaaaaa", records...)
		matches(t, setup, query, []unwatch.Point{want})
	}
}

// Scenario 4.8 from specs/007-reader/spec.md
func TestReaderDoesNotKnowWhatHasNotBegun(t *testing.T) {
	t.Parallel()

	setup := observedAt(t, append(
		recordsAt(clock(9, 0, 10), requests.Add(1), storage.Observe(5), latency.Observe(10)),
		record{requests.Add(2), clock(9, 8, 0)})...)
	added, levels, observed := unknowns(clock(9, 0, 0), time.Minute, 10),
		unknowns(clock(9, 0, 0), time.Minute, 10), unknowns(clock(9, 0, 0), time.Minute, 10)
	carry(added, 1, 5, 0)
	carry(levels, 1, 5, 5)
	carry(observed, 1, 5, 0)
	added[0], added[8] = knownAt(added[0].Time, 1, 0), knownAt(added[8].Time, 2, 0)
	levels[0], observed[0] = knownAt(levels[0].Time, 5, 1), knownAt(observed[0].Time, 10, 1)

	from, to := clock(9, 0, 0), clock(9, 10, 0)
	matches(t, setup, between(unwatch.Query{Stream: requests, Func: unwatch.Sum}, from, to), added)
	matches(t, setup, between(unwatch.Query{Stream: storage, Func: unwatch.Last}, from, to), levels)
	matches(t, setup, between(unwatch.Query{Stream: latency, Func: unwatch.Sum}, from, to), observed)
}

func TestReaderGivesZeroForACounterBesideRowsOfAnotherStream(t *testing.T) {
	t.Parallel()

	setup := observedAt(t, record{latency.Observe(10), clock(8, 0, 10)})
	query := unwatch.Query{Stream: requests, Func: unwatch.Sum}

	matches(t, setup, between(query, clock(8, 0, 0), clock(8, 2, 0)), zeros(clock(8, 0, 0), time.Minute, 2))
}

func TestReaderCarriesNothingFromBeforeTheRetentionOfTheArchive(t *testing.T) {
	t.Parallel()

	from := clock(9, 7, 0).Add(-2 * day)
	query := between(unwatch.Query{Stream: storage, Func: unwatch.Last}, from, from.Add(3*time.Minute))
	gone := unknowns(from, time.Minute, 3)
	held := unknowns(from, time.Minute, 3)
	carry(held, 0, 2, 5)

	for before, want := range map[time.Duration][]unwatch.Point{210 * time.Second: gone, 90 * time.Second: held} {
		setup := observedAt(t,
			record{storage.Observe(5), from.Add(-before)}, record{requests.Add(1), from.Add(time.Minute)},
		)
		matches(t, setup, query, want)
	}
}

func TestReaderShowsARowThatIsStoredBeyondRetention(t *testing.T) {
	t.Parallel()

	setup := reading(t, unwatch.Config{})
	put(t, setup.store, coarsest(), 0, "aaaaaaaa", record{requests.Add(1), exampleTime.Add(-405 * day)})
	first := aligned(exampleTime.Add(-410*day), 4*time.Hour)
	want := zeros(first, 4*time.Hour, 121)
	copy(want, unknowns(first, 4*time.Hour, 60))
	want[30] = knownAt(want[30].Time, 1, 0)

	matches(t, setup, longAgo(unwatch.Query{Stream: requests, Func: unwatch.Sum}), want)
}

func TestReaderDoesNotCountWhatHasNotBegunAsUnknown(t *testing.T) {
	t.Parallel()

	current := aligned(exampleTime, 16*time.Hour)
	setup := observedAt(t,
		record{transactions.Observe(10), current.Add(30 * time.Minute)},
		record{transactions.Observe(7), current.Add(-15 * time.Hour)},
	)
	query := unwatch.Query{Stream: transactions, Func: unwatch.Last, MaxPoints: 12}
	series := fetched(t, setup, between(query, current.Add(-11*16*time.Hour), current.Add(16*time.Hour)))

	it.Then(t).Must(it.Equal(len(series), 12))
	it.Then(t).Should(it.Seq(rendered(series[10:])).Equal(rendered([]unwatch.Point{
		unknownAt(current.Add(-16 * time.Hour)), knownAt(current, 10, 1),
	})...))
}
