//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package lambda

import (
	"context"
	"encoding/json"
	"io"

	"github.com/fogfish/unwatch"
)

// responseLimit is the longest response that Lambda returns to a synchronous
// caller, in bytes.
const responseLimit = 6_291_456

// Carrier adds the metrics of an invocation to a response that embeds it, as
// the optional JSON field _metrics. Embed it by value in the response type of
// the handler that WrapCarrier wraps:
//
//	type Response struct {
//		unwatchlambda.Carrier
//		Body string `json:"body"`
//	}
//
// The field is absent from the JSON of a response without metrics, so a caller
// that decodes into a type without Carrier reads the rest, and a caller that
// embeds Carrier reads a response of a function that has none. A response type
// with its own MarshalJSON, also one promoted from another embedded type,
// decides itself whether _metrics is written.
//
// Concurrency: a Carrier is a plain value without a lock.
//
// Ownership: the bytes of Metrics belong to whoever holds the response.
type Carrier struct {
	// Metrics is the payload for Recorder.Absorb of the caller. It is empty if
	// the response has no metrics.
	Metrics []byte `json:"_metrics,omitempty"`
}

// Attach replaces the metrics. WrapCarrier calls it.
//
// Ownership: c keeps metrics and does not copy it. A nil c keeps nothing.
func (c *Carrier) Attach(metrics []byte) {
	if c == nil {
		return
	}

	c.Metrics = metrics
}

// WrapCarrier returns the handler of an isolated function, whose response takes
// the metrics of its invocation to the caller. The Recorder has the sink of
// package github.com/fogfish/unwatch/sink/carrier, and the response type of h
// embeds Carrier, or has a method Attach of its own on a pointer to it. A type
// without it, and a pointer to a response, do not compile.
//
//	lambda.Start(unwatchlambda.WrapCarrier(rec, handler))
//
// The caller decodes the response and passes its Metrics to Recorder.Absorb of
// its own Recorder, with the database that it chooses. Every caller has to,
// also one that invokes the function for asynchronous work, otherwise the
// metrics of that call are lost.
//
// Outcome: the error, the panic value and all of the result except the metrics
// are those of h. WrapCarrier adds no error and no panic.
//
// Isolation: a response has only samples that were recorded during its own
// invocation. The Recorder is empty when the invocation ends.
//
// Ownership of the field: when h returns no error, the returned handler
// replaces what h left in the metrics of the response. A response with an error
// carries none of the invocation: its samples are discarded, as they are after
// a panic.
//
// Response limit: a response that would be longer than 6,291,456 bytes with its
// metrics is returned without them. The length is that of the default encoding
// of the runtime library. lambda.WithSetIndent and lambda.WithSetEscapeHTML of
// github.com/aws/aws-lambda-go/lambda make a response longer, and a function
// that uses them leaves the room itself.
//
// Streams: a response that is an io.Reader has no metrics.
//
// Effects: no I/O, no goroutine, no environment and no credentials. A response
// with metrics is encoded once more, to measure it.
//
// Context: h sees the given context. A nil context stands for
// context.Background.
//
// Concurrency: one invocation at a time for each Recorder, as Lambda runs them.
// Overlapping invocations are safe for memory, but their samples mix. h joins
// the goroutines that it starts before it returns.
//
// Ownership: the returned handler keeps rec and h.
//
// Nil arguments and errors: a nil rec, and one with another sink, attach no
// metrics. A nil h gives a handler whose every call returns an error that
// matches unwatch.ErrInvalidConfig. Discarded metrics are not counted in Drops
// of rec.
func WrapCarrier[In, Out any, P interface {
	*Out
	Attach(metrics []byte)
}](
	rec *unwatch.Recorder,
	h func(context.Context, In) (Out, error),
) func(context.Context, In) (Out, error) {
	if h == nil {
		h = missing[In, Out]
	}

	return func(ctx context.Context, event In) (Out, error) {
		rec.Drain()
		defer rec.Drain()

		out, err := h(orBackground(ctx), event)
		if err == nil {
			attach(P(&out), rec.Drain())
		}

		return out, err
	}
}

// attach replaces the metrics of the response, and takes them away again if the
// response cannot be returned with them.
func attach[Out any, P interface {
	*Out
	Attach(metrics []byte)
}](out P, metrics []byte) {
	out.Attach(metrics)

	if len(metrics) > 0 && barred(*out) {
		out.Attach(nil)
	}
}

// barred tells whether the response goes without metrics. The runtime streams an
// io.Reader only while its JSON is empty.
func barred(response any) bool {
	if _, stream := response.(io.Reader); stream {
		return true
	}

	return tooLong(response)
}

// tooLong tells whether the response, encoded as the runtime encodes it, is
// longer than responseLimit. The newline that ends the encoding does not count,
// because the runtime removes it. A response that cannot be encoded has no
// length.
func tooLong(response any) bool {
	var size counter

	encoder := json.NewEncoder(&size)
	encoder.SetEscapeHTML(false)

	if err := encoder.Encode(response); err != nil {
		return false
	}

	return size-1 > responseLimit
}

// counter is a writer that only counts the bytes.
type counter int

func (c *counter) Write(p []byte) (int, error) {
	*c += counter(len(p))

	return len(p), nil
}

// orBackground is ctx, and context.Background for a nil one.
func orBackground(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}

	return ctx
}
