//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/sink/carrier"
)

// carrying returns a Recorder in carrier mode of the schema that takes the time
// of its samples from the timer.
func carrying(t *testing.T, schema unwatch.Schema, config unwatch.Config, timer *testClock) *unwatch.Recorder {
	t.Helper()

	config.Clock = timer.now
	recorder, err := unwatch.NewRecorder(config, schema, carrier.New())
	it.Then(t).Must(it.Nil(err))

	return recorder
}

// isolated returns a Recorder in carrier mode of recordedSchema.
func isolated(t *testing.T, config unwatch.Config, timer *testClock) *unwatch.Recorder {
	t.Helper()

	schema, err := recordedSchema()
	it.Then(t).Must(it.Nil(err))

	return carrying(t, schema, config, timer)
}

// drainedOf returns the payload of one request that a new Recorder in carrier
// mode records with the context.
func drainedOf(t *testing.T, config unwatch.Config, ctx context.Context) []byte {
	t.Helper()

	recorder := isolated(t, config, &testClock{at: exampleTime})
	recorder.Record(ctx, requests.Add(1))

	return recorder.Drain()
}

// Scenario 2.1 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestCarrierRecorderRecordsWithoutADatabase(t *testing.T) {
	t.Parallel()

	recorder := isolated(t, unwatch.Config{}, &testClock{at: exampleTime})
	recorder.Record(context.Background(), requests.Add(1))

	it.Then(t).Should(
		it.Equal(recorder.Drops(), unwatch.Drops{}),
		it.True(len(recorder.Drain()) > 0),
	)
}

// Scenario 2.2 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestCarrierRecorderRecordsABoundSampleOnce(t *testing.T) {
	t.Parallel()

	unbound := drainedOf(t, unwatch.Config{}, context.Background())
	one := drainedOf(t, unwatch.Config{}, bound(acme()))
	two := drainedOf(t, unwatch.Config{}, bound(acme(), globex()))

	it.Then(t).Should(
		it.True(len(unbound) > 0),
		it.Equal(hexOf(one), hexOf(unbound)),
		it.Equal(hexOf(two), hexOf(unbound)),
	)
}

// Scenario 2.3 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestPayloadNamesNoDatabase(t *testing.T) {
	t.Parallel()

	plain := drainedOf(t, unwatch.Config{}, context.Background())
	named := drainedOf(t, unwatch.Config{DefaultDatabase: globex()}, bound(acme()))

	it.Then(t).Should(
		it.True(len(named) > 0),
		it.Equal(hexOf(named), hexOf(plain)),
		it.True(!bytes.Contains(named, []byte("acme"))),
		it.True(!bytes.Contains(named, []byte("globex"))),
	)
}

// Scenario 2.4 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestCarrierRecorderNeverFlushes(t *testing.T) {
	t.Parallel()

	timer, ctx := &testClock{at: exampleTime}, context.Background()
	recorder := isolated(t, unwatch.Config{}, timer)
	each := isolated(t, unwatch.Config{FlushInterval: unwatch.EveryInvocation}, timer)
	recorder.Record(ctx, requests.Add(1))
	each.Record(ctx, requests.Add(1))
	timer.advance(2 * time.Minute)
	canceled, cancel := context.WithCancel(ctx)
	cancel()

	recorder.FlushIfDue(ctx)()
	each.FlushIfEveryCall(ctx)

	it.Then(t).Should(
		it.Nil(recorder.Flush(canceled)), it.Nil(each.Flush(canceled)),
		it.Equal(recorder.Drops(), unwatch.Drops{}), it.Equal(each.Drops(), unwatch.Drops{}),
		it.True(len(recorder.Drain()) > 0), it.True(len(each.Drain()) > 0),
	)
}

// absorbed returns what a caller holds in acme after it absorbed the payloads
// and flushed.
func absorbed(t *testing.T, payloads ...[]byte) []string {
	t.Helper()

	f := recording(t, unwatch.Config{})
	for _, payload := range payloads {
		f.recorder.Absorb(acme(), payload)
	}

	return flushedInto(t, f, acme())
}

// Scenario 3.1 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestDrainLeavesTheRecorderEmpty(t *testing.T) {
	t.Parallel()

	recorder := isolated(t, unwatch.Config{}, &testClock{at: exampleTime})
	recorder.Record(context.Background(), requests.Add(1), errors.Add(2))

	first, second := recorder.Drain(), recorder.Drain()

	it.Then(t).Should(
		it.Seq(absorbed(t, first)).Equal("tenant:acme 09:05 1 1 0 0", "tenant:acme 09:05 2 2 0 0"),
		it.True(second == nil),
	)
}

