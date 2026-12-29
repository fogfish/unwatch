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
	"testing/quick"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

// randomSamples turns raw numbers into zeros, ones, exact powers of two and
// other values up to 2^40.
func randomSamples(raw []uint64) []int64 {
	samples := make([]int64, len(raw))
	for i, number := range raw {
		rest := number / 4
		switch number % 4 {
		case 0:
			samples[i] = 0
		case 1:
			samples[i] = 1
		case 2:
			samples[i] = 1 << (rest % 41)
		default:
			samples[i] = int64(rest % (1<<40 + 1))
		}
	}

	return samples
}

// percentileOf stores the samples in one minute and fetches one function of
// them over that minute.
func percentileOf(samples []int64, function unwatch.Func) ([]unwatch.Point, error) {
	setup, errSetup := assembleReader(unwatch.Config{})
	schema, errSchema := readSchema()
	records := make([]record, len(samples))
	for i, value := range samples {
		records[i] = record{latency.Observe(value), clock(8, 0, 10)}
	}
	errPut := appendRecords(setup.store, schema, acme(), finest(), 0, "aaaaaaaa", records...)

	query := firstMinute(unwatch.Query{Stream: latency, Func: function})
	series, err := setup.reader.Fetch(context.Background(), acme(), query)

	return series, stderrors.Join(errSetup, errSchema, errPut, err)
}

// estimatesWell compares the percentile n/1000 with the exact one, which is the
// sample of rank n·count/1000, rounded up and at least 1.
func estimatesWell(samples []int64, n int) bool {
	series, err := percentileOf(samples, unwatch.Quantile(float64(n)/1000))
	if err != nil || len(series) != 1 {
		return false
	}

	sorted := slices.Sorted(slices.Values(samples))
	exact := float64(sorted[max(1, (n*len(sorted)+999)/1000)-1])
	got := series[0].Value

	return series[0].Known && series[0].Count == uint64(len(sorted)) &&
		math.Abs(got-exact) <= 0.045*exact &&
		got >= float64(sorted[0]) && got <= float64(sorted[len(sorted)-1])
}

// Scenario 3.4 from specs/007-reader/spec.md
func TestReaderQuantileIsCloseToTheExactPercentile(t *testing.T) {
	t.Parallel()

	property := func(raw []uint64, n uint16) bool {
		return len(raw) == 0 || estimatesWell(randomSamples(raw), int(n%1001))
	}

	it.Then(t).Should(it.Nil(quick.Check(property, quickly())))
}

// Each merge of the rows with a copy of them doubles their samples, so that 10
// and 1000 become 2^41 samples, the edge case "A percentile of 0 or 1" from
// specs/007-reader/spec.md.
func TestReaderQuantileOneIsTheMaximumOfTrillionsOfSamples(t *testing.T) {
	t.Parallel()

	setup := reading(t, unwatch.Config{})
	schema, errSchema := readSchema()
	rows := rowsOf(finest().Step, recordsAt(clock(8, 0, 10), latency.Observe(10), latency.Observe(1000))...)
	failures := []error{errSchema}
	for range 40 {
		copied, err := rows.Coarsen(finest().Step)
		failures = append(failures, err, rows.Merge(copied))
	}
	segment, errEncode := schema.Encode(rows, clock(8, 0, 0))
	errPut := appendSegment(setup.store, acme(), finest(), clock(8, 0, 0), 0, "aaaaaaaa", segment)
	it.Then(t).Must(it.Nil(stderrors.Join(append(failures, errEncode, errPut)...)))

	series := fetched(t, setup, firstMinute(unwatch.Query{Stream: latency, Func: unwatch.Quantile(1)}))

	it.Then(t).Must(it.Equal(len(series), 1))
	it.Then(t).Should(
		it.Equal(series[0].Count, uint64(1)<<41),
		it.Equal(series[0].Value, 1000.0),
	)
}

func TestReaderQuantileAtTheEndsAndAtAWholeRank(t *testing.T) {
	t.Parallel()

	samples := make([]int64, 100)
	for i := range samples {
		samples[i] = int64(1000 * math.Pow(1.2, float64(i)))
	}
	lowest, errLowest := percentileOf(samples, unwatch.Quantile(0))
	highest, errHighest := percentileOf(samples, unwatch.Quantile(1))
	seventh, errSeventh := percentileOf(samples, unwatch.Quantile(0.07))

	it.Then(t).Must(
		it.Nil(stderrors.Join(errLowest, errHighest, errSeventh)),
		it.Equal(len(lowest)+len(highest)+len(seventh), 3),
	)
	it.Then(t).Should(
		it.Equal(lowest[0].Value, float64(samples[0])),
		it.Equal(highest[0].Value, float64(samples[99])),
		it.True(math.Abs(seventh[0].Value-float64(samples[6])) <= 0.045*float64(samples[6])),
	)
}
