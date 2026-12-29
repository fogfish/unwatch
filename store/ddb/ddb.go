//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package ddb

import (
	"context"
	"iter"
	"time"

	keyval "github.com/fogfish/dynamo/v4"
	dynamo "github.com/fogfish/dynamo/v4/service/ddb"
	"github.com/fogfish/faults"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/attribute"
	"github.com/fogfish/unwatch/internal/item"
)

// resultLimit bounds the items of one result page, and so what is read beyond
// the end of a range.
const resultLimit = 100

const (
	errClient = faults.Type("new: client is nil")
	errTable  = faults.Type("new: table name is empty")
	errNoNew  = faults.Type("append: store is not made by New")
	errAppend = faults.Type("append: request failed")
	errRange  = faults.Type("range: request failed")
)

// Store keeps segments in one DynamoDB table. It implements unwatch.Store and is
// safe for concurrent use. It starts no goroutine and needs no Close. New makes
// it: the zero Store has no table and no archive, so Append returns
// unwatch.ErrInvalidConfig and Range yields it for every archive.
type Store struct {
	table    *dynamo.Storage[attribute.Record]
	archives []unwatch.Archive
}

// New returns the store of a table. The client is that of dynamo/v4, which
// *dynamodb.Client of the AWS SDK implements. It returns
// unwatch.ErrInvalidConfig for a nil client or an empty table name, and the
// error of config.Resolve. It sends no request and reads no environment and no
// credentials. The Store keeps the client, and its retries and timeouts are
// those of that client.
func New(client dynamo.DynamoDB, table string, config unwatch.Config) (*Store, error) {
	switch {
	case client == nil:
		return nil, errClient.With(unwatch.ErrInvalidConfig)
	case table == "":
		return nil, errTable.With(unwatch.ErrInvalidConfig)
	}

	resolved, err := config.Resolve()
	if err != nil {
		return nil, err
	}

	storage, err := dynamo.New[attribute.Record](table,
		dynamo.WithDynamoDB(unconditional{client}),
	)
	if err != nil {
		return nil, err
	}

	return &Store{table: storage, archives: resolved.Archives}, nil
}

// Append adds a segment to a chunk, as unwatch.Store says. It is one UpdateItem
// without a condition and without a read before it, which also sets the expiry
// in t, and it returns the size of the item that the update returns.
//
// It returns unwatch.ErrInvalidKey, unwatch.ErrMalformedSegment, the error of
// the context, unwatch.ErrInvalidConfig for a Store that New did not make, the
// cause of a failed request and, for an item that also holds
// something foreign, unwatch.ErrMalformedChunk. With the last the segment is
// written, and after a failed request it may have been. Repeating the call is
// harmless. Append is safe for concurrent use and does not keep the segment.
func (store *Store) Append(ctx context.Context, key unwatch.PageKey, id unwatch.SegmentID, segment []byte) (int, error) {
	if err := item.CheckAppend(ctx, key, id, segment); err != nil {
		return 0, err
	}
	if store.table == nil {
		return 0, errNoNew.With(unwatch.ErrInvalidConfig)
	}

	stored, err := store.table.Update(ctx, attribute.Written(key, id, segment))
	if err != nil {
		return 0, errAppend.With(causeOf(err))
	}

	chunk, err := stored.Chunk(key.Database())
	if err != nil {
		return 0, err
	}

	return item.Size(key.Database(), chunk), nil
}

// Range yields the chunks of an archive, as unwatch.Store says. It is one Query
// for each result page of at most 100 chunks, with eventually consistent reads,
// so it may not yet see a segment that was just appended.
//
// It yields unwatch.ErrInvalidKey, unwatch.ErrInvalidConfig,
// unwatch.ErrOutOfRange, unwatch.ErrMalformedChunk, the error of the context or
// the cause of a failed request, after the chunks before it. Range is safe for
// concurrent use, and the bytes of a yielded chunk belong to the caller.
func (store *Store) Range(ctx context.Context, db unwatch.Database, archive int, from, to time.Time) iter.Seq2[unwatch.Chunk, error] {
	return func(yield func(unwatch.Chunk, error) bool) {
		span, err := item.NewSpan(store.archives, db, archive, from, to)
		switch {
		case err != nil:
			yield(unwatch.Chunk{}, err)
		case !span.Empty:
			store.query(ctx, db, span, yield)
		}
	}
}

// query requests the result pages of a span, one after another, until the items
// end, the span ends or the caller stops.
func (store *Store) query(ctx context.Context, db unwatch.Database, span item.Span, yield func(unwatch.Chunk, error) bool) {
	prefix := attribute.KeyOf(db, span.First[:1])
	cursor := keyval.Cursor[attribute.Record](attribute.KeyOf(db, span.First))

	for cursor != nil {
		if err := ctx.Err(); err != nil {
			yield(unwatch.Chunk{}, err)
			return
		}

		records, next, err := store.table.MatchKey(ctx, prefix, cursor, keyval.Limit[attribute.Record](resultLimit))
		if err != nil {
			yield(unwatch.Chunk{}, errRange.With(err))
			return
		}

		if !emit(db, span.Last, records, yield) {
			return
		}

		cursor = next
	}
}

// emit yields the chunks of one result page. It returns false when no further
// request is needed: an item is after the last page or does not decode, or the
// caller stops.
func emit(db unwatch.Database, last string, records []attribute.Record, yield func(unwatch.Chunk, error) bool) bool {
	for _, rec := range records {
		if sortKey := rec.SortKey(); len(sortKey) >= len(last) && sortKey[:len(last)] > last {
			return false
		}

		chunk, err := rec.Chunk(db)
		if err != nil {
			yield(unwatch.Chunk{}, err)
			return false
		}

		if !yield(chunk, nil) {
			return false
		}
	}

	return true
}
