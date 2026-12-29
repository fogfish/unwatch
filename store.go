//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"context"
	"iter"
	"time"
)

// Store keeps segments and returns them by database, archive and time. A store
// is safe for concurrent use. It does not keep the bytes given to Append, and
// the bytes of a chunk that it yields belong to the caller. Its error texts hold
// neither the bytes of a segment nor the name of the database; the error of a
// client is passed on as it is. Match errors with errors.Is. No argument and no
// stored item makes a store panic.
//
// The port expects TTL events: a store deletes a chunk some time after its
// expiry, and the deletion is an event that consolidation of the page starts
// from: the consolidator of package github.com/fogfish/unwatch/consolidator
// folds the deleted chunk into the next archive. An expired chunk is yielded
// until it is deleted.
type Store interface {
	// Append sets the segment under its id in the chunk of the key, sets the
	// expiry of the chunk to the one in the key, and returns the size of the
	// whole stored item. The same id again leaves one segment. The store does
	// not keep the bytes of the segment.
	//
	// It returns ErrInvalidKey for a zero key or id, ErrMalformedSegment for
	// an empty segment, the error of a context that is done and the cause of a
	// failed request. It returns ErrMalformedChunk when the item also holds
	// something that a store does not write, although the segment was written.
	// After a failed request the segment may have been written. Repeating the
	// same call is harmless.
	Append(ctx context.Context, key PageKey, id SegmentID, segment []byte) (size int, err error)
	// Range yields the chunks of one archive of the database, from the page
	// that holds from to the page that holds to, both included, in the order of
	// their sort keys. No chunks is not an error, and there are none when from
	// is after to. An error is yielded once, with the zero Chunk, and ends the
	// sequence. Each iteration reads anew.
	//
	// The errors are ErrInvalidKey for the zero database, ErrInvalidConfig for
	// an archive that is not configured, ErrOutOfRange for a time that no sort
	// key can hold, ErrMalformedChunk for a stored item that a store does not
	// write, the error of a context that is done and the cause of a failed
	// request.
	Range(ctx context.Context, db Database, archive int, from, to time.Time) iter.Seq2[Chunk, error]
}
