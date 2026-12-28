//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	stderrors "errors"
	"fmt"
	"math/rand"
	"slices"
	"testing"
	"testing/quick"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

const seed = 20261228

type record struct {
	sample unwatch.Sample
	at     time.Time
}

type pair struct {
	index int
	count uint64
}

type entry struct {
	row      time.Time
	number   int
	label    int
	labelled bool
	kind     unwatch.StreamType
	sum      int64
	count    uint64
	min      int64
	max      int64
	last     int64
	lastAt   time.Time
	buckets  []pair
}

func quickly() *quick.Config {
	return &quick.Config{MaxCount: 200, Rand: rand.New(rand.NewSource(seed))}
}

func clock(hour, minute, second int) time.Time {
	return time.Date(2026, time.December, 28, hour, minute, second, 0, time.UTC)
}

func rowsOf(step time.Duration, records ...record) *unwatch.Rows {
	rows, err := unwatch.NewRows(step)
	if err != nil {
		return nil
	}

	for _, r := range records {
		rows.Add(r.sample, r.at)
	}

	return rows
}

func recordsAt(at time.Time, samples ...unwatch.Sample) []record {
	records := make([]record, 0, len(samples))
	for _, sample := range samples {
		records = append(records, record{sample, at})
	}

	return records
}

func exampleRecords() []record {
	query := latency.With("query")

	return slices.Concat(
		recordsAt(clock(9, 5, 1), requests.Add(1), requests.Add(1), requests.Add(1), errors.Add(1)),
		recordsAt(clock(9, 5, 30), query.Observe(98), query.Observe(120), query.Observe(410)),
		recordsAt(clock(9, 6, 59), requests.Add(1), query.Observe(105)),
	)
}

func exampleRows() *unwatch.Rows {
	return rowsOf(time.Minute, exampleRecords()...)
}

func entryOf(cell unwatch.Cell) entry {
	label, labelled := cell.Label()
	last, lastAt := cell.Last()
	got := entry{
		row: cell.Row(), number: cell.Number(), label: label, labelled: labelled,
		kind: cell.Type(), sum: cell.Sum(), count: cell.Count(),
		min: cell.Min(), max: cell.Max(), last: last, lastAt: lastAt,
	}

	for index, count := range cell.Buckets() {
		got.buckets = append(got.buckets, pair{index, count})
	}

	return got
}

func snapshot(rows *unwatch.Rows) []entry {
	var entries []entry
	for cell := range rows.Cells() {
		entries = append(entries, entryOf(cell))
	}

	return entries
}

func render(entries []entry) string {
	return fmt.Sprint(entries)
}

func holds(t *testing.T, rows *unwatch.Rows, want ...entry) {
	t.Helper()

	it.Then(t).Should(
		it.Equal(render(snapshot(rows)), render(want)),
	)
}

func single(t *testing.T, rows *unwatch.Rows) entry {
	t.Helper()

	entries := snapshot(rows)
	it.Then(t).Must(it.Equal(len(entries), 1))

	return entries[0]
}

func withoutBuckets(entries []entry) []entry {
	for i := range entries {
		entries[i].buckets = nil
	}

	return entries
}

func invalidStep(t *testing.T, err error, texts ...string) {
	t.Helper()

	it.Then(t).Must(
		it.True(stderrors.Is(err, unwatch.ErrInvalidStep)),
	)
	for _, text := range texts {
		it.Then(t).Should(
			it.String(err.Error()).Contain(text),
		)
	}
}

func sumCell(row time.Time, number int, sum int64) entry {
	return entry{row: row, number: number, kind: unwatch.TypeCounter, sum: sum}
}

func observed(row time.Time, label int, count uint64, sum, smallest, largest int64) entry {
	return entry{
		row: row, number: numLatency, label: max(label, 0), labelled: label >= 0,
		kind: unwatch.TypeHistogram, count: count, sum: sum, min: smallest, max: largest,
	}
}

func level(row time.Time, count uint64, sum, smallest, largest, last int64, lastAt time.Time) entry {
	return entry{
		row: row, number: numStorage, kind: unwatch.TypeGauge,
		count: count, sum: sum, min: smallest, max: largest, last: last, lastAt: lastAt,
	}
}

// Scenario 1.1 from specs/002-rows-aggregation/spec.md
func TestRowsFoldSamplesIntoCells(t *testing.T) {
	t.Parallel()

	got := withoutBuckets(snapshot(exampleRows()))

	it.Then(t).Should(
		it.Equal(render(got), render([]entry{
			sumCell(clock(9, 5, 0), numRequests, 3),
			sumCell(clock(9, 5, 0), numErrors, 1),
			observed(clock(9, 5, 0), 1, 3, 628, 98, 410),
			sumCell(clock(9, 6, 0), numRequests, 1),
			observed(clock(9, 6, 0), 1, 1, 105, 105, 105),
		})),
	)
}

