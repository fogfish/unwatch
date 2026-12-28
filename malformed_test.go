//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"encoding/binary"
	stderrors "errors"
	"math"
	"math/rand"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

func refusals(err error) int {
	matches := 0
	for _, refusal := range []error{unwatch.ErrUnknownVersion, unwatch.ErrUnknownStream, unwatch.ErrMalformedSegment} {
		if stderrors.Is(err, refusal) {
			matches++
		}
	}

	return matches
}

func answered(rows *unwatch.Rows, err error) bool {
	if err == nil {
		return rows != nil
	}

	return rows == nil && refusals(err) == 1
}

func measured(schema unwatch.Schema, segment []byte, page time.Time, step time.Duration) (uint64, *unwatch.Rows, error) {
	var before, after runtime.MemStats

	runtime.ReadMemStats(&before)
	rows, err := schema.Decode(segment, page, step)
	runtime.ReadMemStats(&after)

	return after.TotalAlloc - before.TotalAlloc, rows, err
}

func allowance(segment []byte) uint64 {
	return 64<<10 + 1024*uint64(len(segment))
}

func uvarint(value uint64) string {
	return hexOf(binary.AppendUvarint(nil, value))
}

func prefixes(segment []byte) [][]byte {
	var inputs [][]byte
	for n := range segment {
		inputs = append(inputs, slices.Clone(segment[:n]))
	}

	return inputs
}

func changes(segment []byte) [][]byte {
	var inputs [][]byte
	for i := range segment {
		for value := range 256 {
			if byte(value) != segment[i] {
				changed := slices.Clone(segment)
				changed[i] = byte(value)
				inputs = append(inputs, changed)
			}
		}
	}

	return inputs
}

func noise() [][]byte {
	random := rand.New(rand.NewSource(seed))
	inputs := make([][]byte, 5000)
	for i := range inputs {
		data := make([]byte, random.Intn(48))
		random.Read(data)
		if i%2 == 0 {
			data = append([]byte{1}, data...)
		}
		inputs[i] = data
	}

	return inputs
}

func damaged() [][]byte {
	return slices.Concat(
		prefixes(exampleSegment()), changes(exampleSegment()),
		prefixes(consolidatedSegment()), changes(consolidatedSegment()),
		noise(),
	)
}

// Scenario 3.1 from specs/003-segment-codec/spec.md
func TestDecodeAnswersAnyInput(t *testing.T) {
	t.Parallel()

	for _, schema := range []unwatch.Schema{declared(t), {}} {
		unanswered := ""
		for _, segment := range damaged() {
			rows, err := schema.Decode(segment, clock(9, 0, 0), time.Minute)
			if !answered(rows, err) {
				unanswered = "no answer for: " + hexOf(segment)
				break
			}
		}

		it.Then(t).Should(it.Equal(unanswered, ""))
	}
}

// Scenario 3.2 from specs/003-segment-codec/spec.md
func TestDecodeDoesNotTrustCounts(t *testing.T) {
	schema := declared(t)
	largest := uvarint(math.MaxUint64)

	for _, text := range []string{"01 00 " + largest, "01 00 01 06 01 00 00 00 " + largest} {
		segment := bytesOf(text)

		growth, rows, err := measured(schema, segment, clock(9, 0, 0), time.Minute)

		refusedDecoding(t, rows, err, unwatch.ErrMalformedSegment)
		it.Then(t).Should(it.LessOrEqual(growth, allowance(segment)))
	}
}

// Scenario 3.3 from specs/003-segment-codec/spec.md
func TestDecodeRefusesCutSegment(t *testing.T) {
	t.Parallel()

	const firstRow = 22
	cut := append(prefixes(exampleSegment()), nil)

	for _, segment := range cut {
		if len(segment) != firstRow {
			rows, err := declared(t).Decode(segment, clock(9, 0, 0), time.Minute)

			refusedDecoding(t, rows, err, unwatch.ErrMalformedSegment)
		}
	}

	rows := decoded(t, exampleSegment()[:firstRow], clock(9, 0, 0), time.Minute)
	holds(t, rows, snapshot(exampleRows())[:3]...)
}

type refusedInput struct {
	name    string
	segment string
}

func brokenStructure() []refusedInput {
	return []refusedInput{
		{"version only", "01"},
		{"row without cells", "01 05 00"},
		{"second row with offset zero", "01 05 01 02 01 00 01 02 01"},
		{"cells descending by number", "01 05 02 04 01 02 01"},
		{"cells descending by label", "01 05 02 03 02 01 03 01 01"},
		{"cell twice", "01 05 02 02 01 02 01"},
		{"labelled cell before the one without label", "01 05 02 03 00 01 02 01"},
		{"bucket distance zero", "01 05 01 06 02 c4 01 62 00 02 34 01 00 01"},
		{"key zero", "01 05 01 00 01"},
		{"key one", "01 05 01 01 00 01"},
	}
}

func brokenNumbers() []refusedInput {
	return []refusedInput{
		{"longer version", "81 00 05 01 02 01"},
		{"longer offset", "01 85 00 01 02 01"},
		{"longer count", "01 05 81 00 02 01"},
		{"longer key", "01 05 01 82 00 01"},
		{"longer field", "01 05 01 02 85 00"},
		{"offset of more than 64 bits", "01 ff ff ff ff ff ff ff ff ff 02 01 02 01"},
		{"field of more than 64 bits", "01 05 01 02 ff ff ff ff ff ff ff ff ff ff 01"},
	}
}

