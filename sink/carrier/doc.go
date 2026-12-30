//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package carrier is the sink of carrier mode, for a function that has no route
// to AWS or to a database. A Recorder that is made with it sends nothing: it
// keeps the samples until Recorder.Drain returns them as one payload, which the
// function returns inside its response. The caller merges the payload into the
// database that it chooses with Recorder.Absorb of its own Recorder, which
// sends it with the rest.
//
// The isolated function wraps its handler with the middleware WrapCarrier of
// package github.com/fogfish/unwatch/lambda, imported as unwatchlambda, and its
// response embeds the type Carrier of that package, which adds the field
// _metrics:
//
//	type Response struct {
//		unwatchlambda.Carrier
//		Body string `json:"body"`
//	}
//
//	rec, err := unwatch.NewRecorder(config, schema, carrier.New())
//	lambda.Start(unwatchlambda.WrapCarrier(rec, handler))
//
// A response that cannot embed Carrier takes the payload in a field of its own.
// Then the handler drains the Recorder itself, at the start of an invocation,
// deferred, and into the response, so that nothing of one invocation reaches
// another:
//
//	func handler(ctx context.Context, req Request) (Response, error) {
//		rec.Drain()
//		defer rec.Drain()
//		rec.Record(ctx, requests.Add(1))
//		return Response{Body: body, Metrics: rec.Drain()}, nil
//	}
//
// The caller names the database, which the payload does not:
//
//	rec.Absorb(db, response.Metrics)
//
// Every caller must absorb, including one that invokes the function for
// asynchronous work, otherwise the metrics of that call are lost. A response
// with an error carries no metrics.
//
// A Recorder is in carrier mode only if its Sender is a Sink. A Sender of the
// application that holds a Sink in a field is another sink, so Drain of its
// Recorder returns nothing. A type that embeds Sink has its methods and is a
// carrier sink too.
package carrier
