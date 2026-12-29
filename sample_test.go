//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"math"
	"testing"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

func sampled(t *testing.T, sample unwatch.Sample, urn string, value int64, valid bool) {
	t.Helper()

	it.Then(t).Should(
		it.Equal(sample.URN(), urn),
		it.Equal(sample.Value(), value),
		it.Equal(sample.Valid(), valid),
	)
}

// Scenario 4.1 from specs/001-schema-and-stream-identity/spec.md
func TestSampleOfCounter(t *testing.T) {
	t.Parallel()

	sampled(t, requests.Add(1), "urn:gateway:requests", 1, true)
}

// Scenario 4.2 from specs/001-schema-and-stream-identity/spec.md
func TestSampleOfLabel(t *testing.T) {
	t.Parallel()

	sampled(t, latency.By.Query.Observe(105), "urn:gateway:latency:query", 105, true)
}

// Scenario 4.3 from specs/001-schema-and-stream-identity/spec.md
func TestSampleWithoutLabel(t *testing.T) {
	t.Parallel()

	sampled(t, latency.Observe(105), "urn:gateway:latency", 105, true)
}

// Scenario 4.4 from specs/001-schema-and-stream-identity/spec.md
func TestSampleOfUndeclaredLabel(t *testing.T) {
	t.Parallel()

	sampled(t, latency.Match("delete").Observe(105), "urn:gateway:latency:other", 105, true)
}

// Scenario 4.5 from specs/001-schema-and-stream-identity/spec.md
func TestNegativeValueIsInvalid(t *testing.T) {
	t.Parallel()

	sampled(t, requests.Add(-1), "urn:gateway:requests", -1, false)
	sampled(t, latency.Observe(-1), "urn:gateway:latency", -1, false)
}

// Scenario 4.6 from specs/001-schema-and-stream-identity/spec.md
func TestNegativeGaugeIsValid(t *testing.T) {
	t.Parallel()

	sampled(t, storage.Observe(-1), "urn:gateway:storage", -1, true)
}

func TestZeroValueIsValid(t *testing.T) {
	t.Parallel()

	sampled(t, requests.Add(0), "urn:gateway:requests", 0, true)
	sampled(t, latency.Observe(0), "urn:gateway:latency", 0, true)
	sampled(t, storage.Observe(0), "urn:gateway:storage", 0, true)
}

func TestExtremeValuesAreKept(t *testing.T) {
	t.Parallel()

	sampled(t, requests.Add(math.MaxInt64), "urn:gateway:requests", math.MaxInt64, true)
	sampled(t, requests.Add(math.MinInt64), "urn:gateway:requests", math.MinInt64, false)
	sampled(t, storage.Observe(math.MinInt64), "urn:gateway:storage", math.MinInt64, true)
}

func TestSelectionWithoutDeclaredLabel(t *testing.T) {
	t.Parallel()

	sampled(t, bareRequests.Match("query").Add(1), "urn:gateway:requests:other", 1, true)
	sampled(t, bareStorage.Match("").Observe(1), "urn:gateway:storage:other", 1, true)
	sampled(t, latency.Match("").Observe(1), "urn:gateway:latency:other", 1, true)
}

func TestSampleWithoutStream(t *testing.T) {
	t.Parallel()

	sampled(t, unwatch.Sample{}, "", 0, false)
	sampled(t, unwatch.Counter{}.Add(1), "", 1, false)
	sampled(t, unwatch.Gauge{}.Observe(1), "", 1, false)
	sampled(t, unwatch.Histogram{}.Observe(1), "", 1, false)
	sampled(t, unwatch.LabelledCounter[Gateway, Calls, Access]{}.By.Read.Add(1), "", 1, false)
	it.Then(t).Should(it.Equal(unwatch.Counter{}.URN(), ""))
}

func TestZeroDeclaration(t *testing.T) {
	t.Parallel()

	counter := unwatch.CounterStream[Gateway, Requests]{}
	gauge := unwatch.GaugeStream[Gateway, Storage]{}
	histogram := unwatch.HistogramStream[Gateway, Latency]{}

	it.Then(t).Should(
		it.Equal(counter.URN(), "urn:gateway:requests"),
		it.Equal(gauge.URN(), "urn:gateway:storage"),
		it.Equal(histogram.URN(), "urn:gateway:latency"),
	)
	sampled(t, counter.Add(-1), "urn:gateway:requests", -1, false)
	sampled(t, unwatch.LabelledCounter[Gateway, Requests, struct{}]{}.Match("query").Add(1), "urn:gateway:requests:other", 1, true)
	sampled(t, unwatch.LabelledGauge[Gateway, Storage, struct{}]{}.Match("query").Observe(-1), "urn:gateway:storage:other", -1, true)
	sampled(t, unwatch.LabelledHistogram[Gateway, Latency, struct{}]{}.Match("query").Observe(1), "urn:gateway:latency:other", 1, true)
}

func TestSampleOfTypeWithoutName(t *testing.T) {
	t.Parallel()

	declared := gateway.CounterBy[[]string, Access](1)

	it.Then(t).Should(
		it.Equal(declared.URN(), ""),
		it.Equal(declared.By.Read.URN(), ""),
	)
	sampled(t, declared.Add(1), "", 1, true)
	sampled(t, declared.Match("query").Add(1), "", 1, true)
}
