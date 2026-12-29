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
	"fmt"
	"math"
	"time"

	"github.com/fogfish/unwatch"
	unwatchlambda "github.com/fogfish/unwatch/lambda"
)

var exampleTime = time.Date(2026, 12, 29, 9, 0, 30, 0, time.UTC)

// exampleAssembled returns a fixture whose clock shows the time of now.
func exampleAssembled(interval time.Duration, now *time.Time) (fixture, error) {
	return assembled(unwatch.Config{FlushInterval: interval, Clock: func() time.Time { return *now }})
}

func (f fixture) sums(databases ...unwatch.Database) ([]float64, error) {
	totals, failed := []float64{}, []error{}
	for _, db := range databases {
		total, err := f.sum(db)
		totals, failed = append(totals, total), append(failed, err)
	}

	return totals, errors.Join(failed...)
}

// With EveryInvocation the samples of each call are stored before it returns.
func ExampleWrap() {
	now := exampleTime
	f, err := exampleAssembled(unwatch.EveryInvocation, &now)
	if err != nil {
		fmt.Println(err)
		return
	}

	handle := unwatchlambda.Wrap(f.recorder, f.counting)
	ctx := unwatch.WithDatabase(context.Background(), acme())
	for range 2 {
		if _, err := handle(ctx, request{Tenant: "acme"}); err != nil {
			fmt.Println(err)
		}
	}

	fmt.Println(f.sum(acme()))
	// Output: 2 <nil>
}

// The error of the handler is returned unchanged, also when the flush fails.
func ExampleWrap_outcome() {
	now := exampleTime
	f, err := exampleAssembled(unwatch.EveryInvocation, &now)
	if err != nil {
		fmt.Println(err)
		return
	}
	f.store.Script(failing)

	handle := unwatchlambda.Wrap(f.recorder, func(ctx context.Context, in request) (response, error) {
		f.recorder.Record(ctx, requests.Add(1))
		return response{Echo: in.Tenant}, errors.New("order refused")
	})
	ctx := unwatch.WithDatabase(context.Background(), acme())
	out, err := handle(ctx, request{Tenant: "acme"})

	fmt.Println(out.Echo, err, len(f.store.Updates()))
	// Output: acme order refused 1
}

// The handler sees the deadline of the invocation, not a shortened one.
func ExampleWrap_deadline() {
	now := exampleTime
	f, err := exampleAssembled(unwatch.EveryInvocation, &now)
	if err != nil {
		fmt.Println(err)
		return
	}

	deadline := time.Now().Add(time.Minute)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	handle := unwatchlambda.Wrap(f.recorder, func(ctx context.Context, in request) (response, error) {
		seen, bounded := ctx.Deadline()
		fmt.Println(bounded, seen.Equal(deadline))
		return response{}, nil
	})
	if _, err := handle(ctx, request{}); err != nil {
		fmt.Println(err)
	}
	// Output: true true
}

// A rule names the databases of an event, here the tenant and the fleet.
func ExampleWrapFor() {
	now := exampleTime
	f, err := exampleAssembled(unwatch.EveryInvocation, &now)
	if err != nil {
		fmt.Println(err)
		return
	}

	handle := unwatchlambda.WrapFor(f.recorder, tenantAndFleet, f.counting)
	for _, tenant := range []string{"acme", "globex", "globex"} {
		if _, err := handle(context.Background(), request{Tenant: tenant}); err != nil {
			fmt.Println(err)
		}
	}

	fmt.Println(f.sums(acme(), globex(), fleet()))
	// Output: [1 2 3] <nil>
}

// report prints the rate of requests of a minute, and whether the p99 of the
// latency is within 5 % of the exact one.
func (f fixture) report(name string, db unwatch.Database, start time.Time, p99 float64) {
	rate, errRate := f.fetch(db, unwatch.Query{Stream: requests, Func: unwatch.Rate}, start)
	tail, errTail := f.fetch(db, unwatch.Query{Stream: latency, Func: unwatch.P99}, start)
	if err := errors.Join(errRate, errTail); err != nil || len(rate) != 1 || len(tail) != 1 {
		fmt.Println(name, "has no series", err)
		return
	}

	fmt.Println(name, rate[0].Value, math.Abs(tail[0].Value-p99) <= 0.05*p99)
}

// The history of a function is read back, percentiles included.
func ExampleWrapFor_history() {
	now := exampleTime
	f, err := exampleAssembled(unwatch.EveryInvocation, &now)
	if err != nil {
		fmt.Println(err)
		return
	}

	handle := unwatchlambda.WrapFor(f.recorder, tenantAndFleet, f.measuring)
	for _, in := range traffic() {
		if _, err := handle(context.Background(), in); err != nil {
			fmt.Println(err)
		}
	}
	start := now.Truncate(time.Minute)
	now = now.Add(2 * time.Minute)

	f.report("acme", acme(), start, 60)
	f.report("globex", globex(), start, 319)
	f.report("fleet", fleet(), start, 319)
	// Output:
	// acme 1 true
	// globex 2 true
	// fleet 3 true
}

// The shutdown callback stores what no invocation has flushed.
func ExampleOnShutdown() {
	now := exampleTime
	f, err := exampleAssembled(time.Minute, &now)
	if err != nil {
		fmt.Println(err)
		return
	}

	handle := unwatchlambda.Wrap(f.recorder, f.counting)
	ctx := unwatch.WithDatabase(context.Background(), acme())
	if _, err := handle(ctx, request{Tenant: "acme"}); err != nil {
		fmt.Println(err)
	}
	fmt.Println(f.sum(acme()))

	unwatchlambda.OnShutdown(f.recorder)()
	fmt.Println(f.sum(acme()))
	// Output:
	// 0 <nil>
	// 1 <nil>
}

// Start is the whole main of a function: Wrap, plus the shutdown flush. It does
// not return, so this example is compiled and not run.
func ExampleStart() {
	f, err := assembled(unwatch.Config{})
	if err != nil {
		fmt.Println(err)
		return
	}

	unwatchlambda.Start(f.recorder, f.counting)
}
