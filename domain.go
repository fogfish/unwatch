//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

// Domain is the namespace of the streams of an application, named by the type N.
// It declares the streams, so that the namespace is written once:
//
//	var shop unwatch.Domain[Shop]
//
//	var (
//		orders = shop.Counter[Orders](numOrders)
//		stock  = shop.GaugeBy[Stock, Goods](numStock, unwatch.Item)
//	)
//
// The type S of a stream names it, and the methods with By in their name take a
// struct type L whose fields are the labels of the stream. A Domain holds
// nothing: its zero value is ready to use, and it is safe for concurrent use.
//
// The number of a stream stands for its URN in stored data. It is positive and
// unique within a schema, which NewSchema checks. Declare the numbers of a
// schema as one constant block with iota:
//
//	const (
//		numOrders = iota + 1
//		numStock
//	)
//
// Add a new constant only at the end of the block, so that no number changes or
// is used again. NewSchema cannot detect either.
//
// A stream stays declared, with its type, until the last segment that holds it
// has expired, also when nothing records it any more, because Schema.Decode
// refuses a whole segment with a number that the schema does not have. Only
// then remove the stream from the schema and replace its constant by _.
type Domain[N any] struct{}

// Counter declares a counter that has the given number and counts items.
func (Domain[N]) Counter[S any](number int) CounterStream[N, S] {
	return CounterStream[N, S]{desc: description{number: number}}
}

// CounterBy declares a counter as Counter does, with the fields of the struct L
// as its labels. LabelledCounter describes L.
func (Domain[N]) CounterBy[S, L any](number int) LabelledCounter[N, S, L] {
	return labelledCounter[N, S, L](description{number: number})
}

// Gauge declares a gauge that has the given number and unit. An empty unit
// means Item.
func (Domain[N]) Gauge[S any](number int, unit Unit) GaugeStream[N, S] {
	return GaugeStream[N, S]{desc: description{number: number, unit: unit}}
}

// GaugeBy declares a gauge as Gauge does, with the fields of the struct L as
// its labels. LabelledGauge describes L.
func (Domain[N]) GaugeBy[S, L any](number int, unit Unit) LabelledGauge[N, S, L] {
	return labelledGauge[N, S, L](description{number: number, unit: unit})
}

// Histogram declares a histogram that has the given number and unit. An empty
// unit means Item.
func (Domain[N]) Histogram[S any](number int, unit Unit) HistogramStream[N, S] {
	return HistogramStream[N, S]{desc: description{number: number, unit: unit}}
}

// HistogramBy declares a histogram as Histogram does, with the fields of the
// struct L as its labels. LabelledHistogram describes L.
func (Domain[N]) HistogramBy[S, L any](number int, unit Unit) LabelledHistogram[N, S, L] {
	return labelledHistogram[N, S, L](description{number: number, unit: unit})
}
