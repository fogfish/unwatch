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
	"math"
	"slices"
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

func between(query unwatch.Query, from, to time.Time) unwatch.Query {
	query.From, query.To = from, to

	return query
}

func firstMinute(query unwatch.Query) unwatch.Query {
	return between(query, clock(8, 0, 0), clock(8, 1, 0))
}

func observedAt(t *testing.T, records ...record) readerSetup {
	t.Helper()

	setup := reading(t, unwatch.Config{})
	put(t, setup.store, finest(), 0, "aaaaaaaa", records...)

	return setup
}

// givesInTheFirstMinute fetches the minute from 08:00 with each function and
// compares its one point with the value of that function.
func givesInTheFirstMinute(t *testing.T, setup readerSetup, query unwatch.Query, count uint64, functions []unwatch.Func, values []float64) {
	t.Helper()

	for i, function := range functions {
		query.Func = function
		series := fetched(t, setup, firstMinute(query))
		want := []unwatch.Point{knownAt(clock(8, 0, 0), values[i], count)}

		it.Then(t).Should(it.Seq(rendered(series)).Equal(rendered(want)...))
	}
}

// Scenario 3.1 from specs/007-reader/spec.md
func TestReaderRateOfACounterIsPerSecond(t *testing.T) {
	t.Parallel()

	setup := observedAt(t,
		record{requests.Add(60), clock(8, 0, 10)}, record{requests.Add(30), clock(8, 0, 20)},
		record{requests.Add(90), clock(8, 5, 0)},
	)
	query := between(unwatch.Query{Stream: requests, Func: unwatch.Rate}, clock(8, 0, 0), clock(8, 15, 0))
	minutes := fetched(t, setup, query)
	query.MaxPoints = 1
	whole := fetched(t, setup, query)

	want := zeros(clock(8, 0, 0), time.Minute, 15)
	want[0].Value, want[5].Value = 1.5, 1.5

	it.Then(t).Should(
		it.Seq(rendered(minutes)).Equal(rendered(want)...),
		it.Seq(rendered(whole)).Equal(rendered([]unwatch.Point{knownAt(clock(8, 0, 0), 0.2, 0)})...),
	)
}

// Scenario 3.2 from specs/007-reader/spec.md
func TestReaderFunctionsOfAHistogram(t *testing.T) {
	t.Parallel()

	setup := observedAt(t, recordsAt(clock(8, 0, 10), latency.Observe(10), latency.Observe(20), latency.Observe(90))...)

	givesInTheFirstMinute(t, setup, unwatch.Query{Stream: latency}, 3,
		[]unwatch.Func{unwatch.Rate, unwatch.Sum, unwatch.Average, unwatch.Min, unwatch.Max},
		[]float64{0.05, 120, 40, 10, 90},
	)
}

// Scenario 3.3 from specs/007-reader/spec.md
func TestReaderFunctionsOfAGauge(t *testing.T) {
	t.Parallel()

	setup := observedAt(t,
		record{storage.Observe(100), clock(8, 0, 10)}, record{storage.Observe(300), clock(8, 0, 20)},
		record{storage.Observe(200), clock(8, 0, 30)},
	)

	givesInTheFirstMinute(t, setup, unwatch.Query{Stream: storage}, 3,
		[]unwatch.Func{unwatch.Average, unwatch.Min, unwatch.Max, unwatch.Last},
		[]float64{200, 100, 300, 200},
	)
}

// Scenario 3.5 from specs/007-reader/spec.md
func TestReaderNamedPercentilesAreQuantiles(t *testing.T) {
	t.Parallel()

	setup := observedAt(t, recordsAt(clock(8, 0, 10), latency.Observe(10), latency.Observe(200), latency.Observe(3000))...)
	named := []unwatch.Func{unwatch.P50, unwatch.P99, unwatch.P999}
	for i, q := range []float64{0.50, 0.99, 0.999} {
		query := firstMinute(unwatch.Query{Stream: latency, Func: named[i]})
		short := rendered(fetched(t, setup, query))
		query.Func = unwatch.Quantile(q)
		long := rendered(fetched(t, setup, query))

		it.Then(t).Must(it.Equal(len(short), 1))
		it.Then(t).Should(
			it.Equal(named[i], unwatch.Quantile(q)),
			it.Seq(long).Equal(short...),
		)
	}
}

