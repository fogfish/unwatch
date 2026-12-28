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
	"math"
	"math/rand"
	"reflect"
	"slices"
	"sync"
	"testing"
	"testing/quick"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

func decoded(t *testing.T, segment []byte, page time.Time, step time.Duration) *unwatch.Rows {
	t.Helper()

	rows, err := declared(t).Decode(segment, page, step)
	it.Then(t).Must(it.Nil(err))

	return rows
}

func refusedDecoding(t *testing.T, rows *unwatch.Rows, err, want error, texts ...string) {
	t.Helper()

	it.Then(t).Must(
		it.True(stderrors.Is(err, want)),
	)
	it.Then(t).Should(
		it.True(rows == nil),
	)
	for _, text := range texts {
		it.Then(t).Should(
			it.String(err.Error()).Contain(text),
		)
	}
}

func restored(schema unwatch.Schema, rows *unwatch.Rows, step time.Duration) (*unwatch.Rows, error) {
	segment, err := schema.Encode(rows, earliestPage())
	if err != nil {
		return nil, err
	}

	return schema.Decode(segment, earliestPage(), step)
}

func survives(schema unwatch.Schema, rows *unwatch.Rows, step time.Duration) bool {
	if len(snapshot(rows)) == 0 {
		return true
	}

	got, err := restored(schema, rows, step)

	return err == nil && render(snapshot(got)) == render(snapshot(rows))
}

func survivesAtEveryStep(schema unwatch.Schema, records []record) bool {
	rows := rowsOf(time.Minute, records...)

	for _, step := range []time.Duration{time.Minute, 15 * time.Minute, 4 * time.Hour} {
		coarse, err := rows.Coarsen(step)
		if err != nil || !survives(schema, coarse, step) {
			return false
		}
	}

	return true
}

func mergesAsDirectly(schema unwatch.Schema, a, b []record) bool {
	first, second := rowsOf(time.Minute, a...), rowsOf(time.Minute, b...)
	if len(snapshot(first)) == 0 || len(snapshot(second)) == 0 {
		return true
	}

	got, errFirst := restored(schema, first, time.Minute)
	other, errSecond := restored(schema, second, time.Minute)
	if errFirst != nil || errSecond != nil || got.Merge(other) != nil {
		return false
	}

	return render(snapshot(got)) == render(snapshot(fold(first, second)))
}

type wide []record

func wideSample(random *rand.Rand) unwatch.Sample {
	level := int64(random.Uint64())
	positive := random.Int63() >> random.Intn(63)

	return pick(random, []unwatch.Sample{
		requests.Add(positive), requests.With("cli").Add(positive), errors.Add(positive),
		latency.Observe(positive), latency.With("query").Observe(positive), latency.With("delete").Observe(positive),
		storage.Observe(level), storage.With("disk").Observe(level),
	})
}

func wideTime(random *rand.Rand) time.Time {
	span := pick(random, []time.Duration{time.Minute, 8 * time.Hour, 100 * 365 * 24 * time.Hour})

	return clock(9, 0, 0).Add(time.Duration(random.Int63n(int64(span))))
}

// Generate draws samples of any value at any time to the nanosecond.
func (wide) Generate(random *rand.Rand, size int) reflect.Value {
	records := make(wide, random.Intn(size+1))
	for i := range records {
		records[i] = record{wideSample(random), wideTime(random)}
	}

	return reflect.ValueOf(records)
}

// Scenario 2.1 from specs/003-segment-codec/spec.md
func TestDecodeExampleSegment(t *testing.T) {
	t.Parallel()

	rows := decoded(t, exampleSegment(), clock(9, 0, 0), time.Minute)

	it.Then(t).Should(it.Equal(len(snapshot(rows)), 5))
	holds(t, rows, snapshot(exampleRows())...)
}

// Scenario 2.2 from specs/003-segment-codec/spec.md
func TestDecodeConsolidatedSegment(t *testing.T) {
	t.Parallel()

	rows := decoded(t, consolidatedSegment(), clock(8, 0, 0), 15*time.Minute)

	it.Then(t).Should(it.Equal(len(snapshot(rows)), 3))
	holds(t, rows, snapshot(consolidatedRows())...)
}

