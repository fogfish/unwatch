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
	"slices"
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/sink/carrier"
	"github.com/fogfish/unwatch/store/mem"
)

func benchmarkRecord(b *testing.B, ctx context.Context, sample unwatch.Sample) {
	_, recorder, err := assembled(unwatch.Config{
		DefaultDatabase: globex(),
		Clock:           func() time.Time { return exampleTime },
	})
	if err != nil {
		b.Fatal(err)
	}

	benchmarkRecording(b, recorder, ctx, sample)
}

func benchmarkCarrierRecord(b *testing.B, sample unwatch.Sample) {
	config := unwatch.Config{Clock: func() time.Time { return exampleTime }}
	schema, errSchema := recordedSchema()
	recorder, errRecorder := unwatch.NewRecorder(config, schema, carrier.New())
	if err := stderrors.Join(errSchema, errRecorder); err != nil {
		b.Fatal(err)
	}

	benchmarkRecording(b, recorder, context.Background(), sample)
}

func benchmarkRecording(b *testing.B, recorder *unwatch.Recorder, ctx context.Context, sample unwatch.Sample) {
	recorder.Record(ctx, sample)

	b.ReportAllocs()
	for b.Loop() {
		recorder.Record(ctx, sample)
	}
}

// hourOfLatencies is one observation in each minute from 08:00 to 09:00.
func hourOfLatencies() []record {
	records := make([]record, 60)
	for i := range records {
		records[i] = record{latency.By.Query.Observe(int64(100 + i)), clock(8, i, 0)}
	}

	return records
}

func BenchmarkReaderFetch(b *testing.B) {
	config := unwatch.Config{Clock: func() time.Time { return exampleTime }}
	store, errStore := mem.New(config)
	schema, errSchema := readSchema()
	errPut := appendRecords(store, schema, acme(), finest(), 0, "aaaaaaaa", hourOfLatencies()...)
	reader, errReader := unwatch.NewReader(config, schema, store)
	if err := stderrors.Join(errStore, errSchema, errPut, errReader); err != nil {
		b.Fatal(err)
	}
	query := unwatch.Query{Stream: latency.By.Query, Func: unwatch.P99, From: clock(8, 0, 0), To: clock(9, 0, 0)}

	b.ReportAllocs()
	for b.Loop() {
		if _, err := reader.Fetch(context.Background(), acme(), query); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRecorderRecord(b *testing.B) {
	one, unbound := bound(acme()), context.Background()

	b.Run("counter", func(b *testing.B) { benchmarkRecord(b, one, requests.Add(1)) })
	b.Run("histogram", func(b *testing.B) { benchmarkRecord(b, one, latency.Observe(98)) })
	b.Run("counter to the default", func(b *testing.B) { benchmarkRecord(b, unbound, requests.Add(1)) })
	b.Run("histogram to the default", func(b *testing.B) { benchmarkRecord(b, unbound, latency.Observe(98)) })
	b.Run("counter in carrier mode", func(b *testing.B) { benchmarkCarrierRecord(b, requests.Add(1)) })
	b.Run("histogram in carrier mode", func(b *testing.B) { benchmarkCarrierRecord(b, latency.Observe(98)) })
}

func TestRecordAllocationsInCarrierMode(t *testing.T) {
	recorder := isolated(t, unwatch.Config{DefaultDatabase: globex()}, &testClock{at: exampleTime})
	one, unbound := bound(acme()), context.Background()
	counter, histogram := requests.Add(1), latency.Observe(98)
	record := func() {
		recorder.Record(one, counter, histogram)
		recorder.Record(unbound, counter, histogram)
	}
	record()

	allocations := testing.AllocsPerRun(100, record)

	it.Then(t).Should(
		it.Equal(allocations, 0),
		it.True(len(recorder.Drain()) > 0),
	)
}

func TestRecordAllocations(t *testing.T) {
	f := recording(t, unwatch.Config{DefaultDatabase: globex()})
	one, unbound := bound(acme()), context.Background()
	counter, histogram := requests.Add(1), latency.Observe(98)
	record := func() {
		f.recorder.Record(one, counter, histogram)
		f.recorder.Record(unbound, counter, histogram)
	}
	record()

	allocations := testing.AllocsPerRun(100, record)

	it.Then(t).Should(
		it.Equal(allocations, 0),
		it.Seq(flushedInto(t, f, acme(), globex())).Equal(
			"tenant:acme 09:05 1 102 0 0", "tenant:acme 09:05 3 9996 102 0",
			"tenant:globex 09:05 1 102 0 0", "tenant:globex 09:05 3 9996 102 0",
		),
	)
}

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
	query, mutate := latency.By.Query, latency.By.Mutate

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
