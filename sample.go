//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import "slices"

type selection struct {
	desc  description
	name  func(label ...string) string
	kind  StreamType
	label string
}

func (s selection) with(label string) selection {
	s.label = resolve(s.desc.labels, label)
	return s
}

func (s selection) sample(value int64) Sample {
	return Sample{of: s, value: value}
}

// urn is empty for a selection without a stream and for a stream whose Go types
// give no usable name.
func (s selection) urn() string {
	switch {
	case s.name == nil:
		return ""
	case s.label == "":
		return s.name()
	default:
		return s.name(s.label)
	}
}

func (s selection) index() int {
	switch s.label {
	case "":
		return -1
	case other:
		return 0
	default:
		return slices.Index(s.desc.labels, s.label) + 1
	}
}

// Counter is the stream of one label of a counter, which a LabelledCounter
// gives. The declaration of a counter is a CounterStream. A Counter is
// immutable, safe for concurrent use and reusable. The zero value has no stream.
type Counter struct{ of selection }

// URN identifies the stream with its label. It is empty for the zero Counter
// and for a stream whose Go types give no usable name.
func (s Counter) URN() string {
	return s.of.urn()
}

// Add makes a sample that adds the value to the selected stream. A negative
// value makes an invalid sample, and so does the zero Counter. It does not fail
// or panic.
func (s Counter) Add(value int64) Sample {
	return s.of.sample(value)
}

// Gauge is the stream of one label of a gauge, which a LabelledGauge gives.
// The declaration of a gauge is a GaugeStream. A Gauge is immutable, safe for
// concurrent use and reusable. The zero value has no stream.
type Gauge struct{ of selection }

// URN identifies the stream with its label. It is empty for the zero Gauge
// and for a stream whose Go types give no usable name.
func (s Gauge) URN() string {
	return s.of.urn()
}

// Observe makes a sample of the level of the selected stream. Any value is
// valid, but the zero Gauge makes an invalid sample. It does not fail or panic.
func (s Gauge) Observe(value int64) Sample {
	return s.of.sample(value)
}

// Histogram is the stream of one label of a histogram, which a LabelledHistogram
// gives. The declaration of a histogram is a HistogramStream. A Histogram is
// immutable, safe for concurrent use and reusable. The zero value has no stream.
type Histogram struct{ of selection }

// URN identifies the stream with its label. It is empty for the zero Histogram
// and for a stream whose Go types give no usable name.
func (s Histogram) URN() string {
	return s.of.urn()
}

// Observe makes a sample of one observation of the selected stream. A negative
// value makes an invalid sample, and so does the zero Histogram. It does not
// fail or panic.
func (s Histogram) Observe(value int64) Sample {
	return s.of.sample(value)
}

// Sample is one value of a stream. It is immutable and safe for concurrent use.
// The zero value has no stream and is invalid.
//
// The handler of package github.com/fogfish/unwatch/slog records a Sample that is
// passed to log/slog. A Sample has no LogValue method, so what any other handler
// writes for it has no defined form.
type Sample struct {
	of    selection
	value int64
}

// URN identifies the stream of the sample, with its label if it has one. It is
// computed on each call, and is empty for a sample without a stream or with a
// stream whose Go types give no usable name.
func (s Sample) URN() string {
	return s.of.urn()
}

// Value returns the value that the sample was made with, also when the sample
// is invalid.
func (s Sample) Value() int64 {
	return s.value
}

// Valid reports whether the sample can be recorded. It is false for a negative
// value of a counter or a histogram, and for a sample without a stream.
func (s Sample) Valid() bool {
	return s.of.name != nil && (s.of.kind == TypeGauge || s.value >= 0)
}
