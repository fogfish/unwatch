//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// The program caller is the calling side of the example of carrier mode: it
// invokes the isolated function, absorbs the metrics of each response into the
// database of the tenant and prints what it reads back.
//
// It runs without AWS: the isolated function is called in the same process, the
// store is in memory and the clock is simulated.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/fogfish/gold"
	"github.com/fogfish/unwatch"
	unwatchlambda "github.com/fogfish/unwatch/lambda"
	"github.com/fogfish/unwatch/lambda/example/isolated/work"
	"github.com/fogfish/unwatch/lambda/example/telemetry"
	"github.com/fogfish/unwatch/sink/direct"
	"github.com/fogfish/unwatch/store/mem"
)

// opening is the time at which the simulated clock starts.
var opening = time.Date(2026, time.December, 30, 9, 0, 30, 0, time.UTC)

// traffic is what the caller serves: the same request of a tenant, many times.
var traffic = []struct {
	times   int
	request work.Request
}{
	{times: 60, request: work.Request{Tenant: "acme", Latency: 40}},
	{times: 120, request: work.Request{Tenant: "globex", Latency: 200}},
}

// invocation sends an event in JSON to the isolated function and returns its
// response in JSON.
type invocation func(ctx context.Context, event []byte) ([]byte, error)

// handler is the business logic of the calling function.
type handler func(context.Context, work.Request) (work.Response, error)

func main() {
	if err := run(); err != nil {
		panic(err)
	}
}

// run serves the traffic and then reports the history of each tenant.
func run() error {
	now := opening
	config := telemetry.Config()
	config.Clock = func() time.Time { return now }

	invoke, errIsolated := isolated(config)
	rec, reader, errCaller := assemble(config)
	if err := errors.Join(errIsolated, errCaller); err != nil {
		return err
	}

	if err := serve(context.Background(), calling(rec, invoke)); err != nil {
		return err
	}

	now = now.Add(2 * time.Minute)

	return report(context.Background(), reader)
}

// isolated makes the isolated function as its caller sees it. A deployed caller
// calls the Lambda API at this place.
func isolated(config unwatch.Config) (invocation, error) {
	rec, err := work.Recorder(config)
	if err != nil {
		return nil, err
	}

	return lambda.NewHandler(work.Handler(rec)).Invoke, nil
}

// assemble makes the Recorder of the calling function, which writes to a store
// in memory, and the Reader of the same store.
func assemble(config unwatch.Config) (*unwatch.Recorder, *unwatch.Reader, error) {
	schema, errSchema := telemetry.Schema()
	store, errStore := mem.New(config)
	sink, errSink := direct.New(store, "caller", config)
	rec, errRecorder := unwatch.NewRecorder(config, schema, sink)
	reader, errReader := unwatch.NewReader(config, schema, store)

	return rec, reader, errors.Join(errSchema, errStore, errSink, errRecorder, errReader)
}

// calling is the wrapped handler of the calling function: it invokes the
// isolated function and absorbs the metrics of the response into the database of
// the tenant.
func calling(rec *unwatch.Recorder, invoke invocation) handler {
	return unwatchlambda.Wrap(rec, func(ctx context.Context, in work.Request) (work.Response, error) {
		response, err := call(ctx, invoke, in)
		if err != nil {
			return response, err
		}

		rec.Absorb(unwatch.DB(gold.ToIRI[telemetry.Tenant](in.Tenant)), response.Metrics)

		return response, nil
	})
}

// call sends the request to the isolated function and decodes its response.
func call(ctx context.Context, invoke invocation, in work.Request) (work.Response, error) {
	var response work.Response

	event, err := json.Marshal(in)
	if err != nil {
		return response, err
	}

	encoded, err := invoke(ctx, event)
	if err != nil {
		return response, err
	}

	err = json.Unmarshal(encoded, &response)

	return response, err
}

// serve sends the traffic to the calling function.
func serve(ctx context.Context, handle handler) error {
	for _, load := range traffic {
		for range load.times {
			if _, err := handle(ctx, load.request); err != nil {
				return err
			}
		}
	}

	return nil
}

// report prints the history of each tenant of the traffic.
func report(ctx context.Context, reader *unwatch.Reader) error {
	for _, load := range traffic {
		if err := show(ctx, reader, load.request.Tenant); err != nil {
			return err
		}
	}

	return nil
}

// show prints the rate and the p99 latency of the requests of the tenant in the
// minute of the start.
func show(ctx context.Context, reader *unwatch.Reader, tenant string) error {
	db := unwatch.DB(gold.ToIRI[telemetry.Tenant](tenant))
	from := opening.Truncate(time.Minute)
	query := unwatch.Query{Stream: telemetry.Served, Func: unwatch.Rate, From: from, To: from.Add(time.Minute)}
	rate, errRate := reader.Fetch(ctx, db, query)

	query.Stream, query.Func = telemetry.Elapsed, unwatch.P99
	p99, errP99 := reader.Fetch(ctx, db, query)
	if err := errors.Join(errRate, errP99); err != nil {
		return err
	}

	for i := range min(len(rate), len(p99)) {
		fmt.Printf("%s %g requests/s, p99 %g ms\n", tenant, rate[i].Value, p99[i].Value)
	}

	return nil
}
