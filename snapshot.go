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

// Point is the value of one interval of time. It is a plain value that its
// holder can change, and goroutines may share it while nobody does.
type Point struct {
	// Time is the start of the interval, in UTC.
	Time time.Time
	// Value is 0 when it is unknown.
	Value float64
	// Count is the number of samples behind Value, for histograms and gauges.
	Count uint64
	// Known is false when the value is unknown.
	Known bool
}

// Snapshot is what one read of a database returned. It is immutable and safe
// for concurrent use, and holds nothing that has to be closed. Reader.FetchAll
// makes it.
type Snapshot struct {
	schema Schema
	xff    float64
	// retained is the time at which the retention of the selected archive began
	// when the database was read.
	retained time.Time
	bounds   bounds
	tracks   tracks
	// filled is true when a stream has a row in the range.
	filled bool
}

// Series returns the series of one stream and function: a point for each
// interval of the range, in ascending order. It is empty for an empty range, and
// when no stream has a row in the range and the stream carries no value into it.
// It reads nothing from the store, and returns what Reader.Fetch returns for the
// same stream, function, range, stored data and clock.
//
// It returns ErrInvalidQuery for no stream, no function or a function that the
// type of the stream does not have, and ErrUnknownStream for a stream that the
// schema does not have, which the zero Snapshot has none of. With an error the
// series is nil. The caller owns the returned slice. Series is safe for
// concurrent use.
func (s Snapshot) Series(stream selectable, function Func) ([]Point, error) {
	of, err := selectionOf(stream, s.schema)
	if err != nil {
		return nil, err
	}

	if err := checkFunction(function, of.kind); err != nil {
		return nil, err
	}

	return s.series(of, function), nil
}

// series is Series of a selection and a function that are checked. An empty range
// has no rows, and only a gauge can have points when no stream has a row in the
// range.
func (s Snapshot) series(of selection, function Func) []Point {
	back := s.schema.reachOf(of.desc.number, of.kind)
	if s.bounds.end == s.bounds.first || !s.filled && !back.gauge {
		return []Point{}
	}

	track := s.tracks[trackID{number: of.desc.number, label: of.index(), kind: of.kind}]
	found := s.bounds.intervals(track, s.bounds.firstRow(back, s.retained), back)
	if !s.filled && !slices.ContainsFunc(found[1:], func(i interval) bool { return i.carried }) {
		return []Point{}
	}

	seconds := float64(s.bounds.rows * s.bounds.step)
	points := make([]Point, s.bounds.points())
	for i := range points {
		if found[i+1].known(s.xff) && (function != Delta || found[i].known(s.xff)) {
			points[i] = function.apply(found[i], found[i+1], of.kind, seconds)
		}
		points[i].Time = s.bounds.startOf(i)
	}

	return points
}

// Step returns the length of the interval of the points, a multiple of the step
// of the archive that was selected. It is the step of the finest archive for an
// empty range, and 0 for the zero Snapshot.
func (s Snapshot) Step() time.Duration {
	return time.Duration(s.bounds.rows*s.bounds.step) * time.Second
}
