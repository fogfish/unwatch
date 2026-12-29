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
	"time"

	"github.com/fogfish/gold"
	"github.com/fogfish/unwatch"
)

type Gateway struct{}

type (
	Requests struct{}
	Errors   struct{}
	Latency  struct{}
	Storage  struct{}
)

// The number of each stream, unique in the schema. Add new ones at the end only.
const (
	numRequests = iota + 1
	numErrors
	numLatency
	numStorage
)

var (
	requests = unwatch.Counter[Gateway, Requests](numRequests)
	errors   = unwatch.Counter[Gateway, Errors](numErrors)
	latency  = unwatch.Histogram[Gateway, Latency](numLatency, unwatch.Millisecond).Labels("query", "mutate")
	storage  = unwatch.Gauge[Gateway, Storage](numStorage, unwatch.Byte).Heartbeat(24 * time.Hour)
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
	fmt.Println(latency.URN("query"))
	fmt.Println(latency.URN("delete"))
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

func ExampleDB() {
	acme := unwatch.DB(gold.ToIRI[Tenant]("acme"))

	fmt.Println(acme == unwatch.DB(gold.ToIRI[Tenant]("acme")))
	fmt.Println(acme == unwatch.DB(gold.ToIRI[Instance]("acme")))
	// Output:
	// true
	// false
}

func ExampleRows_Add() {
	rows, err := unwatch.NewRows(time.Minute)
	if err != nil {
		fmt.Println(err)
		return
	}

	at := time.Date(2026, 12, 28, 9, 5, 1, 0, time.UTC)
	query := latency.With("query")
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
	query := latency.With("query")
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
	query := latency.With("query")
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

func ExampleNewRows() {
	_, err := unwatch.NewRows(0)
	fmt.Println(stderrors.Is(err, unwatch.ErrInvalidStep))

	rows, err := unwatch.NewRows(time.Minute)
	if err != nil {
		fmt.Println(err)
		return
	}

	at := time.Date(2026, 12, 28, 9, 5, 0, 0, time.UTC)
	rows.Add(latency.With("query").Observe(98), at)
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