// Scenario 3.2 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestDrainReturnsTheNewSamplesOnly(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	recorder := isolated(t, unwatch.Config{}, &testClock{at: exampleTime})
	recorder.Record(ctx, requests.Add(1))
	first := recorder.Drain()

	recorder.Record(ctx, errors.Add(2))
	second := recorder.Drain()

	it.Then(t).Should(
		it.Seq(absorbed(t, first)).Equal("tenant:acme 09:05 1 1 0 0"),
		it.Seq(absorbed(t, second)).Equal("tenant:acme 09:05 2 2 0 0"),
	)
}

// Scenario 3.3 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestDrainOfAnEmptyRecorderReturnsNothing(t *testing.T) {
	t.Parallel()

	recorder := isolated(t, unwatch.Config{}, &testClock{at: exampleTime})
	empty := recorder.Drain()
	recorder.Record(context.Background(), requests.Add(1))

	it.Then(t).Should(
		it.True(empty == nil),
		it.True(len(recorder.Drain()) > 0),
	)
}

// Scenario 3.4 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbOfAnEmptyPayloadChangesNothing(t *testing.T) {
	t.Parallel()

	payload := drainedOf(t, unwatch.Config{}, context.Background())
	f := recording(t, unwatch.Config{})

	f.recorder.Absorb(acme(), nil)
	f.recorder.Absorb(acme(), []byte{})
	empty := flushedInto(t, f, acme())
	updates := len(f.store.Updates())
	f.recorder.Absorb(acme(), payload)

	it.Then(t).Should(
		it.Equal(f.recorder.Drops(), unwatch.Drops{}),
		it.Equal(len(empty), 0),
		it.Equal(updates, 0),
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:05 1 1 0 0"),
	)
}

// Edge case of the ownership of a payload, from
// specs/010-carrier-payload-drain-and-absorb/spec.md
func TestDrainedPayloadDoesNotChange(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	recorder := isolated(t, unwatch.Config{}, &testClock{at: exampleTime})
	recorder.Record(ctx, requests.Add(1))
	first := recorder.Drain()
	kept := hexOf(first)

	recorder.Record(ctx, requests.Add(7))
	second := recorder.Drain()

	it.Then(t).Should(
		it.True(len(first) > 0),
		it.Equal(hexOf(first), kept),
		it.True(hexOf(second) != kept),
	)
}

// Edge case of a frozen environment, from
// specs/010-carrier-payload-drain-and-absorb/spec.md
func TestDrainDropsRowsOlderThanTheLateLimit(t *testing.T) {
	t.Parallel()

	timer := &testClock{at: exampleTime}
	recorder := isolated(t, unwatch.Config{}, timer)
	recorder.Record(context.Background(), requests.Add(1), errors.Add(1))
	timer.advance(25 * time.Hour)

	payload := recorder.Drain()

	it.Then(t).Should(
		it.True(payload == nil),
		it.Equal(recorder.Drops(), unwatch.Drops{Late: 2}),
	)
}

// Edge case of a time that no payload holds, from
// specs/010-carrier-payload-drain-and-absorb/spec.md
func TestCarrierRecorderDropsTimesBeyondThePayload(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	timer := &testClock{at: time.Date(2263, time.January, 1, 0, 0, 0, 0, time.UTC)}
	recorder := isolated(t, unwatch.Config{}, timer)
	recorder.Record(ctx, requests.Add(1))
	far := recorder.Drain()

	timer.set(exampleTime)
	recorder.Record(ctx, requests.Add(2))
	near := recorder.Drain()

	it.Then(t).Should(
		it.True(far == nil),
		it.Equal(recorder.Drops(), unwatch.Drops{Invalid: 1}),
		it.Seq(absorbed(t, near)).Equal("tenant:acme 09:05 1 2 0 0"),
	)
}

// exampleBody is the example payload of two rows without its check.
func exampleBody() []byte {
	return append(bytesOf("01 3c 02 81 bd a5 0e 03"), exampleSegment()[3:]...)
}

