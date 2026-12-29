//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"iter"
	"maps"
	"slices"
	"time"
)

// Rows aggregates samples into cells at one step. A row is an interval of one
// step, which starts at a multiple of the step since the Unix epoch. A cell
// folds the samples of one row, stream number, label and type. Rows does not
// check a sample against a schema.
//
// Rows changes in place and is not safe for concurrent use: guard it with a
// lock when goroutines share it. It must not be changed while Cells is
// iterated.
//
// Make Rows with NewRows. On a nil or zero Rows, Add does nothing, Cells yields
// nothing, and Merge and Coarsen return ErrInvalidStep.
type Rows struct {
	step  time.Duration
	cells map[key]summary
}

// NewRows makes empty Rows of the step. The step must be positive, otherwise it
// returns nil and an error that matches ErrInvalidStep. The caller owns the
// result, which is not safe for concurrent use without a lock.
func NewRows(step time.Duration) (*Rows, error) {
	if step <= 0 {
		return nil, errStepNotPositive.With(ErrInvalidStep, step)
	}

	return &Rows{step: step, cells: map[key]summary{}}, nil
}

// Add folds the sample into the cell of the row that holds the time at. The
// time may be in any order and any location. It does nothing for an invalid
// sample, so check Sample.Valid first to count what is dropped. It does not
// fail or panic.
//
// Add changes r, which needs a lock when goroutines share it. It does not
// change the sample.
func (r *Rows) Add(sample Sample, at time.Time) {
	if r == nil || r.step <= 0 || !sample.Valid() {
		return
	}

	k := key{
		row:    r.rowOf(at),
		number: sample.of.desc.number,
		label:  sample.of.index(),
		kind:   sample.of.kind,
	}

	var one [1]bucket
	counted := buckets(one[:0])
	if sample.of.kind == TypeHistogram {
		counted = counted.observe(sample.value)
	}

	r.fold(k, summaryOf(sample, at), counted)
}

func (r *Rows) rowOf(at time.Time) time.Time {
	epoch := time.Unix(0, 0)
	shift := epoch.Sub(epoch.Truncate(r.step))

	return at.Add(-shift).Truncate(r.step).Add(shift).UTC()
}

func (r *Rows) fold(k key, s summary, counted buckets) {
	held, has := r.cells[k]
	if has {
		s = held.merge(s)
	}

	s.buckets = held.buckets.merge(counted)
	r.cells[k] = s
}

// count returns how many cells r, which is not nil, holds.
func (r *Rows) count() int {
	return len(r.cells)
}

// removeOne removes one cell of r, any one of them: the caller uses it where all
// cells are of one row, and so are equally old. It does nothing for empty Rows.
func (r *Rows) removeOne() {
	for k := range r.cells {
		delete(r.cells, k)

		return
	}
}

// Merge adds the cells of other to r. It changes r only, and the two share no
// data. Both must have the same step, and neither may be nil or zero, otherwise
// it returns an error that matches ErrInvalidStep and changes nothing.
//
// Merge is associative and commutative: the order and the grouping of merges do
// not change the result. It is not safe to call while another goroutine changes
// r or other.
//
// Merge does not remove duplicates, so a sample that both hold counts twice. A
// Reader removes them before it merges: a segment id counts once in a page, and
// a chunk that a consolidated segment names as its source is ignored.
func (r *Rows) Merge(other *Rows) error {
	step, another := r.period(), other.period()
	if step <= 0 || step != another {
		return errStepsDiffer.With(ErrInvalidStep, step, another)
	}

	for k, s := range other.cells {
		r.fold(k, s, s.buckets)
	}

	return nil
}

func (r *Rows) period() time.Duration {
	if r == nil {
		return 0
	}

	return r.step
}

// Coarsen returns new Rows of a longer step, which hold the cells of r folded
// into the rows of that step. The step must be a positive multiple of the step
// of r, and r must not be nil or zero, otherwise it returns nil and an error
// that matches ErrInvalidStep.
//
// Coarsen does not change r, and the result shares no data with it. The caller
// owns the result. It is safe to call concurrently with other calls that only
// read r, not with Add or Merge on r.
func (r *Rows) Coarsen(step time.Duration) (*Rows, error) {
	present := r.period()
	if present <= 0 || step <= 0 || step%present != 0 {
		return nil, errStepNotMultiple.With(ErrInvalidStep, step, present)
	}

	coarse := &Rows{step: step, cells: map[key]summary{}}
	for k, s := range r.cells {
		k.row = coarse.rowOf(k.row)
		coarse.fold(k, s, s.buckets)
	}

	return coarse, nil
}

// Between returns new Rows of the same step with the cells whose row starts at
// from or later and before to, so that rows can be split by page before they are
// encoded. From after to gives Rows without cells, and a nil or zero r gives
// zero Rows.
//
// Between does not change r, and the result shares no data with it that can
// change. The caller owns the result. It is safe to call concurrently with other
// calls that only read r, not with Add or Merge on r.
func (r *Rows) Between(from, to time.Time) *Rows {
	if r.period() <= 0 {
		return &Rows{}
	}

	part := &Rows{step: r.step, cells: map[key]summary{}}
	for k, s := range r.cells {
		if k.row.Before(from) || !k.row.Before(to) {
			continue
		}

		s.buckets = slices.Clone(s.buckets)
		part.cells[k] = s
	}

	return part
}

// Cells iterates the cells of r in the order of row, stream number and label,
// where a cell without a label comes first. Cells that differ in type only
// follow the order of the type names. A nil or zero Rows yields nothing.
//
// Each Cell is a copy, which the caller may keep. Rows must not be changed
// during the iteration. It is safe to iterate concurrently with other calls
// that only read r.
func (r *Rows) Cells() iter.Seq[Cell] {
	return func(yield func(Cell) bool) {
		if r == nil {
			return
		}

		for _, k := range slices.SortedFunc(maps.Keys(r.cells), key.compare) {
			held := r.cells[k]
			held.buckets = slices.Clone(held.buckets)
			if !yield(Cell{key: k, summary: held}) {
				return
			}
		}
	}
}
