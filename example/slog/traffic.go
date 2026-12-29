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
	"fmt"
	"sync/atomic"
	"time"
)

// The history that the program plays, in UTC: three hours, in which the payment
// provider has an incident of ten minutes and nobody counts the shirts after
// 09:00.
var (
	opening       = time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	incidentStart = opening.Add(120 * time.Minute)
	incidentEnd   = opening.Add(130 * time.Minute)
	closing       = opening.Add(180 * time.Minute)
)

// clock is a simulated time, safe for concurrent use as Config.Clock asks.
type clock struct{ seconds atomic.Int64 }

func newClock(at time.Time) *clock {
	c := &clock{}
	c.seconds.Store(at.Unix())

	return c
}

// Now returns the simulated time.
func (c *clock) Now() time.Time {
	return time.Unix(c.seconds.Load(), 0).UTC()
}

func (c *clock) advance(d time.Duration) {
	c.seconds.Add(int64(d / time.Second))
}

// play serves two orders a minute and takes the inventory every half hour. Every
// third order is of globex and the others are of acme.
func play(ctx context.Context, lib *library, clock *clock) {
	for number := 0; clock.Now().Before(closing); number++ {
		at := clock.Now()
		if number%60 == 0 {
			lib.serve(ctx, func(ctx context.Context) {
				takeInventory(ctx, lib.warehouse(), inventoryAt(number/60))
			})
		}

		name := "acme"
		if number%3 == 2 {
			name = "globex"
		}
		lib.serve(ctx, func(ctx context.Context) {
			checkout(ctx, lib.tenant(name), orderOf(number, at))
		})
		clock.advance(30 * time.Second)
	}
}

// orderOf makes up an order. In the incident payments are twenty times slower
// and every fourth one times out.
func orderOf(number int, at time.Time) order {
	n := int64(number)
	made := order{
		id:            fmt.Sprintf("N%03d", number),
		items:         1 + n%4,
		cents:         (1 + n%4) * 1500,
		cartMillis:    5 + n%6,
		paymentMillis: 80 + n%30,
	}

	incident := !at.Before(incidentStart) && at.Before(incidentEnd)
	if incident {
		made.paymentMillis *= 20
	}

	switch {
	case incident && number%4 == 0:
		made.refusal = "timeout"
	case number%100 == 50:
		made.refusal = "card"
	case number == 111:
		made.refusal = "fraud-check"
	}

	return made
}

// inventoryAt makes up the levels at a half hour. The mugs are sold and, at
// 11:00, delivered. The customers only grow.
func inventoryAt(half int) inventory {
	mugs := int64(400 - 90*half)
	if half >= 4 {
		mugs += 500
	}

	return inventory{
		mugs:      mugs,
		shirts:    250,
		counted:   half == 0,
		customers: int64(1000 + 25*half + 5*half*half),
	}
}
