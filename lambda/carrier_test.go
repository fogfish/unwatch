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
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	unwatchlambda "github.com/fogfish/unwatch/lambda"
	"github.com/fogfish/unwatch/sink/carrier"
)

type answer struct {
	unwatchlambda.Carrier
	Body string `json:"body"`
}

type answerer = func(context.Context, request) (answer, error)

type referring struct {
	*unwatchlambda.Carrier
	Body string `json:"body"`
}

type plain struct {
	Body string `json:"body"`
}

type callKey struct{}

// isolatedRecorder returns a Recorder in carrier mode.
func isolatedRecorder(config unwatch.Config) (*unwatch.Recorder, error) {
	schema, errSchema := unwatch.NewSchema(requests, latency)
	rec, errRecorder := unwatch.NewRecorder(config, schema, carrier.New())

	return rec, errors.Join(errSchema, errRecorder)
}

func isolating(t *testing.T, config unwatch.Config) *unwatch.Recorder {
	t.Helper()

	rec, err := isolatedRecorder(config)
	it.Then(t).Must(it.Nil(err))

	return rec
}

// requestsOf absorbs the payloads into acme of a caller, without a drop, and
// returns the number of requests that the caller then reads.
func requestsOf(t *testing.T, payloads ...[]byte) float64 {
	t.Helper()

	caller := assembling(t, everyInvocation)
	for _, payload := range payloads {
		caller.recorder.Absorb(acme(), payload)
	}
	it.Then(t).Must(
		it.Nil(caller.recorder.Flush(context.Background())),
		it.Equal(caller.recorder.Drops(), unwatch.Drops{}),
	)

	return caller.total(t, acme())
}

// invoked is the response of the handler as the Lambda runtime encodes it.
func invoked(t *testing.T, h any, event string) []byte {
	t.Helper()

	encoded, err := lambda.NewHandler(h).Invoke(context.Background(), []byte(event))
	it.Then(t).Must(it.Nil(err))

	return encoded
}

func decoded(t *testing.T, encoded []byte) answer {
	t.Helper()

	var out answer
	it.Then(t).Must(it.Nil(json.Unmarshal(encoded, &out)))

	return out
}

// adding records n requests and returns the body and the error.
func adding(rec *unwatch.Recorder, n int64, body string, err error) answerer {
	return func(ctx context.Context, _ request) (answer, error) {
		rec.Record(ctx, requests.Add(n))

		return answer{Body: body}, err
	}
}

// crashing records one request and panics with the value.
func crashing(rec *unwatch.Recorder, value any) answerer {
	return func(ctx context.Context, _ request) (answer, error) {
		rec.Record(ctx, requests.Add(1))
		panic(value)
	}
}

// keeping records the samples and returns the response that it keeps.
func keeping(rec *unwatch.Recorder, kept answer, samples ...unwatch.Sample) answerer {
	return func(ctx context.Context, _ request) (answer, error) {
		rec.Record(ctx, samples...)

		return kept, nil
	}
}

// recovering calls h and returns what it returns, or the value that it panicked
// with.
func recovering(h answerer) (out answer, panicked any, err error) {
	defer func() { panicked = recover() }()
	out, err = h(context.Background(), request{})

	return out, panicked, err
}

// hammered calls h 50 times in each of 8 goroutines and returns the metrics.
func hammered(h answerer) [][]byte {
	var (
		group    sync.WaitGroup
		mutex    sync.Mutex
		payloads [][]byte
	)
	for range 8 {
		group.Go(func() {
			for range 50 {
				out, _ := h(context.Background(), request{})
				mutex.Lock()
				payloads = append(payloads, out.Metrics)
				mutex.Unlock()
			}
		})
	}
	group.Wait()

	return payloads
}

// Scenario 1.2 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestWrapCarrierAttachesTheMetricsOfTheInvocation(t *testing.T) {
	t.Parallel()

	rec := isolating(t, unwatch.Config{})
	h := unwatchlambda.WrapCarrier(rec, adding(rec, 3, "done", nil))

	for range 2 {
		out, err := h(context.Background(), request{})

		it.Then(t).Should(
			it.Nil(err),
			it.Equal(out.Body, "done"),
			it.Equal(requestsOf(t, out.Metrics), 3.0),
		)
	}
}

// Scenario 2.1 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestWrapCarrierDiscardsTheMetricsOfAnError(t *testing.T) {
	t.Parallel()

	rec := isolating(t, unwatch.Config{})
	refused, errRefusal := unwatchlambda.WrapCarrier(rec, adding(rec, 1, "partial", errRefused))(context.Background(), request{})
	left := rec.Drain()
	out, err := unwatchlambda.WrapCarrier(rec, adding(rec, 10, "done", nil))(context.Background(), request{})

	it.Then(t).Should(
		it.Equal(errRefusal, errRefused),
		it.Equal(len(refused.Metrics), 0),
		it.True(left == nil),
		it.Nil(err),
		it.Equal(requestsOf(t, out.Metrics), 10.0),
		it.True(rec.Drain() == nil),
	)
}

