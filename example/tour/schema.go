//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package main

import (
	"context"
	"fmt"
	"time"

	"github.com/fogfish/gold"
	"github.com/fogfish/unwatch"
)

type (
	// Gateway is the namespace of the streams.
	Gateway struct{}
	// Requests is the stream that counts requests.
	Requests struct{}
	// Failures is the stream that counts failed requests.
	Failures struct{}
	// Latency is the stream of the time that requests take.
	Latency struct{}
	// Storage is the stream of the bytes that a tenant stores.
	Storage struct{}
	// Unknown is a stream that the schema does not have.
	Unknown struct{}
	// Tenant is the kind of database that holds the history of one tenant.
	Tenant struct{}
	// Fleet is the kind of database that holds the history of all tenants.
	Fleet struct{}
)

// Operations are the labels of latency. Add new ones at the end only.
type Operations struct {
	Query  unwatch.Histogram
	Mutate unwatch.Histogram
}

// gateway declares the streams of the namespace.
var gateway unwatch.Domain[Gateway]

// The number of each stream, unique in the schema. Stored data refers to a
// stream by it, so add new ones at the end only.
const (
	numRequests = iota + 1
	numFailures
	numLatency
	numStorage
	numUnknown
)

// A counter sums increments, a histogram answers percentiles, and a gauge shows
// a level, which it carries forward for its heartbeat. Labels split a stream
// into one for each field of a struct.
var (
	requests = gateway.Counter[Requests](numRequests)
	failures = gateway.Counter[Failures](numFailures)
	latency  = gateway.HistogramBy[Latency, Operations](numLatency, unwatch.Millisecond)
	storage  = gateway.Gauge[Storage](numStorage, unwatch.Byte).Heartbeat(90 * time.Minute)
	unknown  = gateway.Counter[Unknown](numUnknown)
)

// Each database has a history of its own. A total such as the fleet is an
// ordinary database, into which the application records as well.
var (
	acme   = unwatch.DB(gold.ToIRI[Tenant]("acme"))
	globex = unwatch.DB(gold.ToIRI[Tenant]("globex"))
	fleet  = unwatch.DB(gold.ToIRI[Fleet]("all"))
)

// showStreams prints the declarations that the schema has checked.
func (t *tour) showStreams(context.Context) error {
	fmt.Fprintln(t.out, "1. The schema declares the streams")
	for _, stream := range t.schema.Streams() {
		fmt.Fprintf(t.out, "   %d %-22s %-9s %s %v\n",
			stream.Number(), stream.URN(), stream.Type(), stream.Unit(), stream.Labels())
	}

	return nil
}
