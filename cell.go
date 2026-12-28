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
	"iter"
	"time"
)

type key struct {
	row    time.Time
	number int
	label  int
	kind   StreamType
}

func (k key) compare(another key) int {
	return cmp.Or(
		k.row.Compare(another.row),
		cmp.Compare(k.number, another.number),
		cmp.Compare(k.label, another.label),
		cmp.Compare(k.kind, another.kind),
	)
}

type summary struct {
	sum     int64
	count   uint64
	min     int64
	max     int64
	last    int64
	lastAt  time.Time
	buckets buckets
}

func summaryOf(sample Sample, at time.Time) summary {
	v := sample.value

	switch sample.of.kind {
	case TypeCounter:
		return summary{sum: v}
	case TypeGauge:
		return summary{sum: v, count: 1, min: v, max: v, last: v, lastAt: at.Round(0).UTC()}
	default:
		return summary{sum: v, count: 1, min: v, max: v}
	}
}

func (s summary) merge(another summary) summary {
	s.sum += another.sum
	s.count += another.count
	s.min = min(s.min, another.min)
	s.max = max(s.max, another.max)

	if cmp.Or(another.lastAt.Compare(s.lastAt), cmp.Compare(another.last, s.last)) > 0 {
		s.last, s.lastAt = another.last, another.lastAt
	}

	return s
}

// Cell is the aggregate of the samples of one row, stream number, label and
// type, as Rows.Cells yields it. It is a copy: it never changes and is safe for
// concurrent use. A field that the type of the cell does not have is zero. The
// zero Cell has an empty type and no content. No method of Cell fails or
// panics.
//
// Sums and counts that overflow 64 bits wrap around, as integers in Go do.
type Cell struct {
	key     key
	summary summary
}

// Row returns the start of the row, in UTC. Every type has it.
func (c Cell) Row() time.Time {
	return c.key.row
}

// Number returns the number of the stream. Every type has it.
func (c Cell) Number() int {
	return c.key.number
}

// Label returns the position of the label in Stream.Labels, where 0 is other.
// For a cell without a label it returns 0 and false. Every type has it.
//
// A cell of rows that Schema.Decode returned, also after Merge or Coarsen, may
// hold an index for which Stream.Labels has no position, because a newer schema
// wrote the segment. Check the index against the length of Stream.Labels before
// you use it to index that slice.
func (c Cell) Label() (index int, labelled bool) {
	if c.key.kind == "" || c.key.label < 0 {
		return 0, false
	}

	return c.key.label, true
}

// Type returns the type of the stream. Every type has it.
func (c Cell) Type() StreamType {
	return c.key.kind
}

// Sum returns the sum of the values. Counter, gauge and histogram cells have
// it.
func (c Cell) Sum() int64 {
	return c.summary.sum
}

// Count returns the number of samples. Gauge and histogram cells have it, a
// counter cell returns 0.
func (c Cell) Count() uint64 {
	return c.summary.count
}

// Min returns the smallest value. Gauge and histogram cells have it, a counter
// cell returns 0.
func (c Cell) Min() int64 {
	return c.summary.min
}

// Max returns the largest value. Gauge and histogram cells have it, a counter
// cell returns 0.
func (c Cell) Max() int64 {
	return c.summary.max
}

// Last returns the value of the latest sample and its time, in UTC. Among
// samples of the same time it is the largest value. Only a gauge cell has it,
// other cells return 0 and the zero time.
func (c Cell) Last() (value int64, at time.Time) {
	return c.summary.last, c.summary.lastAt
}

// Buckets iterates the buckets that hold a value, as index and count, in the
// ascending order of the index. Only a histogram cell has them, other cells
// yield nothing.
//
// Bucket i holds the values greater than 2^(i/8) and at most 2^((i+1)/8), and
// the value 1 is in bucket 0. The value 0 is in no bucket: the number of zeros
// is Count minus the sum of the buckets.
func (c Cell) Buckets() iter.Seq2[int, uint64] {
	return func(yield func(int, uint64) bool) {
		for _, b := range c.summary.buckets {
			if !yield(b.index, b.count) {
				return
			}
		}
	}
}
