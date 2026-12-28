# Data Model: Segment Codec

The format is defined by [example.segment]. This document adds how each field maps to `Rows` and what the decoder checks. Nothing is stored in new exported types.

## Segment

| Part | Field | Encoding | Value | Refused as malformed when |
| --- | --- | --- | --- | --- |
| segment | version | unsigned | 1 | truncated; any other version gives `ErrUnknownVersion` |
| row | offset | unsigned | rows since the page start for the first row, since the previous row for the others | 0 for any row but the first; the row is too far from the page start |
| row | cells | unsigned | number of cells in the row | 0 |
| cell | key | unsigned | number × 2, plus 1 with a label | the number is 0; key and label do not ascend within the row |
| cell | label | unsigned, only with a label | label index | it does not fit into an `int` |

A segment has at least one row and ends with the last cell of a row. In addition, every field is refused when it is truncated, longer than 64 bits or not in its shortest form.

A positive number that is not in the schema gives `ErrUnknownStream`. This is checked as soon as the key is read.

## Payloads

| Type | Fields in order | Encoding |
| --- | --- | --- |
| counter | sum | unsigned |
| gauge | count; sum; min; max − min; last; time of last | unsigned; zigzag; zigzag; unsigned; zigzag; unsigned |
| histogram | count; sum; min; max − min; number of buckets; then distance and count of each bucket | unsigned |

| Field | Refused as malformed when |
| --- | --- |
| min of a histogram | it does not fit into an `int64` |
| max − min | min plus the distance does not fit into an `int64` |
| last | it is below min or above max |
| time of last | it is not below the step |
| bucket distance | 0 for any bucket but the first; the bucket is above 503 |

**Deliberately accepted**: any count, 0 included, for a cell or a bucket; any sum; a sum of buckets above the count. All of these can result from an addition that wrapped around.

## Mapping to `Rows`

| `Rows` | Segment |
| --- | --- |
| step | not stored; argument of `Decode` |
| start of the row | page start + index × step, where the index is the sum of all offsets so far |
| number, label | key and label; no label is −1 inside `Rows` |
| type | not stored; found in the schema by the number |
| sum, count, min, max, last | payload, 64 bits each |
| time of last | start of the row + stored nanoseconds, in UTC |
| buckets | index = sum of the distances so far; the slice is new and sorted |

Fields that a type does not have stay zero, as `Add` leaves them.

## Checks of the encoder

In this order; the first that fails decides the error.

| Check | Error |
| --- | --- |
| the rows are nil or zero | `ErrInvalidStep` |
| the page start is not the start of a row at this step | `ErrInvalidPage` |
| there are no cells | `ErrInvalidPage` |
| a row starts before the page, or too far after it | `ErrInvalidPage` |
| the schema has no stream with the number and type of a cell | `ErrUnknownStream` |

A label index is never checked against the schema.

## Checks of the decoder

1. The step is positive, else `ErrInvalidStep`.
2. The page start is the start of a row at this step, else `ErrInvalidPage`.
3. The version is 1, else `ErrUnknownVersion`; a truncated version is malformed.
4. The rows, until the input ends. The first problem ends the reading.

## Invariants

- `Decode(Encode(rows))` equals `rows` in every field, for the same schema, page start and step.
- `Encode(Decode(segment))` equals `segment` for every accepted segment.
- Neither method changes or keeps its arguments, and results share no memory with them.