func brokenValues() []refusedInput {
	beyond := uvarint(math.MaxInt64)

	return []refusedInput{
		{"label above int", "01 05 01 03 " + uvarint(uint64(math.MaxInt)+1) + " 01"},
		{"first bucket above 503", "01 05 01 06 01 00 00 00 01 f8 03 01"},
		{"bucket distances above 503", "01 05 01 06 02 00 00 00 02 f7 03 01 01 01"},
		{"bucket distance that overflows", "01 05 01 06 02 00 00 00 02 01 01 " + uvarint(math.MaxUint64) + " 01"},
		{"min of histogram above int64", "01 05 01 06 01 00 " + uvarint(1<<63) + " 00 00"},
		{"max of histogram above int64", "01 05 01 06 01 00 01 " + beyond + " 00"},
		{"max of gauge above int64", "01 05 01 08 01 00 02 " + beyond + " 02 00"},
		{"last below min", "01 05 01 08 01 00 0a 00 08 00"},
		{"last above max", "01 05 01 08 01 00 0a 00 0c 00"},
		{"time of last at the step", "01 05 01 08 01 00 00 00 00 80 b0 9d c2 df 01"},
	}
}

func brokenRows() []refusedInput {
	furthest := uint64(math.MaxInt64 / int64(time.Minute))

	return []refusedInput{
		{"first row too far", "01 " + uvarint(furthest+1) + " 01 02 01"},
		{"rows that add up too far", "01 " + uvarint(furthest) + " 01 02 01 01 01 02 01"},
		{"offsets that overflow", "01 05 01 02 01 " + uvarint(math.MaxUint64) + " 01 02 01"},
	}
}

// Scenario 3.4 from specs/003-segment-codec/spec.md
func TestDecodeRefusesMalformedSegment(t *testing.T) {
	t.Parallel()

	schema := declared(t)
	inputs := slices.Concat(brokenStructure(), brokenNumbers(), brokenValues(), brokenRows())

	for _, input := range inputs {
		t.Run(input.name, func(t *testing.T) {
			t.Parallel()

			rows, err := schema.Decode(bytesOf(input.segment), clock(9, 0, 0), time.Minute)

			refusedDecoding(t, rows, err, unwatch.ErrMalformedSegment, "position ")
			it.Then(t).Should(it.Equal(refusals(err), 1))
		})
	}
}

// Edge case of a row too far from the page start, from
// specs/003-segment-codec/spec.md
func TestDecodeRefusesRowPastTheLastTime(t *testing.T) {
	t.Parallel()

	const fromYearOne = 62135596800
	page := time.Unix(math.MaxInt64-fromYearOne, 0).Truncate(time.Minute)

	rows, err := declared(t).Decode(exampleSegment(), page, time.Minute)

	refusedDecoding(t, rows, err, unwatch.ErrMalformedSegment, "position ")
}

type acceptedInput struct {
	name    string
	segment string
}

func unusualSegments() []acceptedInput {
	largest := uvarint(math.MaxUint64)

	return []acceptedInput{
		{"count of zero", "01 05 01 08 00 00 00 00 00 00"},
		{"bucket count of zero", "01 05 01 06 00 00 62 00 01 34 00"},
		{"bucket counts above the cell count", "01 05 01 06 01 62 62 00 01 34 05"},
		{"sum of ten bytes", "01 05 01 02 " + largest},
		{"highest bucket", "01 05 01 06 01 00 00 00 01 f7 03 01"},
		{"label index 3", "01 05 01 07 03 01 00 00 00 00"},
		{"largest label index", "01 05 01 03 " + uvarint(uint64(math.MaxInt)) + " 01"},
		{"time of last just below the step", "01 05 01 08 01 00 00 00 00 " + uvarint(uint64(time.Minute)-1)},
		{"widest gauge", "01 05 01 08 02 01 " + largest + " " + largest + " " + uvarint(math.MaxUint64-1) + " 00"},
	}
}

func rewritten(schema unwatch.Schema, segment []byte) bool {
	rows, err := schema.Decode(segment, clock(9, 0, 0), time.Minute)
	if err != nil {
		return true
	}

	again, err := schema.Encode(rows, clock(9, 0, 0))

	return err == nil && hexOf(again) == hexOf(segment)
}

// Scenario 3.5 from specs/003-segment-codec/spec.md
func TestAcceptedSegmentEncodesToItself(t *testing.T) {
	t.Parallel()

	schema := declared(t)
	differing := ""
	for _, segment := range damaged() {
		if !rewritten(schema, segment) {
			differing = "differs: " + hexOf(segment)
			break
		}
	}
	it.Then(t).Should(it.Equal(differing, ""))

	for _, input := range unusualSegments() {
		t.Run(input.name, func(t *testing.T) {
			t.Parallel()

			rows := decoded(t, bytesOf(input.segment), clock(9, 0, 0), time.Minute)

			it.Then(t).Should(
				it.Equal(hexOf(encoded(t, rows, clock(9, 0, 0))), hexOf(bytesOf(input.segment))),
			)
		})
	}
}