// recordedExample records the samples of the example segment, at 09:05 and one
// minute later.
func recordedExample(recorder *unwatch.Recorder, timer *testClock) {
	ctx, query := context.Background(), latency.By.Query
	recorder.Record(ctx,
		requests.Add(1), requests.Add(1), requests.Add(1), errors.Add(1),
		query.Observe(98), query.Observe(120), query.Observe(410),
	)
	timer.advance(time.Minute)
	recorder.Record(ctx, requests.Add(1), query.Observe(105))
}

// The bytes of version 1, from
// specs/010-carrier-payload-drain-and-absorb/data-model.md
func TestDrainWritesTheBytesOfVersionOne(t *testing.T) {
	t.Parallel()

	timer := &testClock{at: exampleTime}
	recorder := isolated(t, unwatch.Config{}, timer)
	recordedExample(recorder, timer)
	body := exampleBody()

	it.Then(t).Should(
		it.Equal(hexOf(checkOf(body)), "98 94 2b d3"),
		it.Equal(hexOf(recorder.Drain()), hexOf(sealed(body))),
	)
}

// recordedMinutesFrom is a carrier recorder that holds one row of requests in
// each of 20 minutes, but none before the minute of the given number.
func recordedMinutesFrom(t *testing.T, config unwatch.Config, first int) *unwatch.Recorder {
	t.Helper()

	timer := &testClock{at: exampleTime}
	recorder := isolated(t, config, timer)
	for i := range 20 {
		if i >= first {
			recorder.Record(context.Background(), requests.Add(int64(i+1)))
		}
		timer.advance(time.Minute)
	}

	return recorder
}

// Scenario 5.5 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestDrainKeepsTheNewestRowsWithinTheLimit(t *testing.T) {
	t.Parallel()

	reference := recordedMinutesFrom(t, unwatch.Config{}, 15).Drain()
	limited := recordedMinutesFrom(t, unwatch.Config{PayloadLimit: len(reference)}, 0)

	payload := limited.Drain()

	it.Then(t).Should(
		it.True(len(reference) > 0),
		it.Equal(hexOf(payload), hexOf(reference)),
		it.Equal(limited.Drops(), unwatch.Drops{Overflow: 15}),
		it.True(limited.Drain() == nil),
	)
}

// Scenario 5.5 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestDrainReturnsNothingWhenNoRowFits(t *testing.T) {
	t.Parallel()

	recorder := recordedMinutesFrom(t, unwatch.Config{PayloadLimit: 4}, 19)

	first, second := recorder.Drain(), recorder.Drain()

	it.Then(t).Should(
		it.True(first == nil),
		it.True(second == nil),
		it.Equal(recorder.Drops(), unwatch.Drops{Overflow: 1}),
	)
}

// Scenario 7.1 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestDrainOfADirectRecorderChangesNothing(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	carried := isolated(t, unwatch.Config{}, &testClock{at: exampleTime})
	for _, recorder := range []*unwatch.Recorder{f.recorder, carried} {
		recorder.Record(bound(acme()), requests.Add(1))
		recorder.Record(bound(globex()), requests.Add(2))
	}

	payload := f.recorder.Drain()

	it.Then(t).Should(
		it.True(payload == nil),
		it.Equal(f.recorder.Drops(), unwatch.Drops{}),
		it.Seq(flushedInto(t, f, acme(), globex())).Equal("tenant:acme 09:05 1 1 0 0", "tenant:globex 09:05 1 2 0 0"),
		it.True(len(carried.Drain()) > 0),
	)
}

// wrappedSink is a Sender of an application that holds a carrier sink.
type wrappedSink struct{ inner carrier.Sink }

func (w wrappedSink) Send(ctx context.Context, deliveries []unwatch.Delivery) ([]unwatch.Delivery, error) {
	return w.inner.Send(ctx, deliveries)
}

// Edge case of a sender that wraps the carrier sink, from
// specs/010-carrier-payload-drain-and-absorb/research.md
func TestDrainOfAWrappedCarrierSinkReturnsNothing(t *testing.T) {
	t.Parallel()

	schema, errSchema := recordedSchema()
	recorder, errRecorder := unwatch.NewRecorder(unwatch.Config{}, schema, wrappedSink{carrier.New()})
	it.Then(t).Must(it.Nil(errSchema), it.Nil(errRecorder))
	carried := isolated(t, unwatch.Config{}, &testClock{at: exampleTime})

	recorder.Record(bound(acme()), requests.Add(1))
	carried.Record(bound(acme()), requests.Add(1))

	it.Then(t).Should(
		it.True(recorder.Drain() == nil),
		it.True(len(carried.Drain()) > 0),
	)
}
