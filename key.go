//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"strings"
	"time"
)

const base36Digits = "0123456789abcdefghijklmnopqrstuvwxyz"

// PageKey is where a segment is written: a database, a chunk of a page and the
// expiry of the page. Slot.Key makes it. It is immutable, safe for concurrent
// use and comparable with ==. The zero PageKey addresses nothing.
type PageKey struct {
	db      Database
	sortKey string
	expiry  int64
}

// Database returns the database of the key.
func (key PageKey) Database() Database {
	return key.db
}

// SortKey returns the text under which the chunk is stored.
func (key PageKey) SortKey() string {
	return key.sortKey
}

// Expiry returns the time after which the page may be deleted, in UTC.
func (key PageKey) Expiry() time.Time {
	return time.Unix(key.expiry, 0).UTC()
}

// Key returns the key of a chunk of the page, with the expiry of the page. It
// returns ErrInvalidKey for the zero database or the zero Slot, and
// ErrOutOfRange for a chunk outside 0 to 1295. With an error the PageKey is
// zero.
func (slot Slot) Key(db Database, chunk int) (PageKey, error) {
	switch {
	case db == Database{}:
		return PageKey{}, errKeyDatabase.With(ErrInvalidKey)
	case slot.expiry <= 0:
		return PageKey{}, errKeySlot.With(ErrInvalidKey)
	}

	sortKey, err := slot.SortKey(chunk)
	if err != nil {
		return PageKey{}, err
	}

	return PageKey{db: db, sortKey: sortKey, expiry: slot.expiry}, nil
}

// SegmentID is the name of a segment inside its chunk. It is immutable, safe for
// concurrent use and comparable with ==. The zero SegmentID names nothing.
type SegmentID struct{ text string }

// NewSegmentID returns the id of 7 or 8 characters of 0-9a-z. It returns
// ErrInvalidKey and the zero SegmentID for any other text.
func NewSegmentID(text string) (SegmentID, error) {
	if len(text) < 7 || len(text) > 8 || !isBase36(text) {
		return SegmentID{}, errSegmentID.With(ErrInvalidKey)
	}

	return SegmentID{text: text}, nil
}

// String returns the text of the id, or "" for the zero SegmentID.
func (id SegmentID) String() string {
	return id.text
}

func (id SegmentID) compare(another SegmentID) int {
	return strings.Compare(id.text, another.text)
}

func isBase36(text string) bool {
	return strings.Trim(text, base36Digits) == ""
}
