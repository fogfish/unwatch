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
	"encoding/hex"
	stderrors "errors"
	"fmt"
	"slices"
	"time"

	"github.com/fogfish/gold"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/storetest"
	"github.com/fogfish/unwatch/sink/carrier"
	"github.com/fogfish/unwatch/sink/direct"
	"github.com/fogfish/unwatch/store/mem"
)

type Gateway struct{}

type (
	Requests struct{}
	Errors   struct{}
	Latency  struct{}
	Storage  struct{}
)

// Operations are the labels of latency. Add new ones at the end only.
type Operations struct {
	Query  unwatch.Histogram
	Mutate unwatch.Histogram
}

var gateway unwatch.Domain[Gateway]

// The number of each stream, unique in the schema. Add new ones at the end only.
const (
	numRequests = iota + 1
	numErrors
	numLatency
	numStorage
)

var (
	requests = gateway.Counter[Requests](numRequests)
	errors   = gateway.Counter[Errors](numErrors)
	latency  = gateway.HistogramBy[Latency, Operations](numLatency, unwatch.Millisecond)
	storage  = gateway.Gauge[Storage](numStorage, unwatch.Byte).Heartbeat(24 * time.Hour)
)

type (
	Tenant   struct{}
	Instance struct{}
)

func gatewaySchema() (unwatch.Schema, error) {
	return unwatch.NewSchema(requests, errors, latency, storage)
}

// Scenario 1.1 from specs/001-schema-and-stream-identity/spec.md
func Example() {
	fmt.Println(requests.URN())
	fmt.Println(errors.URN())
	fmt.Println(latency.URN())
	fmt.Println(storage.URN())
	fmt.Println(latency.By.Query.URN())
	fmt.Println(latency.Match("delete").URN())
	// Output:
	// urn:gateway:requests
	// urn:gateway:errors
	// urn:gateway:latency
	// urn:gateway:storage
	// urn:gateway:latency:query
	// urn:gateway:latency:other
}

func ExampleNewSchema() {
	schema, err := gatewaySchema()
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, stream := range schema.Streams() {
		fmt.Println(stream.URN(), stream.Number(), stream.Labels())
	}
	// Output:
	// urn:gateway:requests 1 [other]
	// urn:gateway:errors 2 [other]
	// urn:gateway:latency 3 [other query mutate]
	// urn:gateway:storage 4 [other]
}

func ExampleCounterStream_Add() {
	for _, sample := range []unwatch.Sample{requests.Add(1), requests.Add(-1)} {
		fmt.Println(sample.URN(), sample.Value(), sample.Valid())
	}
	// Output:
	// urn:gateway:requests 1 true
	// urn:gateway:requests -1 false
}

func ExampleDomain() {
	type Stock struct{}
	type Goods struct {
		Mug  unwatch.Gauge
		Card unwatch.Gauge `unwatch:"gift-card"`
	}
	stock := gateway.GaugeBy[Stock, Goods](1, unwatch.Item)

	fmt.Println(stock.By.Mug.Observe(250).URN())
	fmt.Println(stock.By.Card.Observe(3).URN())
	fmt.Println(stock.Match("gift-card").URN())
	fmt.Println(stock.Match("shirt").URN())
	// Output:
	// urn:gateway:stock:mug
	// urn:gateway:stock:gift-card
	// urn:gateway:stock:gift-card
	// urn:gateway:stock:other
}

func ExampleDB() {
	acme := unwatch.DB(gold.ToIRI[Tenant]("acme"))

	fmt.Println(acme == unwatch.DB(gold.ToIRI[Tenant]("acme")))
	fmt.Println(acme == unwatch.DB(gold.ToIRI[Instance]("acme")))
	// Output:
	// true
	// false
}

func ExampleNewDatabase() {
	db, err := unwatch.NewDatabase("tenant:acme")

	fmt.Println(db, err)
	fmt.Println(db == unwatch.DB(gold.ToIRI[Tenant]("acme")))

	_, err = unwatch.NewDatabase("acme")
	fmt.Println(stderrors.Is(err, unwatch.ErrInvalidKey))
	// Output:
	// tenant:acme <nil>
	// true
	// true
}

