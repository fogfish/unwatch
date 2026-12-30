//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"context"
	stderrors "errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/storetest"
	"github.com/fogfish/unwatch/sink/direct"
	"github.com/fogfish/unwatch/store/mem"
)

// recordedInMinutes records one row in each of the minutes that follow, with
// the values 1, 2 and so on.
func recordedInMinutes(ctx context.Context, f fixture, minutes int) {
	for i := range minutes {
		f.recorder.Record(ctx, requests.Add(int64(i+1)))
		f.clock.advance(time.Minute)
	}
}

// keptFirst records the samples and fails their flush.
func keptFirst(t *testing.T, ctx context.Context, f fixture, samples ...unwatch.Sample) {
	t.Helper()

	f.store.Script(failing(false))
	f.recorder.Record(ctx, samples...)
	err := f.recorder.Flush(context.Background())
	it.Then(t).Must(it.True(stderrors.Is(err, errStoreFailed)))
	f.store.Script(nil)
}

// Scenario 4.1 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderDropsTheOldestRowsBeyondTheCap(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{MemoryCap: 3})
	recordedInMinutes(bound(acme()), f, 5)

	lines := flushedInto(t, f, acme())

	it.Then(t).Should(
		it.Seq(lines).Equal(
			"tenant:acme 09:07 1 3 0 0", "tenant:acme 09:08 1 4 0 0", "tenant:acme 09:09 1 5 0 0",
		),
		it.Equal(f.recorder.Drops(), unwatch.Drops{Overflow: 2}),
	)
}

// Scenario 4.2 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderDropsAKeptSegmentAsAWhole(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{MemoryCap: 3})
	ctx := bound(acme())
	keptFirst(t, ctx, f, requests.Add(1), errors.Add(1))

	f.clock.advance(time.Minute)
	f.recorder.Record(ctx, requests.Add(2))
	within := f.recorder.Drops().Overflow
	f.clock.advance(time.Minute)
	f.recorder.Record(ctx, requests.Add(3))

	it.Then(t).Should(
		it.Equal(within, 0),
		it.Equal(f.recorder.Drops(), unwatch.Drops{Overflow: 2}),
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:06 1 2 0 0", "tenant:acme 09:07 1 3 0 0"),
		it.Equal(len(f.store.Updates()), 2),
	)
}

func TestRecorderDropsARowBeforeAnEquallyOldSegment(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{MemoryCap: 2})
	ctx := bound(acme())
	keptFirst(t, ctx, f, requests.Add(1))

	f.recorder.Record(ctx, errors.Add(1), storage.Observe(7))
	lines := flushedInto(t, f, acme())

	it.Then(t).Should(
		it.Equal(f.recorder.Drops(), unwatch.Drops{Overflow: 1}),
		it.Equal(len(lines), 2),
		it.True(slices.Contains(lines, "tenant:acme 09:05 1 1 0 0")),
	)
}

// failingWhenReleased holds every update and then fails it.
func failingWhenReleased(release <-chan struct{}) storetest.Plan {
	return func(ctx context.Context, update storetest.Update) (bool, error) {
		if _, err := holding(release)(ctx, update); err != nil {
			return false, err
		}

		return false, errStoreFailed
	}
}

// failedWhileRecording holds a flush of two rows, records in three more minutes
// and then fails the flush. It returns the rows dropped while it was held.
func failedWhileRecording(ctx context.Context, f fixture) uint64 {
	release := make(chan struct{})
	f.store.Script(failingWhenReleased(release))
	f.recorder.Record(ctx, requests.Add(1), errors.Add(1))
	f.clock.advance(2 * time.Minute)

	wait := f.recorder.FlushIfDue(ctx)
	synctest.Wait()
	recordedInMinutes(ctx, f, 3)
	during := f.recorder.Drops().Overflow
	close(release)
	wait()
	f.store.Script(nil)

	return during
}

