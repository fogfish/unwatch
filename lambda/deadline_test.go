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
	"testing"
	"testing/synctest"
	"time"

	"github.com/fogfish/it/v2"
	unwatchlambda "github.com/fogfish/unwatch/lambda"
)

var answered = outcome{out: response{Echo: "answered"}}

// sleeping answers after it has slept for a while.
func sleeping(d time.Duration) handler {
	return func(ctx context.Context, in request) (response, error) {
		time.Sleep(d)
		return answering(ctx, in)
	}
}

// within calls the handler with an invocation that has the given time left.
func within(left time.Duration, h handler) outcome {
	ctx, cancel := context.WithTimeout(bound(acme()), left)
	defer cancel()

	return observed(h, ctx, request{})
}

// Scenario 3.1 from specs/008-lambda-middleware/spec.md
func TestWrapFlushEndsBeforeDeadline(t *testing.T) {
	t.Parallel()

	forEachInterval(t, func(t *testing.T, interval time.Duration) {
		f := pending(t, interval)
		h := unwatchlambda.Wrap(f.recorder, sleeping(100*time.Millisecond))
		began := time.Now()

		seen := within(500*time.Millisecond, h)
		sends := f.sender.Sends()

		it.Then(t).Must(it.Equal(len(sends), 1))
		it.Then(t).Should(
			it.Equal(seen, answered),
			it.True(sends[0].bounded),
			it.Equal(sends[0].deadline.Sub(began), 400*time.Millisecond),
		)
	})
}

// whole tells that a flush had the flush timeout of one second and no more.
// The invocation has the given time left, and no deadline when that is zero.
func whole(t *testing.T, interval, left time.Duration) {
	t.Helper()

	f := pending(t, interval)
	ctx, cancel := context.Background(), context.CancelFunc(func() {})
	if left > 0 {
		ctx, cancel = context.WithTimeout(context.Background(), left)
	}
	defer cancel()

	seen := observed(unwatchlambda.Wrap(f.recorder, answering), ctx, request{})
	sends := f.sender.Sends()

	it.Then(t).Must(it.Equal(len(sends), 1))
	it.Then(t).Should(
		it.Equal(seen, answered),
		it.True(sends[0].bounded),
		it.Equal(sends[0].deadline.Sub(sends[0].began), time.Second),
	)
}

// Scenario 3.2 from specs/008-lambda-middleware/spec.md
func TestWrapFlushHasWholeTimeout(t *testing.T) {
	t.Parallel()

	forEachInterval(t, func(t *testing.T, interval time.Duration) {
		whole(t, interval, 10*time.Second)
		whole(t, interval, 1100*time.Millisecond)
		whole(t, interval, 0)
	})
}

// idle calls the handler with less time left than a flush needs, and tells that
// the outcome is that of the handler and that the call takes no time.
func idle(t *testing.T, h handler, left time.Duration) {
	t.Helper()

	began := time.Now()
	seen := within(left, h)

	it.Then(t).Should(
		it.Equal(seen, answered),
		it.Equal(time.Since(began), 0),
	)
}

// Scenario 3.3 from specs/008-lambda-middleware/spec.md
func TestWrapSendsNothingWithoutTimeLeft(t *testing.T) {
	t.Parallel()

	forEachInterval(t, func(t *testing.T, interval time.Duration) {
		f := pending(t, interval)
		h := unwatchlambda.Wrap(f.recorder, answering)

		idle(t, h, 100*time.Millisecond)
		idle(t, h, 50*time.Millisecond)
		idle(t, h, -time.Second)
		sends := len(f.sender.Sends())
		later := observed(h, context.Background(), request{})

		it.Then(t).Should(
			it.Equal(sends, 0),
			it.Equal(later, answered),
			it.Equal(f.total(t, acme()), 1.0),
		)
		it.Then(t).Should(it.Equal(sent(t, interval, 500*time.Millisecond), 1))
	})
}

