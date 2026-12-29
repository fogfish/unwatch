//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// The program example is a complete Lambda function in direct mode. It counts
// the requests of each tenant and of the whole fleet, records how long they
// take, and the middleware of unwatch/lambda writes the samples to the DynamoDB
// table "unwatch".
package main

import (
	"context"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-lambda-go/lambdacontext"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/fogfish/gold"
	"github.com/fogfish/unwatch"
	unwatchlambda "github.com/fogfish/unwatch/lambda"
	"github.com/fogfish/unwatch/sink/direct"
	"github.com/fogfish/unwatch/store/ddb"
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
	requests = gateway.Counter[Requests](numRequests)
	latency  = gateway.Histogram[Latency](numLatency, unwatch.Millisecond)
)

type event struct {
	Tenant string `json:"tenant"`
}

type reply struct {
	Tenant string `json:"tenant"`
}

func main() {
	if err := run(); err != nil {
		panic(err)
	}
}

// run assembles the function and serves it. It returns only the error of the
// assembly.
func run() error {
	awsConfig, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		return err
	}

	rec, err := recorder(dynamodb.NewFromConfig(awsConfig))
	if err != nil {
		return err
	}

	lambda.StartWithOptions(
		unwatchlambda.WrapFor(rec, databases, handler(rec)),
		lambda.WithEnableSIGTERM(unwatchlambda.OnShutdown(rec)),
	)

	return nil
}

// recorder makes the Recorder of this environment, which its log stream names.
func recorder(client *dynamodb.Client) (*unwatch.Recorder, error) {
	settings := unwatch.Config{}

	schema, err := unwatch.NewSchema(requests, latency)
	if err != nil {
		return nil, err
	}

	store, err := ddb.New(client, "unwatch", settings)
	if err != nil {
		return nil, err
	}

	sink, err := direct.New(store, lambdacontext.LogStreamName, settings)
	if err != nil {
		return nil, err
	}

	return unwatch.NewRecorder(settings, schema, sink)
}

// databases names the databases of an event: its tenant and the fleet.
func databases(_ context.Context, in event) []unwatch.Database {
	if in.Tenant == "" {
		return nil
	}

	return []unwatch.Database{
		unwatch.DB(gold.ToIRI[Tenant](in.Tenant)),
		unwatch.DB(gold.ToIRI[Fleet]("all")),
	}
}

// handler returns the business logic of the function, which records its samples
// in the databases of the context.
func handler(rec *unwatch.Recorder) func(context.Context, event) (reply, error) {
	return func(ctx context.Context, in event) (reply, error) {
		started := time.Now()
		out := reply(in)
		rec.Record(ctx, requests.Add(1), latency.Observe(time.Since(started).Milliseconds()))

		return out, nil
	}
}
