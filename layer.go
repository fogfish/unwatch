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
	"time"
)

// layer holds the rows of one interval of the step of the finest archive, for
// each database that has samples in it. A Recorder keeps its layers ordered by
// their start, the oldest first.
type layer struct {
	start time.Time
	slot  Slot
	first time.Time
	rows  map[Database]*Rows
}

func (l layer) compare(start time.Time) int {
	return l.start.Compare(start)
}

// of returns the rows of the database in the layer, and makes them if there are
// none.
func (l layer) of(db Database, step time.Duration) *Rows {
	rows, has := l.rows[db]
	if !has {
		rows = emptyRows(step)
		l.rows[db] = rows
	}

	return rows
}

// add folds the sample into the rows of the database and returns how many rows
// it made.
func (l layer) add(db Database, step time.Duration, sample Sample, at time.Time) int {
	rows := l.of(db, step)

	before := rows.count()
	rows.Add(sample, at)

	return rows.count() - before
}

// merge folds the cells of those keys into the rows of the database and returns
// how many rows it made. The rows of the layer may then share the buckets of
// from, which the caller gives up.
func (l layer) merge(db Database, from *Rows, keys []key) int {
	rows := l.of(db, from.step)

	before := rows.count()
	for _, k := range keys {
		s := from.cells[k]
		rows.fold(k, s, s.buckets)
	}

	return rows.count() - before
}

// size returns how many rows the layer holds.
func (l layer) size() int {
	n := 0
	for _, rows := range l.rows {
		n += rows.count()
	}

	return n
}

// removeOne removes one row of the layer, and the database of that row if it has
// no other one left.
func (l layer) removeOne() {
	for db, rows := range l.rows {
		rows.removeOne()
		if rows.count() == 0 {
			delete(l.rows, db)
		}

		return
	}
}

// absorb merges decoded rows into the layers for the database, one interval
// after the other in the order of the keys, which are those of the cells of
// rows. The rows have the step of the finest archive and each of them has a page.
// An interval that started more than LateLimit ago is left out, and its cells
// count as Late. A layer that it makes takes the present time as that of its
// first sample. The caller holds the mutex and gives up the rows.
func (r *Recorder) absorb(db Database, rows *Rows, keys []key) {
	now := r.now()
	earliest := now.Add(-r.config.LateLimit)
	for len(keys) > 0 {
		n := cellsOfRow(keys)
		slot, _ := r.finest.At(keys[0].row)
		if r.finest.startOf(slot).Before(earliest) {
			r.drops.Late += uint64(n)
		} else {
			r.held += r.layerAt(slot, now).merge(db, rows, keys[:n])
		}
		keys = keys[n:]
	}
}

// trim drops the oldest rows while more than MemoryCap of them wait, and counts
// them as Overflow. The caller holds the mutex.
func (r *Recorder) trim() {
	for r.held > r.config.MemoryCap {
		lost := r.dropOldest()
		r.held -= lost
		r.drops.Overflow += uint64(lost)
	}
}

// dropOldest removes the older of the oldest kept delivery, as a whole, and one
// row of the oldest layer, and returns how many rows that were. Of two that are
// equally old the row goes. A layer without rows is removed, without moving the
// others. The Recorder must hold a row, and the caller holds the mutex.
func (r *Recorder) dropOldest() int {
	if len(r.kept) > 0 && (len(r.layers) == 0 || r.kept[0].oldest.Before(r.layers[0].start)) {
		lost := r.kept[0].rows
		r.kept = slices.Delete(r.kept, 0, 1)

		return lost
	}

	r.layers[0].removeOne()
	if len(r.layers[0].rows) == 0 {
		r.layers[0] = layer{}
		r.layers = r.layers[1:]
	}

	return 1
}

// dropLate removes every layer and kept delivery whose oldest row started more
// than LateLimit ago, and counts their rows as Late. The caller holds the mutex.
func (r *Recorder) dropLate() {
	earliest := r.now().Add(-r.config.LateLimit)

	late, _ := slices.BinarySearchFunc(r.layers, earliest, layer.compare)
	lost := 0
	for _, l := range r.layers[:late] {
		lost += l.size()
	}
	r.layers = slices.Delete(r.layers, 0, late)

	r.kept = slices.DeleteFunc(r.kept, func(d Delivery) bool {
		if !d.oldest.Before(earliest) {
			return false
		}
		lost += d.rows

		return true
	})

	r.held -= lost
	r.drops.Late += uint64(lost)
}

// emptyRows returns Rows of a step that is known to be positive.
func emptyRows(step time.Duration) *Rows {
	return &Rows{step: step, cells: map[key]summary{}}
}

// pageStart returns the start of the page of the slot, counted from the Unix
// epoch.
func (archive Archive) pageStart(slot Slot) time.Time {
	return time.Unix(slot.page*int64(archive.Page/time.Second), 0).UTC()
}

// startOf returns the start of the interval of the slot.
func (archive Archive) startOf(slot Slot) time.Time {
	return archive.pageStart(slot).Add(time.Duration(slot.row) * archive.Step)
}

// page is the rows of one database in one page of the finest archive, which
// become one segment. Its start is that of its oldest row.
type page struct {
	db    Database
	slot  Slot
	start time.Time
	rows  *Rows
}

func (p page) compare(another page) int {
	return cmp.Or(
		cmp.Compare(p.slot.page, another.slot.page),
		cmp.Compare(p.db.iri, another.db.iri),
	)
}

// pagesOf merges the rows of the layers by database and page, in the order of
// page and database name. All layers have the given step and are ordered by
// their start, the oldest first. It does not change them, and the result shares
// no data with them.
func pagesOf(taken []layer, step time.Duration) []page {
	type address struct {
		db     Database
		number int64
	}

	found := map[address]page{}
	for _, l := range taken {
		for db, rows := range l.rows {
			at := address{db: db, number: l.slot.page}
			if _, has := found[at]; !has {
				found[at] = page{db: db, slot: l.slot, start: l.start, rows: emptyRows(step)}
			}
			_ = found[at].rows.Merge(rows)
		}
	}

	return slices.SortedFunc(maps.Values(found), page.compare)
}
