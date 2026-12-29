//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package item

import (
	"context"
	"slices"
	"strconv"
	"time"

	"github.com/fogfish/faults"
	"github.com/fogfish/unwatch"
)

const (
	errKeyZero      = faults.Type("append: page key is zero")
	errIDZero       = faults.Type("append: segment id is zero")
	errSegmentEmpty = faults.Type("append: segment is empty")
	errDatabaseZero = faults.Type("range: database is zero")
	errArchive      = faults.Safe1[int]("range: archive %d is not configured")
)

// CheckAppend checks the arguments of an append. It returns
// unwatch.ErrInvalidKey for a zero key or id, unwatch.ErrMalformedSegment for
// an empty segment and the error of a context that is done.
func CheckAppend(ctx context.Context, key unwatch.PageKey, id unwatch.SegmentID, segment []byte) error {
	switch {
	case key == unwatch.PageKey{}:
		return errKeyZero.With(unwatch.ErrInvalidKey)
	case id == unwatch.SegmentID{}:
		return errIDZero.With(unwatch.ErrInvalidKey)
	case len(segment) == 0:
		return errSegmentEmpty.With(unwatch.ErrMalformedSegment)
	}

	return ctx.Err()
}

// The names of the attributes of a stored chunk, beside its segments. The keys
// are the default ones of dynamo/v4.
const (
	// HashKey is the attribute of the database, the hash key.
	HashKey = "prefix"
	// SortKey is the attribute of the sort key of the chunk, the range key.
	SortKey = "suffix"
	// Expiry is the attribute of the expiry in Unix seconds, the TTL.
	Expiry = "t"
)

// sortKeyLength is the number of characters of the sort key of a chunk.
const sortKeyLength = 8

// Span is the pages of a range, as the first 6 characters of their sort keys.
type Span struct {
	// First is the prefix of the page that holds the start of the range.
	First string
	// Last is the prefix of the page that holds the end of the range.
	Last string
	// Empty says that the range holds no page.
	Empty bool
}

// NewSpan checks the arguments of a range and returns its pages. It returns
// unwatch.ErrInvalidKey for the zero database, unwatch.ErrInvalidConfig for an
// archive id that is not in archives and unwatch.ErrOutOfRange for a time that
// has no page. The span is empty when from is after to.
func NewSpan(archives []unwatch.Archive, db unwatch.Database, archive int, from, to time.Time) (Span, error) {
	if db == (unwatch.Database{}) {
		return Span{}, errDatabaseZero.With(unwatch.ErrInvalidKey)
	}

	at := slices.IndexFunc(archives, func(a unwatch.Archive) bool { return a.ID == archive })
	if at < 0 {
		return Span{}, errArchive.With(unwatch.ErrInvalidConfig, archive)
	}

	first, err := pageOf(archives[at], from)
	if err != nil {
		return Span{}, err
	}

	last, err := pageOf(archives[at], to)
	if err != nil {
		return Span{}, err
	}

	return Span{First: first, Last: last, Empty: from.After(to)}, nil
}

// Base returns the bytes of a stored chunk without segments: the names and
// values of its database, its sort key and its expiry.
func Base(db unwatch.Database, expiry time.Time) int {
	return len(HashKey) + len(db.String()) +
		len(SortKey) + sortKeyLength +
		len(Expiry) + sizeOfNumber(expiry.Unix())
}

// Size returns the bytes of the names and values of a stored chunk.
func Size(db unwatch.Database, chunk unwatch.Chunk) int {
	size := Base(db, chunk.Expiry())

	for id, segment := range chunk.Segments() {
		size += len(id.String()) + len(segment)
	}

	return size
}

func pageOf(archive unwatch.Archive, t time.Time) (string, error) {
	slot, err := archive.At(t)
	if err != nil {
		return "", err
	}

	sortKey, err := slot.SortKey(0)
	if err != nil {
		return "", err
	}

	return sortKey[:len(sortKey)-2], nil
}

func sizeOfNumber(value int64) int {
	return (len(strconv.FormatInt(value, 10))+1)/2 + 1
}
