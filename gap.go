//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"slices"
	"time"
)

// interval is what the rows of one point hold.
type interval struct {
	// total is the merge of the rows with samples.
	total summary
	// sampled is true when at least one row is merged into total.
	sampled bool
	// counted is the number of rows that have begun or have samples, and unknown
	// the number of those whose value is not known.
	counted, unknown int64
	// carried is true when a row without samples carries a value of a gauge,
	// and held is the last of these values.
	carried bool
	held    int64
}

// add returns the interval with a row with samples merged into it. It copies the
// buckets of the first one, because buckets.merge changes its receiver and a
// Snapshot never changes. The result takes over the buckets of i, which is not
// to be used again.
func (i interval) add(row summary) interval {
	i.counted++
	if !i.sampled {
		row.buckets = slices.Clone(row.buckets)
		i.total, i.sampled = row, true

		return i
	}

	total := i.total.merge(row)
	total.buckets = total.buckets.merge(row.buckets)
	i.total = total

	return i
}

// known is true when a row of the interval is known and the share of the unknown
// ones is at most xff. The share is a quotient, so that 29 rows of 100 are not
// above 0.29, which 0.29 of 100 rows rounds below.
func (i interval) known(xff float64) bool {
	return i.unknown < i.counted && float64(i.unknown)/float64(i.counted) <= xff
}

// level returns the last value of a gauge in the interval: that of its samples,
// or else the last one that it carries. It has none without either.
func (i interval) level() (int64, bool) {
	if i.sampled {
		return i.total.last, true
	}

	return i.held, i.carried
}

// carriedValue is what a row of a gauge without samples takes: the last value of
// the samples before it, until one heartbeat after its time. The zero
// carriedValue is carried into no row.
type carriedValue struct {
	value int64
	until time.Time
}

// miss returns the interval with a row without samples, which has the first
// state that applies. It has not begun, and does not count. It ended before the
// retention of the coarsest archive began, and is unknown. It is a row of a
// counter or a histogram, and is zero. It is a row of a gauge, which takes the
// carried value when it starts no later than the value is carried, and is
// unknown otherwise.
func (i interval) miss(within bounds, row int64, back reach, last carriedValue) interval {
	switch {
	case row > within.clock:
		return i
	case row < within.kept:
		i.unknown++
	case !back.gauge:
	case !within.startOfRow(row).After(last.until):
		i.carried, i.held = true, last.value
	default:
		i.unknown++
	}

	i.counted++

	return i
}

// intervals folds the rows of one track into the interval before the range and
// one interval for each point of the range, in this order. It uses no row before
// since, the first row to read: such a row is unknown. A row has samples, or
// else the state that miss gives it.
//
// The work does not grow with the length of the range: see visited.
func (b bounds) intervals(track map[int64]summary, since int64, back reach) []interval {
	before := b.first - b.rows
	low, high := b.visited(track, since)
	found := b.unvisited(low)

	var last carriedValue
	for row := low; row < high; row++ {
		s, has := track[row]
		if has {
			last = carriedValue{value: s.last, until: s.lastAt.Add(back.heartbeat)}
		}
		switch {
		case row < before:
		case has:
			at := (row - before) / b.rows
			found[at] = found[at].add(s)
		default:
			at := (row - before) / b.rows
			found[at] = found[at].miss(b, row, back, last)
		}
	}

	return found
}

// unvisited returns the interval before the range and one for each point, in
// which the rows below low, which are not looked at, count as unknown.
func (b bounds) unvisited(low int64) []interval {
	before := b.first - b.rows
	found := make([]interval, b.points()+1)
	for i := range found {
		skipped := min(max(low-before-int64(i)*b.rows, 0), b.rows)
		found[i].counted, found[i].unknown = skipped, skipped
	}

	return found
}

// visited returns the rows to look at, from low to before high. A row below low
// is unknown: it is before since, or it ended before the retention began and is
// before the first stored row. A row from high on has no samples and has not
// begun, or is after the range.
func (b bounds) visited(track map[int64]summary, since int64) (low, high int64) {
	low, high = b.kept, b.clock+1
	for row := range track {
		if row >= since {
			low, high = min(low, row), max(high, row+1)
		}
	}

	return max(low, since), min(high, b.end)
}
