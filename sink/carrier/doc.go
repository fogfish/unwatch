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
// The isolated function drains its Recorder at the start of an invocation,
// deferred, and into its response, so that nothing of one invocation reaches
// another:
//
//	rec, err := unwatch.NewRecorder(config, schema, carrier.New())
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
//
// The middleware WrapCarrier of package lambda, which is to drain on every
// return path, and the Carrier type, which is to add the field _metrics to a
// response, are not implemented yet.
package carrier
