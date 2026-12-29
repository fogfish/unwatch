//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package storetest_test

import (
	stderrors "errors"
	"testing"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/storetest"
)

// Scenario 3.1 from specs/005-dynamodb-store/spec.md
// Scenario 3.3 from specs/005-dynamodb-store/spec.md
// Scenario 3.4 from specs/005-dynamodb-store/spec.md
func TestMemoryConforms(t *testing.T) {
	t.Parallel()

	storetest.Conform(t, func(t *testing.T) unwatch.Store {
		store, err := storetest.NewMemory(unwatch.Config{})
		it.Then(t).Must(it.Nil(err))

		return store
	})
}

func TestMemoryRefusesQueue(t *testing.T) {
	t.Parallel()

	_, err := storetest.NewMemory(unwatch.Config{Sink: unwatch.Queue})

	it.Then(t).Should(it.True(stderrors.Is(err, unwatch.ErrNotImplemented)))
}
