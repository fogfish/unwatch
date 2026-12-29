//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	stderrors "errors"
	"testing"
	"time"

	"github.com/fogfish/gold"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

func acme() unwatch.Database {
	return unwatch.DB(gold.ToIRI[Tenant]("acme"))
}

func exampleSlot(t *testing.T) unwatch.Slot {
	t.Helper()

	slot, err := finest().At(exampleTime)
	it.Then(t).Must(it.Nil(err))

	return slot
}

func TestKeyOfTheExampleItem(t *testing.T) {
	t.Parallel()

	key, err := exampleSlot(t).Key(acme(), 0)

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(key.Database(), acme()),
		it.Equal(key.SortKey(), "00apgx00"),
		it.Equal(key.Expiry(), time.Unix(1798624800, 0).UTC()),
	)
}

func TestKeyOfChunks(t *testing.T) {
	t.Parallel()

	slot := exampleSlot(t)
	first, errFirst := slot.Key(acme(), 0)
	last, errLast := slot.Key(acme(), 1295)

	it.Then(t).Should(
		it.Nil(errFirst),
		it.Nil(errLast),
		it.Equal(last.SortKey(), "00apgxzz"),
		it.True(first != last),
	)
}

type refusedKey struct {
	slot  unwatch.Slot
	db    unwatch.Database
	chunk int
	want  error
}

func refusedKeys(t *testing.T) map[string]refusedKey {
	t.Helper()

	slot := exampleSlot(t)

	return map[string]refusedKey{
		"zero database":    {slot, unwatch.Database{}, 0, unwatch.ErrInvalidKey},
		"zero slot":        {unwatch.Slot{}, acme(), 0, unwatch.ErrInvalidKey},
		"negative chunk":   {slot, acme(), -1, unwatch.ErrOutOfRange},
		"chunk after last": {slot, acme(), 1296, unwatch.ErrOutOfRange},
	}
}

func TestKeyRefused(t *testing.T) {
	t.Parallel()

	for name, c := range refusedKeys(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			key, err := c.slot.Key(c.db, c.chunk)

			it.Then(t).Should(
				it.True(stderrors.Is(err, c.want)),
				it.Equal(key, unwatch.PageKey{}),
			)
		})
	}
}

func TestSegmentIDAccepted(t *testing.T) {
	t.Parallel()

	for _, text := range []string{"4k9x02ma", "0apgx00"} {
		id, err := unwatch.NewSegmentID(text)

		it.Then(t).Should(
			it.Nil(err),
			it.Equal(id.String(), text),
			it.True(id != unwatch.SegmentID{}),
		)
	}
}

func TestSegmentIDRefused(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		"", "4k9x02", "4k9x02maz", "4K9X02MA", "4k9x02m-",
		"db", "page", "prefix", "suffix", "t", "id",
	} {
		id, err := unwatch.NewSegmentID(text)

		it.Then(t).Should(
			it.True(stderrors.Is(err, unwatch.ErrInvalidKey)),
			it.Equal(id, unwatch.SegmentID{}),
		)
	}
}

func TestDatabaseString(t *testing.T) {
	t.Parallel()

	it.Then(t).Should(
		it.Equal(acme().String(), "tenant:acme"),
		it.Equal(unwatch.Database{}.String(), ""),
	)
}
