//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"slices"
	"time"

	"github.com/fogfish/gold"
)

// StreamType is the kind of a stream, which decides what its values mean.
type StreamType string

const (
	// TypeCounter is the type of a stream that adds up its values.
	TypeCounter StreamType = "counter"
	// TypeGauge is the type of a stream that observes a level.
	TypeGauge StreamType = "gauge"
	// TypeHistogram is the type of a stream that observes a distribution.
	TypeHistogram StreamType = "histogram"
)

type description struct {
	number    int
	unit      Unit
	labels    []string
	heartbeat time.Duration
}

func (d description) withLabels(values []string) description {
	d.labels = slices.Concat(d.labels, values)
	return d
}

func streamURN[N, S any](declared, values []string) gold.URN[N, S] {
	var label []string
	if len(values) > 0 {
		label = []string{resolve(declared, values...)}
	}

	return gold.URN[N, S](nameOf[N, S](label...))
}

// CounterStream is the declaration of a counter in the namespace N, named by
// the type S. It is immutable and safe for concurrent use. Its methods do not
// fail or panic, and NewSchema reports the mistakes of a declaration. The zero
// value is a declaration with the number zero, which NewSchema refuses.
type CounterStream[N, S any] struct{ desc description }

// Counter declares a counter that has the given number and counts items.
//
// The number stands for the URN of the stream in stored data. It is positive
// and unique within a schema, which NewSchema checks. Declare the numbers of a
// schema as one constant block with iota:
//
//	const (
//		numRequests = iota + 1
//		numErrors
//	)
//
// Add a new constant only at the end of the block, so that no number changes or
// is used again. NewSchema cannot detect either.
//
// A stream stays declared, with its type, until the last segment that holds it
// has expired, also when nothing records it any more, because Schema.Decode
// refuses a whole segment with a number that the schema does not have. Only
// then remove the stream from the schema and replace its constant by _.
func Counter[N, S any](number int) CounterStream[N, S] {
	return CounterStream[N, S]{desc: description{number: number}}
}

// Unit returns a copy of the declaration that counts in the given unit. An
// empty unit means Item.
func (s CounterStream[N, S]) Unit(unit Unit) CounterStream[N, S] {
	s.desc.unit = unit
	return s
}

// Labels returns a copy of the declaration with the values appended to its
// labels. It copies the values and leaves the original unchanged.
func (s CounterStream[N, S]) Labels(values ...string) CounterStream[N, S] {
	s.desc = s.desc.withLabels(values)
	return s
}

func (s CounterStream[N, S]) unlabelled() selection {
	return selection{desc: s.desc, name: nameOf[N, S], kind: TypeCounter}
}

// With selects the stream of one label. A label that is not declared selects
// the stream of the label "other".
func (s CounterStream[N, S]) With(label string) CounterSelection {
	return CounterSelection{of: s.unlabelled().with(label)}
}

// Add makes a sample that adds the value to the counter, without a label. A
// negative value makes an invalid sample.
func (s CounterStream[N, S]) Add(value int64) Sample {
	return s.unlabelled().sample(value)
}

// URN identifies the stream. Without an argument it is the URN of the stream
// itself. With one label it is the URN of that label, or of "other" when the
// label is not declared; more than one argument gives "other" too. It is empty
// when N or S gives no usable name. The arguments are not retained.
func (s CounterStream[N, S]) URN(label ...string) gold.URN[N, S] {
	return streamURN[N, S](s.desc.labels, label)
}

// GaugeStream is the declaration of a gauge in the namespace N, named by the
// type S. It is immutable and safe for concurrent use. Its methods do not fail
// or panic, and NewSchema reports the mistakes of a declaration. The zero value
// is a declaration with the number zero, which NewSchema refuses.
type GaugeStream[N, S any] struct{ desc description }