func TestRecorderDoesNotTouchRowsBeingSent(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := recording(t, unwatch.Config{MemoryCap: 3})

		during := failedWhileRecording(bound(acme()), f)

		it.Then(t).Should(
			it.Equal(during, 0),
			it.Equal(f.recorder.Drops(), unwatch.Drops{Overflow: 2}),
			it.Seq(flushedInto(t, f, acme())).Equal(
				"tenant:acme 09:07 1 1 0 0", "tenant:acme 09:08 1 2 0 0", "tenant:acme 09:09 1 3 0 0",
			),
			it.Equal(len(f.store.Updates()), 2),
		)
	})
}

func TestRecorderDropsNeverGoDown(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{MemoryCap: 1})
	ctx := bound(acme())
	recordedInMinutes(ctx, f, 2)

	first, second := f.recorder.Drops(), f.recorder.Drops()
	flushedInto(t, f, acme())
	third := f.recorder.Drops()
	recordedInMinutes(ctx, f, 2)

	it.Then(t).Should(
		it.Equal(first, unwatch.Drops{Overflow: 1}),
		it.Equal(second, first),
		it.Equal(third, first),
		it.Equal(f.recorder.Drops(), unwatch.Drops{Overflow: 2}),
	)
}

// Scenario 4.3 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderDropsWhatIsOlderThanTheLateLimit(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	ctx := bound(acme())
	keptFirst(t, ctx, f, requests.Add(1), errors.Add(1))
	f.clock.advance(time.Minute)
	f.recorder.Record(ctx, requests.Add(3))

	f.clock.advance(25 * time.Hour)
	f.recorder.Record(ctx, requests.Add(4))
	lines := flushedInto(t, f, acme())

	it.Then(t).Should(
		it.Equal(f.recorder.Drops(), unwatch.Drops{Late: 3}),
		it.Equal(len(f.store.Updates()), 2),
		it.Seq(lines).Equal("tenant:acme 10:06 1 4 0 0"),
	)
}

func TestRecorderSendsARowExactlyTheLateLimitOld(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		age     time.Duration
		updates int
		late    uint64
	}{
		{24 * time.Hour, 1, 0},
		{24*time.Hour + time.Nanosecond, 0, 1},
	} {
		f := recording(t, unwatch.Config{})
		f.recorder.Record(bound(acme()), requests.Add(1))
		f.clock.set(clock(9, 5, 0).Add(c.age))
		err := f.recorder.Flush(context.Background())

		it.Then(t).Should(
			it.Nil(err),
			it.Equal(len(f.store.Updates()), c.updates),
			it.Equal(f.recorder.Drops().Late, c.late),
		)
	}
}

// Scenario 4.4 from specs/006-recorder-and-direct-sink/spec.md
func TestRecorderCountsInvalidAndUndeclaredSamples(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})

	f.recorder.Record(bound(acme()), requests.Add(1), requests.Add(-1), unlisted.Add(1), errors.Add(2))

	it.Then(t).Should(
		it.Equal(f.recorder.Drops(), unwatch.Drops{Invalid: 1, Undeclared: 1}),
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:05 1 1 0 0", "tenant:acme 09:05 2 2 0 0"),
	)
}

type refusedRecorder struct {
	config unwatch.Config
	schema unwatch.Schema
	sender unwatch.Sender
	named  string
}

func refusedRecorders(t *testing.T) []refusedRecorder {
	t.Helper()

	memory, errMemory := mem.New(unwatch.Config{})
	sink, errSink := direct.New(memory, "env-1", unwatch.Config{})
	schema, errSchema := recordedSchema()
	it.Then(t).Must(it.Nil(errMemory), it.Nil(errSink), it.Nil(errSchema))

	return []refusedRecorder{
		{unwatch.Config{MemoryCap: -1}, schema, sink, "MemoryCap"},
		{unwatch.Config{}, unwatch.Schema{}, sink, "schema"},
		{unwatch.Config{}, schema, nil, "sender"},
	}
}

