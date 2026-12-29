//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package lambda_test

import (
	"context"
	"errors"
	"math"
	"testing"
	"testing/synctest"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	unwatchlambda "github.com/fogfish/unwatch/lambda"
)

func (f fixture) measuring(ctx context.Context, in request) (response, error) {
	f.recorder.Record(ctx, requests.Add(1), latency.Observe(int64(in.Latency)))

	return response{Echo: in.Tenant}, nil
}

// served gives the traffic of one minute to the wrapped handler of each
// fixture, and returns the start of that minute once it has passed.
func served(t *testing.T, fixtures ...fixture) time.Time {
	t.Helper()

	start := time.Now()
	handlers := []handler{}
	for _, f := range fixtures {
		handlers = append(handlers, unwatchlambda.WrapFor(f.recorder, tenantAndFleet, f.measuring))
	}
	failed := []error{}
	for _, in := range traffic() {
		for _, h := range handlers {
			_, err := h(context.Background(), in)
			failed = append(failed, err)
		}
		time.Sleep(300 * time.Millisecond)
	}
	time.Sleep(time.Until(start.Add(2 * time.Minute)))
	it.Then(t).Must(it.Nil(errors.Join(failed...)))

	return start
}

func (f fixture) fetch(db unwatch.Database, query unwatch.Query, start time.Time) ([]unwatch.Point, error) {
	query.From, query.To = start, start.Add(time.Minute)

	return f.reader.Fetch(context.Background(), db, query)
}

// minute returns the rate of requests and the p99 of latency of the database
// for the minute that starts at start.
func (f fixture) minute(t *testing.T, db unwatch.Database, start time.Time) []unwatch.Point {
	t.Helper()

	rate, errRate := f.fetch(db, unwatch.Query{Stream: requests, Func: unwatch.Rate}, start)
	p99, errP99 := f.fetch(db, unwatch.Query{Stream: latency, Func: unwatch.P99}, start)

	it.Then(t).Must(
		it.Nil(errRate),
		it.Nil(errP99),
		it.Equal(len(rate), 1),
		it.Equal(len(p99), 1),
	)

	return []unwatch.Point{rate[0], p99[0]}
}

func (f fixture) reads(t *testing.T, db unwatch.Database, start time.Time, rate, p99 float64) {
	t.Helper()

	points := f.minute(t, db, start)

	it.Then(t).Should(
		it.True(points[0].Known),
		it.Equal(points[0].Value, rate),
		it.True(points[1].Known),
		it.LessOrEqual(math.Abs(points[1].Value-p99), 0.05*p99),
	)
}

// Scenario 5.1 from specs/008-lambda-middleware/spec.md
func TestWrapForHistoryIsReadBack(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := assembling(t, everyInvocation)

		start := served(t, f)

		f.reads(t, acme(), start, 1, 60)
		f.reads(t, globex(), start, 2, 319)
		f.reads(t, fleet(), start, 3, 319)
	})
}

// Scenario 5.2 from specs/008-lambda-middleware/spec.md
func TestWrapForHistoryDoesNotDependOnFlushInterval(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		every := assembling(t, everyInvocation)
		later := assembling(t, unwatch.Config{})

		start := served(t, every, later)
		unwatchlambda.OnShutdown(later.recorder)()

		for _, db := range []unwatch.Database{acme(), globex(), fleet()} {
			want := every.minute(t, db, start)
			it.Then(t).Should(it.Seq(later.minute(t, db, start)).Equal(want...))
		}
	})
}
