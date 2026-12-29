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
	"strings"
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

func segmentID(t *testing.T, text string) unwatch.SegmentID {
	t.Helper()

	id, err := unwatch.NewSegmentID(text)
	it.Then(t).Should(it.Nil(err))

	return id
}

func listed(chunk unwatch.Chunk) []string {
	list := []string{}
	for id, segment := range chunk.Segments() {
		list = append(list, id.String()+"="+string(segment))
	}

	return list
}

func TestChunkOfTheExampleItem(t *testing.T) {
	t.Parallel()

	chunk, err := unwatch.NewChunk("00apgx00", time.Unix(1798624800, 0), map[unwatch.SegmentID][]byte{
		segmentID(t, "b71qzz0e"): []byte("second"),
		segmentID(t, "4k9x02ma"): []byte("first"),
	})

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(chunk.SortKey(), "00apgx00"),
		it.Equal(chunk.Archive(), 0),
		it.Equal(chunk.Page(), int64(499569)),
		it.Equal(chunk.Number(), 0),
		it.Equal(chunk.Expiry(), time.Unix(1798624800, 0).UTC()),
		it.Seq(listed(chunk)).Equal("4k9x02ma=first", "b71qzz0e=second"),
	)
}

func TestChunkStopsWithTheCaller(t *testing.T) {
	t.Parallel()

	chunk, err := unwatch.NewChunk("z0apgx0b", time.Unix(1798624800, 0), map[unwatch.SegmentID][]byte{
		segmentID(t, "4k9x02ma"): []byte("first"),
		segmentID(t, "b71qzz0e"): []byte("second"),
	})

	seen := 0
	for range chunk.Segments() {
		seen++
		break
	}

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(chunk.Archive(), 35),
		it.Equal(chunk.Number(), 11),
		it.Equal(seen, 1),
	)
}

type malformed struct {
	sortKey  string
	expiry   time.Time
	segments map[unwatch.SegmentID][]byte
	text     string
}

func malformedChunks(t *testing.T) map[string]malformed {
	t.Helper()

	expiry := time.Unix(1798624800, 0)
	id := segmentID(t, "4k9x02ma")
	good := map[unwatch.SegmentID][]byte{id: []byte("payload")}

	return map[string]malformed{
		"short sort key":     {"00apgx0", expiry, good, "00apgx0"},
		"long sort key":      {"00apgx000", expiry, good, "00apgx000"},
		"uppercase sort key": {"00APGX00", expiry, good, "00APGX00"},
		"huge sort key":      {strings.Repeat("a", 1000), expiry, good, "aaaaaaaaaaaaaaaa"},
		"expiry at epoch":    {"00apgx00", time.Unix(0, 0), good, "00apgx00"},
		"expiry before":      {"00apgx00", time.Unix(-1, 0), good, "00apgx00"},
		"zero expiry":        {"00apgx00", time.Time{}, good, "00apgx00"},
		"nil segments":       {"00apgx00", expiry, nil, "00apgx00"},
		"no segments":        {"00apgx00", expiry, map[unwatch.SegmentID][]byte{}, "00apgx00"},
		"zero id":            {"00apgx00", expiry, map[unwatch.SegmentID][]byte{{}: []byte("payload")}, "00apgx00"},
		"empty segment":      {"00apgx00", expiry, map[unwatch.SegmentID][]byte{id: {}}, "00apgx00"},
	}
}

func TestChunkMalformed(t *testing.T) {
	t.Parallel()

	for name, c := range malformedChunks(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			chunk, err := unwatch.NewChunk(c.sortKey, c.expiry, c.segments)

			it.Then(t).Must(it.True(stderrors.Is(err, unwatch.ErrMalformedChunk)))
			it.Then(t).Should(
				it.String(err.Error()).Contain(c.text),
				it.True(!strings.Contains(err.Error(), "payload")),
				it.True(len(err.Error()) < 200),
				it.Equal(chunk.SortKey(), ""),
				it.Seq(listed(chunk)).BeEmpty(),
			)
		})
	}
}

func TestChunkZero(t *testing.T) {
	t.Parallel()

	chunk := unwatch.Chunk{}
	_, err := unwatch.NewChunk("", time.Time{}, nil)

	it.Then(t).Should(
		it.True(stderrors.Is(err, unwatch.ErrMalformedChunk)),
		it.Equal(chunk.SortKey(), ""),
		it.Equal(chunk.Archive(), 0),
		it.Equal(chunk.Page(), int64(0)),
		it.Equal(chunk.Number(), 0),
		it.Equal(chunk.Expiry(), time.Time{}),
		it.Seq(listed(chunk)).BeEmpty(),
	)
}