// Scenario 2.3 from specs/003-segment-codec/spec.md
func TestDecodeReturnsWhatWasEncoded(t *testing.T) {
	t.Parallel()

	schema := declared(t)
	drawn := func(records batch) bool { return survivesAtEveryStep(schema, records) }
	wider := func(records wide) bool { return survivesAtEveryStep(schema, records) }

	it.Then(t).Should(
		it.Nil(quick.Check(drawn, quickly())),
		it.Nil(quick.Check(wider, quickly())),
	)
}

func TestWideCasesAreDifficult(t *testing.T) {
	t.Parallel()

	var all batch
	random := rand.New(rand.NewSource(seed))
	for range quickly().MaxCount {
		all = append(all, batch(wide(nil).Generate(random, 50).Interface().(wide))...)
	}

	it.Then(t).Should(
		it.True(hasStream(all, "urn:gateway:requests")),
		it.True(hasStream(all, "urn:gateway:storage")),
		it.True(hasStream(all, "urn:gateway:latency")),
		it.True(hasStream(all, "urn:gateway:latency:query")),
		it.True(slices.ContainsFunc(all, func(r record) bool { return r.at.Nanosecond() != 0 })),
	)
}

// Scenario 2.4 from specs/003-segment-codec/spec.md
func TestDecodeExtremeGauge(t *testing.T) {
	t.Parallel()

	for _, values := range [][2]int64{{math.MinInt64, math.MaxInt64}, {math.MaxInt64, math.MinInt64}} {
		rows := rowsOf(time.Minute,
			record{storage.Observe(values[0]), clock(9, 5, 0)},
			record{storage.Observe(values[1]), clock(9, 5, 1)},
		)

		got := decoded(t, encoded(t, rows, clock(9, 0, 0)), clock(9, 0, 0), time.Minute)

		holds(t, got, level(clock(9, 5, 0), 2, -1, math.MinInt64, math.MaxInt64, values[1], clock(9, 5, 1)))
	}
}

// Scenario 2.5 from specs/003-segment-codec/spec.md
func TestDecodeSumsThatWrappedAround(t *testing.T) {
	t.Parallel()

	at := clock(9, 5, 0)
	rows := rowsOf(time.Minute, recordsAt(at,
		requests.Add(math.MaxInt64), requests.Add(math.MaxInt64),
		latency.Observe(math.MaxInt64), latency.Observe(math.MaxInt64),
	)...)
	histogram := observed(at, -1, 2, -2, math.MaxInt64, math.MaxInt64)
	histogram.buckets = []pair{{503, 2}}

	got := decoded(t, encoded(t, rows, clock(9, 0, 0)), clock(9, 0, 0), time.Minute)

	holds(t, got, sumCell(at, numRequests, -2), histogram)
}

// Scenario 2.6 from specs/003-segment-codec/spec.md
func TestDecodedRowsMergeAsDirectly(t *testing.T) {
	t.Parallel()

	schema := declared(t)
	drawn := func(a, b batch) bool { return mergesAsDirectly(schema, a, b) }
	wider := func(a, b wide) bool { return mergesAsDirectly(schema, a, b) }

	it.Then(t).Should(
		it.Nil(quick.Check(drawn, quickly())),
		it.Nil(quick.Check(wider, quickly())),
	)
}

func TestDecodeFurthestRow(t *testing.T) {
	t.Parallel()

	rows := math.MaxInt64 / int64(time.Minute)
	furthest := clock(9, 0, 0).Add(time.Duration(rows) * time.Minute)
	sample := record{storage.Observe(1), furthest.Add(time.Second)}

	got := decoded(t, encoded(t, rowsOf(time.Minute, sample), clock(9, 0, 0)), clock(9, 0, 0), time.Minute)

	holds(t, got, level(furthest, 1, 1, 1, 1, 1, sample.at))
}

