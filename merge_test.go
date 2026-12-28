//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/quick"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

type batch []record

func drawnTimes() []time.Time {
	return []time.Time{
		clock(9, 5, 0), clock(9, 5, 30), clock(9, 6, 0), clock(9, 16, 0),
		clock(9, 44, 59), clock(13, 0, 0), clock(17, 30, 0),
		clock(9, 5, 30).In(time.FixedZone("ahead", 3*60*60)),
		time.Date(1969, time.December, 31, 19, 0, 0, 0, time.UTC),
		time.Date(1969, time.December, 31, 23, 59, 30, 0, time.UTC),
	}
}

func drawnValues() []int64 {
	return []int64{math.MinInt64, math.MaxInt64, -1, 0, 1, 2, 4, 98, 105, 1024}
}

func drawnStreams() []func(int64) unwatch.Sample {
	return []func(int64) unwatch.Sample{
		requests.Add, errors.Add, latency.Observe,
		latency.With("query").Observe, latency.With("mutate").Observe, latency.With("delete").Observe,
		storage.Observe, storage.With("disk").Observe,
	}
}

func pick[T any](random *rand.Rand, values []T) T {
	return values[random.Intn(len(values))]
}

// Generate draws samples from few streams, values and times, so that they
// collide in cells and at instants.
func (batch) Generate(random *rand.Rand, size int) reflect.Value {
	records := make(batch, random.Intn(size+1))
	for i := range records {
		sample := pick(random, drawnStreams())(pick(random, drawnValues()))
		records[i] = record{sample, pick(random, drawnTimes())}
	}

	return reflect.ValueOf(records)
}

func folded(records batch) *unwatch.Rows {
	return rowsOf(time.Minute, records...)
}

func fold(into *unwatch.Rows, others ...*unwatch.Rows) *unwatch.Rows {
	for _, other := range others {
		if err := into.Merge(other); err != nil {
			return nil
		}
	}

	return into
}

func levelRows(value int64) *unwatch.Rows {
	return rowsOf(time.Minute, record{storage.Observe(value), clock(9, 5, 0)})
}

// Scenario 3.1 from specs/002-rows-aggregation/spec.md
func TestMergeEqualsDirectAdding(t *testing.T) {
	t.Parallel()

	records := exampleRecords()
	into := rowsOf(time.Minute, records[:5]...)
	other := rowsOf(time.Minute, records[5:]...)
	before := render(snapshot(other))

	err := into.Merge(other)

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(render(snapshot(into)), render(snapshot(exampleRows()))),
		it.Equal(len(snapshot(into)), 5),
		it.Equal(render(snapshot(other)), before),
	)
}

// Scenario 3.2 from specs/002-rows-aggregation/spec.md
func TestMergeIsCommutative(t *testing.T) {
	t.Parallel()

	property := func(a, b batch) bool {
		direct := render(snapshot(folded(slices.Concat(a, b))))

		return render(snapshot(fold(folded(a), folded(b)))) == direct &&
			render(snapshot(fold(folded(b), folded(a)))) == direct
	}

	it.Then(t).Should(
		it.Nil(quick.Check(property, quickly())),
		it.Equal(len(snapshot(fold(exampleRows(), levelRows(1)))), 6),
	)
}

// Scenario 3.3 from specs/002-rows-aggregation/spec.md
func TestMergeIsAssociative(t *testing.T) {
	t.Parallel()

	property := func(a, b, c batch) bool {
		direct := render(snapshot(folded(slices.Concat(a, b, c))))
		left := fold(fold(folded(a), folded(b)), folded(c))
		right := fold(folded(a), fold(folded(b), folded(c)))

		return render(snapshot(left)) == direct && render(snapshot(right)) == direct
	}

	it.Then(t).Should(
		it.Nil(quick.Check(property, quickly())),
		it.Equal(len(snapshot(fold(exampleRows(), fold(levelRows(1), levelRows(2))))), 6),
	)
}

