//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

type funcKind int

const (
	kindRate funcKind = iota + 1
	kindSum
	kindAverage
	kindMin
	kindMax
	kindLast
	kindDelta
	kindQuantile
)

// Func is what a point shows of the samples of its interval. It is comparable,
// immutable and safe for concurrent use, and its zero value is no function. A
// query refuses the zero value, and a function that the type of its stream does
// not have, with ErrInvalidQuery.
type Func struct {
	kind funcKind
	q    float64
}

var (
	// Rate is per second: the sum of a counter, the samples of a histogram.
	Rate = Func{kind: kindRate}
	// Sum is the sum of a counter or a histogram.
	Sum = Func{kind: kindSum}
	// Average is the average of a gauge or a histogram.
	Average = Func{kind: kindAverage}
	// Min is the smallest value of a gauge or a histogram.
	Min = Func{kind: kindMin}
	// Max is the largest value of a gauge or a histogram.
	Max = Func{kind: kindMax}
	// Last is the latest value of a gauge.
	Last = Func{kind: kindLast}
	// Delta is, for a gauge, the last value minus the one of the interval
	// before.
	Delta = Func{kind: kindDelta}
	// P50 is Quantile(0.50).
	P50 = Quantile(0.50)
	// P99 is Quantile(0.99).
	P99 = Quantile(0.99)
	// P999 is Quantile(0.999).
	P999 = Quantile(0.999)
)

// Quantile is the percentile q of a histogram, for q from 0 to 1. A query
// refuses any other q, NaN included, with ErrInvalidQuery.
func Quantile(q float64) Func {
	return Func{kind: kindQuantile, q: q}
}

// apply returns the point, without its time, of a known interval of that many
// seconds of a stream of the type. The interval before it, known too, serves
// Delta only. An interval without samples has the carried value of a gauge, or
// else a rate and a sum of 0 and no other function. A counter has no count of
// samples.
func (f Func) apply(before, at interval, kind StreamType, seconds float64) Point {
	switch {
	case f == Delta:
		return difference(before, at)
	case at.carried && !at.sampled:
		return Point{Value: float64(at.held), Known: true}
	case at.total.count == 0 && f != Rate && f != Sum:
		return Point{}
	}

	point := Point{Value: f.measure(at.total, kind, seconds), Count: at.total.count, Known: true}
	if kind == TypeCounter {
		point.Count = 0
	}

	return point
}

// measure returns the value of a function other than Delta of the merged
// samples of an interval. Only Rate and Sum may be asked of no samples.
func (f Func) measure(total summary, kind StreamType, seconds float64) float64 {
	switch f.kind {
	case kindRate:
		if kind == TypeHistogram {
			return float64(total.count) / seconds
		}

		return float64(total.sum) / seconds
	case kindSum:
		return float64(total.sum)
	case kindAverage:
		return float64(total.sum) / float64(total.count)
	case kindMin:
		return float64(total.min)
	case kindMax:
		return float64(total.max)
	case kindLast:
		return float64(total.last)
	default:
		return quantileOf(total, f.q)
	}
}

// difference is the last value of an interval minus the one of the interval
// before it. It is unknown when one of them has no value, and when the value
// decreased, because a decrease is a reset of the total. The integers are
// subtracted before they are converted, so large totals lose nothing.
func difference(before, at interval) Point {
	earlier, had := before.level()
	later, has := at.level()
	if !had || !has || later < earlier {
		return Point{}
	}

	grown := uint64(later) - uint64(earlier)

	return Point{Value: float64(grown), Count: at.total.count, Known: true}
}

// validFor tells whether a stream of the type has the function. The zero Func
// is one of no type.
func (f Func) validFor(kind StreamType) bool {
	switch f.kind {
	case kindRate, kindSum:
		return kind == TypeCounter || kind == TypeHistogram
	case kindAverage, kindMin, kindMax:
		return kind == TypeGauge || kind == TypeHistogram
	case kindLast, kindDelta:
		return kind == TypeGauge
	case kindQuantile:
		return kind == TypeHistogram && f.q >= 0 && f.q <= 1
	default:
		return false
	}
}
