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
	"fmt"
	"sync"
	"testing"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

// flushedInto flushes the fixture and returns what the databases hold.
func flushedInto(t *testing.T, f fixture, databases ...unwatch.Database) []string {
	t.Helper()

	err := f.recorder.Flush(context.Background())
	it.Then(t).Must(it.Nil(err))

	return f.stored(t, databases...)
}

// Scenario 2.1 from specs/006-recorder-and-direct-sink/spec.md
func TestBindingToTwoDatabasesRecordsInEach(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})

	f.recorder.Record(bound(acme(), globex()), requests.Add(1))

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, acme(), globex())).Equal(
			"tenant:acme 09:05 1 1 0 0", "tenant:globex 09:05 1 1 0 0",
		),
	)
}

// Scenario 2.2 from specs/006-recorder-and-direct-sink/spec.md
func TestNestedBindingReplacesTheOuterOne(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	outer := bound(acme())
	inner := unwatch.WithDatabase(outer, globex())

	f.recorder.Record(inner, requests.Add(1))
	f.recorder.Record(outer, requests.Add(2))

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, acme(), globex())).Equal(
			"tenant:acme 09:05 1 2 0 0", "tenant:globex 09:05 1 1 0 0",
		),
	)
}

// Scenario 2.3 from specs/006-recorder-and-direct-sink/spec.md
func TestDefaultDatabaseReceivesUnboundSamples(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{DefaultDatabase: globex()})

	f.recorder.Record(context.Background(), requests.Add(1))
	f.recorder.Record(bound(acme()), requests.Add(2))

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, acme(), globex())).Equal(
			"tenant:acme 09:05 1 2 0 0", "tenant:globex 09:05 1 1 0 0",
		),
	)
}

// Scenario 2.4 from specs/006-recorder-and-direct-sink/spec.md
func TestUnboundSampleWithoutDefaultIsDropped(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})

	f.recorder.Record(context.Background(), requests.Add(1))
	f.recorder.Record(bound(acme()), requests.Add(2))

	it.Then(t).Should(
		it.Equal(f.recorder.Drops(), unwatch.Drops{Unbound: 1}),
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:05 1 2 0 0"),
		it.Equal(len(f.store.Updates()), 1),
	)
}

func recordedConcurrently(f fixture, databases []unwatch.Database, times int) {
	var group sync.WaitGroup

	for i, db := range databases {
		group.Go(func() {
			ctx := bound(db)
			for range times {
				f.recorder.Record(ctx, requests.Add(int64(i+1)))
			}
		})
	}
	group.Wait()
}

// Scenario 2.5 from specs/006-recorder-and-direct-sink/spec.md
func TestDatabasesRecordingAtOnceStayApart(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	databases := tenants(8)
	want := []string{}
	for i, db := range databases {
		want = append(want, fmt.Sprintf("%s 09:05 1 %d 0 0", db, 100*(i+1)))
	}

	recordedConcurrently(f, databases, 100)

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, databases...)).Equal(want...),
	)
}

func TestDatabaseNamedTwiceReceivesTheSampleOnce(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})

	f.recorder.Record(bound(acme(), acme()), requests.Add(1))

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:05 1 1 0 0"),
	)
}

func TestZeroDatabaseInABindingIsIgnored(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})

	f.recorder.Record(bound(unwatch.Database{}, acme()), requests.Add(1))

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:05 1 1 0 0"),
		it.Equal(f.recorder.Drops(), unwatch.Drops{}),
	)
}

func TestBindingThatNamesNothingLeavesOnlyTheDefault(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{DefaultDatabase: globex()})
	outer := bound(acme())

	f.recorder.Record(unwatch.WithDatabase(outer), requests.Add(1))
	f.recorder.Record(unwatch.WithDatabase(outer, unwatch.Database{}), requests.Add(2))

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, acme(), globex())).Equal("tenant:globex 09:05 1 3 0 0"),
	)
}

func TestBindingThatNamesNothingWithoutADefaultIsUnbound(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})

	f.recorder.Record(unwatch.WithDatabase(bound(acme())), requests.Add(1))

	it.Then(t).Should(
		it.Equal(f.recorder.Drops(), unwatch.Drops{Unbound: 1}),
	)
}

func TestBindingDoesNotKeepTheSlice(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	databases := []unwatch.Database{acme()}
	ctx := unwatch.WithDatabase(context.Background(), databases...)
	databases[0] = globex()

	f.recorder.Record(ctx, requests.Add(1))

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, acme(), globex())).Equal("tenant:acme 09:05 1 1 0 0"),
	)
}

func TestBindingOfANilContextIsOfTheBackground(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	var none context.Context
	ctx := unwatch.WithDatabase(none, acme())
	it.Then(t).Must(it.True(ctx != nil))

	f.recorder.Record(ctx, requests.Add(1))

	it.Then(t).Should(
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:05 1 1 0 0"),
	)
}