// Scenario 2.2 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestWrapCarrierDiscardsTheMetricsOfAPanic(t *testing.T) {
	t.Parallel()

	rec := isolating(t, unwatch.Config{})
	broken := &cause{text: "boom"}
	_, panicked, _ := recovering(unwatchlambda.WrapCarrier(rec, crashing(rec, broken)))
	left := rec.Drain()
	out, err := unwatchlambda.WrapCarrier(rec, adding(rec, 10, "done", nil))(context.Background(), request{})

	it.Then(t).Should(
		it.True(panicked == any(broken)),
		it.True(left == nil),
		it.Nil(err),
		it.Equal(requestsOf(t, out.Metrics), 10.0),
		it.True(rec.Drain() == nil),
	)
}

// Scenario 2.3 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestWrapCarrierDiscardsWhatWasRecordedBeforeTheInvocation(t *testing.T) {
	t.Parallel()

	rec := isolating(t, unwatch.Config{})
	rec.Record(context.Background(), requests.Add(1))
	out, err := unwatchlambda.WrapCarrier(rec, adding(rec, 10, "done", nil))(context.Background(), request{})

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(requestsOf(t, out.Metrics), 10.0),
		it.True(rec.Drain() == nil),
	)
}

// Scenario 2.4 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestWrapCarrierReplacesTheMetricsOfAKeptResponse(t *testing.T) {
	t.Parallel()

	rec := isolating(t, unwatch.Config{})
	kept := answer{Carrier: unwatchlambda.Carrier{Metrics: []byte("stale")}, Body: "kept"}
	silent, errSilent := unwatchlambda.WrapCarrier(rec, keeping(rec, kept))(context.Background(), request{})
	counted, errCounted := unwatchlambda.WrapCarrier(rec, keeping(rec, kept, requests.Add(10)))(context.Background(), request{})

	it.Then(t).Should(
		it.Nil(errSilent),
		it.Equal(silent.Body, "kept"),
		it.Equal(len(silent.Metrics), 0),
		it.Nil(errCounted),
		it.Equal(requestsOf(t, counted.Metrics), 10.0),
	)
}

// Scenario 3.1 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestWrapCarrierKeepsTheResultAndTheError(t *testing.T) {
	t.Parallel()

	rec := isolating(t, unwatch.Config{})
	out, err := unwatchlambda.WrapCarrier(rec, adding(rec, 1, "partial", errRefused))(context.Background(), request{})

	it.Then(t).Should(
		it.Equal(err, errRefused),
		it.Equal(out.Body, "partial"),
		it.Equal(len(out.Metrics), 0),
	)
}

// Scenario 3.2 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestWrapCarrierLetsAPanicPass(t *testing.T) {
	t.Parallel()

	rec := isolating(t, unwatch.Config{})
	broken := &cause{text: "boom"}
	_, panicked, _ := recovering(unwatchlambda.WrapCarrier(rec, crashing(rec, broken)))

	it.Then(t).Should(
		it.True(panicked == any(broken)),
	)
}

// Scenario 3.3 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestWrapCarrierHandsOverTheEventAndTheContext(t *testing.T) {
	t.Parallel()

	var seen request
	var value any
	h := unwatchlambda.WrapCarrier(isolating(t, unwatch.Config{}),
		func(ctx context.Context, in request) (answer, error) {
			seen, value = in, ctx.Value(callKey{})
			return answer{}, nil
		})
	in := request{Tenant: "acme", Latency: 7}
	_, err := h(context.WithValue(context.Background(), callKey{}, "id-1"), in)

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(seen, in),
		it.True(value == "id-1"),
	)
}

func TestWrapCarrierWithoutAHandlerReturnsAnError(t *testing.T) {
	t.Parallel()

	h := unwatchlambda.WrapCarrier[request, answer](isolating(t, unwatch.Config{}), nil)

	for range 2 {
		out, panicked, err := recovering(h)

		it.Then(t).Should(
			it.True(panicked == nil),
			it.Equal(out.Body, ""),
			it.Equal(len(out.Metrics), 0),
			it.True(errors.Is(err, unwatch.ErrInvalidConfig)),
		)
	}
}

func TestWrapCarrierReplacesANilContext(t *testing.T) {
	t.Parallel()

	given := false
	h := unwatchlambda.WrapCarrier(isolating(t, unwatch.Config{}),
		func(ctx context.Context, _ request) (answer, error) {
			given = ctx != nil
			return answer{}, nil
		})
	var none context.Context
	_, err := h(none, request{})

	it.Then(t).Should(
		it.Nil(err),
		it.True(given),
	)
}