// Scenario 1.2 from specs/002-rows-aggregation/spec.md
func TestRowHoldsItsWholeInterval(t *testing.T) {
	t.Parallel()

	rows := rowsOf(time.Minute,
		record{requests.Add(1), clock(9, 5, 0)},
		record{requests.Add(1), clock(9, 6, 0).Add(-time.Nanosecond)},
		record{requests.Add(1), clock(9, 6, 0)},
	)

	holds(t, rows,
		sumCell(clock(9, 5, 0), numRequests, 2),
		sumCell(clock(9, 6, 0), numRequests, 1),
	)
}

// Scenario 1.3 from specs/002-rows-aggregation/spec.md
func TestRowsAreAlignedToTheEpoch(t *testing.T) {
	t.Parallel()

	rows := rowsOf(7*24*time.Hour, record{requests.Add(1), clock(9, 5, 0)})

	holds(t, rows, sumCell(time.Date(2026, time.December, 24, 0, 0, 0, 0, time.UTC), numRequests, 1))
}

// Scenario 1.4 from specs/002-rows-aggregation/spec.md
func TestRowsAreAlignedBeforeTheEpoch(t *testing.T) {
	t.Parallel()

	at := time.Date(1969, time.December, 31, 23, 59, 30, 0, time.UTC)
	rows := rowsOf(time.Minute, record{requests.Add(1), at})

	holds(t, rows, sumCell(time.Date(1969, time.December, 31, 23, 59, 0, 0, time.UTC), numRequests, 1))
}

// Scenario 1.5 from specs/002-rows-aggregation/spec.md
func TestEachLabelHasItsOwnCell(t *testing.T) {
	t.Parallel()

	rows := rowsOf(time.Minute, recordsAt(clock(9, 5, 0),
		latency.With("query").Observe(10),
		latency.With("mutate").Observe(20),
		latency.With("delete").Observe(30),
		latency.Observe(40),
	)...)
	got := withoutBuckets(snapshot(rows))

	it.Then(t).Should(
		it.Equal(render(got), render([]entry{
			observed(clock(9, 5, 0), -1, 1, 40, 40, 40),
			observed(clock(9, 5, 0), 0, 1, 30, 30, 30),
			observed(clock(9, 5, 0), 1, 1, 10, 10, 10),
			observed(clock(9, 5, 0), 2, 1, 20, 20, 20),
		})),
	)
}

// Scenario 1.6 from specs/002-rows-aggregation/spec.md
func TestGaugeCellSummarisesLevels(t *testing.T) {
	t.Parallel()

	rows := rowsOf(time.Minute,
		record{storage.Observe(-5), clock(9, 5, 10)},
		record{storage.Observe(20), clock(9, 5, 30)},
		record{storage.Observe(7), clock(9, 5, 20)},
	)

	holds(t, rows, level(clock(9, 5, 0), 3, 22, -5, 20, 20, clock(9, 5, 30)))
}

// Scenario 1.7 from specs/002-rows-aggregation/spec.md
func TestInvalidSampleChangesNothing(t *testing.T) {
	t.Parallel()

	rows := rowsOf(time.Minute, record{requests.Add(1), clock(9, 5, 0)})

	for _, sample := range []unwatch.Sample{requests.Add(-1), latency.Observe(-1), {}} {
		rows.Add(sample, clock(9, 5, 0))
	}

	holds(t, rows, sumCell(clock(9, 5, 0), numRequests, 1))
}

func TestRowsTreatOneInstantInTwoZonesAsOne(t *testing.T) {
	t.Parallel()

	utc := clock(9, 5, 30)
	ahead := utc.In(time.FixedZone("ahead", 3*60*60))

	for _, records := range [][]record{
		{{storage.Observe(2), utc}, {storage.Observe(1), ahead}},
		{{storage.Observe(1), ahead}, {storage.Observe(2), utc}},
	} {
		holds(t, rowsOf(time.Minute, records...), level(clock(9, 5, 0), 2, 3, 1, 2, 2, utc))
	}
}

func TestRowsIgnoreTheMonotonicClock(t *testing.T) {
	t.Parallel()

	now := time.Now()
	rows := rowsOf(time.Minute,
		record{storage.Observe(1), now},
		record{storage.Observe(2), now.Round(0)},
	)

	holds(t, rows, level(now.Truncate(time.Minute).UTC(), 2, 3, 1, 2, 2, now.Round(0).UTC()))
}

func TestGaugeAboveZeroNeverReportsZero(t *testing.T) {
	t.Parallel()

	rows := rowsOf(time.Minute,
		record{storage.Observe(5), clock(9, 5, 10)},
		record{storage.Observe(9), clock(9, 5, 5)},
	)

	holds(t, rows, level(clock(9, 5, 0), 2, 14, 5, 9, 5, clock(9, 5, 10)))
}

func TestCounterOfZerosHasCell(t *testing.T) {
	t.Parallel()

	rows := rowsOf(time.Minute, record{requests.Add(0), clock(9, 5, 0)})

	holds(t, rows, sumCell(clock(9, 5, 0), numRequests, 0))
}

func TestGaugeSamplesOfOneTimeAndValue(t *testing.T) {
	t.Parallel()

	rows := rowsOf(time.Minute, recordsAt(clock(9, 5, 0), storage.Observe(7), storage.Observe(7))...)

	holds(t, rows, level(clock(9, 5, 0), 2, 14, 7, 7, 7, clock(9, 5, 0)))
}
