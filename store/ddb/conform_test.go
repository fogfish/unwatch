//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package ddb_test

import (
	"context"
	"strings"
	"testing"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/storetest"
	"github.com/fogfish/unwatch/store/ddb"
	"github.com/fogfish/unwatch/store/mem"
)

var _ unwatch.Store = (*ddb.Store)(nil)

// Scenario 3.1 from specs/005-dynamodb-store/spec.md and
// Scenario 3.2 from specs/009-cdk-construct-and-consolidator/spec.md
func TestStoreConforms(t *testing.T) {
	t.Parallel()

	storetest.Conform(t, func(t *testing.T) unwatch.Store {
		return opened(t, newStub())
	})
}

func written(t *testing.T, store unwatch.Store) (sizes []int, chunks []string) {
	t.Helper()

	for _, c := range []struct{ id, segment string }{
		{"4k9x02ma", strings.Repeat("a", 35)},
		{"b71qzz0e", strings.Repeat("b", 35)},
	} {
		size, err := store.Append(context.Background(), keyAt(t, 0, 0), segmentID(t, c.id), []byte(c.segment))
		it.Then(t).Should(it.Nil(err))
		sizes = append(sizes, size)
	}

	chunks, failures := drain(store.Range(context.Background(), acme(), 0, exampleTime(), exampleTime()))
	it.Then(t).Should(it.Seq(failures).BeEmpty())

	return sizes, chunks
}

// Scenario 3.2 from specs/005-dynamodb-store/spec.md and
// Scenario 3.3 from specs/009-cdk-construct-and-consolidator/spec.md
func TestStoresAgree(t *testing.T) {
	t.Parallel()

	memory, err := mem.New(unwatch.Config{})
	it.Then(t).Must(it.Nil(err))

	sizes, chunks := written(t, opened(t, newStub()))
	sizesInMemory, chunksInMemory := written(t, memory)
	want := "00apgx00 4k9x02ma=" + strings.Repeat("a", 35) + " b71qzz0e=" + strings.Repeat("b", 35)

	it.Then(t).Should(
		it.Seq(sizes).Equal(81, 124),
		it.Seq(sizesInMemory).Equal(81, 124),
		it.Seq(chunks).Equal(want),
		it.Seq(chunksInMemory).Equal(want),
	)
}
