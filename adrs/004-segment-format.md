# ADR 004 - Segment format

**Status**: Accepted
**Date**: 2026-12-28

## Context

A segment is the only copy of the samples of one page. It is written once and read for as long as the data is kept, by releases that are newer and older than the one that wrote it. Appendix A.4 of [ARCHITECTURE.md](../.tars/spec/ARCHITECTURE.md) gives the layout and the bytes of one segment, but it does not say which gauge fields are zigzag-encoded, what unit the time of `last` has, what a decoder refuses, or how an encoder and a decoder are called. [ADR 003](003-rows-aggregation.md) asks this format to carry sums that wrapped around, any distance between minimum and maximum, and the exact time of `last`.

The decoder is the first function of the library that reads bytes it did not write. It runs inside applications, so a damaged segment must neither stop them nor exhaust their memory. The alternatives that were rejected are in [research.md](../specs/003-segment-codec/research.md).

## Decision

1. **The format is version 1 of appendix A.4.** A segment is the version followed by at least one row; a row is its offset, the number of its cells and at least one cell; a cell is its key, the label index if the key announces one, and a payload that the type of the stream decides. The key is the stream number × 2, plus 1 with a label. The first offset counts rows from the start of the page, every other one from the previous row. Every field is a varint.
2. **Three fields are zigzag-encoded: the sum, the minimum and the last of a gauge.** Every other field is the unsigned 64-bit pattern of its value. The maximum is written as `max − min`.
3. **The time of `last` is the number of nanoseconds since the start of its row.**
4. **There is one encoding of the same rows, and the decoder refuses every other input.** Rows ascend. The cells of a row ascend by stream number and then label, a cell without a label first. Buckets ascend. A varint has its shortest form. A segment is read completely or not at all: a refusal returns no rows.
5. **An announced number of cells or buckets only ends a loop.** It never sizes an allocation.
6. **An unknown stream number refuses the segment, and an unknown label index is kept.** The number alone decides the type of the payload, and a payload has no length prefix. The payload does not depend on the label.
7. **The public API is two methods of `Schema` and four errors.**

```go
func (Schema) Encode(rows *Rows, page time.Time) ([]byte, error)
func (Schema) Decode(segment []byte, page time.Time, step time.Duration) (*Rows, error)

const ErrUnknownVersion   = faults.Type("unknown segment version")
const ErrUnknownStream    = faults.Type("unknown stream")
const ErrMalformedSegment = faults.Type("malformed segment")
const ErrInvalidPage      = faults.Type("invalid page")
```

The schema gives the type of each stream in both directions. The page start, the step and the schema are not stored. `ErrInvalidStep` of ADR 003 is reused for rows without a step and for a step that is not positive.

## Consequences

- The bytes of version 1 are fixed for ever. A change of the format needs a new version, and a release that writes it must be preceded by the releases that read it.
- A stream must stay declared, with its type, until the last segment that holds it has expired.
- A new stream is deployed first to what decodes and then to what records. A new label needs no order.
- A segment has no length and no checksum. One that is cut between two rows is a valid, shorter segment and is not detected, so the store keeps a segment whole.
- A wrong page start, step or stream type cannot be detected in general. The rows are then wrong.
- The limit on the memory and the time of a decoder is the length of the segment that the caller accepts.
- A gauge cell of a 1-minute row spends 5 to 6 bytes on the time of `last`, and a sum that wrapped around to a negative number takes 10 bytes.
