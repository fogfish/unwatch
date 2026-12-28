//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"time"

	"github.com/fogfish/faults"
)

// ErrInvalidSchema is the error of a schema with a wrong declaration. Every
// error of NewSchema matches it with errors.Is.
const ErrInvalidSchema = faults.Type("invalid schema")

// ErrInvalidStep is the error of a step that does not fit. NewRows and
// Schema.Decode return it for a step that is not positive, Schema.Encode for nil
// or zero rows, Rows.Merge for two steps that differ and Rows.Coarsen for a step
// that is not a positive multiple of the present one. Match it with errors.Is.
const ErrInvalidStep = faults.Type("invalid step")

// ErrUnknownVersion is the error of a segment of a version that Schema.Decode
// does not read. Its text holds the version. Decode judges the version before
// the rest of the segment. Match it with errors.Is.
const ErrUnknownVersion = faults.Type("unknown segment version")

// ErrUnknownStream is the error of a stream that the schema does not have.
// Schema.Encode returns it for a cell whose number and type the schema does not
// have, and its text holds both. Schema.Decode returns it for such a number in a
// segment, which a newer schema may have written, and its text holds the number
// and the position in bytes. Match it with errors.Is.
const ErrUnknownStream = faults.Type("unknown stream")

// ErrMalformedSegment is the error of a segment that Schema.Encode does not
// write, such as a damaged one. Schema.Decode returns it, and its text holds the
// position in bytes and the reason. Match it with errors.Is.
const ErrMalformedSegment = faults.Type("malformed segment")

// ErrInvalidPage is the error of rows and a page start that do not fit
// together. Schema.Encode returns it for a page start that is not a multiple of
// the step, rows without cells and a row out of reach of the page start, and
// Schema.Decode for a page start that is not a multiple of the step. Its text
// holds the page start, and the step or the row. Match it with errors.Is.
const ErrInvalidPage = faults.Type("invalid page")

const errUnusableName = faults.Type("Go type gives no usable name")

const (
	errPageNotAligned    = faults.Safe2[time.Time, time.Duration]("page start %s is not a multiple of step %s")
	errPageWithoutCells  = faults.Safe2[time.Time, time.Duration]("page start %s, step %s: rows have no cells")
	errRowOutOfPage      = faults.Safe2[time.Time, time.Time]("page start %s: row %s is before it or too far after it")
	errStreamNotDeclared = faults.Safe2[int, StreamType]("schema has no stream with number %d and type %s")
)

const (
	errVersionUnknown = faults.Safe1[uint64]("segment has version %d")
	errNumberUnknown  = faults.Safe2[uint64, int]("number %d at position %d: schema has no such stream")
)

const (
	errNumberTruncated = faults.Safe1[int]("position %d: number is truncated")
	errNumberTooWide   = faults.Safe1[int]("position %d: number is longer than 64 bits")
	errNumberPadded    = faults.Safe1[int]("position %d: number is not in its shortest form")
	errRowRepeats      = faults.Safe1[int]("position %d: row offset is 0")
	errRowTooFar       = faults.Safe1[int]("position %d: row is too far from the page start")
	errRowEmpty        = faults.Safe1[int]("position %d: row has no cells")
	errNumberZero      = faults.Safe1[int]("position %d: stream number is 0")
	errCellNotAfter    = faults.Safe1[int]("position %d: cell is not after the cell before it")
	errLabelTooLarge   = faults.Safe1[int]("position %d: label index does not fit into an int")
	errMinTooLarge     = faults.Safe1[int]("position %d: minimum does not fit into an int64")
	errMaxTooLarge     = faults.Safe1[int]("position %d: maximum does not fit into an int64")
	errLastOutOfRange  = faults.Safe1[int]("position %d: last value is below the minimum or above the maximum")
	errLastOutOfRow    = faults.Safe1[int]("position %d: time of the last value is not below the step")
	errBucketRepeats   = faults.Safe1[int]("position %d: bucket distance is 0")
	errBucketTooHigh   = faults.Safe1[int]("position %d: bucket is above the highest one")
)

const (
	errStepNotPositive = faults.Safe1[time.Duration]("step %s is not positive")
	errStepsDiffer     = faults.Safe2[time.Duration, time.Duration]("steps %s and %s do not match")
	errStepNotMultiple = faults.Safe2[time.Duration, time.Duration]("step %s is not a positive multiple of %s")
)

const (
	errNumberNotPositive = faults.Safe2[string, int]("stream %s: number %d is not positive")
	errNumberTwice       = faults.Safe3[int, string, string]("number %d is used twice, by %s and %s")
	errURNTwice          = faults.Safe3[string, int, int]("URN %s is used twice, by numbers %d and %d")
	errLabelTwice        = faults.Safe2[string, string]("stream %s: label %q is declared twice")
	errLabelNotAllowed   = faults.Safe2[string, string]("stream %s: label %q is not allowed")
	errNegativeHeartbeat = faults.Safe2[string, time.Duration]("stream %s: heartbeat %s is negative")
	errNamelessStream    = faults.Safe2[int, int]("position %d, number %d: Go type gives no usable name")
	errNilStream         = faults.Safe1[int]("position %d: stream is nil")
)