// Scenario 3.6 from specs/007-reader/spec.md
func TestReaderQuantileOfFewSamplesCarriesTheirCount(t *testing.T) {
	t.Parallel()

	setup := observedAt(t, recordsAt(clock(8, 0, 10), latency.Observe(100), latency.Observe(200), latency.Observe(300))...)
	highest := fetched(t, setup, firstMinute(unwatch.Query{Stream: latency, Func: unwatch.P99}))
	middle := fetched(t, setup, firstMinute(unwatch.Query{Stream: latency, Func: unwatch.P50}))

	it.Then(t).Must(it.Equal(len(middle), 1))
	it.Then(t).Should(
		it.Seq(rendered(highest)).Equal(rendered([]unwatch.Point{knownAt(clock(8, 0, 0), 300, 3)})...),
		it.True(math.Abs(middle[0].Value-200) <= 0.045*200),
		it.Equal(middle[0].Count, 3),
	)
}

// Scenario 3.7 from specs/007-reader/spec.md
func TestReaderDeltaIsTheDifferenceBetweenIntervals(t *testing.T) {
	t.Parallel()

	setup := observedAt(t,
		record{transactions.Observe(100), clock(7, 59, 10)}, record{transactions.Observe(150), clock(8, 0, 10)},
		record{transactions.Observe(170), clock(8, 1, 10)},
	)
	query := unwatch.Query{Stream: transactions, Func: unwatch.Delta}
	series := fetched(t, setup, between(query, clock(8, 0, 0), clock(8, 2, 0)))

	it.Then(t).Should(it.Seq(rendered(series)).Equal(rendered([]unwatch.Point{
		knownAt(clock(8, 0, 0), 50, 1), knownAt(clock(8, 1, 0), 20, 1),
	})...))
}

// Scenario 3.8 from specs/007-reader/spec.md
func TestReaderDeltaOfADecreasedTotalIsUnknown(t *testing.T) {
	t.Parallel()

	setup := observedAt(t,
		record{transactions.Observe(100), clock(8, 0, 10)}, record{transactions.Observe(170), clock(8, 1, 10)},
		record{transactions.Observe(20), clock(8, 2, 10)}, record{transactions.Observe(25), clock(8, 3, 10)},
	)
	query := unwatch.Query{Stream: transactions, Func: unwatch.Delta}
	series := fetched(t, setup, between(query, clock(8, 1, 0), clock(8, 4, 0)))

	it.Then(t).Should(it.Seq(rendered(series)).Equal(rendered([]unwatch.Point{
		knownAt(clock(8, 1, 0), 70, 1), unknownAt(clock(8, 2, 0)), knownAt(clock(8, 3, 0), 5, 1),
	})...))
}

func TestReaderRefusesAFunctionThatTheTypeDoesNotHave(t *testing.T) {
	t.Parallel()

	setup := recent(t)
	every := slices.Concat(gaugeFunctions(), histogramFunctions())
	for _, row := range []struct {
		query unwatch.Query
		has   []unwatch.Func
	}{
		{unwatch.Query{Stream: requests}, counterFunctions()},
		{unwatch.Query{Stream: storage}, gaugeFunctions()},
		{unwatch.Query{Stream: latency}, histogramFunctions()},
	} {
		for _, query := range asking(between(row.query, exampleTime.Add(-time.Hour), exampleTime), every) {
			_, err := setup.reader.Fetch(context.Background(), acme(), query)
			has := slices.Contains(row.has, query.Func)

			it.Then(t).Should(it.True(has && err == nil || !has && stderrors.Is(err, unwatch.ErrInvalidQuery)))
		}
	}
}

func TestReaderDeltaOfLargeTotalsLosesNothing(t *testing.T) {
	t.Parallel()

	setup := observedAt(t,
		record{transactions.Observe(1 << 62), clock(8, 0, 10)},
		record{transactions.Observe(1<<62 + 1), clock(8, 1, 10)},
	)
	query := unwatch.Query{Stream: transactions, Func: unwatch.Delta}
	series := fetched(t, setup, between(query, clock(8, 1, 0), clock(8, 2, 0)))

	it.Then(t).Should(it.Seq(rendered(series)).Equal(rendered([]unwatch.Point{knownAt(clock(8, 1, 0), 1, 1)})...))
}

func TestReaderCountOfACounterIsZero(t *testing.T) {
	t.Parallel()

	setup := observedAt(t, recordsAt(clock(8, 0, 10), requests.Add(2), requests.Add(3))...)

	givesInTheFirstMinute(t, setup, unwatch.Query{Stream: requests}, 0,
		[]unwatch.Func{unwatch.Sum}, []float64{5},
	)
}
