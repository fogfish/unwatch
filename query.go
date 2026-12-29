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
	"math"
	"reflect"
	"runtime"
	"time"
)

const defaultMaxPoints = 500

type selectable interface {
	selected() selection
}

func (s CounterStream[N, S]) selected() selection {
	return s.unlabelled()
}

func (s GaugeStream[N, S]) selected() selection {
	return s.unlabelled()
}

func (s HistogramStream[N, S]) selected() selection {
	return s.unlabelled()
}

func (s LabelledCounter[N, S, L]) selected() selection {
	return s.unlabelled()
}

func (s LabelledGauge[N, S, L]) selected() selection {
	return s.unlabelled()
}

func (s LabelledHistogram[N, S, L]) selected() selection {
	return s.unlabelled()
}

func (s Counter) selected() selection {
	return s.of
}

func (s Gauge) selected() selection {
	return s.of
}

func (s Histogram) selected() selection {
	return s.of
}

// Query asks for one function of one stream over a range of time. It is a plain
// value that its holder can change, and goroutines may share it while nobody
// does. Reader.Fetch checks it, returns an error for what it refuses and does
// not keep it.
type Query struct {
	// Stream is a declared stream, or one label of it.
	Stream selectable
	// Func is what each point shows.
	Func Func
	// From is the start of the range, which is included.
	From time.Time
	// To is the end of the range, which is excluded.
	To time.Time
	// MaxPoints is the largest number of points. 0 stands for 500, and a
	// negative number is refused. Give at least 2: intervals are aligned to the
	// Unix epoch, so a single point that holds a whole range can be much longer
	// than the range. A range and MaxPoints that ask for more points than the
	// platform can address, which needs a 32-bit address space, are refused.
	MaxPoints int
}

// selectionOf returns what the stream selects, which the schema must have.
func selectionOf(stream selectable, schema Schema) (selection, error) {
	of, present := selectedBy(stream)
	if !present {
		return selection{}, errQueryStream.With(ErrInvalidQuery)
	}

	if !schema.declares(of.desc.number, of.kind) {
		return selection{}, errStreamNotDeclared.With(ErrUnknownStream, of.desc.number, of.kind)
	}

	return of, nil
}

// selectedBy is not present for a nil stream, a nil pointer to a declaration
// and the zero value of a selection.
func selectedBy(stream selectable) (of selection, present bool) {
	defer func() { present = recover() == nil && of.name != nil }()

	return stream.selected(), true
}

// checkFunction refuses a function that a stream of the type does not have.
func checkFunction(function Func, kind StreamType) error {
	if !function.validFor(kind) {
		return errQueryFunction.With(ErrInvalidQuery, kind)
	}

	return nil
}

// checkMaxPoints returns the largest number of points that a query allows.
func checkMaxPoints(maxPoints int) (int, error) {
	if maxPoints < 0 {
		return 0, errQueryMaxPoints.With(ErrInvalidQuery, maxPoints)
	}

	return cmp.Or(maxPoints, defaultMaxPoints), nil
}

// checkPoints refuses a series that the platform cannot address, whose
// allocation would panic. A series is folded from one interval for each point
// and one before them, and the intervals and the points are held at once.
func checkPoints(points int64) error {
	point := uint64(reflect.TypeFor[Point]().Size())
	folded := uint64(reflect.TypeFor[interval]().Size())
	if uint64(points) > (addressable()-folded)/(point+folded) {
		return errQueryPoints.With(ErrInvalidQuery, points)
	}

	return nil
}

// addressable returns the number of bytes that the platform can address: those
// of its pointers, but half of 32 bits on mips, which keeps the upper half for
// its kernel, and 32 bits on wasm, whose memory is smaller than its pointers.
func addressable() uint64 {
	switch runtime.GOARCH {
	case "mips", "mipsle":
		return math.MaxInt32
	case "wasm":
		return math.MaxUint32
	default:
		return uint64(^uintptr(0))
	}
}
