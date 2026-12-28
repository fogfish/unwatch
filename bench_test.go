//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"slices"
	"testing"
	"time"

	"github.com/fogfish/unwatch"
)

func benchmarkAdd(b *testing.B, sample unwatch.Sample) {
	at := clock(9, 5, 0)
	rows := rowsOf(time.Minute, record{sample, at})

	b.ReportAllocs()
	for b.Loop() {
		rows.Add(sample, at)
	}
}

func BenchmarkRowsAdd(b *testing.B) {
	b.Run("counter", func(b *testing.B) { benchmarkAdd(b, requests.Add(1)) })
	b.Run("gauge", func(b *testing.B) { benchmarkAdd(b, storage.Observe(1)) })
	b.Run("histogram", func(b *testing.B) { benchmarkAdd(b, latency.Observe(98)) })
}

func BenchmarkRowsMerge(b *testing.B) {
	records := slices.Concat(exampleRecords(), recordsAt(clock(9, 5, 0), storage.Observe(1)))
	into := rowsOf(time.Minute, records...)
	other := rowsOf(time.Minute, records...)

	b.ReportAllocs()
	for b.Loop() {
		if err := into.Merge(other); err != nil {
			b.Fatal(err)
		}
	}
}

func pageRows() *unwatch.Rows {
	query, mutate := latency.With("query"), latency.With("mutate")

	var records []record
	for minute := range 5 {
		records = append(records, recordsAt(clock(9, minute, 1),
			requests.Add(3), errors.Add(1), storage.Observe(1024),
			query.Observe(98), query.Observe(120), query.Observe(410),
			mutate.Observe(105), mutate.Observe(2048),
		)...)
	}

	return rowsOf(time.Minute, records...)
}

func benchmarkEncode(b *testing.B, rows *unwatch.Rows) {
	schema, errSchema := gatewaySchema()
	segment, errEncode := schema.Encode(rows, clock(9, 0, 0))
	if errSchema != nil || errEncode != nil {
		b.Fatal(errSchema, errEncode)
	}

	b.SetBytes(int64(len(segment)))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := schema.Encode(rows, clock(9, 0, 0)); err != nil {
			b.Fatal(err)
		}
	}
}

func benchmarkDecode(b *testing.B, rows *unwatch.Rows) {
	schema, errSchema := gatewaySchema()
	segment, errEncode := schema.Encode(rows, clock(9, 0, 0))
	if errSchema != nil || errEncode != nil {
		b.Fatal(errSchema, errEncode)
	}

	b.SetBytes(int64(len(segment)))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := schema.Decode(segment, clock(9, 0, 0), time.Minute); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSchemaEncode(b *testing.B) {
	b.Run("example", func(b *testing.B) { benchmarkEncode(b, exampleRows()) })
	b.Run("page", func(b *testing.B) { benchmarkEncode(b, pageRows()) })
}

func BenchmarkSchemaDecode(b *testing.B) {
	b.Run("example", func(b *testing.B) { benchmarkDecode(b, exampleRows()) })
	b.Run("page", func(b *testing.B) { benchmarkDecode(b, pageRows()) })
}
