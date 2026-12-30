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
	"hash/crc32"
	"time"
)

// payloadVersion is the version of the carrier payload. It is counted apart from
// that of a segment, and the bytes of a version never change.
const payloadVersion = 1

// encodeCarried writes cells of rows as a carrier payload of version 1: the
// version, the step in seconds, the number of intervals, the intervals as in a
// segment with their times counted from the Unix epoch, and the CRC-32 (IEEE,
// big-endian) of all bytes before it. The keys are those of the cells to write,
// at least one, sorted by key.compare. Every row is within the reach of the
// epoch.
func encodeCarried(rows *Rows, keys []key) []byte {
	data := binary.AppendUvarint(nil, payloadVersion)
	data = binary.AppendUvarint(data, uint64(rows.step/time.Second))
	data = binary.AppendUvarint(data, uint64(intervalsOf(keys)))
	data = appendRows(data, rows, keys, time.Unix(0, 0).UTC())

	return binary.BigEndian.AppendUint32(data, crc32.ChecksumIEEE(data))
}

func intervalsOf(keys []key) int {
	n := 0
	for ; len(keys) > 0; n++ {
		keys = keys[cellsOfRow(keys):]
	}

	return n
}

// decodeCarried reads a carrier payload into new Rows of the step of the finest
// archive. It accepts the payload completely or returns the reason to refuse it.
// A number that the payload announces only ends a loop and never sizes an
// allocation, so memory and time are bounded by the length of the payload, which
// the caller judges first. It neither changes nor keeps the payload.
func (s Schema) decodeCarried(payload []byte, finest Archive) (*Rows, error) {
	r := &reader{data: payload}
	if err := readCarriedHeader(r, finest.Step); err != nil {
		return nil, err
	}

	rows := emptyRows(finest.Step)
	latest := s.readIntervals(r, rows)
	if r.more() {
		r.fail(errPayloadTail)
	}

	if _, err := finest.At(latest); err != nil {
		r.fail(err)
	}

	if r.err != nil {
		return nil, r.err
	}

	return rows, nil
}

// readCarriedHeader judges the version, then the check at the end of the
// payload, which it cuts off, and then the step.
func readCarriedHeader(r *reader, step time.Duration) error {
	if found := r.uvarint(); found != payloadVersion {
		r.fail(errPayloadVersion)
	}

	if r.err != nil {
		return r.err
	}

	end := len(r.data) - crc32.Size
	if end < r.at || binary.BigEndian.Uint32(r.data[end:]) != crc32.ChecksumIEEE(r.data[:end]) {
		return errPayloadCheck
	}
	r.data = r.data[:end]

	if found := r.uvarint(); found != uint64(step/time.Second) {
		r.fail(errPayloadStep)
	}

	return r.err
}

// readIntervals reads the number of intervals and then that many of them into
// rows, and returns the start of the latest one.
func (s Schema) readIntervals(r *reader, rows *Rows) time.Time {
	epoch := time.Unix(0, 0).UTC()

	n := r.uvarint()
	if n == 0 {
		r.fail(errPayloadRows)
	}

	index := uint64(0)
	for smallest := uint64(0); n > 0 && r.err == nil; n, smallest = n-1, 1 {
		index = s.readRow(r, rows, epoch, index, smallest)
	}

	return epoch.Add(time.Duration(index) * rows.step)
}
