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
	"math/big"
	"math/bits"
	"slices"
)

var thresholds = thresholdsOfScale3()

func thresholdsOfScale3() (table [7]uint64) {
	for j := range table {
		root := new(big.Int).Lsh(big.NewInt(1), uint(497+j))
		for range 3 {
			root.Sqrt(root)
		}
		table[j] = root.Uint64()
	}

	return table
}

func bucketOf(value int64) (int, bool) {
	if value < 2 {
		return 0, value == 1
	}

	e := bits.Len64(uint64(value-1)) - 1
	k, _ := slices.BinarySearch(thresholds[:], uint64(value)<<(62-e))

	return 8*e + k, true
}

type bucket struct {
	index int
	count uint64
}

func (b bucket) compare(index int) int {
	return cmp.Compare(b.index, index)
}

type buckets []bucket

func (b buckets) observe(value int64) buckets {
	if index, has := bucketOf(value); has {
		return append(b, bucket{index: index, count: 1})
	}

	return b
}

func (b buckets) merge(another buckets) buckets {
	for _, added := range another {
		at, has := slices.BinarySearchFunc(b, added.index, bucket.compare)
		if has {
			b[at].count += added.count
			continue
		}
		b = slices.Insert(b, at, added)
	}

	return b
}
