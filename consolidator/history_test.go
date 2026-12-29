//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package consolidator_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"testing"
	"testing/synctest"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/consolidator"
	"github.com/fogfish/unwatch/internal/storetest"
	unwatchlambda "github.com/fogfish/unwatch/lambda"
	"github.com/fogfish/unwatch/sink/direct"
	"github.com/fogfish/unwatch/store/mem"
)

type request struct{ Latency int }

type response struct{}

// deployment is a function that records in direct mode, the reader of its series
// and the consolidator of its table.
type deployment struct {
	db       unwatch.Database
	store    *storetest.Expiring
	recorder *unwatch.Recorder
	reader   *unwatch.Reader
	handler  *consolidator.Consolidator
}

func deployed(t *testing.T) deployment {
	t.Helper()

	config := unwatch.Config{FlushInterval: unwatch.EveryInvocation}
	db, _ := unwatch.NewDatabase("tenant:acme")
	schema, errSchema := declared()
	memory, errMemory := mem.New(config)
	store := storetest.Expire(memory)
	sink, errSink := direct.New(store, "env-1", config)
	recorder, errRecorder := unwatch.NewRecorder(config, schema, sink)
	reader, errReader := unwatch.NewReader(config, schema, store)
	handler, errHandler := consolidator.New(consolidator.Config{}, schema, memory)
	it.Then(t).Must(it.Nil(errors.Join(errSchema, errMemory, errSink, errRecorder, errReader, errHandler)))

	return deployment{db: db, store: store, recorder: recorder, reader: reader, handler: handler}
}

// served gives 60 requests, with latencies of 1 to 60, to the wrapped handler
// within one minute, and returns the start of that minute once it has passed.
func (d deployment) served(t *testing.T) time.Time {
	t.Helper()

	start := time.Now()
	measuring := func(ctx context.Context, in request) (response, error) {
		d.recorder.Record(ctx, requests.Add(1), latency.By.Query.Observe(int64(in.Latency)))

		return response{}, nil
	}
	databases := func(context.Context, request) []unwatch.Database { return []unwatch.Database{d.db} }
	handler := unwatchlambda.WrapFor(d.recorder, databases, measuring)

	for i := range 60 {
		_, err := handler(context.Background(), request{Latency: i + 1})
		it.Then(t).Must(it.Nil(err))
		time.Sleep(900 * time.Millisecond)
	}
	time.Sleep(time.Until(start.Add(2 * time.Minute)))

	return start
}

func (d deployment) fetched(t *testing.T, query unwatch.Query) []unwatch.Point {
	t.Helper()

	points, err := d.reader.Fetch(context.Background(), d.db, query)
	it.Then(t).Must(it.Nil(err), it.True(len(points) > 0))

	return points
}

// hour renders the series of the hour from start at the step of 15 minutes.
func (d deployment) hour(t *testing.T, start time.Time) []string {
	t.Helper()

	lines := []string{}
	for i, query := range []unwatch.Query{
		{Stream: requests, Func: unwatch.Sum}, {Stream: requests, Func: unwatch.Rate},
		{Stream: latency.By.Query, Func: unwatch.P99}, {Stream: latency.By.Query, Func: unwatch.Average},
	} {
		query.From, query.To, query.MaxPoints = start, start.Add(time.Hour), 4
		for _, p := range d.fetched(t, query) {
			lines = append(lines, fmt.Sprintf("%d %s %g %d %t", i, p.Time.Format(time.RFC3339), p.Value, p.Count, p.Known))
		}
	}

	return lines
}

// Scenario 6.1 from specs/009-cdk-construct-and-consolidator/spec.md
func TestHistoryOfAFunctionIsReadBack(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		d := deployed(t)
		start := d.served(t)

		rate := d.fetched(t, unwatch.Query{Stream: requests, Func: unwatch.Rate, From: start, To: start.Add(time.Minute)})
		p99 := d.fetched(t, unwatch.Query{Stream: latency.By.Query, Func: unwatch.P99, From: start, To: start.Add(time.Minute)})

		it.Then(t).Should(
			it.True(rate[0].Known),
			it.Equal(rate[0].Value, 1.0),
			it.True(p99[0].Known),
			it.LessOrEqual(math.Abs(p99[0].Value-60), 0.05*60),
		)
	})
}

// Scenario 6.2 from specs/009-cdk-construct-and-consolidator/spec.md
func TestHistoryOfAFunctionSurvivesConsolidation(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		d := deployed(t)
		start := d.served(t)
		before := d.hour(t, start)

		records, errDelete := d.store.Delete(d.db, 0, start, start.Add(time.Hour))
		it.Then(t).Must(it.Nil(errDelete), it.True(len(records) > 0))
		answer, err := d.handler.Handle(context.Background(), events.DynamoDBEvent{Records: records})

		it.Then(t).Should(
			it.Nil(err),
			it.Equal(len(answer.BatchItemFailures), 0),
			it.Equal(len(before), 16),
			it.Seq(d.hour(t, start)).Equal(before...),
		)
	})
}
