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
	"time"
)

// Sender is what a sink implements. A Recorder encodes segments, decides when to
// send them and holds what comes back.
//
// A Sender fixes Key and ID of a delivery that has none before the first attempt
// and never changes ones that are set. It returns every delivery that may not
// have arrived, with key and id, and no other one. It returns the value that it
// got with only Key and ID set, not a new one, which would lose what the
// Recorder knows about its rows. It returns when the context is done and leaves
// no goroutine behind. It changes neither the given slice nor the bytes of a
// segment, and it is safe for concurrent use. The caller gives at most one new
// delivery for each database and page in one call.
type Sender interface {
	// Send delivers segments and returns those that were not delivered, in the
	// given order, with an error if there are any.
	Send(ctx context.Context, deliveries []Delivery) (kept []Delivery, err error)
}

// Delivery is a segment on its way to a page. Its copies share the bytes of the
// segment, and goroutines may share them while nobody changes them.
type Delivery struct {
	// Database is the database of the samples of the segment.
	Database Database
	// Slot is the place of the page of the segment in the finest archive.
	Slot Slot
	// Segment holds the encoded rows.
	Segment []byte
	// Key is where the segment is written. It is zero until the sink fixes it.
	Key PageKey
	// ID is the name of the segment in its chunk. It is zero until the sink
	// fixes it.
	ID SegmentID

	// rows is how many rows the segment holds.
	rows int
	// oldest is the start of the oldest row of the segment.
	oldest time.Time
}

func (d Delivery) compareAge(another Delivery) int {
	return d.oldest.Compare(another.oldest)
}
