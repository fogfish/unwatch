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
	"maps"
	"math"
	"slices"
	"time"
)

const version = 1

// Encode writes the rows of the page that starts at page as a segment of version
// 1, with all cells of rows. Equal rows give equal bytes. The page start is a
// multiple of the step since the Unix epoch, in any time zone. It is not stored,
// so Decode needs the same one. Encode does not know where the page ends: split
// the rows by page first, with Rows.Between.
//
// A segment holds the rows of one page, each relative to the start of the page.
// It is not the carrier payload of Recorder.Drain, which holds rows of absolute
// time and which Recorder.Absorb reads. The segment has no id.
//
// Encode returns ErrInvalidStep for nil or zero rows. It returns ErrInvalidPage
// for a page start that is not a multiple of the step, for rows without cells
// and for a row before the page start or more than about 292 years after it. It
// returns ErrUnknownStream for a cell whose number and type the schema does not
// have. A label index that the schema does not know is written as it is. With an
// error the segment is nil.
//
// The segment belongs to the caller. Encode does not change or keep rows, and it
// does not panic. A Schema is safe for concurrent use, but rows must not change
// while they are encoded.
func (s Schema) Encode(rows *Rows, page time.Time) ([]byte, error) {
	keys, err := pageKeys(rows, page)
	if err != nil {
		return nil, err
	}

	if err := s.checkStreams(keys); err != nil {
		return nil, err
	}

	return appendRows([]byte{version}, rows, keys, page), nil
}

// Decode reads the segment of the page that starts at page into new Rows of the
// step, ready for Merge and Coarsen. A segment stores neither the page start nor
// the step nor the types of the streams, so a wrong page start, step or stream
// type is not detected in general: the rows are then wrong.
//
// Decode returns ErrInvalidStep for a step that is not positive and
// ErrInvalidPage for a page start that is not a multiple of the step since the
// Unix epoch. It returns ErrUnknownVersion for a version other than 1,
// ErrUnknownStream for a number that the schema does not have and
// ErrMalformedSegment for anything else that Encode does not write. A segment is
// read completely or not at all: with an error the rows are nil. A segment cut
// exactly between two rows is itself a shorter segment, and is accepted.
//
// A label index that the schema does not know is kept: Cell.Label returns it,
// although Stream.Labels has no such position.
//
// The segment may come from anywhere. Decode does not panic, and its memory and
// time are bounded by the length of the segment, which the caller limits. The
// rows belong to the caller. Decode does not change or keep the segment. A
// Schema is safe for concurrent use.
func (s Schema) Decode(segment []byte, page time.Time, step time.Duration) (*Rows, error) {
	rows, err := NewRows(step)
	if err != nil {
		return nil, err
	}

	start := rows.rowOf(page)
	if !start.Equal(page) {
		return nil, errPageNotAligned.With(ErrInvalidPage, page, step)
	}

	r := &reader{data: segment}
	if err := readVersion(r); err != nil {
		return nil, err
	}

	if err := s.readRows(r, rows, start); err != nil {
		return nil, err
	}

	return rows, nil
}

func readVersion(r *reader) error {
	found := r.uvarint()
	if r.err == nil && found != version {
		r.fail(errVersionUnknown.With(ErrUnknownVersion, found))
	}

	return r.err
}

func (s Schema) readRows(r *reader, rows *Rows, start time.Time) error {
	index := uint64(0)
	for smallest := uint64(0); smallest == 0 || r.more(); smallest = 1 {
		index = s.readRow(r, rows, start, index, smallest)
	}

	return r.err
}

// readRow reads one interval of a segment or a payload, its offset from the
// previous one and then its cells, and returns its index, counted in steps from
// start. The offset is at least smallest.
func (s Schema) readRow(r *reader, rows *Rows, start time.Time, previous, smallest uint64) uint64 {
	at := r.at
	index := readRowIndex(r, previous, smallest, rows.step)
	s.readCells(r, rows, rowAfter(r, at, start, time.Duration(index)*rows.step))

	return index
}

func readRowIndex(r *reader, previous, smallest uint64, step time.Duration) uint64 {
	at := r.at
	offset := r.uvarint()
	switch {
	case offset < smallest:
		r.refuse(errRowRepeats, at)
	case offset > uint64(math.MaxInt64/int64(step))-previous:
		r.refuse(errRowTooFar, at)
	default:
		return previous + offset
	}

	return previous
}

