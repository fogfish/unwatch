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
	"testing"
	"testing/synctest"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/fogfish/gold"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	unwatchlambda "github.com/fogfish/unwatch/lambda"
)

// timing is the handler of the isolated side: it records one request and its
// latency.
func timing(rec *unwatch.Recorder) answerer {
	return func(ctx context.Context, in request) (answer, error) {
		rec.Record(ctx, requests.Add(1), latency.Observe(int64(in.Latency)))

		return answer{Body: in.Tenant}, nil
	}
}

// invoking passes the request to the isolated function as the JSON of an event,
// and decodes its response.
func invoking(ctx context.Context, isolated lambda.Handler, in request) (answer, error) {
	var out answer

	event, err := json.Marshal(in)
	if err != nil {
		return out, err
	}

	encoded, err := isolated.Invoke(ctx, event)
	if err != nil {
		return out, err
	}

	err = json.Unmarshal(encoded, &out)

	return out, err
}

// calling is the handler of the caller: it invokes the isolated function and
// absorbs the metrics into the database of the tenant.
func (f fixture) calling(isolated lambda.Handler) handler {
	return unwatchlambda.Wrap(f.recorder, func(ctx context.Context, in request) (response, error) {
		out, err := invoking(ctx, isolated, in)
		f.recorder.Absorb(unwatch.DB(gold.ToIRI[Tenant](in.Tenant)), out.Metrics)

		return response{Echo: out.Body}, err
	})
}

// carried gives the traffic of one minute to the handler of a caller, and
// returns the start of that minute once it has passed.
func carried(t *testing.T, caller handler) time.Time {
	t.Helper()

	start := time.Now()
	failed := []error{}
	for _, in := range traffic() {
		_, err := caller(context.Background(), in)
		failed = append(failed, err)
		time.Sleep(300 * time.Millisecond)
	}
	time.Sleep(time.Until(start.Add(2 * time.Minute)))
	it.Then(t).Must(it.Nil(errors.Join(failed...)))

	return start
}

// Scenario 1.1 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestWrapCarrierHistoryIsReadBackByTheCaller(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		rec := isolating(t, unwatch.Config{})
		isolated := lambda.NewHandler(unwatchlambda.WrapCarrier(rec, timing(rec)))
		caller := assembling(t, everyInvocation)

		start := carried(t, caller.calling(isolated))

		caller.reads(t, acme(), start, 1, 60)
		caller.reads(t, globex(), start, 2, 319)
		it.Then(t).Should(
			it.Equal(rec.Drops(), unwatch.Drops{}),
			it.Equal(caller.recorder.Drops(), unwatch.Drops{}),
		)
	})
}
