//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// The program isolated is a complete Lambda function in carrier mode: it has no
// route to a store and returns its metrics inside its response. It needs no AWS
// access: no grant, no table and no setting of the environment.
//
// Invoke it with an event that names a tenant and the milliseconds that the work
// takes:
//
//	{"tenant": "acme", "latency": 40}
//
// The response carries the metrics in its field _metrics. The caller has to
// absorb them with Recorder.Absorb, as the program lambda/example/caller does.
// Metrics that no caller absorbs are lost.
//
// Not implemented yet: a CDK app that deploys the example of carrier mode in a
// VPC.
package main

import (
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/fogfish/unwatch/lambda/example/isolated/work"
	"github.com/fogfish/unwatch/lambda/example/telemetry"
)

func main() {
	rec, err := work.Recorder(telemetry.Config())
	if err != nil {
		panic(err)
	}

	lambda.Start(work.Handler(rec))
}