// Scenario 4.5 from specs/006-recorder-and-direct-sink/spec.md
func TestNewRecorderRefusesWhatIsNotValid(t *testing.T) {
	t.Parallel()

	for _, c := range refusedRecorders(t) {
		recorder, err := unwatch.NewRecorder(c.config, c.schema, c.sender)

		it.Then(t).Must(it.True(stderrors.Is(err, unwatch.ErrInvalidConfig)))
		it.Then(t).Should(
			it.String(err.Error()).Contain(c.named),
			it.True(recorder == nil),
		)
	}
}

func TestNewRecorderRefusesQueueMode(t *testing.T) {
	t.Parallel()

	valid := refusedRecorders(t)[0]
	recorder, err := unwatch.NewRecorder(unwatch.Config{Sink: unwatch.Queue}, valid.schema, valid.sender)

	it.Then(t).Must(it.True(stderrors.Is(err, unwatch.ErrNotImplemented)))
	it.Then(t).Should(
		it.String(err.Error()).Contain("queue mode"),
		it.True(recorder == nil),
	)
}

func TestSampleWithSeveralFaultsCountsOnce(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	unbound := context.Background()

	f.recorder.Record(unbound, requests.Add(-1))
	f.recorder.Record(unbound, unlisted.Add(1))
	f.recorder.Record(unbound, unlisted.Add(-1))
	f.recorder.Record(unbound, requests.Add(1))

	it.Then(t).Should(
		it.Equal(f.recorder.Drops(), unwatch.Drops{Invalid: 2, Undeclared: 1, Unbound: 1}),
	)
}

func TestStreamOfAnotherTypeIsUndeclared(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	other := gateway.Gauge[Unlisted](numRequests, unwatch.Item)

	f.recorder.Record(bound(acme()), other.Observe(1))

	it.Then(t).Should(
		it.Equal(f.recorder.Drops(), unwatch.Drops{Undeclared: 1}),
	)
}

func TestSampleAtATimeWithoutAPageIsInvalid(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	f.clock.set(time.Unix(-1, 0))

	f.recorder.Record(bound(acme()), requests.Add(1))
	err := f.recorder.Flush(context.Background())

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(f.recorder.Drops(), unwatch.Drops{Invalid: 1}),
		it.Equal(len(f.store.Updates()), 0),
	)
}

func TestClockThatGoesBackwardsFailsNothing(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	ctx := bound(acme())
	f.recorder.Record(ctx, requests.Add(1))

	f.clock.set(clock(9, 3, 0))
	f.recorder.Record(ctx, requests.Add(2))

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:03 1 2 0 0", "tenant:acme 09:05 1 1 0 0"),
	)
}

func TestNilRecorderDoesNothing(t *testing.T) {
	t.Parallel()

	var recorder *unwatch.Recorder
	ctx := context.Background()

	recorder.Record(bound(acme()), requests.Add(1))
	wait := recorder.FlushIfDue(ctx)
	it.Then(t).Must(it.True(wait != nil))
	wait()
	recorder.FlushIfEveryCall(ctx)
	err := recorder.Flush(ctx)

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(recorder.Drops(), unwatch.Drops{}),
	)
}

func TestRecordersWithoutAnArchiveHaveNoPayload(t *testing.T) {
	t.Parallel()

	var missing *unwatch.Recorder
	var zero unwatch.Recorder

	missing.Absorb(acme(), validPayload())
	zero.Absorb(acme(), validPayload())

	it.Then(t).Should(
		it.True(missing.Drain() == nil),
		it.Equal(missing.Drops(), unwatch.Drops{}),
		it.True(zero.Drain() == nil),
		it.Equal(zero.Drops(), unwatch.Drops{Refused: 1}),
	)
}

func TestZeroRecorderDropsEverythingAsInvalid(t *testing.T) {
	t.Parallel()

	var recorder unwatch.Recorder
	ctx := context.Background()

	recorder.Record(bound(acme()), requests.Add(1), requests.Add(2))
	recorder.FlushIfDue(ctx)()
	recorder.FlushIfEveryCall(ctx)
	err := recorder.Flush(ctx)

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(recorder.Drops(), unwatch.Drops{Invalid: 2}),
	)
}
