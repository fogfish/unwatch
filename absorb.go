//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"cmp"
	"maps"
	"slices"
)

// Absorb merges a payload into the database, so that the next flush sends it
// with the rest. A payload that it cannot use is dropped whole and counted. A
// nil Recorder and an empty payload do nothing and count nothing.
//
// The payload is one that Drain returns, and may come from anywhere. Absorb
// drops it and counts it once as Refused when it is longer than PayloadLimit, is
// damaged or of another version, has another step than the finest archive, or
// has a time without a page or a stream that the schema does not have. Otherwise
// all of it counts, and its rows then obey LateLimit and MemoryCap as those of
// Record do: rows that started more than LateLimit ago count as Late, and the
// oldest rows beyond MemoryCap as Overflow. A payload that is absorbed twice
// counts twice.
//
// The zero Database stands for the DefaultDatabase. Without one, all rows of the
// payload count as Unbound. A Recorder in carrier mode ignores db and holds the
// rows for its own Drain.
//
// A flush is due when absorbed rows have waited for the FlushInterval. Absorb
// returns no error, does no I/O and does not panic, and its memory and time are
// bounded by the length of the payload, and so by PayloadLimit. It does not
// change or keep the payload. It is safe for concurrent use with every method of
// the Recorder, starts no goroutine and does not wait for a flush.
func (r *Recorder) Absorb(db Database, payload []byte) {
	if r == nil || len(payload) == 0 {
		return
	}
	if len(payload) > r.config.PayloadLimit {
		r.refusePayload()
		return
	}

	rows, err := r.schema.decodeCarried(payload, r.finest)
	if err != nil {
		r.refusePayload()
		return
	}

	r.hold(db, rows, slices.SortedFunc(maps.Keys(rows.cells), key.compare))
}

// refusePayload counts a payload that Absorb drops whole.
func (r *Recorder) refusePayload() {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.drops.Refused++
}

// hold merges decoded rows, which nobody else holds, into the database that they
// go to, and without one counts their cells as Unbound.
func (r *Recorder) hold(db Database, rows *Rows, keys []key) {
	target, found := r.targetOf(db)

	r.mutex.Lock()
	defer r.mutex.Unlock()

	if !found {
		r.drops.Unbound += uint64(len(keys))
		return
	}

	r.absorb(target, rows, keys)
	r.trim()
}

// targetOf returns the database of rows that are absorbed for db: in carrier
// mode the zero one, under which all rows are then held, and otherwise db or,
// for the zero db, the default one. It reports false if there is none.
func (r *Recorder) targetOf(db Database) (Database, bool) {
	if r.carries {
		return Database{}, true
	}

	target := cmp.Or(db, r.config.DefaultDatabase)

	return target, target != Database{}
}