func TestDecodeInAnyTimeZone(t *testing.T) {
	t.Parallel()

	page := clock(9, 0, 0).In(time.FixedZone("ahead", 3*60*60))

	rows := decoded(t, exampleSegment(), page, time.Minute)

	holds(t, rows, snapshot(exampleRows())...)
}

func TestDecodeRefusesStepThatIsNotPositive(t *testing.T) {
	t.Parallel()

	for _, step := range []time.Duration{0, -time.Minute} {
		rows, err := declared(t).Decode(exampleSegment(), clock(9, 0, 0), step)

		refusedDecoding(t, rows, err, unwatch.ErrInvalidStep, step.String())
	}
}

func TestDecodeRefusesPageThatDoesNotFit(t *testing.T) {
	t.Parallel()

	rows, err := declared(t).Decode(exampleSegment(), clock(9, 0, 30), time.Minute)

	refusedDecoding(t, rows, err, unwatch.ErrInvalidPage, "09:00:30", "1m0s")
}

func mistaken(t *testing.T) []unwatch.Schema {
	t.Helper()

	first, errFirst := unwatch.NewSchema(
		unwatch.Gauge[Gateway, Requests](numRequests, unwatch.Item),
		unwatch.Histogram[Gateway, Errors](numErrors, unwatch.Item),
		unwatch.Counter[Gateway, Latency](numLatency),
		storage,
	)
	second, errSecond := unwatch.NewSchema(
		unwatch.Histogram[Gateway, Requests](numRequests, unwatch.Item),
		unwatch.Gauge[Gateway, Errors](numErrors, unwatch.Item),
		unwatch.Gauge[Gateway, Latency](numLatency, unwatch.Millisecond),
		unwatch.Counter[Gateway, Storage](numStorage),
	)
	it.Then(t).Must(it.Nil(errFirst), it.Nil(errSecond))

	return []unwatch.Schema{declared(t), first, second}
}

func TestDecodeWithWrongArguments(t *testing.T) {
	t.Parallel()

	segments := [][]byte{exampleSegment(), consolidatedSegment(), bytesOf(gaugeSegment)}
	steps := []time.Duration{time.Nanosecond, time.Second, time.Minute, 15 * time.Minute, 4 * time.Hour, math.MaxInt64}
	pages := []time.Time{clock(9, 0, 0), clock(8, 0, 0), time.Unix(0, 0), earliestPage(), {}}
	unanswered := ""

	for _, schema := range mistaken(t) {
		for _, segment := range segments {
			for _, step := range steps {
				for _, page := range pages {
					rows, err := schema.Decode(segment, page, step)
					if (rows == nil) != (err != nil) {
						unanswered = fmt.Sprintf("% x at %s on %s", segment, step, page)
					}
				}
			}
		}
	}

	it.Then(t).Should(it.Equal(unanswered, ""))
}

func TestDecodedRowsShareNothingWithSegment(t *testing.T) {
	t.Parallel()

	segment := exampleSegment()
	rows := decoded(t, segment, clock(9, 0, 0), time.Minute)
	untouched := hexOf(segment)
	for i := range segment {
		segment[i] = 0xff
	}

	it.Then(t).Should(it.Equal(untouched, hexOf(exampleSegment())))
	holds(t, rows, snapshot(exampleRows())...)
}

func TestCodecIsSafeForConcurrentUse(t *testing.T) {
	t.Parallel()

	schema, rows, segment := declared(t), exampleRows(), exampleSegment()
	results := make([]string, 8)

	var group sync.WaitGroup
	for i := range results {
		group.Go(func() {
			data, errEncode := schema.Encode(rows, clock(9, 0, 0))
			got, errDecode := schema.Decode(segment, clock(9, 0, 0), time.Minute)
			results[i] = fmt.Sprint(errEncode, errDecode, hexOf(data), render(snapshot(got)))
		})
	}
	group.Wait()

	want := fmt.Sprint(nil, nil, hexOf(exampleSegment()), render(snapshot(exampleRows())))
	for _, result := range results {
		it.Then(t).Should(it.Equal(result, want))
	}
}
