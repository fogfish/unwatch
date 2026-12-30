//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"maps"
	"slices"
	"sort"
)

// Drain returns everything that a Recorder in carrier mode holds as one payload
// and leaves it empty. It returns nil if there is nothing to return, and for a
// Recorder with any other sink, whose data stays for its next flush. A nil
// Recorder returns nil. The payload names no database: it is for Absorb.
//
// Rows that started more than LateLimit ago are not returned and count as Late.
// The payload is not longer than PayloadLimit. The oldest rows that do not fit
// are left out, counted as Overflow and not held again. So each recorded sample
// is in at most one payload.
//
// Drain returns no error, does no I/O and does not panic. The payload belongs to
// the caller. It is safe for concurrent use with every method of the Recorder,
// starts no goroutine and does not wait for a flush.
func (r *Recorder) Drain() []byte {
	if r == nil || !r.carries {
		return nil
	}

	rows := r.drained()
	if rows.count() == 0 {
		return nil
	}

	return r.fitted(rows, slices.SortedFunc(maps.Keys(rows.cells), key.compare))
}

// fitted encodes the cells of those keys, at least one and the oldest first. It
// leaves out the fewest of the oldest that make the payload no longer than
// PayloadLimit, counts them as Overflow, and returns nil if none is left.
func (r *Recorder) fitted(rows *Rows, keys []key) []byte {
	payload := encodeCarried(rows, keys)
	if len(payload) <= r.config.PayloadLimit {
		return payload
	}

	left := 1 + sort.Search(len(keys)-1, func(i int) bool {
		return len(encodeCarried(rows, keys[i+1:])) <= r.config.PayloadLimit
	})
	r.leaveOut(left)
	if left == len(keys) {
		return nil
	}

	return encodeCarried(rows, keys[left:])
}

// leaveOut counts rows that do not fit a payload.
func (r *Recorder) leaveOut(rows int) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.drops.Overflow += uint64(rows)
}

// drained takes all layers as a flush does, what is late dropped, and returns
// their rows merged into Rows of the step of the finest archive, which nobody
// else holds. A Recorder in carrier mode keeps no delivery.
func (r *Recorder) drained() *Rows {
	_, taken := r.takeAll()

	merged := emptyRows(r.finest.Step)
	for _, l := range taken {
		for _, rows := range l.rows {
			_ = merged.Merge(rows)
		}
	}

	return merged
}