func ExampleFormatArchives() {
	config, err := unwatch.Config{}.Resolve()
	if err != nil {
		fmt.Println(err)
		return
	}

	text := unwatch.FormatArchives(config.Archives)
	fmt.Println(text)

	archives, err := unwatch.ParseArchives(text)
	fmt.Println(slices.Equal(archives, config.Archives), err)
	// Output:
	// 0:60:3600:172800,1:900:14400:2764800,2:14400:86400:34560000
	// true <nil>
}

func ExampleFormatSchema() {
	schema, err := gatewaySchema()
	if err != nil {
		fmt.Println(err)
		return
	}

	text := unwatch.FormatSchema(schema)
	fmt.Println(text)

	read, err := unwatch.ParseSchema(text)
	fmt.Println(len(read.Streams()), err)
	// Output:
	// 1c,2c,3h,4g
	// 4 <nil>
}

func ExampleRows_Between() {
	rows, err := unwatch.NewRows(time.Minute)
	if err != nil {
		fmt.Println(err)
		return
	}

	page := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	rows.Add(requests.Add(1), page.Add(-time.Minute))
	rows.Add(requests.Add(2), page)

	for cell := range rows.Between(page, page.Add(time.Hour)).Cells() {
		fmt.Println(cell.Row().Format("15:04"), cell.Sum())
	}
	// Output:
	// 10:00 2
}

func ExampleRows_Add() {
	rows, err := unwatch.NewRows(time.Minute)
	if err != nil {
		fmt.Println(err)
		return
	}

	at := time.Date(2026, 12, 28, 9, 5, 1, 0, time.UTC)
	query := latency.By.Query
	for _, sample := range []unwatch.Sample{
		requests.Add(1), requests.Add(1), requests.Add(1), errors.Add(1),
		query.Observe(98), query.Observe(120), query.Observe(410),
	} {
		rows.Add(sample, at)
	}
	rows.Add(requests.Add(1), at.Add(time.Minute))
	rows.Add(query.Observe(105), at.Add(time.Minute))

	for cell := range rows.Cells() {
		fmt.Println(cell.Row().Format("15:04"), cell.Number(), cell.Type(), cell.Sum(), cell.Count())
	}
	// Output:
	// 09:05 1 counter 3 0
	// 09:05 2 counter 1 0
	// 09:05 3 histogram 628 3
	// 09:06 1 counter 1 0
	// 09:06 3 histogram 105 1
}

func ExampleCell_Buckets() {
	rows, err := unwatch.NewRows(time.Minute)
	if err != nil {
		fmt.Println(err)
		return
	}

	at := time.Date(2026, 12, 28, 9, 5, 0, 0, time.UTC)
	for _, milliseconds := range []int64{98, 105, 120, 410} {
		rows.Add(latency.Observe(milliseconds), at)
	}

	for cell := range rows.Cells() {
		for index, count := range cell.Buckets() {
			fmt.Println(index, count)
		}
	}
	// Output:
	// 52 1
	// 53 1
	// 55 1
	// 69 1
}

func ExampleRows_Merge() {
	first, errFirst := unwatch.NewRows(time.Minute)
	second, errSecond := unwatch.NewRows(time.Minute)
	if errFirst != nil || errSecond != nil {
		fmt.Println(errFirst, errSecond)
		return
	}

	at := time.Date(2026, 12, 28, 9, 5, 0, 0, time.UTC)
	first.Add(requests.Add(1), at)
	first.Add(storage.Observe(10), at)
	second.Add(requests.Add(1), at)
	second.Add(storage.Observe(30), at)

	fmt.Println(first.Merge(second))
	for cell := range first.Cells() {
		last, _ := cell.Last()
		fmt.Println(cell.Number(), cell.Sum(), cell.Count(), last)
	}
	// Output:
	// <nil>
	// 1 2 0 0
	// 4 40 2 30
}

