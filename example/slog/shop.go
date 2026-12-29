//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package main

import (
	"context"
	"log/slog"

	unwatchslog "github.com/fogfish/unwatch/slog"
)

// order is a request of a customer. The times are given here. A real application
// measures them, with time.Since(started).Milliseconds().
type order struct {
	id            string
	items         int64
	cents         int64
	cartMillis    int64
	paymentMillis int64
	refusal       string
}

// checkout serves one order. The logger knows the tenant already, so nothing here
// names a database.
//
// The first record is not logged, because debug is off, but its sample is
// recorded. One record may hold samples of several streams, of any type.
func checkout(ctx context.Context, log *slog.Logger, o order) {
	log = log.With(slog.String("order", o.id))

	log.DebugContext(ctx, "cart loaded",
		unwatchslog.Metrics(latency.By.Cart.Observe(o.cartMillis)),
	)

	if o.refusal != "" {
		refuse(ctx, log, o)
		return
	}

	log.InfoContext(ctx, "order paid",
		unwatchslog.Metrics(
			orders.Add(1),
			revenue.Add(o.cents),
			basket.Observe(o.items),
			latency.By.Payment.Observe(o.paymentMillis),
		),
	)
}

// refuse records an order that was not paid. The label of the counter is the
// reason that the payment provider returns. A reason that the stream does not
// declare is recorded as "other", so a new one cannot add streams without limit.
// The log keeps the exact text.
func refuse(ctx context.Context, log *slog.Logger, o order) {
	log.ErrorContext(ctx, "payment refused",
		slog.String("reason", o.refusal),
		slog.Int64("ms", o.paymentMillis),
		unwatchslog.Metrics(
			orders.Add(1),
			failures.Match(o.refusal).Add(1),
			latency.By.Payment.Observe(o.paymentMillis),
		),
	)
}

// inventory is what the warehouse counts.
type inventory struct {
	mugs      int64
	shirts    int64
	counted   bool
	customers int64
}

// takeInventory runs every half hour and records levels. When nobody has counted
// the shirts it records nothing for them, and not zero, which would say that
// there are none.
func takeInventory(ctx context.Context, log *slog.Logger, i inventory) {
	log.InfoContext(ctx, "inventory taken",
		unwatchslog.Metrics(
			stock.By.Mug.Observe(i.mugs),
			customers.Observe(i.customers),
		),
	)

	if !i.counted {
		log.WarnContext(ctx, "shirts not counted")
		return
	}

	log.InfoContext(ctx, "shirts counted", unwatchslog.Metrics(stock.By.Shirt.Observe(i.shirts)))
}
