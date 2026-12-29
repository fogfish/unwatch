//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"math"
	"time"
)

// horizon is 2200-01-01T00:00:00Z in seconds since the Unix epoch.
const horizon = 7_258_118_400

// bounds are the rows of one range, as numbers of rows of the selected archive
// since the Unix epoch.
type bounds struct {
	// step is the number of seconds of a row.
	step int64
	// rows is the number of rows of a point.
	rows int64
	// first is the first row of the range.
	first int64
	// end is the row after the last one of the range.
	end int64
	// kept is the first row that had not ended when the retention of the
	// coarsest archive began.
	kept int64
	// clock is the last row that has begun.
	clock int64
}

// rowAt returns the row that holds the time at, and the first row for a time
// before 1970.
func (b bounds) rowAt(at time.Time) int64 {
	return max(0, at.Unix()) / b.step
}

func (b bounds) holds(row int64) bool {
	return row >= b.first && row < b.end
}

// points returns how many points a range that is not empty has.
func (b bounds) points() int64 {
	return (b.end - b.first) / b.rows
}

// startOf returns the start of the interval of the point, in UTC.
func (b bounds) startOf(point int) time.Time {
	return time.Unix((b.first+int64(point)*b.rows)*b.step, 0).UTC()
}

// startOfRow returns the time at which the row starts, in UTC.
func (b bounds) startOfRow(row int64) time.Time {
	return time.Unix(row*b.step, 0).UTC()
}

// reach is what a read uses of the rows before its range. The zero reach is
// nothing, which is what counters and histograms need.
type reach struct {
	// gauge is true when a value is carried into the range and the first
	// difference needs the value before it.
	gauge bool
	// heartbeat is how long a value of a gauge is carried.
	heartbeat time.Duration
}

// reachOf returns the reach of the stream that the schema has with the number
// and the type.
func (s Schema) reachOf(number int, kind StreamType) reach {
	for _, stream := range s.streams {
		if stream.desc.number == number && kind == TypeGauge {
			return reach{gauge: true, heartbeat: stream.desc.heartbeat}
		}
	}

	return reach{}
}

// longestReach returns the reach of a read that serves every stream of the
// schema: that of the gauge with the longest heartbeat, and nothing without a
// gauge.
func (s Schema) longestReach() reach {
	found := reach{}
	for _, stream := range s.streams {
		if stream.kind == TypeGauge {
			found = reach{gauge: true, heartbeat: max(found.heartbeat, stream.desc.heartbeat)}
		}
	}

	return found
}

// firstRow returns the first row to read. For a gauge it is the row that holds
// the start of the range minus one interval and the heartbeat, but no row that
// ended before retained, the time at which the retention of the selected archive
// began, because TTL may or may not have removed it. It is never after the first
// row of the range.
func (b bounds) firstRow(back reach, retained time.Time) int64 {
	if !back.gauge {
		return b.first
	}

	wanted := (b.first-b.rows)*b.step - int64(back.heartbeat/time.Second)

	return min(b.first, max(max(0, wanted)/b.step, retained.Unix()/b.step))
}

// until returns the last second of the last row of the range.
func (b bounds) until() time.Time {
	return time.Unix(b.end*b.step-1, 0).UTC()
}

// checkTimes refuses a time before 1970 or from the year 2200 on.
func checkTimes(times ...time.Time) error {
	for _, at := range times {
		if seconds := at.Unix(); seconds < 0 || seconds >= horizon {
			return errQueryTime.With(ErrOutOfRange, at)
		}
	}

	return nil
}

// resolutionOf chooses the step of a range that is not empty. It returns the
// archives to read, of which the last is the selected one, and the rows of the
// range. The archive is the first one that covers from and needs at most limit
// points, or else the coarsest one with the smallest multiple of its step that
// does.
func resolutionOf(archives []Archive, now, from, to time.Time, limit int64) ([]Archive, bounds) {
	first, last := from.Unix(), to.Add(-time.Nanosecond).Unix()
	for i, archive := range archives {
		step := int64(archive.Step / time.Second)
		if !from.Before(now.Add(-archive.Retention)) && pointsOf(first, last, step) <= limit {
			return archives[:i+1], boundsOf(first, last, step, 1)
		}
	}

	step := int64(archives[len(archives)-1].Step / time.Second)

	return archives, boundsOf(first, last, step, smallestMultiple(first, last, step, limit))
}

func boundsOf(first, last, step, rows int64) bounds {
	length := step * rows

	return bounds{
		step:  step,
		rows:  rows,
		first: first / length * rows,
		end:   (last/length + 1) * rows,
	}
}

// pointsOf counts the intervals of the seconds, aligned to the Unix epoch, from
// the one of the first second to the one of the last.
func pointsOf(first, last, seconds int64) int64 {
	return last/seconds - first/seconds + 1
}

// smallestMultiple returns the smallest multiple of the step that needs at most
// limit points, where limit is positive. The count is the same between two
// multiples at which an end of the range changes its interval, so it jumps from
// one of them to the next.
func smallestMultiple(first, last, step, limit int64) int64 {
	k := int64(1)
	for pointsOf(first, last, k*step) > limit {
		k = min(nextChange(first, step, k), nextChange(last, step, k))
	}

	return k
}

// nextChange returns the next multiple above k at which the second is in an
// interval of another number.
func nextChange(second, step, k int64) int64 {
	number := second / (k * step)
	if number == 0 {
		return math.MaxInt64
	}

	return second/(number*step) + 1
}
