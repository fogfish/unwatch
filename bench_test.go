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
