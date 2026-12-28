//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"strconv"
	"strings"
	"time"
)

const (
	maxPage  = 60466175
	maxChunk = 1295
)

// Slot is the place of a time in an archive: its page number, row and expiry.
// Archive.At makes it. It is immutable and safe for concurrent use. The zero
// Slot is page 0 and row 0 of the archive with ID 0, and expires at the Unix
// epoch.
type Slot struct {
	id     int
	page   int64
	row    int64
	expiry int64
}

// At returns the slot of the archive that holds the time. Pages are aligned to
// the Unix epoch. At counts whole Unix seconds, rounded down, so the location of
// the time does not matter.
//
// It checks the archive first and returns ErrInvalidConfig for an ID outside 0
// to 35, a Step, Page or Retention that is not a positive whole number of
// seconds, a Page below 1 minute or a Step that does not divide Page. It returns
// ErrOutOfRange for a time before 1970 or with a page number above 60466175.
// With an error the Slot is zero. At uses no clock or time zone and does not
// panic.
func (archive Archive) At(t time.Time) (Slot, error) {
	if err := archive.check(); err != nil {
		return Slot{}, err
	}

	seconds, span := t.Unix(), int64(archive.Page/time.Second)
	if seconds < 0 || seconds/span > maxPage {
		return Slot{}, errTimeOutOfRange.With(ErrOutOfRange, archive.ID, t)
	}

	page := seconds / span

	return Slot{
		id:     archive.ID,
		page:   page,
		row:    seconds % span / int64(archive.Step/time.Second),
		expiry: (page+1)*span + int64(archive.Retention/time.Second),
	}, nil
}

// Page returns the page number, the number of page spans from the Unix epoch to
// the start of the page. It does not panic.
func (slot Slot) Page() int64 {
	return slot.page
}

// Row returns the row of the time within its page, counted from 0. It does not
// panic.
func (slot Slot) Row() int64 {
	return slot.row
}

// Expiry returns the time after which the page may be deleted: its end plus the
// retention of the archive. It is in UTC and has whole seconds, so
// Expiry().Unix() is the value to store. It does not panic.
func (slot Slot) Expiry() time.Time {
	return time.Unix(slot.expiry, 0).UTC()
}

// SortKey returns the text under which a chunk of the page is stored: the
// archive ID, the page number and the chunk, as 1, 5 and 2 characters of
// lower-case base 36 padded with 0. Keys of one archive order as their pages and
// then their chunks do. The text is a stored format and does not change within a
// major version.
//
// It returns ErrOutOfRange and "" for a chunk outside 0 to 1295. It does not
// panic.
func (slot Slot) SortKey(chunk int) (string, error) {
	if chunk < 0 || chunk > maxChunk {
		return "", errChunkOutOfRange.With(ErrOutOfRange, chunk)
	}

	return base36(int64(slot.id), 1) + base36(slot.page, 5) + base36(int64(chunk), 2), nil
}

func base36(value int64, width int) string {
	digits := strconv.FormatInt(value, 36)

	return strings.Repeat("0", width-len(digits)) + digits
}