// sent is how many deliveries a call with the given time left makes.
func sent(t *testing.T, interval, left time.Duration) int {
	t.Helper()

	f := pending(t, interval)
	within(left, unwatchlambda.Wrap(f.recorder, answering))

	return len(f.sender.Sends())
}

// Scenario 3.4 from specs/008-lambda-middleware/spec.md
func TestWrapReturnsBeforeDeadlineOverHangingStore(t *testing.T) {
	t.Parallel()

	forEachInterval(t, func(t *testing.T, interval time.Duration) {
		f := pending(t, interval)
		h := unwatchlambda.Wrap(f.recorder, answering)
		f.store.Script(hanging)
		began := time.Now()

		first := within(500*time.Millisecond, h)
		took := time.Since(began)
		f.store.Script(nil)
		second := observed(h, context.Background(), request{})

		it.Then(t).Should(
			it.Equal(first, answered),
			it.Equal(took, 400*time.Millisecond),
			it.Equal(second, answered),
			it.Equal(f.total(t, acme()), 1.0),
		)
	})
}

type trace struct{}

type probe struct {
	deadline time.Time
	bounded  bool
	value    any
}

// probing notes the context that the handler sees.
func probing(seen *[]probe) handler {
	return func(ctx context.Context, _ request) (response, error) {
		deadline, bounded := ctx.Deadline()
		*seen = append(*seen, probe{deadline: deadline, bounded: bounded, value: ctx.Value(trace{})})
		return response{}, nil
	}
}

// Scenario 3.5 from specs/008-lambda-middleware/spec.md
func TestWrapHandlerKeepsContextOfInvocation(t *testing.T) {
	t.Parallel()

	forEachInterval(t, func(t *testing.T, interval time.Duration) {
		f := pending(t, interval)
		seen := []probe{}
		h := unwatchlambda.Wrap(f.recorder, probing(&seen))
		traced := context.WithValue(context.Background(), trace{}, "id-1")
		ctx, cancel := context.WithTimeout(traced, 500*time.Millisecond)
		defer cancel()
		deadline, _ := ctx.Deadline()

		observed(h, ctx, request{})
		observed(h, context.Background(), request{})

		it.Then(t).Must(it.Equal(len(seen), 2))
		it.Then(t).Should(
			it.Equal(seen[0], probe{deadline: deadline, bounded: true, value: "id-1"}),
			it.Equal(seen[1], probe{}),
		)
	})
}

func TestWrapFlushHasEndedWhenHandlerOutlivesDeadline(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := pending(t, time.Minute)
		f.store.Script(hanging)
		began := time.Now()

		seen := within(500*time.Millisecond, unwatchlambda.Wrap(f.recorder, sleeping(time.Second)))
		sends := f.sender.Sends()

		it.Then(t).Must(it.Equal(len(sends), 1))
		it.Then(t).Should(
			it.Equal(seen, answered),
			it.Equal(sends[0].ended.Sub(began), 400*time.Millisecond),
		)
	})
}

func TestWrapSendsNothingWithCanceledContext(t *testing.T) {
	t.Parallel()

	forEachInterval(t, func(t *testing.T, interval time.Duration) {
		f := pending(t, interval)
		var reason error
		h := func(ctx context.Context, in request) (response, error) {
			reason = ctx.Err()
			return answering(ctx, in)
		}
		canceled, cancel := context.WithCancel(bound(acme()))
		cancel()

		seen := observed(unwatchlambda.Wrap(f.recorder, h), canceled, request{})
		sends := len(f.sender.Sends())
		later := observed(unwatchlambda.Wrap(f.recorder, answering), context.Background(), request{})

		it.Then(t).Should(
			it.Equal(seen, answered), it.True(errors.Is(reason, context.Canceled)),
			it.Equal(sends, 0), it.Equal(later, answered),
			it.Equal(f.total(t, acme()), 1.0),
		)
	})
}
