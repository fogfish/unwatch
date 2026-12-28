//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"fmt"
	"testing"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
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

	appended, errAppended := unwatch.NewSchema(latency.Labels("delete"))
	original, errOriginal := unwatch.NewSchema(latency)

	it.Then(t).Should(
		it.Seq(labelsOf(t, appended, errAppended)).Equal("other", "query", "mutate", "delete"),
		it.Seq(labelsOf(t, original, errOriginal)).Equal("other", "query", "mutate"),
	)
}

// Scenario 3.3 from specs/001-schema-and-stream-identity/spec.md
func TestUndeclaredLabelHasIndexZero(t *testing.T) {
	t.Parallel()

	sample := latency.With("delete").Observe(1)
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

	declared := storage.Labels("used", "free")
	schema, err := unwatch.NewSchema(declared)

	it.Then(t).Should(
		it.Seq(labelsOf(t, schema, err)).Equal("other", "used", "free"),
		it.Equal(declared.With("free").Observe(1).URN(), "urn:gateway:storage:free"),
	)
}

func TestLabelsAreCopied(t *testing.T) {
	t.Parallel()

	values := []string{"read", "write"}
	declared := requests.Labels(values...)
	values[0] = "changed"

	schema, err := unwatch.NewSchema(declared)
	labels := labelsOf(t, schema, err)
	it.Then(t).Must(it.Equal(len(labels), 3))
	labels[1] = "changed"

	it.Then(t).Should(
		it.Seq(schema.Streams()[0].Labels()).Equal("other", "read", "write"),
		it.Equal(declared.URN("read"), "urn:gateway:requests:read"),
	)
}

func TestDerivedDeclarationsShareNoLabels(t *testing.T) {
	t.Parallel()

	base := requests.Labels("a").Labels("b").Labels("c")
	first := base.Labels("x")
	second := base.Labels("y")

	schemaFirst, errFirst := unwatch.NewSchema(first)
	schemaSecond, errSecond := unwatch.NewSchema(second)

	it.Then(t).Should(
		it.Seq(labelsOf(t, schemaFirst, errFirst)).Equal("other", "a", "b", "c", "x"),
		it.Seq(labelsOf(t, schemaSecond, errSecond)).Equal("other", "a", "b", "c", "y"),
	)
}

func TestManyAppendedLabelsKeepIndexes(t *testing.T) {
	t.Parallel()

	declared := latency
	expected := []string{"other", "query", "mutate"}

	for i := range 100 {
		label := fmt.Sprintf("op%d", i)
		declared = declared.Labels(label)
		expected = append(expected, label)

		schema, err := unwatch.NewSchema(declared)

		it.Then(t).Must(
			it.Seq(labelsOf(t, schema, err)).Equal(expected...),
		)
	}
}
