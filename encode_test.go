//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"encoding/hex"
	stderrors "errors"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"
	"testing/quick"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

const gaugeSegment = "01 05 01 08 03 2c 09 19 28 80 d8 8e e1 6f"

func bytesOf(text string) []byte {
	data, err := hex.DecodeString(strings.ReplaceAll(text, " ", ""))
	if err != nil {
		return nil
	}

	return data
}

func hexOf(data []byte) string {
	return fmt.Sprintf("% x", data)
}

func exampleSegment() []byte {
	return bytesOf("01 05 03 02 03 04 01 07 01 03 f4 04 62 b8 02 03 34 01 03 01 0e 01" +
		"01 02 02 01 07 01 01 69 69 00 01 35 01")
}

func consolidatedSegment() []byte {
	return bytesOf("01 04 03 02 04 04 01 07 01 04 dd 05 62 b8 02 04 34 01 01 01 02 01 0e 01")
}

func consolidatedRows() *unwatch.Rows {
	rows, err := exampleRows().Coarsen(15 * time.Minute)
	if err != nil {
		return nil
	}

	return rows
}

func earliestPage() time.Time {
	return time.Date(1969, time.December, 31, 0, 0, 0, 0, time.UTC)
}

func declared(t *testing.T) unwatch.Schema {
	t.Helper()

	schema, err := gatewaySchema()
	it.Then(t).Must(it.Nil(err))

	return schema
}

func encoded(t *testing.T, rows *unwatch.Rows, page time.Time) []byte {
	t.Helper()

	data, err := declared(t).Encode(rows, page)
	it.Then(t).Must(it.Nil(err))

	return data
}

func refusedEncoding(t *testing.T, schema unwatch.Schema, rows *unwatch.Rows, page time.Time, want error, texts ...string) {
	t.Helper()

	data, err := schema.Encode(rows, page)

	it.Then(t).Must(
		it.True(stderrors.Is(err, want)),
	)
	it.Then(t).Should(
		it.True(data == nil),
	)
	for _, text := range texts {
		it.Then(t).Should(
			it.String(err.Error()).Contain(text),
		)
	}
}

// Scenario 1.1 from specs/003-segment-codec/spec.md
func TestEncodeExampleRows(t *testing.T) {
	t.Parallel()

	data := encoded(t, exampleRows(), clock(9, 0, 0))

	it.Then(t).Should(
		it.Equal(len(data), 35),
		it.Equal(hexOf(data), hexOf(exampleSegment())),
	)
}

// Scenario 1.2 from specs/003-segment-codec/spec.md
func TestEncodeConsolidatedRows(t *testing.T) {
	t.Parallel()

	data := encoded(t, consolidatedRows(), clock(8, 0, 0))

	it.Then(t).Should(
		it.Equal(len(data), 24),
		it.Equal(hexOf(data), hexOf(consolidatedSegment())),
	)
}

// Scenario 1.3 from specs/003-segment-codec/spec.md
func TestEncodeGaugeRows(t *testing.T) {
	t.Parallel()

	rows := rowsOf(time.Minute,
		record{storage.Observe(-5), clock(9, 5, 10)},
		record{storage.Observe(7), clock(9, 5, 20)},
		record{storage.Observe(20), clock(9, 5, 30)},
	)

	data := encoded(t, rows, clock(9, 0, 0))

	it.Then(t).Should(
		it.Equal(hexOf(data), gaugeSegment),
	)
}

func shuffled(records []record, order int64) []record {
	mixed := slices.Clone(records)
	rand.New(rand.NewSource(order)).Shuffle(len(mixed), func(i, j int) {
		mixed[i], mixed[j] = mixed[j], mixed[i]
	})

	return mixed
}

func mergedParts(step time.Duration, records []record) *unwatch.Rows {
	parts := rowsOf(step)
	for chunk := range slices.Chunk(records, 3) {
		parts = fold(parts, rowsOf(step, chunk...))
	}

	return parts
}

func encodesEqually(schema unwatch.Schema, records batch, order int64) bool {
	rows := folded(records)
	if len(snapshot(rows)) == 0 {
		return true
	}

	page := earliestPage()
	want, errWant := schema.Encode(rows, page)
	mixed, errMixed := schema.Encode(folded(shuffled(records, order)), page)
	parts, errParts := schema.Encode(mergedParts(time.Minute, shuffled(records, order)), page)

	return errWant == nil && errMixed == nil && errParts == nil && len(want) > 0 &&
		hexOf(mixed) == hexOf(want) && hexOf(parts) == hexOf(want)
}

