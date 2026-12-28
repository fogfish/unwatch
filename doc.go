//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package unwatch declares the metric streams of an application and identifies
// them by URN. A stream is a counter, a gauge or a histogram, and two Go types
// name it, so a misspelt name does not compile. A schema collects the streams
// and checks them, and a sample is one value of a stream. A database name tells
// where samples belong.
//
// Each stream also has a number, which stands for its URN in stored data. The
// number is positive and unique within a schema. Declare the numbers as one
// constant block with iota, add new ones only at its end and keep the place of
// a retired stream as _, so that no number changes or is used again.
//
// Declare the streams, collect them into a schema and make a sample:
//
//	type (
//		Gateway struct{}
//		Latency struct{}
//	)
//
//	const (
//		numLatency = iota + 1
//	)
//
//	latency := unwatch.Histogram[Gateway, Latency](numLatency, unwatch.Millisecond).Labels("query", "mutate")
//
//	schema, err := unwatch.NewSchema(latency)
//	if err != nil {
//		return err
//	}
//
//	sample := latency.With("query").Observe(12)
//	fmt.Println(schema.Streams()[0].URN(), sample.URN(), sample.Value())
//
// It prints urn:gateway:latency urn:gateway:latency:query 12.
//
// Every value of this package is immutable and safe for concurrent use, and no
// function of this package panics.
//
// Not implemented yet: recording, aggregation and encoding of samples, slog
// attributes and the OpenTelemetry mapping.
package unwatch
