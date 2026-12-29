//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package item_test

import (
	"context"
	stderrors "errors"
	"testing"
	"time"

	"github.com/fogfish/gold"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/item"
)

type Tenant struct{}

const day = 24 * time.Hour

var exampleTime = time.Unix(1798448720, 0).UTC()

func acme() unwatch.Database {
	return unwatch.DB(gold.ToIRI[Tenant]("acme"))
}

func defaultArchives() []unwatch.Archive {
	return []unwatch.Archive{
		{ID: 0, Step: time.Minute, Page: time.Hour, Retention: 2 * day},
		{ID: 1, Step: 15 * time.Minute, Page: 4 * time.Hour, Retention: 32 * day},
		{ID: 2, Step: 4 * time.Hour, Page: day, Retention: 400 * day},
	}
}

func exampleKey(t *testing.T) unwatch.PageKey {
	t.Helper()

	slot, errSlot := defaultArchives()[0].At(exampleTime)
	key, errKey := slot.Key(acme(), 0)
	it.Then(t).Should(it.Nil(errSlot), it.Nil(errKey))

	return key
}

func segmentID(t *testing.T, text string) unwatch.SegmentID {
	t.Helper()

	id, err := unwatch.NewSegmentID(text)
	it.Then(t).Should(it.Nil(err))

	return id
}

type checked struct {
	ctx     context.Context
	key     unwatch.PageKey
	id      unwatch.SegmentID
	segment []byte
	want    error
}

func checkedAppends(t *testing.T) map[string]checked {
	t.Helper()

	live := context.Background()
	done, cancel := context.WithCancel(live)
	cancel()

	key, id, segment := exampleKey(t), segmentID(t, "4k9x02ma"), []byte("payload")

	return map[string]checked{
		"zero key":       {done, unwatch.PageKey{}, id, nil, unwatch.ErrInvalidKey},
		"zero id":        {done, key, unwatch.SegmentID{}, nil, unwatch.ErrInvalidKey},
		"nil segment":    {done, key, id, nil, unwatch.ErrMalformedSegment},
		"empty segment":  {done, key, id, []byte{}, unwatch.ErrMalformedSegment},
		"cancelled":      {done, key, id, segment, context.Canceled},
		"good arguments": {live, key, id, segment, nil},
	}
}

func TestCheckAppend(t *testing.T) {
	t.Parallel()

	for name, c := range checkedAppends(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := item.CheckAppend(c.ctx, c.key, c.id, c.segment)

			it.Then(t).Should(it.True(stderrors.Is(err, c.want)))
		})
	}
}

type refusedSpan struct {
	db       unwatch.Database
	archive  int
	from, to time.Time
	want     error
}

func refusedSpans() map[string]refusedSpan {
	before := time.Unix(-1, 0)
	after := time.Unix(60466176*3600, 0)

	return map[string]refusedSpan{
		"zero database":     {unwatch.Database{}, 7, before, before, unwatch.ErrInvalidKey},
		"unknown archive":   {acme(), 7, before, before, unwatch.ErrInvalidConfig},
		"from before 1970":  {acme(), 0, before, exampleTime, unwatch.ErrOutOfRange},
		"to before 1970":    {acme(), 0, exampleTime, before, unwatch.ErrOutOfRange},
		"from after a page": {acme(), 0, after, exampleTime, unwatch.ErrOutOfRange},
		"to after a page":   {acme(), 0, exampleTime, after, unwatch.ErrOutOfRange},
	}
}

func TestSpanRefused(t *testing.T) {
	t.Parallel()

	for name, c := range refusedSpans() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			span, err := item.NewSpan(defaultArchives(), c.db, c.archive, c.from, c.to)

			it.Then(t).Should(
				it.True(stderrors.Is(err, c.want)),
				it.Equal(span, item.Span{}),
			)
		})
	}
}

func TestSpanNamesTheArchive(t *testing.T) {
	t.Parallel()

	_, err := item.NewSpan(defaultArchives(), acme(), 7, exampleTime, exampleTime)

	it.Then(t).Must(it.True(stderrors.Is(err, unwatch.ErrInvalidConfig)))
	it.Then(t).Should(it.String(err.Error()).Contain("archive 7"))
}

func TestSpanEmpty(t *testing.T) {
	t.Parallel()

	for _, from := range []time.Time{
		exampleTime.Add(time.Nanosecond),
		exampleTime.Add(time.Second),
		exampleTime.Add(2 * time.Hour),
	} {
		span, err := item.NewSpan(defaultArchives(), acme(), 0, from, exampleTime)

		it.Then(t).Should(
			it.Nil(err),
			it.True(span.Empty),
		)
	}
}

func TestSpanOfPages(t *testing.T) {
	t.Parallel()

	nextPage := time.Date(2026, time.December, 28, 10, 0, 0, 0, time.UTC)

	for name, c := range map[string]struct {
		archive  int
		from, to time.Time
		want     item.Span
	}{
		"one instant":     {0, exampleTime, exampleTime, item.Span{First: "00apgx", Last: "00apgx"}},
		"start of a page": {0, exampleTime, nextPage, item.Span{First: "00apgx", Last: "00apgy"}},
		"coarser archive": {1, exampleTime, exampleTime, item.Span{First: "102od8", Last: "102od8"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			span, err := item.NewSpan(defaultArchives(), acme(), c.archive, c.from, c.to)

			it.Then(t).Should(
				it.Nil(err),
				it.Equal(span, c.want),
			)
		})
	}
}

func TestBaseOfTheExampleItem(t *testing.T) {
	t.Parallel()

	it.Then(t).Should(
		it.Equal(item.Base(acme(), time.Unix(1798624800, 0)), 38),
	)
}

func TestSizeIsBaseAndSegments(t *testing.T) {
	t.Parallel()

	expiry := time.Unix(1798624800, 0)
	chunk, err := unwatch.NewChunk("00apgx00", expiry, map[unwatch.SegmentID][]byte{
		segmentID(t, "4k9x02ma"): make([]byte, 35),
		segmentID(t, "b71qzz0e"): make([]byte, 876),
	})

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(item.Size(acme(), chunk), item.Base(acme(), expiry)+8+35+8+876),
	)
}

func TestSizeOfTheExampleItem(t *testing.T) {
	t.Parallel()

	first, second := segmentID(t, "4k9x02ma"), segmentID(t, "b71qzz0e")
	expiry := time.Unix(1798624800, 0)

	one, errOne := unwatch.NewChunk("00apgx00", expiry, map[unwatch.SegmentID][]byte{
		first: make([]byte, 35),
	})
	two, errTwo := unwatch.NewChunk("00apgx00", expiry, map[unwatch.SegmentID][]byte{
		first:  make([]byte, 35),
		second: make([]byte, 35),
	})

	it.Then(t).Should(
		it.Nil(errOne),
		it.Nil(errTwo),
		it.Equal(item.Size(acme(), one), 81),
		it.Equal(item.Size(acme(), two), 124),
	)
}
