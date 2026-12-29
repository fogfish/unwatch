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
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

func checkDecoding(t *testing.T, schema unwatch.Schema, segment []byte, page time.Time, step time.Duration) {
	t.Helper()

	growth, rows, err := measured(schema, segment, page, step)

	it.Then(t).Must(it.True(answered(rows, err)))
	it.Then(t).Should(it.LessOrEqual(growth, allowance(segment)))
	if err != nil {
		return
	}

	again, errAgain := schema.Encode(rows, page)
	it.Then(t).Should(
		it.Nil(errAgain),
		it.Equal(hexOf(again), hexOf(segment)),
	)
}

func padded(value int64, width int) string {
	digits := strconv.FormatInt(value, 36)

	return strings.Repeat("0", max(0, width-len(digits))) + digits
}

func checkChunk(t *testing.T, chunk unwatch.Chunk, sortKey string, expiry int64, id unwatch.SegmentID, segment []byte) {
	t.Helper()

	key := padded(int64(chunk.Archive()), 1) + padded(chunk.Page(), 5) + padded(int64(chunk.Number()), 2)
	it.Then(t).Should(
		it.Equal(chunk.SortKey(), sortKey),
		it.Equal(key, sortKey),
		it.Equal(chunk.Expiry().Unix(), expiry),
	)

	count := 0
	for name, content := range chunk.Segments() {
		count++
		it.Then(t).Should(it.Equal(name, id), it.Equal(string(content), string(segment)))
	}
	it.Then(t).Should(it.Equal(count, 1))
}

func FuzzNewChunk(f *testing.F) {
	f.Fuzz(func(t *testing.T, sortKey string, expiry int64, text string, segment []byte) {
		id, err := unwatch.NewSegmentID(text)
		if err != nil {
			return
		}

		chunk, err := unwatch.NewChunk(sortKey, time.Unix(expiry, 0), map[unwatch.SegmentID][]byte{id: segment})
		if err != nil {
			it.Then(t).Should(
				it.True(stderrors.Is(err, unwatch.ErrMalformedChunk)),
				it.Equal(chunk.SortKey(), ""),
			)
			return
		}

		checkChunk(t, chunk, sortKey, expiry, id, segment)
	})
}

func FuzzParseArchives(f *testing.F) {
	f.Fuzz(func(t *testing.T, text string) {
		archives, err := unwatch.ParseArchives(text)
		if err != nil {
			it.Then(t).Should(
				it.True(stderrors.Is(err, unwatch.ErrInvalidConfig)),
				it.Equal(len(archives), 0),
			)
			return
		}

		it.Then(t).Should(it.Equal(unwatch.FormatArchives(archives), text))
	})
}

func FuzzParseSchema(f *testing.F) {
	f.Fuzz(func(t *testing.T, text string) {
		schema, err := unwatch.ParseSchema(text)
		if err != nil {
			it.Then(t).Should(
				it.True(stderrors.Is(err, unwatch.ErrInvalidSchema)),
				it.Equal(len(schema.Streams()), 0),
			)
			return
		}

		it.Then(t).Should(it.Equal(unwatch.FormatSchema(schema), text))
	})
}

func FuzzNewDatabase(f *testing.F) {
	f.Fuzz(func(t *testing.T, name string) {
		db, err := unwatch.NewDatabase(name)
		if err != nil {
			it.Then(t).Should(
				it.True(stderrors.Is(err, unwatch.ErrInvalidKey)),
				it.Equal(db, unwatch.Database{}),
			)
			return
		}

		it.Then(t).Should(it.Equal(db.String(), name))
	})
}

func FuzzSchemaDecode(f *testing.F) {
	schema, err := gatewaySchema()
	if err != nil {
		f.Fatal(err)
	}

	f.Fuzz(func(t *testing.T, segment []byte) {
		checkDecoding(t, schema, segment, clock(9, 0, 0), time.Minute)
		checkDecoding(t, schema, segment, clock(8, 0, 0), 15*time.Minute)
	})
}
