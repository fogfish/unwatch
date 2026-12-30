//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package work is the isolated side of the example of carrier mode: the request,
// the response that carries the metrics, the Recorder and the wrapped handler.
// The program github.com/fogfish/unwatch/lambda/example/isolated serves it as a
// Lambda function, and the program lambda/example/caller invokes it.
package work

import (
	"context"

	"github.com/fogfish/unwatch"
	unwatchlambda "github.com/fogfish/unwatch/lambda"
	"github.com/fogfish/unwatch/lambda/example/telemetry"
	"github.com/fogfish/unwatch/sink/carrier"
)

// Request is the event of the isolated function.
type Request struct {
	// Tenant names whom the request is served for.
	Tenant string `json:"tenant"`
	// Latency stands for the milliseconds that the work of the request takes.
	Latency int64 `json:"latency"`
}

// Response is the response of the isolated function, which takes the metrics of
// the invocation to the caller.
type Response struct {
	unwatchlambda.Carrier

	// Tenant names whom the request was served for.
	Tenant string `json:"tenant"`
}

// Recorder makes the Recorder of the isolated function in carrier mode, which
// needs no AWS access. It returns the error of unwatch.NewRecorder.
func Recorder(config unwatch.Config) (*unwatch.Recorder, error) {
	schema, err := telemetry.Schema()
	if err != nil {
		return nil, err
	}

	return unwatch.NewRecorder(config, schema, carrier.New())
}

// Handler returns the wrapped handler of the isolated function, which records
// each request in rec and returns the metrics in its response.
func Handler(rec *unwatch.Recorder) func(context.Context, Request) (Response, error) {
	return unwatchlambda.WrapCarrier(rec, func(ctx context.Context, in Request) (Response, error) {
		rec.Record(ctx, telemetry.Served.Add(1), telemetry.Elapsed.Observe(in.Latency))

		return Response{Tenant: in.Tenant}, nil
	})
}
