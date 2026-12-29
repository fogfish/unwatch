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
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	unwatchlambda "github.com/fogfish/unwatch/lambda"
)

var everyInvocation = unwatch.Config{FlushInterval: unwatch.EveryInvocation}

// delivered returns the names of the databases that the sender saw, sorted.
func (f fixture) delivered() []string {
	names := []string{}
	for _, send := range f.sender.Sends() {
		for _, db := range send.databases {
			names = append(names, db.String())
		}
	}
	slices.Sort(names)

	return slices.Compact(names)
}

// serve calls the handler once for each tenant, in turn.
func serve(t *testing.T, h handler, tenants ...string) {
	t.Helper()

	for _, tenant := range tenants {
		seen := observed(h, context.Background(), request{Tenant: tenant})
		it.Then(t).Should(it.Equal(seen, outcome{out: response{Echo: tenant}}))
	}
}

// Scenario 4.1 from specs/008-lambda-middleware/spec.md
func TestWrapForBindsDatabasesOfEvent(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := assembling(t, everyInvocation)
		h := unwatchlambda.WrapFor(f.recorder, tenantAndFleet, f.counting)
		names := []string{acme().String(), globex().String(), fleet().String()}
		slices.Sort(names)

		serve(t, h, "acme", "globex", "globex")

		it.Then(t).Should(
			it.Equal(f.total(t, acme()), 1.0),
			it.Equal(f.total(t, globex()), 2.0),
			it.Equal(f.total(t, fleet()), 3.0),
			it.Seq(f.delivered()).Equal(names...),
		)
	})
}

// Scenario 4.2 from specs/008-lambda-middleware/spec.md
func TestWrapForLeavesRequestUnbound(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := assembling(t, everyInvocation)
		h := unwatchlambda.WrapFor(f.recorder, tenantAndFleet, f.counting)

		serve(t, h, "")

		it.Then(t).Should(
			it.Equal(len(f.sender.Sends()), 0),
			it.Equal(f.recorder.Drops().Unbound, 1),
		)
	})
}

// Scenario 4.3 from specs/008-lambda-middleware/spec.md
func TestWrapForLeavesDefaultDatabase(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		config := everyInvocation
		config.DefaultDatabase = globex()
		f := assembling(t, config)
		h := unwatchlambda.WrapFor(f.recorder, tenantAndFleet, f.counting)

		serve(t, h, "")

		it.Then(t).Should(
			it.Equal(f.total(t, globex()), 1.0),
			it.Seq(f.delivered()).Equal(globex().String()),
		)
	})
}

// Scenario 4.4 from specs/008-lambda-middleware/spec.md
func TestWrapForBindingOfHandlerWins(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := assembling(t, everyInvocation)
		rebinding := func(ctx context.Context, in request) (response, error) {
			return f.counting(unwatch.WithDatabase(ctx, globex()), in)
		}

		serve(t, unwatchlambda.WrapFor(f.recorder, tenantAndFleet, rebinding), "acme")

		it.Then(t).Should(
			it.Equal(f.total(t, globex()), 1.0),
			it.Seq(f.delivered()).Equal(globex().String()),
		)
	})
}

func TestWrapForNilRule(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := assembling(t, everyInvocation)
		h := unwatchlambda.WrapFor(f.recorder, nil, f.counting)

		seen := observed(h, bound(acme()), request{Tenant: "acme"})

		it.Then(t).Should(
			it.Equal(seen, outcome{out: response{Echo: "acme"}}),
			it.Equal(f.recorder.Drops().Unbound, 1),
			it.Equal(f.total(t, acme()), 0.0),
		)
	})
}

func TestWrapForPanickingRule(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := pending(t, time.Minute)
		f.sender.Hook(func(context.Context) { time.Sleep(200 * time.Millisecond) })
		broken := &cause{text: "rule"}
		rule := func(context.Context, request) []unwatch.Database { panic(broken) }

		seen := observed(unwatchlambda.WrapFor(f.recorder, rule, answering), context.Background(), request{})

		it.Then(t).Should(
			it.True(seen.panicked == any(broken)),
			it.True(f.flushed()),
		)
	})
}

func TestWrapForRuleSeesEventAndContext(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := assembling(t, everyInvocation)
		var event request
		var value any
		rule := func(ctx context.Context, in request) []unwatch.Database {
			event, value = in, ctx.Value(trace{})
			return tenantAndFleet(ctx, in)
		}
		ctx := context.WithValue(context.Background(), trace{}, "id-1")

		observed(unwatchlambda.WrapFor(f.recorder, rule, f.counting), ctx, request{Tenant: "acme", Latency: 7})

		it.Then(t).Should(
			it.Equal(event, request{Tenant: "acme", Latency: 7}),
			it.True(value == any("id-1")),
		)
	})
}

// alternating calls the handler n times at once, for two tenants in turn.
func alternating(n int, h handler) error {
	tenants := []string{"acme", "globex"}
	failed := make([]error, n)
	var group sync.WaitGroup
	for i := range n {
		group.Go(func() {
			_, failed[i] = h(context.Background(), request{Tenant: tenants[i%2]})
		})
	}
	group.Wait()

	return errors.Join(failed...)
}

func TestWrapForConcurrentCallsDoNotMix(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := assembling(t, everyInvocation)

		err := alternating(20, unwatchlambda.WrapFor(f.recorder, tenantAndFleet, f.counting))

		it.Then(t).Should(
			it.Nil(err),
			it.Equal(f.total(t, acme()), 10.0),
			it.Equal(f.total(t, globex()), 10.0),
			it.Equal(f.total(t, fleet()), 20.0),
		)
	})
}
