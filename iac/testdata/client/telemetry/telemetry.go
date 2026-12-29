//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package telemetry declares what the service of the client records, for its
// functions and for its infrastructure.
package telemetry

import "github.com/fogfish/unwatch"

// Service is the domain of the streams.
type Service struct{}

// Requests counts the requests of the service.
type Requests struct{}

var service unwatch.Domain[Service]

// The number of each stream, unique in the schema. Add new ones at the end only.
const (
	numRequests = iota + 1
)

// Served is the counter of the requests.
var Served = service.Counter[Requests](numRequests)

// Schema is the schema of the service.
func Schema() (unwatch.Schema, error) {
	return unwatch.NewSchema(Served)
}

// Config is the configuration of the deployment.
func Config() unwatch.Config {
	return unwatch.Config{}
}
