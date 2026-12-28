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

func Schema() (unwatch.Schema, error) {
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
	schema, err := Schema()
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
