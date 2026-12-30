//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package telemetry declares what the programs under
// github.com/fogfish/unwatch/lambda/example record, and what the app of
// github.com/fogfish/unwatch/iac/example deploys for the direct one.
package telemetry

import (
	"time"

	"github.com/fogfish/unwatch"
)

type (
	// Gateway is the namespace of the streams.
	Gateway struct{}
	// Requests is the stream that counts requests.
	Requests struct{}
	// Latency is the stream of the time that requests take.
	Latency struct{}
	// Tenant is the kind of database that holds the history of one tenant.
	Tenant struct{}
	// Fleet is the kind of database that holds the history of all tenants.
	Fleet struct{}
)

var gateway unwatch.Domain[Gateway]

// The number of each stream, unique in the schema. Add new ones at the end only.
const (
	numRequests = iota + 1
	numLatency
)

var (
	// Served is the counter of the requests.
	Served = gateway.Counter[Requests](numRequests)
	// Elapsed is the histogram of the milliseconds that requests take.
	Elapsed = gateway.Histogram[Latency](numLatency, unwatch.Millisecond)
)

// Schema is the schema of the streams, the one that the function records and the
// consolidator folds.
func Schema() (unwatch.Schema, error) {
	return unwatch.NewSchema(Served, Elapsed)
}

// Config is the configuration of the deployment. Each invocation sends its own
// samples, so that a single one is seen in the table. A busy function leaves
// FlushInterval at its default, which writes at most once a minute for each
// environment and adds no write to most invocations.
//
// The first write of an environment also connects to DynamoDB, which takes more
// than the default FlushTimeout of 1 s in a function with 128 MB. The samples
// would then wait for the next invocation of that environment.
func Config() unwatch.Config {
	return unwatch.Config{
		FlushInterval: unwatch.EveryInvocation,
		FlushTimeout:  5 * time.Second,
	}
}