// Scenario 3.4 from specs/002-rows-aggregation/spec.md
func TestLargerValueWinsAtOneTime(t *testing.T) {
	t.Parallel()

	want := level(clock(9, 5, 0), 2, 40, 10, 30, 30, clock(9, 5, 0))

	for _, values := range [][2]int64{{10, 30}, {30, 10}} {
		into := levelRows(values[0])
		err := into.Merge(levelRows(values[1]))

		it.Then(t).Should(it.Nil(err))
		holds(t, into, want)
	}
}

// Scenario 3.5 from specs/002-rows-aggregation/spec.md
func TestMergeRefusesAnotherStep(t *testing.T) {
	t.Parallel()

	fine := rowsOf(time.Minute, record{requests.Add(1), clock(9, 5, 0)})
	coarse := rowsOf(15*time.Minute, record{requests.Add(2), clock(9, 5, 0)})

	invalidStep(t, fine.Merge(coarse), "1m0s", "15m0s")
	invalidStep(t, coarse.Merge(fine), "1m0s", "15m0s")
	holds(t, fine, sumCell(clock(9, 5, 0), numRequests, 1))
	holds(t, coarse, sumCell(clock(9, 0, 0), numRequests, 2))
}

// Scenario 3.6 from specs/002-rows-aggregation/spec.md
func TestOverflowingSumsWrapAround(t *testing.T) {
	t.Parallel()

	at := clock(9, 5, 0)
	a := batch(recordsAt(at, requests.Add(math.MaxInt64), latency.Observe(math.MaxInt64), storage.Observe(math.MinInt64)))
	b := batch(recordsAt(at, requests.Add(1), latency.Observe(1), storage.Observe(-1)))
	c := batch(recordsAt(at, requests.Add(math.MaxInt64)))
	histogram := observed(at, -1, 2, math.MinInt64, 1, math.MaxInt64)
	histogram.buckets = []pair{{0, 1}, {503, 1}}
	want := []entry{
		sumCell(at, numRequests, -1),
		histogram,
		level(at, 2, math.MaxInt64, math.MinInt64, -1, -1, at),
	}

	holds(t, fold(folded(a), folded(b), folded(c)), want...)
	holds(t, fold(folded(c), folded(b), folded(a)), want...)
	holds(t, fold(folded(a), fold(folded(b), folded(c))), want...)
}

// Scenario 3.7 from specs/002-rows-aggregation/spec.md
func TestSumThatFitsIsExactInAnyGrouping(t *testing.T) {
	t.Parallel()

	at := clock(9, 5, 0)
	want := level(at, 3, math.MaxInt64, -1, math.MaxInt64, math.MaxInt64, at)

	for _, v := range [][3]int64{
		{math.MaxInt64, 1, -1}, {math.MaxInt64, -1, 1}, {1, math.MaxInt64, -1},
		{1, -1, math.MaxInt64}, {-1, math.MaxInt64, 1}, {-1, 1, math.MaxInt64},
	} {
		holds(t, fold(levelRows(v[0]), levelRows(v[1]), levelRows(v[2])), want)
		holds(t, fold(levelRows(v[0]), fold(levelRows(v[1]), levelRows(v[2]))), want)
	}
}

// Scenario 3.8 from specs/002-rows-aggregation/spec.md
func TestMergedRowsShareNothing(t *testing.T) {
	t.Parallel()

	at := clock(9, 5, 0)
	one := rowsOf(time.Minute, record{latency.Observe(98), at})
	other := rowsOf(time.Minute)

	err := other.Merge(one)
	one.Add(latency.Observe(98), at)
	other.Add(latency.Observe(410), at)

	it.Then(t).Should(it.Nil(err))
	first, second := single(t, one), single(t, other)
	it.Then(t).Should(
		it.Equal(first.sum, int64(196)),
		it.Seq(first.buckets).Equal(pair{52, 2}),
		it.Equal(second.sum, int64(508)),
		it.Seq(second.buckets).Equal(pair{52, 1}, pair{69, 1}),
	)
}