func ExampleRows_Coarsen() {
	rows, err := unwatch.NewRows(time.Minute)
	if err != nil {
		fmt.Println(err)
		return
	}

	at := time.Date(2026, 12, 28, 9, 5, 0, 0, time.UTC)
	query := latency.By.Query
	for _, sample := range []unwatch.Sample{
		requests.Add(3), errors.Add(1), query.Observe(98), query.Observe(120), query.Observe(410),
	} {
		rows.Add(sample, at)
	}
	rows.Add(requests.Add(1), at.Add(time.Minute))
	rows.Add(query.Observe(105), at.Add(time.Minute))

	quarter, err := rows.Coarsen(15 * time.Minute)
	if err != nil {
		fmt.Println(err)
		return
	}
	printRows(quarter)
	// Output:
	// 09:00 1 sum 4
	// 09:00 2 sum 1
	// 09:00 3 sum 733
	// count 4 min 98 max 410
	// bucket 52 1
	// bucket 53 1
	// bucket 55 1
	// bucket 69 1
}

func printRows(rows *unwatch.Rows) {
	for cell := range rows.Cells() {
		fmt.Println(cell.Row().Format("15:04"), cell.Number(), "sum", cell.Sum())
		if cell.Type() == unwatch.TypeHistogram {
			fmt.Println("count", cell.Count(), "min", cell.Min(), "max", cell.Max())
		}
		for index, count := range cell.Buckets() {
			fmt.Println("bucket", index, count)
		}
	}
}

