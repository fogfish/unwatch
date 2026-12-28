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

	"github.com/fogfish/faults"
)

type reader struct {
	data []byte
	at   int
	err  error
}

func (r *reader) fail(err error) {
	if r.err == nil {
		r.err = err
	}
}

func (r *reader) refuse(reason faults.Safe1[int], at int) {
	r.fail(reason.With(ErrMalformedSegment, at))
}

func (r *reader) more() bool {
	return r.err == nil && r.at < len(r.data)
}

func (r *reader) uvarint() uint64 {
	if r.err != nil {
		return 0
	}

	v, n := binary.Uvarint(r.data[r.at:])
	switch {
	case n == 0:
		r.refuse(errNumberTruncated, r.at)
	case n < 0:
		r.refuse(errNumberTooWide, r.at)
	case n > 1 && r.data[r.at+n-1] == 0:
		r.refuse(errNumberPadded, r.at)
	default:
		r.at += n
		return v
	}

	return 0
}

func (r *reader) varint() int64 {
	v := r.uvarint()

	return int64(v>>1) ^ -int64(v&1)
}
