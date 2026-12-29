//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package mem_test

import (
	"context"
	stderrors "errors"
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/storetest"
	"github.com/fogfish/unwatch/store/mem"
)

var _ unwatch.Store = (*mem.Store)(nil)

// Scenario 3.1 from specs/005-dynamodb-store/spec.md
// Scenario 3.3 from specs/005-dynamodb-store/spec.md
// Scenario 3.4 from specs/005-dynamodb-store/spec.md
func TestStoreConforms(t *testing.T) {
	t.Parallel()

	storetest.Conform(t, func(t *testing.T) unwatch.Store {
		store, err := mem.New(unwatch.Config{})
		it.Then(t).Must(it.Nil(err))

		return store
	})
}

func TestNewRefusesQueue(t *testing.T) {
	t.Parallel()

	_, err := mem.New(unwatch.Config{Sink: unwatch.Queue})

	it.Then(t).Should(it.True(stderrors.Is(err, unwatch.ErrNotImplemented)))
}

func TestZeroStoreIsRefused(t *testing.T) {
	t.Parallel()

	at := time.Date(2026, 12, 28, 9, 5, 20, 0, time.UTC)
	archive := unwatch.Archive{ID: 0, Step: time.Minute, Page: time.Hour, Retention: 48 * time.Hour}
	slot, errSlot := archive.At(at)
	key, errKey := slot.Key(acme(), 0)
	id, errID := unwatch.NewSegmentID("4k9x02ma")
	it.Then(t).Must(it.Nil(errSlot), it.Nil(errKey), it.Nil(errID))

	var store mem.Store
	_, errAppend := store.Append(context.Background(), key, id, []byte("segment"))
	it.Then(t).Should(it.True(stderrors.Is(errAppend, unwatch.ErrInvalidConfig)))

	failures := 0
	for _, err := range store.Range(context.Background(), acme(), 0, at, at) {
		it.Then(t).Should(it.True(stderrors.Is(err, unwatch.ErrInvalidConfig)))
		failures++
	}
	it.Then(t).Should(it.Equal(failures, 1))
}
