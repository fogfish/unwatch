//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import "math"

// roundingSlack is the share of a rank by which it is lowered before it is
// rounded up, so that 0.07 of 100 samples is rank 7 although the product of the
// floating point numbers is above 7. The rank is never lowered by more than
// maxSlack of a sample, which the share alone passes from 10^12 samples on.
const (
	roundingSlack = 1e-12
	maxSlack      = 0.5
)

// quantileOf estimates the percentile q, from 0 to 1, of a histogram summary
// that has samples. The first and the last rank are the minimum and the maximum,
// which are exact, and so are the zeros, the samples that no bucket holds.
func quantileOf(total summary, q float64) float64 {
	rank := rankOf(q, total.count)
	switch rank {
	case 1:
		return float64(total.min)
	case total.count:
		return float64(total.max)
	}

	zeros := total.count - total.buckets.samples()
	if rank <= zeros {
		return 0
	}

	middle := middleOf(total.buckets.indexOf(rank - zeros))

	return min(max(middle, float64(total.min)), float64(total.max))
}

// rankOf returns the rank of the sample that is the percentile q of count
// samples, from 1 to count. The percentile 1 is the last rank without a product,
// which does not hold a count above 2^52 to the sample.
func rankOf(q float64, count uint64) uint64 {
	if q == 1 {
		return count
	}

	product := q * float64(count)
	rank := uint64(math.Ceil(product - min(product*roundingSlack, maxSlack)))

	return min(max(rank, 1), count)
}

// middleOf returns the geometric middle of the bounds of the bucket, which has
// the smallest worst error of its values.
func middleOf(index int) float64 {
	return math.Exp2(float64(2*index+1) / 16)
}

func (b buckets) samples() uint64 {
	total := uint64(0)
	for _, held := range b {
		total += held.count
	}

	return total
}

// indexOf returns the index of the bucket that holds the sample of the rank,
// counted from the first sample of the buckets, which are in ascending order.
func (b buckets) indexOf(rank uint64) int {
	for _, held := range b {
		if rank <= held.count {
			return held.index
		}
		rank -= held.count
	}

	return 0
}
