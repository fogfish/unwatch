//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package unwatch declares the metric streams of an application, identifies
// them by URN and aggregates their samples. A stream is a counter, a gauge or a
// histogram, and two Go types name it, so a misspelt name does not compile. A
// schema collects the streams and checks them, and a sample is one value of a
// stream. Rows fold samples into cells, one for each row of time, stream and
// label. A database name tells where samples belong.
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
// Fold samples into rows of one minute, coarsen them to rows of 15 minutes and
// read the cells:
//
//	rows, err := unwatch.NewRows(time.Minute)
//	if err != nil {
//		return err
//	}
//
//	rows.Add(sample, time.Now())
//
//	quarter, err := rows.Coarsen(15 * time.Minute)
//	if err != nil {
//		return err
//	}
//
//	for cell := range quarter.Cells() {
//		fmt.Println(cell.Row(), cell.Number(), cell.Sum(), cell.Count())
//	}
//
// Rows changes in place and needs a lock when goroutines share it. Every other
// value of this package is immutable and safe for concurrent use. No function
// of this package panics.
//
// Not implemented yet: recording and encoding of samples, removal of
// duplicates, percentiles and other read functions, slog attributes and the
// OpenTelemetry mapping.
package unwatch