func TestWrapCarrierWithoutARecorderAttachesNothing(t *testing.T) {
	t.Parallel()

	out, err := unwatchlambda.WrapCarrier(nil, adding(nil, 1, "done", nil))(context.Background(), request{})

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(out.Body, "done"),
		it.Equal(len(out.Metrics), 0),
	)
}

func TestWrapCarrierLeavesAnotherSinkAlone(t *testing.T) {
	t.Parallel()

	f := assembling(t, everyInvocation)
	out, err := unwatchlambda.WrapCarrier(f.recorder, adding(f.recorder, 1, "done", nil))(bound(acme()), request{})
	flushed := f.recorder.Flush(context.Background())

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(out.Body, "done"),
		it.Equal(len(out.Metrics), 0),
		it.Nil(flushed),
		it.Equal(f.total(t, acme()), 1.0),
	)
}

func TestWrapCarrierIgnoresTheBindingOfTheHandler(t *testing.T) {
	t.Parallel()

	rec := isolating(t, unwatch.Config{})
	h := unwatchlambda.WrapCarrier(rec, func(ctx context.Context, _ request) (answer, error) {
		rec.Record(unwatch.WithDatabase(ctx, globex()), requests.Add(1))
		return answer{}, nil
	})
	out, err := h(context.Background(), request{})

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(requestsOf(t, out.Metrics), 1.0),
	)
}

func TestWrapCarrierAcceptsANilCarrier(t *testing.T) {
	t.Parallel()

	rec := isolating(t, unwatch.Config{})
	h := unwatchlambda.WrapCarrier(rec, func(ctx context.Context, _ request) (referring, error) {
		rec.Record(ctx, requests.Add(1))
		return referring{Body: "done"}, nil
	})
	out, err := h(context.Background(), request{})

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(out.Body, "done"),
		it.True(out.Carrier == nil),
	)
}

func TestWrapCarrierIsSafeForMemoryUnderOverlap(t *testing.T) {
	t.Parallel()

	rec := isolating(t, unwatch.Config{})
	h := unwatchlambda.WrapCarrier(rec, adding(rec, 1, "done", nil))
	overlapping := hammered(h)
	later, err := h(context.Background(), request{})
	requestsOf(t, overlapping...)

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(requestsOf(t, later.Metrics), 1.0),
	)
}

// Scenario 4.1 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestWrapCarrierWritesNoFieldWithoutMetrics(t *testing.T) {
	t.Parallel()

	rec := isolating(t, unwatch.Config{})
	silent := func(context.Context, request) (answer, error) { return answer{Body: "done"}, nil }
	without := invoked(t, unwatchlambda.WrapCarrier(rec, silent), `{}`)
	with := invoked(t, unwatchlambda.WrapCarrier(rec, adding(rec, 1, "done", nil)), `{}`)

	it.Then(t).Should(
		it.Equal(string(without), `{"body":"done"}`),
		it.True(strings.Contains(string(with), `"_metrics":"`)),
	)
}

// Scenario 4.2 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestWrapCarrierResponseIsReadWithoutTheField(t *testing.T) {
	t.Parallel()

	rec := isolating(t, unwatch.Config{})
	encoded := invoked(t, unwatchlambda.WrapCarrier(rec, adding(rec, 1, "done", nil)), `{}`)
	var out plain
	err := json.Unmarshal(encoded, &out)

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(out.Body, "done"),
		it.True(strings.Contains(string(encoded), `"_metrics":"`)),
	)
}

// Scenario 4.3 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestWrapCarrierResponseWithoutTheFieldAbsorbsNothing(t *testing.T) {
	t.Parallel()

	rec := isolating(t, unwatch.Config{})
	old := decoded(t, []byte(`{"body":"done"}`))
	sent := decoded(t, invoked(t, unwatchlambda.WrapCarrier(rec, adding(rec, 2, "done", nil)), `{}`))

	it.Then(t).Should(
		it.Equal(old.Body, "done"),
		it.Equal(len(old.Metrics), 0),
		it.Equal(requestsOf(t, old.Metrics), 0.0),
		it.Equal(requestsOf(t, old.Metrics, sent.Metrics), 2.0),
	)
}

func TestCarrierAttachReplacesTheMetrics(t *testing.T) {
	t.Parallel()

	out := answer{}
	out.Attach([]byte{1, 2, 3})
	with, errWith := json.Marshal(out)
	out.Attach(nil)
	without, errWithout := json.Marshal(out)
	var none *unwatchlambda.Carrier
	none.Attach([]byte{1})

	it.Then(t).Should(
		it.Nil(errWith),
		it.Equal(string(with), `{"_metrics":"AQID","body":""}`),
		it.Nil(errWithout),
		it.Equal(string(without), `{"body":""}`),
	)
}