func rowAfter(r *reader, at int, start time.Time, d time.Duration) time.Time {
	row := start.Add(d)
	if row.Sub(start) != d {
		r.refuse(errRowTooFar, at)
	}

	return row
}

func (s Schema) readCells(r *reader, rows *Rows, row time.Time) {
	at := r.at
	n := r.uvarint()
	if n == 0 {
		r.refuse(errRowEmpty, at)
	}

	last := key{row: row, label: -1}
	for ; n > 0 && r.err == nil; n-- {
		last = s.readCell(r, rows, last)
	}
}

func (s Schema) readCell(r *reader, rows *Rows, previous key) key {
	at := r.at
	k := s.readKey(r, previous.row)
	if k.compare(previous) <= 0 {
		r.refuse(errCellNotAfter, at)
	}

	held := readPayload(r, k.kind, k.row, rows.step)
	if r.err == nil {
		rows.cells[k] = held
	}

	return k
}

func (s Schema) readKey(r *reader, row time.Time) key {
	at := r.at
	head := r.uvarint()

	stream := s.numbered(head >> 1)
	switch {
	case head>>1 == 0:
		r.refuse(errNumberZero, at)
	case stream.kind == "":
		r.fail(errNumberUnknown.With(ErrUnknownStream, head>>1, at))
	}

	k := key{row: row, number: stream.desc.number, label: -1, kind: stream.kind}
	if head&1 == 1 {
		k.label = readLabel(r)
	}

	return k
}

func readLabel(r *reader) int {
	at := r.at
	label := r.uvarint()
	if label > math.MaxInt {
		r.refuse(errLabelTooLarge, at)
	}

	return int(label)
}

func (s Schema) numbered(number uint64) Stream {
	i := slices.IndexFunc(s.streams, func(x Stream) bool { return uint64(x.desc.number) == number })
	if i < 0 {
		return Stream{}
	}

	return s.streams[i]
}

func pageKeys(rows *Rows, page time.Time) ([]key, error) {
	step := rows.period()
	switch {
	case step <= 0:
		return nil, errStepNotPositive.With(ErrInvalidStep, step)
	case !rows.rowOf(page).Equal(page):
		return nil, errPageNotAligned.With(ErrInvalidPage, page, step)
	case len(rows.cells) == 0:
		return nil, errPageWithoutCells.With(ErrInvalidPage, page, step)
	}

	keys := slices.SortedFunc(maps.Keys(rows.cells), key.compare)

	return keys, checkReach(page, keys[0].row, keys[len(keys)-1].row)
}

func checkReach(page time.Time, rows ...time.Time) error {
	for _, row := range rows {
		if d := row.Sub(page); d < 0 || !page.Add(d).Equal(row) {
			return errRowOutOfPage.With(ErrInvalidPage, page, row)
		}
	}

	return nil
}

func (s Schema) checkStreams(keys []key) error {
	for _, k := range keys {
		if !s.declares(k.number, k.kind) {
			return errStreamNotDeclared.With(ErrUnknownStream, k.number, k.kind)
		}
	}

	return nil
}

func (s Schema) declares(number int, kind StreamType) bool {
	return slices.ContainsFunc(s.streams, func(x Stream) bool {
		return x.desc.number == number && x.kind == kind
	})
}

func appendRows(data []byte, rows *Rows, keys []key, page time.Time) []byte {
	previous := uint64(0)
	for len(keys) > 0 {
		n := cellsOfRow(keys)
		index := uint64(keys[0].row.Sub(page) / rows.step)

		data = binary.AppendUvarint(data, index-previous)
		data = binary.AppendUvarint(data, uint64(n))
		for _, k := range keys[:n] {
			data = appendCell(data, k, rows.cells[k])
		}

		keys, previous = keys[n:], index
	}

	return data
}

func cellsOfRow(keys []key) int {
	n := slices.IndexFunc(keys, func(k key) bool { return !k.row.Equal(keys[0].row) })
	if n < 0 {
		return len(keys)
	}

	return n
}

func appendCell(data []byte, k key, held summary) []byte {
	head := uint64(k.number) << 1
	if k.label < 0 {
		data = binary.AppendUvarint(data, head)
	} else {
		data = binary.AppendUvarint(data, head|1)
		data = binary.AppendUvarint(data, uint64(k.label))
	}

	return appendPayload(data, k.kind, k.row, held)
}
