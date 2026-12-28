//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"math/rand"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

func withoutStep(t *testing.T, rows *unwatch.Rows) {
	t.Helper()

	rows.Add(requests.Add(1), clock(9, 5, 0))
	holds(t, rows)

	other := rowsOf(time.Minute, record{requests.Add(1), clock(9, 5, 0)})
	coarser, err := rows.Coarsen(time.Minute)

	invalidStep(t, err, "0s", "1m0s")
	invalidStep(t, rows.Merge(other), "0s", "1m0s")
	invalidStep(t, other.Merge(rows), "0s", "1m0s")
	invalidStep(t, rows.Merge(rows), "0s")
	it.Then(t).Should(it.True(coarser == nil))
	holds(t, other, sumCell(clock(9, 5, 0), numRequests, 1))
}

func mixedRecords() []record {
	return slices.Concat(
		recordsAt(clock(9, 5, 0),
			requests.Add(1), requests.Add(1),
			latency.Observe(1), latency.With("delete").Observe(2),
			latency.With("query").Observe(4), latency.With("mutate").Observe(1024),
			storage.Observe(5), storage.With("disk").Observe(6),
		),
		recordsAt(clock(9, 6, 0), requests.Add(3), latency.With("query").Observe(2)),
	)
}

func oneValue(row time.Time, label int, value int64, bucket int) entry {
	got := observed(row, label, 1, value, value, value)
	got.buckets = []pair{{bucket, 1}}

	return got
}

func mixedEntries() []entry {
	first, second := clock(9, 5, 0), clock(9, 6, 0)
	disk := level(first, 1, 6, 6, 6, 6, first)
	disk.labelled = true

	return []entry{
		sumCell(first, numRequests, 2),
		oneValue(first, -1, 1, 0),
		oneValue(first, 0, 2, 7),
		oneValue(first, 1, 4, 15),
		oneValue(first, 2, 1024, 79),
		level(first, 1, 5, 5, 5, 5, first),
		disk,
		sumCell(second, numRequests, 3),
		oneValue(second, 1, 2, 7),
	}
}

// Scenario 5.1 from specs/002-rows-aggregation/spec.md
func TestNewRowsRefusesStepThatIsNotPositive(t *testing.T) {
	t.Parallel()

	for _, step := range []time.Duration{0, -time.Minute} {
		rows, err := unwatch.NewRows(step)

		invalidStep(t, err, step.String())
		it.Then(t).Should(it.True(rows == nil))
	}
}

// Scenario 5.2 from specs/002-rows-aggregation/spec.md
func TestRowsWithoutCells(t *testing.T) {
	t.Parallel()

	fresh, err := unwatch.NewRows(time.Minute)

	it.Then(t).Should(
		it.Nil(err),
		it.True(fresh != nil),
	)
	holds(t, fresh)

	for _, rows := range []*unwatch.Rows{nil, {}} {
		withoutStep(t, rows)
	}
}

// Scenario 5.3 from specs/002-rows-aggregation/spec.md
func TestCellsComeInFixedOrder(t *testing.T) {
	t.Parallel()

	random := rand.New(rand.NewSource(seed))
	for range 10 {
		records := mixedRecords()
		random.Shuffle(len(records), func(i, j int) {
			records[i], records[j] = records[j], records[i]
		})

		holds(t, rowsOf(time.Minute, records...), mixedEntries()...)
	}
}

// Scenario 5.4 from specs/002-rows-aggregation/spec.md
func TestReadCellsCannotChangeRows(t *testing.T) {
	t.Parallel()

	at := clock(9, 5, 0)
	rows := rowsOf(time.Minute, recordsAt(at, requests.Add(1), latency.Observe(98))...)
	cells, got := slices.Collect(rows.Cells()), snapshot(rows)
	it.Then(t).Must(it.Equal(len(cells), 2), it.Equal(len(got), 2))
	it.Then(t).Must(it.Equal(len(got[1].buckets), 1))
	before, kept := render(got), cells[1]
	want := render([]entry{entryOf(kept)})

	got[0].sum, got[1].buckets[0] = 100, pair{1, 100}
	cells[0], cells[1] = unwatch.Cell{}, unwatch.Cell{}
	it.Then(t).Should(it.Equal(render(snapshot(rows)), before))

	rows.Add(latency.Observe(98), at)
	rows.Add(latency.Observe(410), at)
	it.Then(t).Should(
		it.Equal(render([]entry{entryOf(kept)}), want),
		it.True(render(snapshot(rows)) != before),
	)
}

func TestZeroCellIsEmpty(t *testing.T) {
	t.Parallel()

	it.Then(t).Should(
		it.Equal(render([]entry{entryOf(unwatch.Cell{})}), render([]entry{{}})),
	)
}

func TestIterationStopsEarly(t *testing.T) {
	t.Parallel()

	rows := rowsOf(time.Minute, recordsAt(clock(9, 5, 0),
		requests.Add(1), latency.Observe(98), latency.Observe(410),
	)...)

	cells, buckets := 0, 0
	for range rows.Cells() {
		cells++
		break
	}
	for cell := range rows.Cells() {
		for range cell.Buckets() {
			buckets++
			break
		}
	}

	it.Then(t).Should(
		it.Equal(cells, 1),
		it.Equal(buckets, 1),
	)
}

func TestStreamsOfTwoTypesStayApart(t *testing.T) {
	t.Parallel()

	at := clock(9, 5, 0)
	shared := unwatch.Gauge[Gateway, Storage](numRequests, unwatch.Item)
	counted := record{requests.Add(1), at}
	measured := record{shared.Observe(5), at}
	gauge := level(at, 1, 5, 5, 5, 5, at)
	gauge.number = numRequests

	for _, rows := range []*unwatch.Rows{
		fold(rowsOf(time.Minute, counted), rowsOf(time.Minute, measured)),
		fold(rowsOf(time.Minute, measured), rowsOf(time.Minute, counted)),
	} {
		holds(t, rows, sumCell(at, numRequests, 1), gauge)
	}
}

func addLocked(lock *sync.Mutex, rows *unwatch.Rows, records []record, times int) {
	for range times {
		for _, r := range records {
			lock.Lock()
			rows.Add(r.sample, r.at)
			lock.Unlock()
		}
	}
}

func entriesOf(cells []unwatch.Cell) string {
	entries := make([]entry, 0, len(cells))
	for _, cell := range cells {
		entries = append(entries, entryOf(cell))
	}

	return render(entries)
}

func readOften(changed *atomic.Bool, cells []unwatch.Cell, want string) {
	for range 100 {
		changed.CompareAndSwap(false, entriesOf(cells) != want)
	}
}

func TestConcurrentWritersAndReaders(t *testing.T) {
	t.Parallel()

	records := recordsAt(clock(9, 5, 0), requests.Add(1), latency.Observe(98), storage.Observe(2))
	shared := rowsOf(time.Minute, records...)
	kept := slices.Collect(shared.Cells())
	want := entriesOf(kept)

	var lock sync.Mutex
	var group sync.WaitGroup
	var changed atomic.Bool
	for range 4 {
		group.Go(func() { addLocked(&lock, shared, records, 100) })
		group.Go(func() { readOften(&changed, kept, want) })
	}
	group.Wait()

	alone := rowsOf(time.Minute, slices.Repeat(records, 401)...)
	it.Then(t).Should(
		it.True(!changed.Load()),
		it.Equal(len(snapshot(shared)), 3),
		it.Equal(render(snapshot(shared)), render(snapshot(alone))),
	)
}
