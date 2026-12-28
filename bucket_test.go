//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"fmt"
	"math"
	"math/big"
	"testing"
	"testing/quick"
	"time"

	"github.com/fogfish/it/v2"
)

func histogramOf(t *testing.T, values ...int64) entry {
	t.Helper()

	rows := rowsOf(time.Minute)
	for _, value := range values {
		rows.Add(latency.Observe(value), clock(9, 5, 0))
	}

	return single(t, rows)
}

func bucketOf(value int64) int {
	index := -1
	rows := rowsOf(time.Minute, record{latency.Observe(value), clock(9, 5, 0)})
	for cell := range rows.Cells() {
		for bucket := range cell.Buckets() {
			index = bucket
		}
	}

	return index
}

func samplesInBuckets(buckets []pair) uint64 {
	total := uint64(0)
	for _, bucket := range buckets {
		total += bucket.count
	}

	return total
}

func positive(random uint64, shift uint8) int64 {
	return max(int64(random>>1>>(shift%63)), 1)
}

func upperBound(index int) int64 {
	root := new(big.Int).Lsh(big.NewInt(1), uint(index+1))
	for range 3 {
		root.Sqrt(root)
	}

	return root.Int64()
}

// Scenario 2.1 from specs/002-rows-aggregation/spec.md
func TestHistogramCountsValuesInBuckets(t *testing.T) {
	t.Parallel()

	got := histogramOf(t, 98, 105, 120, 410)

	it.Then(t).Should(
		it.Seq(got.buckets).Equal(pair{52, 1}, pair{53, 1}, pair{55, 1}, pair{69, 1}),
	)
}

// Scenario 2.2 from specs/002-rows-aggregation/spec.md
func TestExactPowerIsInTheLowerBucket(t *testing.T) {
	t.Parallel()

	powers := histogramOf(t, 1, 2, 4, 1024)
	above := histogramOf(t, 3, 1025)

	it.Then(t).Should(
		it.Seq(powers.buckets).Equal(pair{0, 1}, pair{7, 1}, pair{15, 1}, pair{79, 1}),
		it.Seq(above.buckets).Equal(pair{12, 1}, pair{80, 1}),
	)
}

// Scenario 2.3 from specs/002-rows-aggregation/spec.md
func TestZeroIsInNoBucket(t *testing.T) {
	t.Parallel()

	got := histogramOf(t, 0, 0, 5)

	it.Then(t).Should(
		it.Equal(got.count, uint64(3)),
		it.Equal(got.sum, int64(5)),
		it.Equal(got.min, int64(0)),
		it.Equal(got.max, int64(5)),
		it.Equal(samplesInBuckets(got.buckets), uint64(1)),
	)
}

// Scenario 2.4 from specs/002-rows-aggregation/spec.md
func TestLargestValueHasTheHighestBucket(t *testing.T) {
	t.Parallel()

	got := histogramOf(t, math.MaxInt64)

	it.Then(t).Should(
		it.Seq(got.buckets).Equal(pair{503, 1}),
	)
}

// Scenario 2.5 from specs/002-rows-aggregation/spec.md
func TestLargerValueIsNotInLowerBucket(t *testing.T) {
	t.Parallel()

	property := func(a, b uint64, shiftA, shiftB uint8) bool {
		small, large := positive(a, shiftA), positive(b, shiftB)
		if small > large {
			small, large = large, small
		}
		below, above := bucketOf(small), bucketOf(large)

		return below >= 0 && below <= above
	}

	it.Then(t).Should(
		it.Nil(quick.Check(property, quickly())),
	)
}

func TestBucketBoundaries(t *testing.T) {
	t.Parallel()

	var wrong []int
	for index := range 503 {
		bound := upperBound(index)
		if below := bucketOf(bound); below < 0 || below > index || bucketOf(bound+1) <= index {
			wrong = append(wrong, index)
		}
	}

	it.Then(t).Should(
		it.Equal(fmt.Sprint(wrong), "[]"),
	)
}
