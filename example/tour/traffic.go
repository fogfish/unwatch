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

	"github.com/fogfish/unwatch"
)

// The history that the program plays, in UTC: three hours, in which nobody uses
// acme for half an hour and acme has an incident of ten minutes.
var (
	opening       = time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	quietStart    = opening.Add(60 * time.Minute)
	quietEnd      = opening.Add(90 * time.Minute)
	incidentStart = opening.Add(120 * time.Minute)
	incidentEnd   = opening.Add(130 * time.Minute)
	closing       = opening.Add(180 * time.Minute)
)

// clock is a simulated time. Config.Clock must be safe for concurrent use,
// because a flush reads it beside the requests.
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

func within(at, start, end time.Time) bool {
	return !at.Before(start) && at.Before(end)
}

// playTraffic serves a request every ten seconds: five of each minute are of
// acme and one is of globex. The Flush at the end is the one of a shutdown.
func (t *tour) playTraffic(ctx context.Context) error {
	served := 0
	for at := t.clock.Now(); at.Before(closing); at = t.clock.Now() {
		switch {
		case at.Second() == 50:
			t.serve(unwatch.WithDatabase(ctx, globex, fleet), served, false)
			served++
		case !within(at, quietStart, quietEnd):
			t.serve(unwatch.WithDatabase(ctx, acme, fleet), served, within(at, incidentStart, incidentEnd))
			served++
		}
		t.clock.advance(10 * time.Second)
	}

	if err := t.rec.Flush(ctx); err != nil {
		return err
	}
	fmt.Fprintf(t.out, "\n2. The Recorder took %d requests from %s to %s\n",
		served, opening.Format("15:04"), closing.Format("15:04"))

	return nil
}

// serve handles one request as a function without the middleware does. A flush
// that is due runs beside the request, and wait joins it before the return.
// Record itself does no I/O. The databases come from the context.
func (t *tour) serve(ctx context.Context, number int, incident bool) {
	wait := t.rec.FlushIfDue(ctx)
	defer wait()

	t.rec.Record(ctx, samplesOf(number, incident)...)
	if at := t.clock.Now(); at.Minute() == 0 && at.Second() == 0 {
		t.rec.Record(ctx, storage.Observe(int64(at.Hour())*1000))
	}
}

// samplesOf returns what a request observes. Every fourth request is a mutation,
// and during an incident requests are ten times slower and those with an odd
// number fail.
func samplesOf(number int, incident bool) []unwatch.Sample {
	operation, millis := latency.By.Query, int64(10+number%7)
	if number%4 == 0 {
		operation, millis = latency.By.Mutate, int64(40+number%11)
	}

	failed := int64(0)
	if incident {
		millis *= 10
		failed = int64(number % 2)
	}

	return []unwatch.Sample{
		requests.Add(1),
		failures.Add(failed),
		operation.Observe(millis),
	}
}
