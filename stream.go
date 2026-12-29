//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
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
	labels    []string // "" keeps the index of a removed label
	mistake   string   // what is wrong with the struct of the labels
	heartbeat time.Duration
}

// CounterStream is the declaration of a counter in the namespace N, named by
// the type S. It is immutable and safe for concurrent use. Its methods do not
// fail or panic, and NewSchema reports the mistakes of a declaration. The zero
// value is a declaration with the number zero, which NewSchema refuses.
type CounterStream[N, S any] struct{ desc description }

// Unit returns a copy of the declaration that counts in the given unit. An
// empty unit means Item.
func (s CounterStream[N, S]) Unit(unit Unit) CounterStream[N, S] {
	s.desc.unit = unit
	return s
}

func (s CounterStream[N, S]) unlabelled() selection {
	return selection{desc: s.desc, name: nameOf[N, S], kind: TypeCounter}
}

// Add makes a sample that adds the value to the counter. A negative value
// makes an invalid sample.
func (s CounterStream[N, S]) Add(value int64) Sample {
	return s.unlabelled().sample(value)
}

// URN identifies the stream. It is empty when N or S gives no usable name.
func (s CounterStream[N, S]) URN() gold.URN[N, S] {
	return gold.URN[N, S](nameOf[N, S]())
}

// GaugeStream is the declaration of a gauge in the namespace N, named by the
// type S. It is immutable and safe for concurrent use. Its methods do not fail
// or panic, and NewSchema reports the mistakes of a declaration. The zero value
// is a declaration with the number zero, which NewSchema refuses.
type GaugeStream[N, S any] struct{ desc description }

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

// Observe makes a sample of the level of the gauge. Any value is valid.
func (s GaugeStream[N, S]) Observe(value int64) Sample {
	return s.unlabelled().sample(value)
}

// URN identifies the stream. It is empty when N or S gives no usable name.
func (s GaugeStream[N, S]) URN() gold.URN[N, S] {
	return gold.URN[N, S](nameOf[N, S]())
}

// HistogramStream is the declaration of a histogram in the namespace N, named
// by the type S. It is immutable and safe for concurrent use. Its methods do
// not fail or panic, and NewSchema reports the mistakes of a declaration. The
// zero value is a declaration with the number zero, which NewSchema refuses.
type HistogramStream[N, S any] struct{ desc description }

func (s HistogramStream[N, S]) unlabelled() selection {
	return selection{desc: s.desc, name: nameOf[N, S], kind: TypeHistogram}
}

// Observe makes a sample of one observation. A negative value makes an
// invalid sample.
func (s HistogramStream[N, S]) Observe(value int64) Sample {
	return s.unlabelled().sample(value)
}

// URN identifies the stream. It is empty when N or S gives no usable name.
func (s HistogramStream[N, S]) URN() gold.URN[N, S] {
	return gold.URN[N, S](nameOf[N, S]())
}
