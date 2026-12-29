//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package storetest

import (
	"context"
	"iter"
	"slices"
	"sync"
	"time"

	"github.com/fogfish/unwatch"
)

// Update is one call of Append, as an Observer received it.
type Update struct {
	// Key is where the segment was to be written.
	Key unwatch.PageKey
	// ID is the name of the segment.
	ID unwatch.SegmentID
	// Segment holds a copy of the bytes, which the holder owns.
	Segment []byte
}

func (update Update) clone() Update {
	update.Segment = slices.Clone(update.Segment)
	return update
}

// Plan decides what becomes of an update: whether the observed store is written,
// and which error the caller receives. It may block, on a channel or until the
// context is done.
type Plan func(ctx context.Context, update Update) (apply bool, err error)

func passes(context.Context, Update) (bool, error) {
	return true, nil
}

// Observer is a store that records the updates of another one and can fail or
// delay them. It implements unwatch.Store and is safe for concurrent use.
type Observer struct {
	store   unwatch.Store
	mutex   sync.Mutex
	plan    Plan
	updates []Update
	running int
	peak    int
}

// Observe returns an observer of the store, which passes every call through.
func Observe(store unwatch.Store) *Observer {
	return &Observer{store: store}
}

// Script sets the plan of the updates that follow. A nil plan passes them
// through.
func (observer *Observer) Script(plan Plan) {
	observer.mutex.Lock()
	defer observer.mutex.Unlock()

	observer.plan = plan
}

// Updates returns every attempt to append, in the order of arrival. The caller
// owns the result.
func (observer *Observer) Updates() []Update {
	observer.mutex.Lock()
	defer observer.mutex.Unlock()

	updates := make([]Update, 0, len(observer.updates))
	for _, update := range observer.updates {
		updates = append(updates, update.clone())
	}

	return updates
}

// Peak returns the most calls of Append that ran at once.
func (observer *Observer) Peak() int {
	observer.mutex.Lock()
	defer observer.mutex.Unlock()

	return observer.peak
}

// Append records the update and follows the plan. It writes the observed store
// if the plan says so, and returns size 0 with the error of the plan, or else
// what the observed store returned.
func (observer *Observer) Append(ctx context.Context, key unwatch.PageKey, id unwatch.SegmentID, segment []byte) (int, error) {
	update := Update{Key: key, ID: id, Segment: segment}.clone()
	plan := observer.enter(update)
	defer observer.leave()

	size, errStore := 0, error(nil)
	apply, errPlan := plan(ctx, update.clone())
	if apply {
		size, errStore = observer.store.Append(ctx, key, id, segment)
	}

	if errPlan != nil {
		return 0, errPlan
	}

	return size, errStore
}

// Range yields the chunks of the observed store.
func (observer *Observer) Range(ctx context.Context, db unwatch.Database, archive int, from, to time.Time) iter.Seq2[unwatch.Chunk, error] {
	return observer.store.Range(ctx, db, archive, from, to)
}

func (observer *Observer) enter(update Update) Plan {
	observer.mutex.Lock()
	defer observer.mutex.Unlock()

	observer.updates = append(observer.updates, update)
	observer.running++
	observer.peak = max(observer.peak, observer.running)

	if observer.plan == nil {
		return passes
	}

	return observer.plan
}

func (observer *Observer) leave() {
	observer.mutex.Lock()
	defer observer.mutex.Unlock()

	observer.running--
}
