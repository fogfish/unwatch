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
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

// Scenario 4.1 from specs/003-segment-codec/spec.md
func TestDecodeRefusesUnknownVersion(t *testing.T) {
	t.Parallel()

	for _, version := range []byte{0, 2} {
		for _, rest := range [][]byte{exampleSegment()[1:], nil, bytesOf("ff ff"), bytesOf("05 00")} {
			segment := append([]byte{version}, rest...)

			rows, err := declared(t).Decode(segment, clock(9, 0, 0), time.Minute)

			refusedDecoding(t, rows, err, unwatch.ErrUnknownVersion, fmt.Sprintf("version %d", version))
		}
	}
}

// Scenario 4.2 from specs/003-segment-codec/spec.md
func TestDecodeRefusesStreamOfNewerSchema(t *testing.T) {
	t.Parallel()

	older, errOlder := unwatch.NewSchema(requests, errors, storage)
	it.Then(t).Must(it.Nil(errOlder))

	rows, err := older.Decode(exampleSegment(), clock(9, 0, 0), time.Minute)

	refusedDecoding(t, rows, err, unwatch.ErrUnknownStream, "number 3", "position ")
}

// Scenario 4.3 from specs/003-segment-codec/spec.md
func TestDecodeKeepsUnknownLabel(t *testing.T) {
	t.Parallel()

	extended := unwatch.Histogram[Gateway, Latency](numLatency, unwatch.Millisecond).Labels("query", "mutate", "delete")
	newer, errNewer := unwatch.NewSchema(requests, errors, extended, storage)
	it.Then(t).Must(it.Nil(errNewer))

	segment, errEncode := newer.Encode(rowsOf(time.Minute, record{extended.With("delete").Observe(98), clock(9, 5, 0)}), clock(9, 0, 0))
	it.Then(t).Must(it.Nil(errEncode))

	got := decoded(t, segment, clock(9, 0, 0), time.Minute)
	want := observed(clock(9, 5, 0), 3, 1, 98, 98, 98)
	want.buckets = []pair{{52, 1}}

	holds(t, got, want)
	it.Then(t).Should(
		it.Equal(hexOf(encoded(t, got, clock(9, 0, 0))), hexOf(segment)),
	)
}

// Scenario 4.4 from specs/003-segment-codec/spec.md
func TestRefusalsAreToldApart(t *testing.T) {
	t.Parallel()

	for _, input := range []struct {
		segment string
		want    error
	}{
		{"02 05 01 02 01", unwatch.ErrUnknownVersion},
		{"01 05 01 12 01", unwatch.ErrUnknownStream},
		{"01 05 00", unwatch.ErrMalformedSegment},
	} {
		rows, err := declared(t).Decode(bytesOf(input.segment), clock(9, 0, 0), time.Minute)

		it.Then(t).Should(
			it.True(rows == nil),
			it.Equal(stderrors.Is(err, unwatch.ErrUnknownVersion), input.want == unwatch.ErrUnknownVersion),
			it.Equal(stderrors.Is(err, unwatch.ErrUnknownStream), input.want == unwatch.ErrUnknownStream),
			it.Equal(stderrors.Is(err, unwatch.ErrMalformedSegment), input.want == unwatch.ErrMalformedSegment),
		)
	}
}
