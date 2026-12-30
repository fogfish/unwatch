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
// error of NewSchema and of ParseSchema matches it with errors.Is.
const ErrInvalidSchema = faults.Type("invalid schema")

// ErrInvalidStep is the error of a step that does not fit. NewRows and
// Schema.Decode return it for a step that is not positive, Schema.Encode for nil
// or zero rows, Rows.Merge for two steps that differ and Rows.Coarsen for a step
// that is not a positive multiple of the present one. Match it with errors.Is.
const ErrInvalidStep = faults.Type("invalid step")

// ErrUnknownVersion is the error of a segment of a version that Schema.Decode
// does not read. Its text holds the version. Decode judges the version before
// the rest of the segment. Reader.Fetch and Reader.FetchAll return it for such a
// stored segment, and their text holds its sort key and segment id too. Match it
// with errors.Is.
const ErrUnknownVersion = faults.Type("unknown segment version")

// ErrUnknownStream is the error of a stream that the schema does not have.
// Schema.Encode returns it for a cell whose number and type the schema does not
// have, and its text holds both. Schema.Decode returns it for such a number in a
// segment, which a newer schema may have written, and its text holds the number
// and the position in bytes. Reader.Fetch and Snapshot.Series return it for a
// query of a stream that the schema does not have, and Reader.Fetch and
// Reader.FetchAll for a stored segment that holds such a number, with its sort
// key and segment id in the text. Match it with errors.Is.
const ErrUnknownStream = faults.Type("unknown stream")

// ErrMalformedSegment is the error of a segment that Schema.Encode does not
// write, such as a damaged one. Schema.Decode returns it, and its text holds the
// position in bytes and the reason. A Store returns it for an empty segment
// given to Append. Reader.Fetch and Reader.FetchAll return it for a stored
// segment that Decode refuses, and their text holds its sort key and segment id
// too. Match it with errors.Is.
const ErrMalformedSegment = faults.Type("malformed segment")

// ErrInvalidPage is the error of rows and a page start that do not fit
// together. Schema.Encode returns it for a page start that is not a multiple of
// the step, rows without cells and a row out of reach of the page start, and
// Schema.Decode for a page start that is not a multiple of the step. Its text
// holds the page start, and the step or the row. Match it with errors.Is.
const ErrInvalidPage = faults.Type("invalid page")

// ErrInvalidConfig is the error of a configuration or an archive that cannot be
// used. Config.Resolve and Archive.At return it, and its text holds the name of
// the field, or "archive N" with the ID. ddb.New returns it for a nil client or
// an empty table name, and a Store for a range of an archive that is not
// configured, with "archive N" in the text. Append of a ddb.Store that ddb.New
// did not make returns it too. NewRecorder returns it for a schema without
// streams or a nil sender, direct.New for a nil store or an empty environment
// name, and Send of a direct.Sink that direct.New did not make. NewReader
// returns it for a schema without streams or a nil store, and Reader.Fetch and
// Reader.FetchAll for a Reader that NewReader did not make. A handler that
// package github.com/fogfish/unwatch/lambda wraps returns it when the handler
// that was given to it is nil. ParseArchives returns it for a text that
// FormatArchives does not write and for archives that break a rule.
// consolidator.New returns it for such archives, a schema without streams or a
// nil store, and Handle of a Consolidator that New did not make. iac.New returns
// it for a schema without streams, for a field of Props that cannot be used and
// for settings of the consolidator above 4 KB. Match it with errors.Is.
const ErrInvalidConfig = faults.Type("invalid config")

// ErrNotImplemented is the error of a capability that is not implemented yet.
// Config.Resolve returns it for the sink Queue, and its text names the sink and
// the check of the SQS message retention. Match it with errors.Is.
const ErrNotImplemented = faults.Type("not implemented")

// ErrOutOfRange is the error of a value that no sort key can hold. Archive.At,
// and a Store for the start or end of a range, return it for a time before 1970
// or after the last page, and Slot.SortKey and Slot.Key for a chunk outside 0
// to 1295. Reader.Fetch and Reader.FetchAll return it for a range that is not
// empty with a time before 1970, from the year 2200 on or without a page. Its
// text holds the value. Match it with errors.Is.
const ErrOutOfRange = faults.Type("out of range")

// ErrInvalidKey is the error of a page key or a segment id that cannot address a
// segment. Slot.Key returns it for the zero database or the zero Slot,
// NewSegmentID for a text that is no id, NewDatabase for a text that is no name
// of a database, and a Store for a zero key, id or database. Match it with
// errors.Is.
const ErrInvalidKey = faults.Type("invalid key")

// ErrMalformedChunk is the error of a stored item that a Store does not write,
// such as one with a damaged sort key or without an expiry. NewChunk and a Store
// return it, and its text holds the sort key. Append of a Store may return it
// although the segment was written, and repeating the call is harmless. Match it
// with errors.Is.
const ErrMalformedChunk = faults.Type("malformed chunk")

// ErrInvalidQuery is the error of a query that cannot be answered: no stream or
// no function, a function that the stream type does not have, a percentile
// outside 0 to 1, a negative number of points or a series of more points than
// the platform can address. Reader.Fetch, Reader.FetchAll and Snapshot.Series
// return it. Match it with errors.Is.
const ErrInvalidQuery = faults.Type("invalid query")

const errUnusableName = faults.Type("Go type gives no usable name")

const errDatabaseName = faults.Type("database name is not a kind and an identity separated by ':'")

