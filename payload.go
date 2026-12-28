//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"encoding/binary"
	"math"
	"time"
)

const highestBucket = 503

func appendPayload(data []byte, kind StreamType, row time.Time, held summary) []byte {
	switch kind {
	case TypeCounter:
		return appendCounter(data, held)
	case TypeGauge:
		return appendGauge(data, row, held)
	default:
		return appendHistogram(data, held)
	}
}

func readPayload(r *reader, kind StreamType, row time.Time, step time.Duration) summary {
	switch kind {
	case TypeCounter:
		return readCounter(r)
	case TypeGauge:
		return readGauge(r, row, step)
	default:
		return readHistogram(r)
	}
}

func readCounter(r *reader) summary {
	return summary{sum: int64(r.uvarint())}
}

func readGauge(r *reader, row time.Time, step time.Duration) summary {
	held := summary{count: r.uvarint(), sum: r.varint(), min: r.varint()}
	held.max = readMax(r, held.min)
	held.last = readLast(r, held.min, held.max)
	held.lastAt = readLastAt(r, row, step)

	return held
}

func readHistogram(r *reader) summary {
	held := summary{count: r.uvarint(), sum: int64(r.uvarint())}
	held.min = readMin(r)
	held.max = readMax(r, held.min)
	held.buckets = readBuckets(r)

	return held
}

func readMin(r *reader) int64 {
	at := r.at
	low := r.uvarint()
	if low > math.MaxInt64 {
		r.refuse(errMinTooLarge, at)
	}

	return int64(low)
}

func readMax(r *reader, low int64) int64 {
	at := r.at
	width := r.uvarint()
	if width > uint64(math.MaxInt64)-uint64(low) {
		r.refuse(errMaxTooLarge, at)
	}

	return int64(uint64(low) + width)
}

func readLast(r *reader, low, high int64) int64 {
	at := r.at
	last := r.varint()
	if last < low || last > high {
		r.refuse(errLastOutOfRange, at)
	}

	return last
}

func readLastAt(r *reader, row time.Time, step time.Duration) time.Time {
	at := r.at
	past := r.uvarint()
	if past >= uint64(step) {
		r.refuse(errLastOutOfRow, at)
	}

	return row.Add(time.Duration(past)).UTC()
}

func readBuckets(r *reader) buckets {
	var counted buckets

	index := 0
	for n := r.uvarint(); n > 0 && r.err == nil; n-- {
		index = readBucketIndex(r, index, len(counted) == 0)
		counted = append(counted, bucket{index: index, count: r.uvarint()})
	}

	return counted
}

func readBucketIndex(r *reader, previous int, first bool) int {
	at := r.at
	distance := r.uvarint()
	switch {
	case distance == 0 && !first:
		r.refuse(errBucketRepeats, at)
	case distance > uint64(highestBucket-previous):
		r.refuse(errBucketTooHigh, at)
	default:
		return previous + int(distance)
	}

	return previous
}

func appendCounter(data []byte, held summary) []byte {
	return binary.AppendUvarint(data, uint64(held.sum))
}

func appendGauge(data []byte, row time.Time, held summary) []byte {
	data = binary.AppendUvarint(data, held.count)
	data = binary.AppendVarint(data, held.sum)
	data = binary.AppendVarint(data, held.min)
	data = binary.AppendUvarint(data, uint64(held.max)-uint64(held.min))
	data = binary.AppendVarint(data, held.last)

	return binary.AppendUvarint(data, uint64(held.lastAt.Sub(row)))
}

func appendHistogram(data []byte, held summary) []byte {
	data = binary.AppendUvarint(data, held.count)
	data = binary.AppendUvarint(data, uint64(held.sum))
	data = binary.AppendUvarint(data, uint64(held.min))
	data = binary.AppendUvarint(data, uint64(held.max)-uint64(held.min))

	return appendBuckets(data, held.buckets)
}

func appendBuckets(data []byte, counted buckets) []byte {
	data = binary.AppendUvarint(data, uint64(len(counted)))

	previous := 0
	for _, b := range counted {
		data = binary.AppendUvarint(data, uint64(b.index-previous))
		data = binary.AppendUvarint(data, b.count)
		previous = b.index
	}

	return data
}