// Gauge declares a gauge that has the given number and unit. An empty unit
// means Item. The number is positive and unique within a schema, as Counter
// describes.
func Gauge[N, S any](number int, unit Unit) GaugeStream[N, S] {
	return GaugeStream[N, S]{desc: description{number: number, unit: unit}}
}

// Labels returns a copy of the declaration with the values appended to its
// labels. It copies the values and leaves the original unchanged.
func (s GaugeStream[N, S]) Labels(values ...string) GaugeStream[N, S] {
	s.desc = s.desc.withLabels(values)
	return s
}

// Heartbeat returns a copy of the declaration with the given heartbeat, the
// time for which a gauge carries its last value forward. Zero, the default,
// carries nothing forward. NewSchema refuses a negative duration.
//
// A long heartbeat makes reads dearer: Reader.Fetch of the gauge reads the store
// that far before the range, and Reader.FetchAll as far as the longest heartbeat
// of the schema. A range of 1 hour with a heartbeat of 24 h reads about 25 pages
// of 1 hour.
func (s GaugeStream[N, S]) Heartbeat(d time.Duration) GaugeStream[N, S] {
	s.desc.heartbeat = d
	return s
}

func (s GaugeStream[N, S]) unlabelled() selection {
	return selection{desc: s.desc, name: nameOf[N, S], kind: TypeGauge}
}

// With selects the stream of one label. A label that is not declared selects
// the stream of the label "other".
func (s GaugeStream[N, S]) With(label string) GaugeSelection {
	return GaugeSelection{of: s.unlabelled().with(label)}
}

// Observe makes a sample of the level of the gauge, without a label. Any value
// is valid.
func (s GaugeStream[N, S]) Observe(value int64) Sample {
	return s.unlabelled().sample(value)
}

// URN identifies the stream. Without an argument it is the URN of the stream
// itself. With one label it is the URN of that label, or of "other" when the
// label is not declared; more than one argument gives "other" too. It is empty
// when N or S gives no usable name. The arguments are not retained.
func (s GaugeStream[N, S]) URN(label ...string) gold.URN[N, S] {
	return streamURN[N, S](s.desc.labels, label)
}

// HistogramStream is the declaration of a histogram in the namespace N, named
// by the type S. It is immutable and safe for concurrent use. Its methods do
// not fail or panic, and NewSchema reports the mistakes of a declaration. The
// zero value is a declaration with the number zero, which NewSchema refuses.
type HistogramStream[N, S any] struct{ desc description }

// Histogram declares a histogram that has the given number and unit. An empty
// unit means Item. The number is positive and unique within a schema, as
// Counter describes.
func Histogram[N, S any](number int, unit Unit) HistogramStream[N, S] {
	return HistogramStream[N, S]{desc: description{number: number, unit: unit}}
}

// Labels returns a copy of the declaration with the values appended to its
// labels. It copies the values and leaves the original unchanged.
func (s HistogramStream[N, S]) Labels(values ...string) HistogramStream[N, S] {
	s.desc = s.desc.withLabels(values)
	return s
}

func (s HistogramStream[N, S]) unlabelled() selection {
	return selection{desc: s.desc, name: nameOf[N, S], kind: TypeHistogram}
}

// With selects the stream of one label. A label that is not declared selects
// the stream of the label "other".
func (s HistogramStream[N, S]) With(label string) HistogramSelection {
	return HistogramSelection{of: s.unlabelled().with(label)}
}

// Observe makes a sample of one observation, without a label. A negative value
// makes an invalid sample.
func (s HistogramStream[N, S]) Observe(value int64) Sample {
	return s.unlabelled().sample(value)
}

// URN identifies the stream. Without an argument it is the URN of the stream
// itself. With one label it is the URN of that label, or of "other" when the
// label is not declared; more than one argument gives "other" too. It is empty
// when N or S gives no usable name. The arguments are not retained.
func (s HistogramStream[N, S]) URN(label ...string) gold.URN[N, S] {
	return streamURN[N, S](s.desc.labels, label)
}
