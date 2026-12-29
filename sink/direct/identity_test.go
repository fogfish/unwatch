//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package direct_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/storetest"
)

// sendTimes sends the same page the given number of times and returns the ids.
func sendTimes(t *testing.T, f fixture, n int) []string {
	t.Helper()

	for range n {
		_, err := f.sink.Send(context.Background(), []unwatch.Delivery{deliveryOf(t, acme(), "one")})
		it.Then(t).Must(it.Nil(err))
	}

	ids := []string{}
	for _, update := range f.store.Updates() {
		ids = append(ids, update.ID.String())
	}

	return ids
}

func storedSegments(t *testing.T, store unwatch.Store) int {
	t.Helper()

	chunks, err := storedChunks(store, acme())
	it.Then(t).Must(it.Nil(err))

	segments := 0
	for _, chunk := range chunks {
		for range chunk.Segments() {
			segments++
		}
	}

	return segments
}

func distinct(texts ...string) int {
	seen := map[string]bool{}
	for _, text := range texts {
		seen[text] = true
	}

	return len(seen)
}

func memoryStore(t *testing.T) *storetest.Memory {
	t.Helper()

	memory, err := storetest.NewMemory(unwatch.Config{})
	it.Then(t).Must(it.Nil(err))

	return memory
}

func TestSegmentIDsAreEightCharactersAndDiffer(t *testing.T) {
	t.Parallel()

	ids := sendTimes(t, fixedSink(t), 20)

	it.Then(t).Must(it.Equal(len(ids), 20))
	it.Then(t).Should(it.Equal(distinct(ids...), 20))
	for _, id := range ids {
		it.Then(t).Should(
			it.Equal(len(id), 8),
			it.Equal(strings.Trim(id, "0123456789abcdefghijklmnopqrstuvwxyz"), ""),
		)
	}
}

// Scenario 5.4 from specs/006-recorder-and-direct-sink/spec.md
func TestSinksOfTwoEnvironmentsWriteTheirOwnSegments(t *testing.T) {
	t.Parallel()

	memory := memoryStore(t)
	config := unwatch.Config{Clock: fixedClock}
	first, second := sinkOver(t, memory, "env-1", config), sinkOver(t, memory, "env-2", config)

	ids := append(sendTimes(t, first, 2), sendTimes(t, second, 2)...)

	it.Then(t).Should(
		it.Equal(distinct(ids...), 4),
		it.Equal(storedSegments(t, memory), 4),
	)
}

// Scenario 5.5 from specs/006-recorder-and-direct-sink/spec.md
func TestSinkOfARestartedProcessOverwritesNothing(t *testing.T) {
	t.Parallel()

	memory, now := memoryStore(t), startedAt
	config := unwatch.Config{Clock: func() time.Time { return now }}
	before := sendTimes(t, sinkOver(t, memory, "env-1", config), 2)

	now = now.Add(time.Second)
	after := sendTimes(t, sinkOver(t, memory, "env-1", config), 2)

	it.Then(t).Should(
		it.Equal(distinct(append(before, after...)...), 4),
		it.Equal(storedSegments(t, memory), 4),
	)
}

func TestSegmentIDIsCalculated(t *testing.T) {
	t.Parallel()

	first := sendTimes(t, fixedSink(t), 1)
	second := sendTimes(t, fixedSink(t), 1)

	it.Then(t).Must(it.Equal(len(first), 1), it.Equal(len(second), 1))
	it.Then(t).Should(it.Equal(first[0], second[0]))
}
