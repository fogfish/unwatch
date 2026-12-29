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
	"strings"
	"sync"
	"time"

	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/item"
)

// address is what finds a stored chunk.
type address struct {
	database unwatch.Database
	sortKey  string
}

// entry is what is stored of one chunk.
type entry struct {
	expiry   time.Time
	segments map[unwatch.SegmentID][]byte
}

// Memory is a store that keeps segments in memory. It implements unwatch.Store
// and is safe for concurrent use. It keeps a copy of the bytes that it is given
// and yields copies, which belong to the caller.
type Memory struct {
	archives []unwatch.Archive
	mutex    sync.Mutex
	entries  map[address]entry
}

// NewMemory returns an empty store with the archives of the configuration. It
// returns the error of config.Resolve.
func NewMemory(config unwatch.Config) (*Memory, error) {
	resolved, err := config.Resolve()
	if err != nil {
		return nil, err
	}

	return &Memory{archives: resolved.Archives, entries: map[address]entry{}}, nil
}

// Append adds a segment to a chunk, as unwatch.Store says.
func (store *Memory) Append(ctx context.Context, key unwatch.PageKey, id unwatch.SegmentID, segment []byte) (int, error) {
	if err := item.CheckAppend(ctx, key, id, segment); err != nil {
		return 0, err
	}

	store.mutex.Lock()
	defer store.mutex.Unlock()

	at := address{database: key.Database(), sortKey: key.SortKey()}
	stored := store.entries[at]
	if stored.segments == nil {
		stored.segments = map[unwatch.SegmentID][]byte{}
	}
	stored.expiry = key.Expiry()
	stored.segments[id] = slices.Clone(segment)
	store.entries[at] = stored

	chunk, err := store.chunk(at)
	if err != nil {
		return 0, err
	}

	return item.Size(at.database, chunk), nil
}

// Range yields the chunks of an archive, as unwatch.Store says.
func (store *Memory) Range(ctx context.Context, db unwatch.Database, archive int, from, to time.Time) iter.Seq2[unwatch.Chunk, error] {
	return func(yield func(unwatch.Chunk, error) bool) {
		span, err := item.NewSpan(store.archives, db, archive, from, to)
		switch {
		case err != nil:
			yield(unwatch.Chunk{}, err)
			return
		case span.Empty:
			return
		case ctx.Err() != nil:
			yield(unwatch.Chunk{}, ctx.Err())
			return
		}

		chunks, err := store.copied(db, span)
		if err != nil {
			yield(unwatch.Chunk{}, err)
			return
		}

		for _, chunk := range chunks {
			if !yield(chunk, nil) {
				return
			}
		}
	}
}

// copied returns the chunks of a span in key order. They share nothing with the
// store, so a caller may append while it reads them.
func (store *Memory) copied(db unwatch.Database, span item.Span) ([]unwatch.Chunk, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	found := []address{}
	for at := range store.entries {
		page := at.sortKey[:len(span.First)]
		if at.database == db && page >= span.First && page <= span.Last {
			found = append(found, at)
		}
	}
	slices.SortFunc(found, func(a, b address) int { return strings.Compare(a.sortKey, b.sortKey) })

	chunks := make([]unwatch.Chunk, 0, len(found))
	for _, at := range found {
		chunk, err := store.chunk(at)
		if err != nil {
			return nil, err
		}
		chunks = append(chunks, chunk)
	}

	return chunks, nil
}

// chunk returns a copy of a stored chunk. The caller holds the mutex.
func (store *Memory) chunk(at address) (unwatch.Chunk, error) {
	stored := store.entries[at]
	segments := make(map[unwatch.SegmentID][]byte, len(stored.segments))
	for id, segment := range stored.segments {
		segments[id] = slices.Clone(segment)
	}

	return unwatch.NewChunk(at.sortKey, stored.expiry, segments)
}