func ExampleSchema_Encode() {
	schema, errSchema := gatewaySchema()
	rows, errRows := unwatch.NewRows(time.Minute)
	if errSchema != nil || errRows != nil {
		fmt.Println(errSchema, errRows)
		return
	}

	at := time.Date(2026, 12, 28, 9, 5, 1, 0, time.UTC)
	query := latency.By.Query
	for _, sample := range []unwatch.Sample{
		requests.Add(1), requests.Add(1), requests.Add(1), errors.Add(1),
		query.Observe(98), query.Observe(120), query.Observe(410),
	} {
		rows.Add(sample, at)
	}
	rows.Add(requests.Add(1), at.Add(time.Minute))
	rows.Add(query.Observe(105), at.Add(time.Minute))

	segment, err := schema.Encode(rows, time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%d bytes\n% x\n", len(segment), segment)
	// Output:
	// 35 bytes
	// 01 05 03 02 03 04 01 07 01 03 f4 04 62 b8 02 03 34 01 03 01 0e 01 01 02 02 01 07 01 01 69 69 00 01 35 01
}

func ExampleSchema_Decode() {
	schema, errSchema := gatewaySchema()
	segment, errHex := hex.DecodeString("01" +
		"0503" + "0203" + "0401" + "070103f40462b802" + "03340103010e01" +
		"0102" + "0201" + "07010169690001" + "3501")
	if errSchema != nil || errHex != nil {
		fmt.Println(errSchema, errHex)
		return
	}

	page := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	rows, err := schema.Decode(segment, page, time.Minute)
	if err != nil {
		fmt.Println(err)
		return
	}

	for cell := range rows.Cells() {
		fmt.Println(cell.Row().Format("15:04"), cell.Number(), cell.Type(), cell.Sum(), cell.Count())
	}
	// Output:
	// 09:05 1 counter 3 0
	// 09:05 2 counter 1 0
	// 09:05 3 histogram 628 3
	// 09:06 1 counter 1 0
	// 09:06 3 histogram 105 1
}

func ExampleSchema_Decode_malformed() {
	schema, errSchema := gatewaySchema()
	cut, errHex := hex.DecodeString("01050302030401070103")
	if errSchema != nil || errHex != nil {
		fmt.Println(errSchema, errHex)
		return
	}

	page := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	rows, err := schema.Decode(cut, page, time.Minute)

	fmt.Println(rows == nil, stderrors.Is(err, unwatch.ErrMalformedSegment))
	// Output:
	// true true
}

func ExampleSchema_Decode_unknownStream() {
	older, errSchema := unwatch.NewSchema(requests, errors)
	segment, errHex := hex.DecodeString("01" +
		"0503" + "0203" + "0401" + "070103f40462b802" + "03340103010e01")
	if errSchema != nil || errHex != nil {
		fmt.Println(errSchema, errHex)
		return
	}

	page := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	rows, err := older.Decode(segment, page, time.Minute)

	fmt.Println(rows == nil, stderrors.Is(err, unwatch.ErrUnknownStream))
	// Output:
	// true true
}

func ExampleArchive_At() {
	archive := unwatch.Archive{ID: 0, Step: time.Minute, Page: time.Hour, Retention: 48 * time.Hour}

	slot, err := archive.At(time.Date(2026, 12, 28, 9, 5, 20, 0, time.UTC))
	if err != nil {
		fmt.Println(err)
		return
	}

	key, err := slot.SortKey(0)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(key, slot.Expiry().Unix())
	// Output:
	// 00apgx00 1798624800
}

func ExampleSlot_Key() {
	archive := unwatch.Archive{ID: 0, Step: time.Minute, Page: time.Hour, Retention: 48 * time.Hour}

	slot, err := archive.At(time.Date(2026, 12, 28, 9, 5, 20, 0, time.UTC))
	if err != nil {
		fmt.Println(err)
		return
	}

	key, err := slot.Key(unwatch.DB(gold.ToIRI[Tenant]("acme")), 0)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(key.Database(), key.SortKey(), key.Expiry().Unix())
	// Output:
	// tenant:acme 00apgx00 1798624800
}

func ExampleConfig_Resolve_invalid() {
	_, err := unwatch.Config{LateLimit: 47 * time.Hour}.Resolve()

	fmt.Println(stderrors.Is(err, unwatch.ErrInvalidConfig))
	// Output:
	// true
}

func ExampleConfig_Resolve() {
	config, err := unwatch.Config{FlushInterval: 5 * time.Minute}.Resolve()
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(config.FlushInterval, config.LateLimit, len(config.Archives))
	// Output:
	// 5m0s 24h0m0s 3
}

// exampleRecorder returns a Recorder over a store in memory, with a clock that
// the example moves.
func exampleRecorder(config unwatch.Config, now *time.Time) (*storetest.Observer, *unwatch.Recorder, error) {
	config.Clock = func() time.Time { return *now }

	return assembled(config)
}

// printStored prints each stored cell as database, minute, stream number, sum,
// count and last value.
func printStored(store unwatch.Store, databases ...unwatch.Database) {
	lines, err := linesOf(store, databases...)
	if err != nil {
		fmt.Println(err)
	}
	for _, line := range lines {
		fmt.Println(line)
	}
}

func ExampleRecorder() {
	now := exampleTime
	store, recorder, err := exampleRecorder(unwatch.Config{}, &now)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()
	recorder.Record(unwatch.WithDatabase(ctx, acme()), requests.Add(1))
	recorder.Record(unwatch.WithDatabase(ctx, globex()), requests.Add(2))
	recorder.FlushIfDue(ctx)()
	fmt.Println(len(store.Updates()), "updates")

	now = now.Add(2 * time.Minute)
	recorder.FlushIfDue(ctx)()
	printStored(store, acme(), globex())
	// Output:
	// 0 updates
	// tenant:acme 09:05 1 1 0 0
	// tenant:globex 09:05 1 2 0 0
}

func ExampleWithDatabase() {
	now := exampleTime
	store, recorder, err := exampleRecorder(unwatch.Config{}, &now)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := unwatch.WithDatabase(context.Background(), acme(), tenant("fleet"))
	recorder.Record(ctx, requests.Add(1))
	recorder.Record(unwatch.WithDatabase(ctx, globex()), requests.Add(2))

	if err := recorder.Flush(ctx); err != nil {
		fmt.Println(err)
	}
	printStored(store, acme(), tenant("fleet"), globex())
	// Output:
	// tenant:acme 09:05 1 1 0 0
	// tenant:fleet 09:05 1 1 0 0
	// tenant:globex 09:05 1 2 0 0
}

func ExampleRecorder_Flush() {
	now := exampleTime
	store, recorder, err := exampleRecorder(unwatch.Config{}, &now)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()
	recorder.Record(unwatch.WithDatabase(ctx, acme()), requests.Add(1))

	store.Script(failing(true))
	fmt.Println(stderrors.Is(recorder.Flush(ctx), errStoreFailed))
	store.Script(nil)
	fmt.Println(recorder.Flush(ctx))

	fmt.Println(len(store.Updates()), "updates")
	printStored(store, acme())
	// Output:
	// true
	// <nil>
	// 2 updates
	// tenant:acme 09:05 1 1 0 0
}

func ExampleRecorder_Drops() {
	now := exampleTime
	store, recorder, err := exampleRecorder(unwatch.Config{MemoryCap: 3}, &now)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := unwatch.WithDatabase(context.Background(), acme())
	for i := range 5 {
		recorder.Record(ctx, requests.Add(int64(i+1)))
		now = now.Add(time.Minute)
	}

	if err := recorder.Flush(ctx); err != nil {
		fmt.Println(err)
	}
	fmt.Println(recorder.Drops().Overflow, "rows dropped")
	printStored(store, acme())
	// Output:
	// 2 rows dropped
	// tenant:acme 09:07 1 3 0 0
	// tenant:acme 09:08 1 4 0 0
	// tenant:acme 09:09 1 5 0 0
}

// exampleIsolated returns a Recorder in carrier mode with a clock that the
// example moves.
func exampleIsolated(now *time.Time) (*unwatch.Recorder, error) {
	config := unwatch.Config{Clock: func() time.Time { return *now }}
	schema, errSchema := recordedSchema()
	recorder, errRecorder := unwatch.NewRecorder(config, schema, carrier.New())

	return recorder, stderrors.Join(errSchema, errRecorder)
}

// exampleCaller returns a Recorder over a store in memory and a Reader of that
// store.
func exampleCaller(now *time.Time) (*unwatch.Recorder, *unwatch.Reader, error) {
	config := unwatch.Config{Clock: func() time.Time { return *now }}
	schema, errSchema := recordedSchema()
	store, errStore := mem.New(config)
	sink, errSink := direct.New(store, "env-1", config)
	recorder, errRecorder := unwatch.NewRecorder(config, schema, sink)
	reader, errReader := unwatch.NewReader(config, schema, store)

	return recorder, reader, stderrors.Join(errSchema, errStore, errSink, errRecorder, errReader)
}

func ExampleRecorder_Absorb() {
	ctx, now := context.Background(), exampleTime
	config := unwatch.Config{Clock: func() time.Time { return now }}
	schema, errSchema := recordedSchema()
	carried, errCarried := unwatch.NewRecorder(config, schema, carrier.New())
	caller, reader, errCaller := exampleCaller(&now)
	if err := stderrors.Join(errSchema, errCarried, errCaller); err != nil {
		fmt.Println(err)
		return
	}

	carried.Record(ctx, requests.Add(3))
	metrics := carried.Drain()

	caller.Absorb(acme(), metrics)
	if err := caller.Flush(ctx); err != nil {
		fmt.Println(err)
	}
	printFetched(reader, unwatch.Query{Stream: requests, Func: unwatch.Sum, From: clock(9, 5, 0), To: clock(9, 6, 0)})
	// Output:
	// 09:05 3 true
}

func ExampleRecorder_Drain() {
	ctx, now := context.Background(), exampleTime
	recorder, err := exampleIsolated(&now)
	if err != nil {
		fmt.Println(err)
		return
	}

	recorder.Record(ctx, requests.Add(1))
	first, second := recorder.Drain(), recorder.Drain()

	fmt.Println(len(first) > 0, len(second))
	// Output:
	// true 0
}

func ExampleRecorder_Absorb_refused() {
	ctx, now := context.Background(), exampleTime
	carried, errCarried := exampleIsolated(&now)
	store, caller, errCaller := exampleRecorder(unwatch.Config{}, &now)
	if err := stderrors.Join(errCarried, errCaller); err != nil {
		fmt.Println(err)
		return
	}

	carried.Record(ctx, requests.Add(1))
	damaged := append(carried.Drain(), 0)
	caller.Absorb(acme(), damaged)

	if err := caller.Flush(ctx); err != nil {
		fmt.Println(err)
	}
	fmt.Println(caller.Drops().Refused, "refused,", len(store.Updates()), "updates")
	// Output:
	// 1 refused, 0 updates
}

func ExampleRecorder_Absorb_limits() {
	ctx, now := context.Background(), exampleTime.Add(-2*time.Hour)
	carried, errCarried := exampleIsolated(&now)
	_, caller, errCaller := exampleRecorder(unwatch.Config{LateLimit: time.Hour, MemoryCap: 2}, &now)
	if err := stderrors.Join(errCarried, errCaller); err != nil {
		fmt.Println(err)
		return
	}

	carried.Record(ctx, requests.Add(1))
	now = exampleTime
	carried.Record(ctx, requests.Add(2), errors.Add(1), storage.Observe(7))
	caller.Absorb(acme(), carried.Drain())

	drops := caller.Drops()
	fmt.Println(drops.Late, "late,", drops.Overflow, "beyond the cap")
	// Output:
	// 1 late, 1 beyond the cap
}

func ExampleRecorder_Absorb_concurrent() {
	ctx, now := context.Background(), exampleTime
	carried, errCarried := exampleIsolated(&now)
	store, caller, errCaller := exampleRecorder(unwatch.Config{}, &now)
	if err := stderrors.Join(errCarried, errCaller); err != nil {
		fmt.Println(err)
		return
	}

	carried.Record(ctx, requests.Add(1))
	metrics := carried.Drain()
	concurrently(8, func() { caller.Absorb(acme(), metrics) })

	if err := caller.Flush(ctx); err != nil {
		fmt.Println(err)
	}
	printStored(store, acme())
	// Output:
	// tenant:acme 09:05 1 8 0 0
}

func ExampleRecorder_Drain_otherSink() {
	ctx, now := context.Background(), exampleTime
	carried, errCarried := exampleIsolated(&now)
	store, writer, errWriter := exampleRecorder(unwatch.Config{}, &now)
	if err := stderrors.Join(errCarried, errWriter); err != nil {
		fmt.Println(err)
		return
	}

	for _, recorder := range []*unwatch.Recorder{writer, carried} {
		recorder.Record(unwatch.WithDatabase(ctx, acme()), requests.Add(1))
	}
	fmt.Println(len(writer.Drain()), len(carried.Drain()) > 0)

	if err := writer.Flush(ctx); err != nil {
		fmt.Println(err)
	}
	printStored(store, acme())
	// Output:
	// 0 true
	// tenant:acme 09:05 1 1 0 0
}

func ExampleNewRows() {
	_, err := unwatch.NewRows(0)
	fmt.Println(stderrors.Is(err, unwatch.ErrInvalidStep))

	rows, err := unwatch.NewRows(time.Minute)
	if err != nil {
		fmt.Println(err)
		return
	}

	at := time.Date(2026, 12, 28, 9, 5, 0, 0, time.UTC)
	rows.Add(latency.By.Query.Observe(98), at)
	rows.Add(latency.Observe(98), at)
	rows.Add(requests.Add(1), at)

	for cell := range rows.Cells() {
		index, labelled := cell.Label()
		fmt.Println(cell.Number(), index, labelled)
	}
	// Output:
	// true
	// 1 0 false
	// 3 0 false
	// 3 1 true
}

func printSeries(series []unwatch.Point) {
	for _, p := range series {
		fmt.Println(p.Time.Format("15:04"), p.Value, p.Known)
	}
}

// exampleReading is a reader at 09:10 of 2026-12-28 over an in-memory store
// that holds the records.
func exampleReading(records ...record) (*unwatch.Reader, *mem.Store, error) {
	config := unwatch.Config{Clock: func() time.Time { return clock(9, 10, 0) }}
	store, errStore := mem.New(config)
	schema, errSchema := readSchema()
	errPut := appendRecords(store, schema, acme(), finest(), 0, "aaaaaaaa", records...)
	reader, errReader := unwatch.NewReader(config, schema, store)

	return reader, store, stderrors.Join(errStore, errSchema, errPut, errReader)
}

func printFetched(reader *unwatch.Reader, query unwatch.Query) {
	series, err := reader.Fetch(context.Background(), acme(), query)
	if err != nil {
		fmt.Println(err)
	}
	printSeries(series)
}

func ExampleReader() {
	reader, _, err := exampleReading(exampleRecords()...)
	if err != nil {
		fmt.Println(err)
		return
	}

	series, err := reader.Fetch(context.Background(), acme(), unwatch.Query{
		Stream: requests, Func: unwatch.Sum, From: clock(9, 4, 0), To: clock(9, 7, 0),
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	printSeries(series)
	// Output:
	// 09:04 0 true
	// 09:05 3 true
	// 09:06 1 true
}

func ExampleReader_consolidated() {
	reader, store, err := exampleReading(quarterRecords()...)
	if err != nil {
		fmt.Println(err)
		return
	}

	printFetched(reader, summedRequests(4))
	err = consolidateInto(store, store, finest(), quarter(), acme(), clock(8, 0, 0))
	if err != nil {
		fmt.Println(err)
		return
	}

	printFetched(reader, summedRequests(4))
	// Output:
	// 08:00 6 true
	// 08:15 4 true
	// 08:30 0 true
	// 08:45 0 true
	// 08:00 6 true
	// 08:15 4 true
	// 08:30 0 true
	// 08:45 0 true
}

func ExampleQuantile() {
	reader, _, err := exampleReading(exampleRecords()...)
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, function := range []unwatch.Func{unwatch.P50, unwatch.Quantile(0.99)} {
		series, err := reader.Fetch(context.Background(), acme(), unwatch.Query{
			Stream: latency.By.Query, Func: function, From: clock(9, 5, 0), To: clock(9, 6, 0),
		})
		if err != nil {
			fmt.Println(err)
		}
		for _, p := range series {
			fmt.Printf("%.0f ms of %d samples\n", p.Value, p.Count)
		}
	}
	// Output:
	// 123 ms of 3 samples
	// 410 ms of 3 samples
}

func ExampleReader_gaps() {
	yesterday := clock(8, 0, 30).Add(-24 * time.Hour)
	reader, _, err := exampleReading(record{storage.Observe(512), yesterday})
	if err != nil {
		fmt.Println(err)
		return
	}

	printFetched(reader, unwatch.Query{
		Stream: storage, Func: unwatch.Last, From: clock(8, 0, 0), To: clock(8, 2, 0),
	})
	// Output:
	// 08:00 512 true
	// 08:01 0 false
}

func ExampleReader_FetchAll() {
	reader, _, err := exampleReading(exampleRecords()...)
	if err != nil {
		fmt.Println(err)
		return
	}

	snapshot, err := reader.FetchAll(context.Background(), acme(), clock(9, 5, 0), clock(9, 7, 0), 500)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(snapshot.Step())
	asked, errAsked := snapshot.Series(requests, unwatch.Sum)
	failed, errFailed := snapshot.Series(errors, unwatch.Sum)
	slowest, errSlowest := snapshot.Series(latency.By.Query, unwatch.Max)
	if err := stderrors.Join(errAsked, errFailed, errSlowest); err != nil {
		fmt.Println(err)
	}
	printSeries(asked)
	printSeries(failed)
	printSeries(slowest)
	// Output:
	// 1m0s
	// 09:05 3 true
	// 09:06 1 true
	// 09:05 1 true
	// 09:06 0 true
	// 09:05 410 true
	// 09:06 105 true
}