func TestRowsWithoutCellsAreNeutral(t *testing.T) {
	t.Parallel()

	want := render(snapshot(exampleRows()))
	right := fold(exampleRows(), rowsOf(time.Minute))
	left := fold(rowsOf(time.Minute), exampleRows())

	it.Then(t).Should(
		it.Equal(len(snapshot(left)), 5),
		it.Equal(render(snapshot(right)), want),
		it.Equal(render(snapshot(left)), want),
	)
}

func TestMergeOfRowsIntoThemselvesDoubles(t *testing.T) {
	t.Parallel()

	rows := exampleRows()
	twice := rowsOf(time.Minute, slices.Concat(exampleRecords(), exampleRecords())...)

	err := rows.Merge(rows)

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(len(snapshot(rows)), 5),
		it.Equal(render(snapshot(rows)), render(snapshot(twice))),
	)
}

func TestCountWrapsAround(t *testing.T) {
	t.Parallel()

	rows := rowsOf(time.Minute, record{latency.Observe(98), clock(9, 5, 0)})
	for range 64 {
		it.Then(t).Must(it.Nil(rows.Merge(rows)))
	}
	got := single(t, rows)

	it.Then(t).Should(
		it.Equal(got.count, uint64(0)),
		it.Equal(got.sum, int64(0)),
		it.Equal(samplesInBuckets(got.buckets), uint64(0)),
		it.Equal(got.min, int64(98)),
		it.Equal(got.max, int64(98)),
	)
}

func TestMergeCreatesNoCellWithoutSamples(t *testing.T) {
	t.Parallel()

	early := rowsOf(time.Minute, record{requests.Add(1), clock(9, 5, 0)})
	late := rowsOf(time.Minute, record{requests.Add(1), clock(9, 7, 0)})

	holds(t, fold(early, late),
		sumCell(clock(9, 5, 0), numRequests, 1),
		sumCell(clock(9, 7, 0), numRequests, 1),
	)
}

func TestDuplicateContentCountsTwice(t *testing.T) {
	t.Parallel()

	one := rowsOf(time.Minute, record{requests.Add(3), clock(9, 5, 0)})
	same := rowsOf(time.Minute, record{requests.Add(3), clock(9, 5, 0)})

	holds(t, fold(one, same), sumCell(clock(9, 5, 0), numRequests, 6))
}

func hasGaugeTie(records batch) bool {
	seen := map[string]int64{}
	for _, r := range records {
		if !strings.HasPrefix(r.sample.URN(), "urn:gateway:storage") {
			continue
		}

		key := fmt.Sprint(r.sample.URN(), r.at.UnixNano())
		if value, found := seen[key]; found && value != r.sample.Value() {
			return true
		}
		seen[key] = r.sample.Value()
	}

	return false
}

func hasOverflow(records batch) bool {
	sums := map[string]*big.Int{}
	for _, r := range records {
		if !r.sample.Valid() {
			continue
		}

		key := fmt.Sprint(r.sample.URN(), r.at.Truncate(time.Minute).Unix())
		if sums[key] == nil {
			sums[key] = new(big.Int)
		}
		if !sums[key].Add(sums[key], big.NewInt(r.sample.Value())).IsInt64() {
			return true
		}
	}

	return false
}

func hasStream(records batch, urn string) bool {
	return slices.ContainsFunc(records, func(r record) bool {
		return r.sample.Valid() && strings.HasPrefix(r.sample.URN(), urn)
	})
}

func TestGeneratedCasesAreDifficult(t *testing.T) {
	t.Parallel()

	var cases []batch
	random := rand.New(rand.NewSource(seed))
	for range quickly().MaxCount {
		cases = append(cases, batch(nil).Generate(random, 50).Interface().(batch))
	}
	all := slices.Concat(cases...)

	it.Then(t).Should(
		it.True(slices.ContainsFunc(cases, hasGaugeTie)),
		it.True(slices.ContainsFunc(cases, hasOverflow)),
		it.True(hasStream(all, "urn:gateway:requests")),
		it.True(hasStream(all, "urn:gateway:storage")),
		it.True(hasStream(all, "urn:gateway:latency")),
	)
}