const (
	errArchivesText = faults.Type("archives: not the text that FormatArchives writes")
	errSchemaText   = faults.Type("schema: not the text that FormatSchema writes")
	errSchemaNumber = faults.Safe1[int]("schema: number %d is not positive or is used twice")
)

const (
	errKeyDatabase = faults.Type("page key: database is zero")
	errKeySlot     = faults.Type("page key: slot is not made by Archive.At")
	errSegmentID   = faults.Type("segment id is not 7 or 8 characters of 0-9a-z")
)

const (
	errChunkSortKey  = faults.Safe1[string]("chunk %q: sort key is not 8 characters of 0-9a-z")
	errChunkExpiry   = faults.Safe1[string]("chunk %s: expiry is not after the Unix epoch")
	errChunkSegments = faults.Safe1[string]("chunk %s: no segments, a zero id or an empty segment")
)

const (
	errArchiveID         = faults.Safe1[int]("archive %d: id is not between 0 and 35")
	errArchiveStep       = faults.Safe2[int, time.Duration]("archive %d: step %s is not a positive whole number of seconds")
	errArchivePage       = faults.Safe2[int, time.Duration]("archive %d: page %s is not a whole number of seconds of at least 1 minute")
	errArchiveRetention  = faults.Safe2[int, time.Duration]("archive %d: retention %s is not a positive whole number of seconds")
	errArchiveStepOfPage = faults.Safe3[int, time.Duration, time.Duration]("archive %d: step %s does not divide page %s")
)

const (
	errRecorderSchema = faults.Type("new recorder: schema has no streams")
	errRecorderSender = faults.Type("new recorder: sender is nil")
)

const errFlushNotStarted = faults.Type("flush: not started")

const (
	errQueryStream    = faults.Type("query: no stream")
	errQueryFunction  = faults.Safe1[StreamType]("query: Func is not one of a %s stream, or its percentile is outside 0 to 1")
	errQueryMaxPoints = faults.Safe1[int]("query: MaxPoints %d is negative")
	errQueryPoints    = faults.Safe1[int64]("query: %d points are more than the platform can address")
	errQueryTime      = faults.Safe1[time.Time]("query: time %s is before 1970 or not before 2200")
)

const (
	errReaderSchema  = faults.Type("new reader: schema has no streams")
	errReaderStore   = faults.Type("new reader: store is nil")
	errReaderNotMade = faults.Type("reader: not made by NewReader")
)

const errSegmentRead = faults.Safe2[string, SegmentID]("chunk %s, segment %s")

const errQueueMode = faults.Type("Sink Queue: queue mode, with its check of the SQS message retention against LateLimit, is not implemented")

const (
	errSinkUnknown       = faults.Safe1[Sink]("Sink %d is neither Direct nor Queue")
	errFlushInterval     = faults.Safe1[time.Duration]("FlushInterval %s is negative and not EveryInvocation")
	errFlushTimeout      = faults.Safe1[time.Duration]("FlushTimeout %s is negative")
	errWindow            = faults.Safe1[time.Duration]("Window %s is not between 0 and 300s")
	errLateLimitNegative = faults.Safe1[time.Duration]("LateLimit %s is negative")
	errMemoryCap         = faults.Safe1[int]("MemoryCap %d is negative")
	errPayloadLimit      = faults.Safe1[int]("PayloadLimit %d is negative")
	errXFF               = faults.Safe1[float64]("XFF %g is not above 0 and at most 1")
)

const (
	errArchiveTwice       = faults.Safe1[int]("archive %d: id is used twice")
	errStepNotCoarser     = faults.Safe3[int, time.Duration, time.Duration]("archive %d: step %s is not a larger multiple of the finer step %s")
	errStepOfFinerPage    = faults.Safe3[int, time.Duration, time.Duration]("archive %d: step %s does not divide the finer page %s")
	errRetentionNotLonger = faults.Safe3[int, time.Duration, time.Duration]("archive %d: retention %s is not above the finer retention %s")
	errRetentionOfPage    = faults.Safe3[int, time.Duration, time.Duration]("archive %d: retention %s is not above the coarser page %s")
	errLateLimitRetention = faults.Safe3[int, time.Duration, time.Duration]("archive %d: LateLimit %s is not below the retention %s less 1h")
)

const (
	errTimeOutOfRange  = faults.Safe2[int, time.Time]("archive %d: time %s is before 1970 or after the last page")
	errChunkOutOfRange = faults.Safe1[int]("chunk %d is not between 0 and 1295")
)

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
	errPayloadVersion = faults.Type("payload: unknown version")
	errPayloadCheck   = faults.Type("payload: check does not match the content")
	errPayloadStep    = faults.Type("payload: step is not that of the finest archive")
	errPayloadRows    = faults.Type("payload: no rows")
	errPayloadTail    = faults.Type("payload: bytes are left after the last row")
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
	errLabelsType        = faults.Safe2[string, string]("stream %s: labels: %s")
	errLabelTwice        = faults.Safe2[string, string]("stream %s: label %q is declared twice")
	errLabelNotAllowed   = faults.Safe2[string, string]("stream %s: label %q is not allowed")
	errNegativeHeartbeat = faults.Safe2[string, time.Duration]("stream %s: heartbeat %s is negative")
	errNamelessStream    = faults.Safe2[int, int]("position %d, number %d: Go type gives no usable name")
	errNilStream         = faults.Safe1[int]("position %d: stream is nil")
)
