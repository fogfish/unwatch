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

// Scenario 1.2 from specs/001-schema-and-stream-identity/spec.md
func TestURNOfDeclaredLabel(t *testing.T) {
	t.Parallel()

	it.Then(t).Should(
		it.Equal(latency.URN("query"), "urn:gateway:latency:query"),
	)
}

// Scenario 1.3 from specs/001-schema-and-stream-identity/spec.md
func TestURNWithoutLabel(t *testing.T) {
	t.Parallel()

	it.Then(t).Should(
		it.Equal(latency.URN(), "urn:gateway:latency"),
	)
}

// Scenario 1.4 from specs/001-schema-and-stream-identity/spec.md
func TestURNOfUndeclaredLabel(t *testing.T) {
	t.Parallel()

	for name, values := range map[string][]string{
		"undeclared":   {"delete"},
		"empty":        {""},
		"two values":   {"query", "mutate"},
		"another case": {"Query"},
		"a urn":        {"urn:a:b"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			it.Then(t).Should(
				it.Equal(latency.URN(values...), "urn:gateway:latency:other"),
			)
		})
	}
}

// Scenario 1.5 from specs/001-schema-and-stream-identity/spec.md
func TestStepsLeaveTheOriginalUnchanged(t *testing.T) {
	t.Parallel()

	labelled := latency.Labels("delete")
	written := requests.Unit(unwatch.Byte)
	beating := storage.Heartbeat(time.Hour)

	it.Then(t).Should(
		it.Equal(labelled.URN("delete"), "urn:gateway:latency:delete"),
		it.Equal(latency.URN("delete"), "urn:gateway:latency:other"),
	)

	before, errBefore := unwatch.NewSchema(requests, storage)
	after, errAfter := unwatch.NewSchema(written, beating)
	original := streamsOf(t, before, errBefore, 2)
	derived := streamsOf(t, after, errAfter, 2)

	it.Then(t).Should(
		it.Equal(original[0].Unit(), unwatch.Item),
		it.Equal(derived[0].Unit(), unwatch.Byte),
		it.Equal(original[1].Heartbeat(), 24*time.Hour),
		it.Equal(derived[1].Heartbeat(), time.Hour),
	)
}
