//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"iter"
	"maps"
	"slices"
	"strconv"
	"time"
)

const (
	sortKeyLength = 8
	quotedSortKey = 16
)

// Chunk is one stored part of a page, with its expiry and its segments. The
// bytes of a chunk that a Store yields belong to the caller. A Chunk is safe to
// share while nobody changes the bytes of its segments. The zero Chunk has no
// segments, and its number methods return zero.
type Chunk struct {
	sortKey  string
	archive  int
	page     int64
	number   int
	expiry   int64
	segments map[SegmentID][]byte
}

// NewChunk returns the chunk that is stored under the sort key. It keeps the map
// and the bytes that it is given. It returns ErrMalformedChunk and the zero
// Chunk for a sort key that is not 8 characters of 0-9a-z, an expiry that is not
// after the Unix epoch, no segments, a zero id or an empty segment.
func NewChunk(sortKey string, expiry time.Time, segments map[SegmentID][]byte) (Chunk, error) {
	switch {
	case len(sortKey) != sortKeyLength || !isBase36(sortKey):
		return Chunk{}, errChunkSortKey.With(ErrMalformedChunk, sortKey[:min(len(sortKey), quotedSortKey)])
	case expiry.Unix() <= 0:
		return Chunk{}, errChunkExpiry.With(ErrMalformedChunk, sortKey)
	case !areSegments(segments):
		return Chunk{}, errChunkSegments.With(ErrMalformedChunk, sortKey)
	}

	return Chunk{
		sortKey:  sortKey,
		archive:  int(value36(sortKey[:1])),
		page:     value36(sortKey[1:6]),
		number:   int(value36(sortKey[6:])),
		expiry:   expiry.Unix(),
		segments: segments,
	}, nil
}

// SortKey returns the text under which the chunk is stored.
func (chunk Chunk) SortKey() string {
	return chunk.sortKey
}

// Archive returns the ID of the archive of the chunk.
func (chunk Chunk) Archive() int {
	return chunk.archive
}

// Page returns the page number of the chunk.
func (chunk Chunk) Page() int64 {
	return chunk.page
}

// Number returns the number of the chunk within its page.
func (chunk Chunk) Number() int {
	return chunk.number
}

// Expiry returns the time after which the chunk may be deleted, in UTC. It is
// the zero time.Time for the zero Chunk.
func (chunk Chunk) Expiry() time.Time {
	if chunk.expiry == 0 {
		return time.Time{}
	}

	return time.Unix(chunk.expiry, 0).UTC()
}

// Segments yields the segments of the chunk in the order of their ids. The bytes
// are not copied, so a change of them changes the chunk.
func (chunk Chunk) Segments() iter.Seq2[SegmentID, []byte] {
	return func(yield func(SegmentID, []byte) bool) {
		for _, id := range slices.SortedFunc(maps.Keys(chunk.segments), SegmentID.compare) {
			if !yield(id, chunk.segments[id]) {
				return
			}
		}
	}
}

func areSegments(segments map[SegmentID][]byte) bool {
	for id, segment := range segments {
		if id == (SegmentID{}) || len(segment) == 0 {
			return false
		}
	}

	return len(segments) > 0
}

func value36(digits string) int64 {
	value, _ := strconv.ParseInt(digits, 36, 64)

	return value
}
