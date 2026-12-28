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

// CounterSelection is the stream of one label of a counter. It is immutable,
// safe for concurrent use and reusable. The zero value has no stream.
type CounterSelection struct{ of selection }

// Add makes a sample that adds the value to the selected stream. A negative
// value makes an invalid sample, and so does the zero CounterSelection. It does
// not fail or panic.
func (s CounterSelection) Add(value int64) Sample {
	return s.of.sample(value)
}

// GaugeSelection is the stream of one label of a gauge. It is immutable, safe
// for concurrent use and reusable. The zero value has no stream.
type GaugeSelection struct{ of selection }

// Observe makes a sample of the level of the selected stream. Any value is
// valid, but the zero GaugeSelection makes an invalid sample. It does not fail
// or panic.
func (s GaugeSelection) Observe(value int64) Sample {
	return s.of.sample(value)
}

// HistogramSelection is the stream of one label of a histogram. It is
// immutable, safe for concurrent use and reusable. The zero value has no
// stream.
type HistogramSelection struct{ of selection }

// Observe makes a sample of one observation of the selected stream. A negative
// value makes an invalid sample, and so does the zero HistogramSelection. It
// does not fail or panic.
func (s HistogramSelection) Observe(value int64) Sample {
	return s.of.sample(value)
}

// Sample is one value of a stream. It is immutable and safe for concurrent use.
// The zero value has no stream and is invalid.
//
// Passing a Sample to log/slog is not implemented yet: it has no LogValue
// method, so what a handler writes for it has no defined form.
type Sample struct {
	of    selection
	value int64
}

// URN identifies the stream of the sample, with its label if it has one. It is
// computed on each call, and is empty for a sample without a stream or with a
// stream whose Go types give no usable name.
func (s Sample) URN() string {
	if s.of.name == nil {
		return ""
	}

	if s.of.label == "" {
		return s.of.name()
	}

	return s.of.name(s.of.label)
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
