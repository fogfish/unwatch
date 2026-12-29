//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package main

import (
	"time"

	"github.com/fogfish/unwatch"
)

type (
	// Shop is the namespace of the streams.
	Shop struct{}
	// Orders is the stream that counts orders, paid or not.
	Orders struct{}
	// Revenue is the stream that adds up the money of paid orders.
	Revenue struct{}
	// Failures is the stream that counts orders that were not paid.
	Failures struct{}
	// Latency is the stream of the time that the steps of an order take.
	Latency struct{}
	// Basket is the stream of the number of items in an order.
	Basket struct{}
	// Stock is the stream of the number of items in the warehouse.
	Stock struct{}
	// Customers is the stream of the number of registered customers.
	Customers struct{}
)

// The labels of a stream are the fields of a struct, so a misspelt label does not
// compile. Stored data refers to a label by its position, so add new ones at the
// end only.
type (
	// Reasons are the labels of failures.
	Reasons struct {
		Timeout unwatch.Counter
		Card    unwatch.Counter
	}
	// Steps are the labels of latency.
	Steps struct {
		Cart    unwatch.Histogram
		Payment unwatch.Histogram
	}
	// Goods are the labels of stock.
	Goods struct {
		Mug   unwatch.Gauge
		Shirt unwatch.Gauge
	}
)

// shop declares the streams of the namespace.
var shop unwatch.Domain[Shop]

// The number of each stream, unique in the schema. Stored data refers to a
// stream by it, so add new ones at the end only.
const (
	numOrders = iota + 1
	numRevenue
	numFailures
	numLatency
	numBasket
	numStock
	numCustomers
)

// A counter answers "how many" and "how much". Add gives what has happened just
// now, not the total so far: Add(1) for an event, or Add(4500) for an amount.
var (
	orders   = shop.Counter[Orders](numOrders)
	revenue  = shop.Counter[Revenue](numRevenue).Unit(unwatch.Cent)
	failures = shop.CounterBy[Failures, Reasons](numFailures)
)

// A histogram answers "how are the values spread": the typical one, the slowest
// 1 %, the largest. Observe gives the value of one event. It is not only for
// time: the basket is a histogram of items.
var (
	latency = shop.HistogramBy[Latency, Steps](numLatency, unwatch.Millisecond)
	basket  = shop.Histogram[Basket](numBasket, unwatch.Item)
)

// A gauge answers "what is the level now". Observe gives the present level, as
// often as the application looks at it. Between two looks the last level is
// carried forward for the heartbeat, and after that it is unknown.
var (
	stock     = shop.GaugeBy[Stock, Goods](numStock, unwatch.Item).Heartbeat(time.Hour)
	customers = shop.Gauge[Customers](numCustomers, unwatch.Item).Heartbeat(time.Hour)
)

// schema collects the streams. The writers and the readers use the same one.
func schema() (unwatch.Schema, error) {
	return unwatch.NewSchema(orders, revenue, failures, latency, basket, stock, customers)
}
