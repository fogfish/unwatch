//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package storetest_test

import (
	"context"
	stderrors "errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/fogfish/faults"
	"github.com/fogfish/gold"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/storetest"
	"github.com/fogfish/unwatch/store/mem"
)

type Tenant struct{}

const failure = faults.Type("store failed")

var observedAt = time.Unix(1798448720, 0).UTC()

func tenant() unwatch.Database {
	return unwatch.DB(gold.ToIRI[Tenant]("acme"))
}

func observed(t *testing.T) (*storetest.Observer, unwatch.Store) {
	t.Helper()

	memory, err := mem.New(unwatch.Config{})
	it.Then(t).Must(it.Nil(err))

	return storetest.Observe(memory), memory
}

func keyOf(t *testing.T, chunk int) unwatch.PageKey {
	t.Helper()

	archive := unwatch.Archive{ID: 0, Step: time.Minute, Page: time.Hour, Retention: 48 * time.Hour}
	slot, errSlot := archive.At(observedAt)
	key, errKey := slot.Key(tenant(), chunk)
	it.Then(t).Must(it.Nil(errSlot), it.Nil(errKey))

	return key
}

func idOf(t *testing.T) unwatch.SegmentID {
	t.Helper()

	id, err := unwatch.NewSegmentID("4k9x02ma")
	it.Then(t).Must(it.Nil(err))

	return id
}

func segments(t *testing.T, store unwatch.Store) []string {
	t.Helper()

	held := []string{}
	for chunk, err := range store.Range(context.Background(), tenant(), 0, observedAt, observedAt) {
		it.Then(t).Must(it.Nil(err))
		for _, segment := range chunk.Segments() {
			held = append(held, string(segment))
		}
	}

	return held
}

func TestObserverPassesThrough(t *testing.T) {
	t.Parallel()

	observer, memory := observed(t)
	key, id := keyOf(t, 0), idOf(t)

	size, err := observer.Append(context.Background(), key, id, []byte("payload"))
	updates := observer.Updates()

	it.Then(t).Should(
		it.Nil(err),
		it.Greater(size, 0),
		it.Seq(segments(t, memory)).Equal("payload"),
		it.Seq(segments(t, observer)).Equal("payload"),
		it.Equal(observer.Peak(), 1),
	)
	it.Then(t).Must(it.Equal(len(updates), 1))
	it.Then(t).Should(
		it.Equal(updates[0].Key, key),
		it.Equal(updates[0].ID, id),
		it.Equal(string(updates[0].Segment), "payload"),
	)
}

func answering(apply bool, err error) storetest.Plan {
	return func(context.Context, storetest.Update) (bool, error) {
		return apply, err
	}
}

type scripted struct {
	plan    storetest.Plan
	written bool
	failed  error
}

func scripts() map[string]scripted {
	return map[string]scripted{
		"applies":            {answering(true, nil), true, nil},
		"fails":              {answering(false, failure), false, failure},
		"applies and fails":  {answering(true, failure), true, failure},
		"neither":            {answering(false, nil), false, nil},
		"passes without one": {nil, true, nil},
	}
}

func TestObserverFollowsThePlan(t *testing.T) {
	t.Parallel()

	for name, c := range scripts() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			observer, memory := observed(t)
			observer.Script(answering(false, failure))
			observer.Script(c.plan)

			size, err := observer.Append(context.Background(), keyOf(t, 0), idOf(t), []byte("payload"))

			it.Then(t).Should(
				it.True(stderrors.Is(err, c.failed)),
				it.Equal(size > 0, c.written && c.failed == nil),
				it.Equal(len(segments(t, memory)) == 1, c.written),
				it.Equal(len(observer.Updates()), 1),
			)
		})
	}
}

func TestObserverReturnsTheErrorOfTheStore(t *testing.T) {
	t.Parallel()

	observer, _ := observed(t)

	size, err := observer.Append(context.Background(), unwatch.PageKey{}, idOf(t), []byte("payload"))

	it.Then(t).Should(
		it.True(stderrors.Is(err, unwatch.ErrInvalidKey)),
		it.Equal(size, 0),
		it.Equal(len(observer.Updates()), 1),
	)
}

func TestObserverCopiesTheBytes(t *testing.T) {
	t.Parallel()

	observer, _ := observed(t)
	segment := []byte("payload")
	_, err := observer.Append(context.Background(), keyOf(t, 0), idOf(t), segment)
	segment[0] = 'x'

	first := observer.Updates()
	it.Then(t).Must(it.Nil(err), it.Equal(len(first), 1))
	first[0].Segment[1] = 'x'

	it.Then(t).Should(it.Equal(string(observer.Updates()[0].Segment), "payload"))
}

func blocking(release <-chan struct{}) storetest.Plan {
	return func(ctx context.Context, _ storetest.Update) (bool, error) {
		select {
		case <-release:
			return true, nil
		case <-ctx.Done():
			return false, ctx.Err()
		}
	}
}

func appendsAtOnce(ctx context.Context, store unwatch.Store, key unwatch.PageKey, id unwatch.SegmentID, n int) func() []error {
	var group sync.WaitGroup

	failed := make([]error, n)
	for i := range n {
		group.Go(func() { _, failed[i] = store.Append(ctx, key, id, []byte("payload")) })
	}

	return func() []error {
		group.Wait()
		return failed
	}
}

func TestObserverPlanBlocksOnAChannel(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		observer, memory := observed(t)
		release := make(chan struct{})
		observer.Script(blocking(release))

		wait := appendsAtOnce(context.Background(), observer, keyOf(t, 0), idOf(t), 3)
		synctest.Wait()
		running, before := observer.Peak(), len(segments(t, memory))
		close(release)

		it.Then(t).Should(
			it.Equal(running, 3),
			it.Equal(before, 0),
			it.Seq(wait()).Equal(nil, nil, nil),
			it.Equal(len(segments(t, memory)), 1),
			it.Equal(observer.Peak(), 3),
			it.Equal(len(observer.Updates()), 3),
		)
	})
}

func TestObserverPlanBlocksUntilTheContextIsDone(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		observer, memory := observed(t)
		observer.Script(blocking(nil))
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		start := time.Now()
		_, err := observer.Append(ctx, keyOf(t, 0), idOf(t), []byte("payload"))

		it.Then(t).Should(
			it.True(stderrors.Is(err, context.DeadlineExceeded)),
			it.Equal(time.Since(start), time.Second),
			it.Equal(len(segments(t, memory)), 0),
		)
	})
}

func TestObserverIsSafeForConcurrentUse(t *testing.T) {
	t.Parallel()

	observer, memory := observed(t)

	wait := appendsAtOnce(context.Background(), observer, keyOf(t, 0), idOf(t), 32)
	for range 32 {
		observer.Updates()
		observer.Peak()
	}

	it.Then(t).Should(
		it.Seq(wait()).Equal(make([]error, 32)...),
		it.Equal(len(observer.Updates()), 32),
		it.Greater(observer.Peak(), 0),
		it.Equal(len(segments(t, memory)), 1),
	)
}
