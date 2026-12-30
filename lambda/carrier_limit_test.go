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
	"math"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	unwatchlambda "github.com/fogfish/unwatch/lambda"
)

// limit is the longest response that Lambda returns to a synchronous caller.
const limit = 6_291_456

const content = "raw content"

type unencodable struct {
	unwatchlambda.Carrier
	Value float64 `json:"value"`
}

type streamed struct {
	unwatchlambda.Carrier
	*strings.Reader
}

// filled records one request and returns a body of n times fill.
func filled(rec *unwatch.Recorder, fill string, n int) answerer {
	return func(ctx context.Context, _ request) (answer, error) {
		rec.Record(ctx, requests.Add(1))

		return answer{Body: strings.Repeat(fill, n)}, nil
	}
}

// sized is the response of filled as the Lambda runtime encodes it.
func sized(t *testing.T, rec *unwatch.Recorder, fill string, n int) []byte {
	t.Helper()

	return invoked(t, unwatchlambda.WrapCarrier(rec, filled(rec, fill, n)), `{}`)
}

// longest is the length of the body with which the response of filled, with its
// metrics, is exactly at the limit. The clock of the bubble of synctest stands
// still, so that equal samples give payloads of equal length.
func longest(t *testing.T, rec *unwatch.Recorder) int {
	t.Helper()

	return 1000 + limit - len(sized(t, rec, "a", 1000))
}

func streaming(rec *unwatch.Recorder) func(context.Context, request) (streamed, error) {
	return func(ctx context.Context, _ request) (streamed, error) {
		rec.Record(ctx, requests.Add(1))

		return streamed{Reader: strings.NewReader(content)}, nil
	}
}

// Scenario 5.1 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestWrapCarrierDiscardsTheMetricsOfAResponseBeyondTheLimit(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		rec := isolating(t, unwatch.Config{})
		n := longest(t, rec) + 1
		encoded := sized(t, rec, "a", n)

		it.Then(t).Should(
			it.True(!bytes.Contains(encoded, []byte(`"_metrics"`))),
			it.Equal(len(encoded), len(`{"body":""}`)+n),
		)
	})
}

// Scenario 5.2 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestWrapCarrierKeepsTheMetricsOfAResponseAtTheLimit(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		rec := isolating(t, unwatch.Config{})
		encoded := sized(t, rec, "a", longest(t, rec))

		it.Then(t).Should(
			it.Equal(len(encoded), limit),
			it.True(bytes.Contains(encoded, []byte(`"_metrics"`))),
		)
	})
}

// Scenario 5.3 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestWrapCarrierDoesNotReturnDiscardedMetricsLater(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		rec := isolating(t, unwatch.Config{})
		sized(t, rec, "a", longest(t, rec)+1)
		out, err := unwatchlambda.WrapCarrier(rec, adding(rec, 10, "done", nil))(context.Background(), request{})

		it.Then(t).Should(
			it.Nil(err),
			it.Equal(requestsOf(t, out.Metrics), 10.0),
		)
	})
}

func TestWrapCarrierMeasuresAsTheRuntimeEncodes(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		rec := isolating(t, unwatch.Config{})
		encoded := sized(t, rec, "<", longest(t, rec))

		it.Then(t).Should(
			it.Equal(len(encoded), limit),
			it.True(bytes.Contains(encoded, []byte(`"_metrics"`))),
		)
	})
}

func TestWrapCarrierReturnsAResponseThatIsTooLongWithoutMetrics(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		rec := isolating(t, unwatch.Config{})
		h := unwatchlambda.WrapCarrier(rec, filled(rec, "a", limit+1))
		out, err := h(context.Background(), request{})

		it.Then(t).Should(
			it.Nil(err),
			it.Equal(len(out.Body), limit+1),
			it.Equal(len(out.Metrics), 0),
		)
	})
}

func TestWrapCarrierKeepsTheMetricsOfAResponseThatCannotBeEncoded(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		rec := isolating(t, unwatch.Config{})
		h := unwatchlambda.WrapCarrier(rec, func(ctx context.Context, _ request) (unencodable, error) {
			rec.Record(ctx, requests.Add(1))
			return unencodable{Value: math.NaN()}, nil
		})
		out, err := h(context.Background(), request{})

		it.Then(t).Should(
			it.Nil(err),
			it.True(math.IsNaN(out.Value)),
			it.Equal(requestsOf(t, out.Metrics), 1.0),
		)
	})
}

func TestWrapCarrierAttachesNothingToAStream(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		rec := isolating(t, unwatch.Config{})
		h := unwatchlambda.WrapCarrier(rec, streaming(rec))
		out, err := h(context.Background(), request{})
		it.Then(t).Must(it.Nil(err), it.True(out.Reader != nil))

		sent := invoked(t, h, `{}`)
		later, errLater := unwatchlambda.WrapCarrier(rec, adding(rec, 10, "done", nil))(context.Background(), request{})

		it.Then(t).Should(
			it.Equal(len(out.Metrics), 0),
			it.Equal(string(sent), content),
			it.Nil(errLater),
			it.Equal(requestsOf(t, later.Metrics), 10.0),
		)
	})
}