// Scenario 1.4 from specs/003-segment-codec/spec.md
func TestEqualRowsGiveEqualBytes(t *testing.T) {
	t.Parallel()

	schema := declared(t)
	property := func(records batch, order int64) bool { return encodesEqually(schema, records, order) }

	it.Then(t).Should(
		it.Nil(quick.Check(property, quickly())),
	)

	for order := range int64(10) {
		records := shuffled(exampleRecords(), order)

		it.Then(t).Should(
			it.Equal(hexOf(encoded(t, folded(records), clock(9, 0, 0))), hexOf(exampleSegment())),
			it.Equal(hexOf(encoded(t, mergedParts(time.Minute, records), clock(9, 0, 0))), hexOf(exampleSegment())),
		)
	}
}

// Scenario 1.5 from specs/003-segment-codec/spec.md
func TestEncodeRefusesRowBeforePage(t *testing.T) {
	t.Parallel()

	refusedEncoding(t, declared(t), exampleRows(), clock(9, 6, 0), unwatch.ErrInvalidPage, "09:06:00", "09:05:00")
}

// Scenario 1.6 from specs/003-segment-codec/spec.md
func TestEncodeRefusesUnknownStream(t *testing.T) {
	t.Parallel()

	without, errWithout := unwatch.NewSchema(requests, errors, storage)
	retyped, errRetyped := unwatch.NewSchema(requests, errors, unwatch.Counter[Gateway, Latency](numLatency), storage)
	it.Then(t).Must(it.Nil(errWithout), it.Nil(errRetyped))

	for _, schema := range []unwatch.Schema{without, retyped} {
		refusedEncoding(t, schema, exampleRows(), clock(9, 0, 0), unwatch.ErrUnknownStream, "number 3", "histogram")
	}
}

func TestEncodeRefusesRowsWithoutStep(t *testing.T) {
	t.Parallel()

	for _, rows := range []*unwatch.Rows{nil, {}} {
		refusedEncoding(t, declared(t), rows, clock(9, 0, 0), unwatch.ErrInvalidStep, "0s")
	}
}

func TestEncodeRefusesPageThatDoesNotFit(t *testing.T) {
	t.Parallel()

	far := rowsOf(time.Minute, record{requests.Add(1), clock(9, 5, 0).AddDate(300, 0, 0)})

	refusedEncoding(t, declared(t), rowsOf(time.Minute), clock(9, 0, 0), unwatch.ErrInvalidPage)
	refusedEncoding(t, declared(t), exampleRows(), clock(9, 0, 30), unwatch.ErrInvalidPage, "09:00:30", "1m0s")
	refusedEncoding(t, declared(t), far, clock(9, 0, 0), unwatch.ErrInvalidPage, "2326")
}

func TestEncodeRefusesTwoTypesOfOneNumber(t *testing.T) {
	t.Parallel()

	gauge := unwatch.Gauge[Gateway, Storage](numRequests, unwatch.Byte)
	rows := rowsOf(time.Minute, recordsAt(clock(9, 5, 0), requests.Add(1), gauge.Observe(1))...)

	refusedEncoding(t, declared(t), rows, clock(9, 0, 0), unwatch.ErrUnknownStream, "number 1", "gauge")
}

func TestEncodeRefusesEveryStreamOfZeroSchema(t *testing.T) {
	t.Parallel()

	refusedEncoding(t, unwatch.Schema{}, exampleRows(), clock(9, 0, 0), unwatch.ErrUnknownStream, "number 1")
}

func TestEncodeInAnyTimeZone(t *testing.T) {
	t.Parallel()

	page := clock(9, 0, 0).In(time.FixedZone("ahead", 3*60*60))

	it.Then(t).Should(
		it.Equal(hexOf(encoded(t, exampleRows(), page)), hexOf(exampleSegment())),
	)
}

func TestEncodeCellsOfZeros(t *testing.T) {
	t.Parallel()

	counter := rowsOf(time.Minute, record{requests.Add(0), clock(9, 5, 0)})
	histogram := rowsOf(time.Minute, recordsAt(clock(9, 5, 0), latency.Observe(0), latency.Observe(0))...)

	it.Then(t).Should(
		it.Equal(hexOf(encoded(t, counter, clock(9, 0, 0))), "01 05 01 02 00"),
		it.Equal(hexOf(encoded(t, histogram, clock(9, 0, 0))), "01 05 01 06 02 00 00 00 00"),
	)
}

func TestEncodeCountThatWrappedAround(t *testing.T) {
	t.Parallel()

	rows := rowsOf(time.Minute, record{latency.Observe(98), clock(9, 5, 0)})
	for range 64 {
		it.Then(t).Must(it.Nil(rows.Merge(rows)))
	}

	it.Then(t).Should(
		it.Equal(hexOf(encoded(t, rows, clock(9, 0, 0))), "01 05 01 06 00 00 62 00 01 34 00"),
	)
}

func TestEncodeDoesNotChangeRows(t *testing.T) {
	t.Parallel()

	rows := exampleRows()
	before := render(snapshot(rows))

	data := encoded(t, rows, clock(9, 0, 0))

	it.Then(t).Should(
		it.Equal(len(data), 35),
		it.Equal(render(snapshot(rows)), before),
	)
}
