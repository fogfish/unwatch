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
	"io"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/fogfish/gold"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	unwatchlambda "github.com/fogfish/unwatch/lambda"
)

// meeting returns a handler that, with the next delivery, waits for the other
// to start, and a function that reports whether both saw it.
func (f fixture) meeting() (handler, func() bool) {
	sent, handled := make(chan struct{}), make(chan struct{})
	start, enter := sync.OnceFunc(func() { close(sent) }), sync.OnceFunc(func() { close(handled) })
	var senderSaw, handlerSaw atomic.Bool

	f.sender.Hook(func(context.Context) {
		start()
		senderSaw.Store(signalled(handled, 100*time.Millisecond))
	})
	h := func(context.Context, request) (response, error) {
		enter()
		handlerSaw.Store(signalled(sent, 100*time.Millisecond))
		return response{}, nil
	}

	return h, func() bool { return senderSaw.Load() && handlerSaw.Load() }
}

// Scenario 1.1 from specs/008-lambda-middleware/spec.md
func TestWrapDueFlushRunsInParallel(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := pending(t, time.Minute)
		h, met := f.meeting()

		_, err := unwatchlambda.Wrap(f.recorder, h)(context.Background(), request{})

		it.Then(t).Should(
			it.Nil(err),
			it.True(met()),
		)
	})
}

// Scenario 1.2 from specs/008-lambda-middleware/spec.md
func TestWrapWaitsForSlowFlush(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := pending(t, time.Minute)
		f.sender.Hook(func(context.Context) { time.Sleep(200 * time.Millisecond) })
		began := time.Now()

		_, err := unwatchlambda.Wrap(f.recorder, answering)(context.Background(), request{})
		took, sends := time.Since(began), f.sender.Sends()

		it.Then(t).Must(it.Equal(len(sends), 1))
		it.Then(t).Should(
			it.Nil(err),
			it.Equal(took, 200*time.Millisecond),
			it.True(!sends[0].ended.IsZero()),
		)
	})
}

// Scenario 1.3 from specs/008-lambda-middleware/spec.md
func TestWrapSendsNothingBeforeDue(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := assembling(t, unwatch.Config{})
		h := unwatchlambda.Wrap(f.recorder, f.counting)

		_, errFirst := h(bound(acme()), request{})
		first := len(f.sender.Sends())
		time.Sleep(2 * time.Minute)
		_, errSecond := h(bound(globex()), request{})

		it.Then(t).Should(
			it.Nil(errors.Join(errFirst, errSecond)),
			it.Equal(first, 0),
			it.Equal(len(f.sender.Sends()), 1),
			it.Equal(f.total(t, acme()), 1.0),
		)
	})
}

// slow records one request, works for a while and then counts itself as
// finished.
func (f fixture) slow(finished *atomic.Int64) handler {
	return func(ctx context.Context, in request) (response, error) {
		f.recorder.Record(ctx, requests.Add(1))
		time.Sleep(10 * time.Millisecond)
		finished.Add(1)
		return response{}, nil
	}
}

// Scenario 1.4 from specs/008-lambda-middleware/spec.md
func TestWrapEveryInvocationFlushesAfterHandler(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := assembling(t, unwatch.Config{FlushInterval: unwatch.EveryInvocation})
		var finished atomic.Int64
		before, sends, totals := []int64{}, []int{}, []float64{}
		f.sender.Hook(func(context.Context) { before = append(before, finished.Load()) })
		h := unwatchlambda.Wrap(f.recorder, f.slow(&finished))

		for range 3 {
			_, err := h(bound(acme()), request{})
			it.Then(t).Must(it.Nil(err))
			sends = append(sends, len(f.sender.Sends()))
			totals = append(totals, f.total(t, acme()))
		}

		it.Then(t).Should(
			it.Seq(sends).Equal(1, 2, 3),
			it.Seq(totals).Equal(1, 2, 3),
			it.Seq(before).Equal(1, 2, 3),
		)
	})
}

func TestWrapKeptDataMakesFlushDue(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := pending(t, time.Minute)
		f.store.Script(failing)
		_, errFirst := unwatchlambda.Wrap(f.recorder, answering)(context.Background(), request{})

		f.store.Script(nil)
		h, met := f.meeting()
		_, errSecond := unwatchlambda.Wrap(f.recorder, h)(context.Background(), request{})

		it.Then(t).Should(
			it.Nil(errors.Join(errFirst, errSecond)),
			it.True(met()),
			it.Equal(len(f.sender.Sends()), 2),
			it.Equal(f.total(t, acme()), 1.0),
		)
	})
}

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }

// streaming returns a response whose reading records one request.
func (f fixture) streaming(ctx context.Context, _ request) (io.Reader, error) {
	return readerFunc(func([]byte) (int, error) {
		f.recorder.Record(ctx, requests.Add(1))
		return 0, io.EOF
	}), nil
}

func TestWrapStreamedSampleBelongsToLaterFlush(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := assembling(t, unwatch.Config{FlushInterval: unwatch.EveryInvocation})
		h := unwatchlambda.Wrap(f.recorder, f.streaming)

		out, errFirst := h(bound(acme()), request{})
		it.Then(t).Must(it.True(out != nil))
		_, errRead := io.ReadAll(out)
		sends, total := len(f.sender.Sends()), f.total(t, acme())
		_, errSecond := h(bound(acme()), request{})

		it.Then(t).Should(
			it.Nil(errors.Join(errFirst, errRead, errSecond)),
			it.Equal(sends, 0),
			it.Equal(total, 0.0),
			it.Equal(f.total(t, acme()), 1.0),
		)
	})
}

// together calls the handler once for each of n databases at the same time and
// returns what each call found stored when it returned.
func (f fixture) together(n int, h handler) ([]float64, error) {
	found, failed := make([]float64, n), make([]error, n)
	var group sync.WaitGroup
	for i := range n {
		group.Go(func() {
			db := unwatch.DB(gold.ToIRI[Tenant](string(rune('a' + i))))
			_, errCall := h(bound(db), request{})
			total, errSum := f.sum(db)
			found[i], failed[i] = total, errors.Join(errCall, errSum)
		})
	}
	group.Wait()

	return found, errors.Join(failed...)
}

func TestWrapConcurrentCallsStoreTheirSamples(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := assembling(t, unwatch.Config{FlushInterval: unwatch.EveryInvocation})

		found, err := f.together(20, unwatchlambda.Wrap(f.recorder, f.counting))

		it.Then(t).Should(
			it.Nil(err),
			it.Seq(found).Equal(slices.Repeat([]float64{1}, 20)...),
		)
	})
}
