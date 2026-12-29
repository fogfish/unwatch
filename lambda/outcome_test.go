//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package lambda_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	unwatchlambda "github.com/fogfish/unwatch/lambda"
)

var errRefused = errors.New("order refused")

type cause struct{ text string }

func returning(out response, err error) handler {
	return func(context.Context, request) (response, error) { return out, err }
}

func panicking(value any) handler {
	return func(context.Context, request) (response, error) { panic(value) }
}

// endings returns a handler for each way a handler can end, and what a caller of
// it sees.
func endings() ([]handler, []outcome) {
	broken := &cause{text: "boom"}
	handlers := []handler{
		returning(response{Echo: "done"}, nil),
		returning(response{Echo: "partial"}, errRefused),
		panicking(broken),
	}
	outcomes := []outcome{
		{out: response{Echo: "done"}},
		{out: response{Echo: "partial"}, err: errRefused},
		{panicked: broken},
	}

	return handlers, outcomes
}

// flushed tells whether the one delivery of a call has ended.
func (f fixture) flushed() bool {
	sends := f.sender.Sends()

	return len(sends) == 1 && !sends[0].ended.IsZero()
}

// ending calls the handler wrapped over a fixture with a sample that is due, and
// tells whether the flush had ended when the call did.
func ending(t *testing.T, interval time.Duration, h handler) (outcome, bool) {
	t.Helper()

	f := pending(t, interval)
	f.sender.Hook(func(context.Context) { time.Sleep(50 * time.Millisecond) })
	seen := observed(unwatchlambda.Wrap(f.recorder, h), context.Background(), request{})

	return seen, f.flushed()
}

// Scenario 2.1 from specs/008-lambda-middleware/spec.md
func TestWrapKeepsResult(t *testing.T) {
	t.Parallel()

	forEachInterval(t, func(t *testing.T, interval time.Duration) {
		handlers, outcomes := endings()

		seen, flushed := ending(t, interval, handlers[0])

		it.Then(t).Should(
			it.Equal(seen, outcomes[0]),
			it.True(flushed),
		)
	})
}

// Scenario 2.2 from specs/008-lambda-middleware/spec.md
func TestWrapKeepsError(t *testing.T) {
	t.Parallel()

	forEachInterval(t, func(t *testing.T, interval time.Duration) {
		handlers, outcomes := endings()

		seen, flushed := ending(t, interval, handlers[1])

		it.Then(t).Should(
			it.True(seen.err == errRefused),
			it.Equal(seen, outcomes[1]),
			it.True(flushed),
		)
	})
}

// Scenario 2.3 from specs/008-lambda-middleware/spec.md
func TestWrapKeepsPanic(t *testing.T) {
	t.Parallel()

	forEachInterval(t, func(t *testing.T, interval time.Duration) {
		handlers, outcomes := endings()

		seen, flushed := ending(t, interval, handlers[2])

		it.Then(t).Should(
			it.True(seen.panicked == outcomes[2].panicked),
			it.True(flushed),
		)
	})
}

// Scenario 2.4 from specs/008-lambda-middleware/spec.md
func TestWrapHidesFailedFlush(t *testing.T) {
	t.Parallel()

	forEachInterval(t, func(t *testing.T, interval time.Duration) {
		f := pending(t, interval)
		f.store.Script(failing)
		handlers, outcomes := endings()

		for i, h := range handlers {
			seen := observed(unwatchlambda.Wrap(f.recorder, h), context.Background(), request{})
			it.Then(t).Should(it.Equal(seen, outcomes[i]))
		}

		it.Then(t).Should(it.Greater(len(f.store.Updates()), 0))
	})
}

// Scenario 2.5 from specs/008-lambda-middleware/spec.md
func TestWrapSendsKeptDataUnchanged(t *testing.T) {
	t.Parallel()

	forEachInterval(t, func(t *testing.T, interval time.Duration) {
		f := pending(t, interval)
		h := unwatchlambda.Wrap(f.recorder, answering)

		f.store.Script(failing)
		first := observed(h, context.Background(), request{})
		f.store.Script(nil)
		second := observed(h, context.Background(), request{})
		updates := f.store.Updates()

		it.Then(t).Must(it.Equal(len(updates), 2))
		it.Then(t).Should(
			it.Equal(first, second),
			it.Equal(updates[1].Key, updates[0].Key),
			it.Equal(updates[1].ID, updates[0].ID),
			it.True(bytes.Equal(updates[1].Segment, updates[0].Segment)),
			it.Equal(f.total(t, acme()), 1.0),
		)
	})
}

func TestWrapNilRecorder(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		handlers, outcomes := endings()

		for i, h := range handlers {
			seen := observed(unwatchlambda.Wrap(nil, h), context.Background(), request{})
			it.Then(t).Should(it.Equal(seen, outcomes[i]))
		}
	})
}

func refusing(t *testing.T, h handler) {
	t.Helper()

	for range 2 {
		seen := observed(h, context.Background(), request{})

		it.Then(t).Should(
			it.Equal(seen.out, response{}),
			it.True(errors.Is(seen.err, unwatch.ErrInvalidConfig)),
			it.True(seen.panicked == nil),
		)
	}
}

func TestWrapNilHandler(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := assembling(t, unwatch.Config{})

		refusing(t, unwatchlambda.Wrap[request, response](f.recorder, nil))
	})
}

func TestWrapForNilHandler(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := assembling(t, unwatch.Config{})

		refusing(t, unwatchlambda.WrapFor[request, response](f.recorder, tenantAndFleet, nil))
	})
}

func TestWrapNilContext(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := assembling(t, unwatch.Config{FlushInterval: unwatch.EveryInvocation})
		reached := false
		h := func(ctx context.Context, in request) (response, error) {
			reached = ctx != nil
			return response{}, nil
		}

		var none context.Context
		seen := observed(unwatchlambda.Wrap(f.recorder, h), none, request{})

		it.Then(t).Should(
			it.Equal(seen, outcome{}),
			it.True(reached),
		)
	})
}
