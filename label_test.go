//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

// WiderOperations are Operations with a label appended.
type WiderOperations struct {
	Query  unwatch.Histogram
	Mutate unwatch.Histogram
	Delete unwatch.Histogram
}

// These declarations have no labels, so that Match gives "other".
var (
	bareRequests = gateway.CounterBy[Requests, struct{}](numRequests)
	bareStorage  = gateway.GaugeBy[Storage, struct{}](numStorage, unwatch.Byte)
)

func labelsOf(t *testing.T, schema unwatch.Schema, err error) []string {
	t.Helper()

	return streamsOf(t, schema, err, 1)[0].Labels()
}

// Scenario 3.1 from specs/001-schema-and-stream-identity/spec.md
func TestLabelIndexes(t *testing.T) {
	t.Parallel()

	schema, err := unwatch.NewSchema(latency)

	it.Then(t).Should(
		it.Seq(labelsOf(t, schema, err)).Equal("other", "query", "mutate"),
	)
}

// Scenario 3.2 from specs/001-schema-and-stream-identity/spec.md
func TestAppendedLabelKeepsIndexes(t *testing.T) {
	t.Parallel()

	appended, errAppended := unwatch.NewSchema(
		gateway.HistogramBy[Latency, WiderOperations](numLatency, unwatch.Millisecond),
	)
	original, errOriginal := unwatch.NewSchema(latency)

	it.Then(t).Should(
		it.Seq(labelsOf(t, appended, errAppended)).Equal("other", "query", "mutate", "delete"),
		it.Seq(labelsOf(t, original, errOriginal)).Equal("other", "query", "mutate"),
	)
}

// Scenario 3.3 from specs/001-schema-and-stream-identity/spec.md
func TestUndeclaredLabelHasIndexZero(t *testing.T) {
	t.Parallel()

	sample := latency.Match("delete").Observe(1)
	schema, err := unwatch.NewSchema(latency)

	labels := labelsOf(t, schema, err)

	it.Then(t).Should(
		it.Equal(sample.URN(), "urn:gateway:latency:other"),
	)
	it.Then(t).Must(it.True(len(labels) > 0))
	it.Then(t).Should(
		it.Equal(labels[0], "other"),
	)
}

func TestStreamWithoutLabelsListsOther(t *testing.T) {
	t.Parallel()

	schema, err := unwatch.NewSchema(requests)

	it.Then(t).Should(
		it.Seq(labelsOf(t, schema, err)).Equal("other"),
	)
}

func TestGaugeLabels(t *testing.T) {
	t.Parallel()

	declared := gateway.GaugeBy[Storage, struct {
		Used unwatch.Gauge
		Free unwatch.Gauge
	}](numStorage, unwatch.Byte)
	schema, err := unwatch.NewSchema(declared)

	it.Then(t).Should(
		it.Seq(labelsOf(t, schema, err)).Equal("other", "used", "free"),
		it.Equal(declared.By.Free.Observe(1).URN(), "urn:gateway:storage:free"),
	)
}

func TestLabelOfTag(t *testing.T) {
	t.Parallel()

	declared := gateway.CounterBy[Requests, struct {
		FraudCheck unwatch.Counter
		GiftCard   unwatch.Counter `unwatch:"gift-card"`
	}](numRequests)
	schema, err := unwatch.NewSchema(declared)

	it.Then(t).Should(
		it.Seq(labelsOf(t, schema, err)).Equal("other", "fraudcheck", "gift-card"),
		it.Equal(declared.By.GiftCard.URN(), "urn:gateway:requests:gift-card"),
		it.Equal(declared.Match("gift-card").URN(), "urn:gateway:requests:gift-card"),
		it.Equal(declared.Match("GiftCard").URN(), "urn:gateway:requests:other"),
	)
}

func TestRemovedLabelKeepsIndexes(t *testing.T) {
	t.Parallel()

	declared := gateway.HistogramBy[Latency, struct {
		_      unwatch.Histogram
		Mutate unwatch.Histogram
	}](numLatency, unwatch.Millisecond)
	schema, err := unwatch.NewSchema(declared)

	it.Then(t).Should(
		it.Seq(labelsOf(t, schema, err)).Equal("other", "", "mutate"),
		it.Equal(declared.Match("").URN(), "urn:gateway:latency:other"),
	)

	before := rowsOf(time.Minute, record{latency.By.Mutate.Observe(98), clock(9, 5, 0)})
	after := rowsOf(time.Minute, record{declared.By.Mutate.Observe(98), clock(9, 5, 0)})

	it.Then(t).Should(
		it.Equal(render(snapshot(after)), render(snapshot(before))),
	)
}

func TestCallerOwnsTheLabels(t *testing.T) {
	t.Parallel()

	schema, err := unwatch.NewSchema(calls)
	labels := labelsOf(t, schema, err)
	it.Then(t).Must(it.Equal(len(labels), 3))
	labels[1] = "changed"

	it.Then(t).Should(
		it.Seq(schema.Streams()[0].Labels()).Equal("other", "read", "write"),
		it.Equal(calls.By.Read.URN(), "urn:gateway:calls:read"),
	)
}

func TestStepsKeepTheLabels(t *testing.T) {
	t.Parallel()

	counter := calls.Unit(unwatch.Byte)
	gauge := gateway.GaugeBy[Storage, struct {
		Used unwatch.Gauge
	}](numStorage, unwatch.Byte).Heartbeat(time.Hour)
	schema, err := unwatch.NewSchema(counter, gauge)
	streams := streamsOf(t, schema, err, 2)

	it.Then(t).Should(
		it.Seq(streams[0].Labels()).Equal("other", "read", "write"),
		it.Equal(streams[0].Unit(), unwatch.Byte),
		it.Equal(counter.By.Write.URN(), "urn:gateway:calls:write"),
		it.Seq(streams[1].Labels()).Equal("other", "used"),
		it.Equal(streams[1].Heartbeat(), time.Hour),
		it.Equal(gauge.By.Used.URN(), "urn:gateway:storage:used"),
	)
}
