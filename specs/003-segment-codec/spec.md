# Feature Specification: Segment Codec

**Feature Branch**: `003-segment-codec`

**Created**: 2026-12-28

**Status**: Draft

**Input**: Issue F0003, "Segment codec": aggregated rows are stored in a few dozen bytes, in a versioned format that later releases can still read.

**Normative source**: [example.segment] and [schema.streams], both amended by this feature; [example.consolidated], [storage.page], [write.aggregation] and [model.stream-types]. Where this document and a block differ, the block wins.

The users of this feature are the parts of Unwatch that store or read segments: the Recorder, the aggregator, the Consolidator and the Reader ([write.aggregation]), and the Go developers who build them.

## User Scenarios & Testing *(mandatory)*

The scenarios use the streams of [schema.streams]: `requests` (counter, 1), `errors` (counter, 2), `latency` (histogram, 3, labels `query` and `mutate`) and `storage` (gauge, 4). Times are UTC on 2026-12-28.

"The example rows" are the content of the segment in [example.segment], at a step of 1 minute on the page that starts at 09:00. "The example segment" is its 35 bytes. "The consolidated rows" and "the consolidated segment" are those of [example.consolidated]: a step of 15 minutes, the page that starts at 08:00, and 24 bytes.

### User Story 1 - Store rows in a compact segment (Priority: P1)

A writer turns the rows of one page into one segment, small enough that many fit into an item of 1 KB.

**Why this priority**: Nothing can be stored without it, and the bytes are permanent once written.

**Independent Test**: Encode the example rows and compare the result with the published bytes.

**Acceptance Scenarios**:

1. **Given** the example rows, **When** they are encoded, **Then** the result is exactly the 35 bytes of [example.segment].
2. **Given** the consolidated rows, **When** they are encoded, **Then** the result is exactly the 24 bytes of [example.consolidated].
3. **Given** `storage` with −5 at 09:05:10, 7 at 09:05:20 and 20 at 09:05:30, **When** the rows are encoded, **Then** the segment is `01 05 01` followed by the gauge cell `08 03 2c 09 19 28 80 d8 8e e1 6f` of [example.segment].
4. **Given** the same samples added in different orders, or merged from different parts, **When** each result is encoded, **Then** all segments are equal byte for byte.
5. **Given** rows of which one starts before the page, **When** they are encoded, **Then** it is refused with a typed error and there is no segment.
6. **Given** rows with a stream that the schema does not have, or has with another type, **When** they are encoded, **Then** it is refused with a typed error and there is no segment.

---

### User Story 2 - Read a segment back without loss (Priority: P1)

A reader turns a segment back into the rows that were stored, and goes on folding them with the rows of other segments.

**Why this priority**: The segment is the only copy of the data. Every result that Unwatch shows passes through this step.

**Independent Test**: Generate rows of all three cell types, encode and decode them, and compare every field.

**Acceptance Scenarios**:

1. **Given** the example segment, **When** it is decoded, **Then** the rows equal the example rows in every field.
2. **Given** the consolidated segment, **When** it is decoded, **Then** the rows equal the consolidated rows in every field.
3. **Given** any rows of counters, gauges and histograms, with and without labels, **When** they are encoded and decoded, **Then** the result equals the original in every field, the time of every `last` to the nanosecond included.
4. **Given** a gauge that observed the smallest and the largest 64-bit value, **When** its rows are encoded and decoded, **Then** minimum, maximum and last are unchanged.
5. **Given** a counter and a histogram whose sums wrapped around to a negative number, **When** their rows are encoded and decoded, **Then** the sums are unchanged.
6. **Given** any rows A and B of one step and page, **When** both are encoded, decoded and then merged, **Then** the result equals A merged with B directly.

---

### User Story 3 - Survive any input (Priority: P1)

A reader receives bytes that it did not write: truncated, damaged or made by an attacker. It refuses them and continues with the next segment.

**Why this priority**: The decoder runs inside applications. One bad segment must not stop them or exhaust their memory.

**Independent Test**: Decode every prefix of the example segments, damaged variants, and generated input.

**Acceptance Scenarios**:

1. **Given** any sequence of bytes, **When** it is decoded, **Then** the result is either rows or a typed error, and never a panic.
2. **Given** a short segment that announces the largest possible number of cells or buckets, **When** it is decoded, **Then** it is refused as malformed, and the memory used is bounded by the length of the input and not by the announced number.
3. **Given** the example segment cut inside a row, or an empty input, **When** it is decoded, **Then** it is refused as malformed and no rows are returned.
4. **Given** a segment with a row without cells, a repeated row, cells or buckets out of order or repeated, a number not in its shortest form, a bucket above 503, a maximum that does not fit into 64 bits, or a time of last outside its row, **When** it is decoded, **Then** it is refused as malformed.
5. **Given** any input that the decoder accepts, **When** the rows are encoded again for the same page and schema, **Then** the result is the input, byte for byte.

---

### User Story 4 - Read data of another release (Priority: P2)

Writers and readers are deployed at different times, so a reader meets segments of a newer format or schema. It can tell these cases from damage.

**Why this priority**: It decides whether an upgrade loses data. It matters only once segments of two releases exist.

**Independent Test**: Encode with one schema and decode with an older one; change the version of a segment and decode it.

**Acceptance Scenarios**:

1. **Given** the example segment with version 0 or 2 in place of 1, **When** it is decoded, **Then** it is refused with an unknown-version error, whatever follows the version.
2. **Given** the example segment and a schema without `latency`, **When** it is decoded, **Then** it is refused with an unknown-stream error, and no rows are returned, those of `requests` and `errors` included.
3. **Given** a segment with label index 3 of `latency`, **When** it is decoded with a schema that declares two labels, **Then** the cell has label index 3 and all its fields, and encoding it again with that schema gives the same bytes.
4. **Given** each kind of refusal, **When** the caller examines the error, **Then** unknown version, unknown stream and malformed segment can be told apart without reading the text.

### Edge Cases

- **Rows without cells** have no segment, because [example.segment] requires at least one row. Encoding them is refused, so a caller does not store an empty record.
- **A page start that is not a multiple of the step** since the Unix epoch, on encoding or decoding, is refused. No row could start there.
- **A nil or zero-value `Rows`, or a step that is not positive**, is refused with `ErrInvalidStep`.
- **A row so far from the page start** that the distance does not fit into the time arithmetic (about 292 years) is refused in both directions, and never wraps to another time. Every row whose distance does fit, the furthest one included, is written and read back.
- **A page start in another time zone** that names the same instant gives the same bytes and the same rows.
- **A counter to which only zeros were added** keeps its cell with sum 0.
- **A histogram of zeros only** has a count and no buckets.
- **A count of a cell or a bucket that wrapped around**, to 0 included, is kept. The decoder therefore does not require that the buckets add up to at most the count.
- **One number with cells of two types** cannot be encoded: at least one of them differs from the schema.
- **A stream number 0** in a segment is malformed, not unknown, because no schema can contain it.
- **A segment cut exactly between two rows** is itself a valid, shorter segment, and is accepted. The format has no length or checksum, and the store keeps a segment whole.
- **A wrong step, page start or schema type** given to the decoder cannot be detected in general, because the segment does not store them. The rows are then wrong, but nothing panics.

## Requirements *(mandatory)*

### Functional Requirements

**Format**

- **FR-001**: The root package MUST provide an encoder from `Rows` to a segment and a decoder from a segment to `Rows`, in the format of [example.segment], with version 1.
- **FR-002**: Both MUST be given the schema and the start of the page. The step MUST come from the rows on encoding, and from the caller on decoding.
- **FR-003**: The offset of the first row MUST be relative to the start of the page, and every other offset to the previous row.
- **FR-004**: The sum, minimum and last of a gauge MUST be zigzag-encoded. Every other field MUST be an unsigned varint. A negative sum of a counter or a histogram MUST be carried as the same 64 bits.
- **FR-005**: The time of the last gauge sample MUST be stored exactly, as nanoseconds since the start of its row.
- **FR-006**: Equal rows MUST give equal bytes, whatever the order in which they were folded.

**Encoding**

- **FR-007**: The encoder MUST refuse, with a typed error and without a segment: rows without cells; a row before the page start; a page start that is not a multiple of the step; and a stream that the schema does not have with that number and type.
- **FR-008**: The encoder MUST accept a label index that the schema does not know, so that decoded rows can always be stored again.
- **FR-009**: The encoder MUST NOT change the rows.

**Decoding**

- **FR-010**: Decoding an encoded segment with the same schema, page start and step MUST return rows equal to the original in every field, for every cell type.
- **FR-011**: The decoder MUST treat its input as untrusted: no input may cause a panic, and memory and time MUST be bounded by the length of the input. An announced number of cells or buckets MUST NOT be trusted before the bytes for them are present.
- **FR-012**: The decoder MUST check the version first, and MUST refuse one that it does not know with a typed error of its own.
- **FR-013**: The decoder MUST refuse a segment with a stream number that the schema does not know with a typed error of its own.
- **FR-014**: The decoder MUST keep a cell whose label index the schema does not know, with that index.
- **FR-015**: The decoder MUST refuse every other input that no encoder writes, with a typed error for malformed segments. Whatever it accepts MUST encode to the same bytes again.
- **FR-016**: A refusal MUST return no rows at all, not the part that was read.
- **FR-017**: The decoder MUST NOT change or retain its input, and the rows it returns MUST belong to the caller.

**Contract and evidence**

- **FR-018**: Callers MUST be able to match each typed error without its text. An error text MUST NOT contain the content of the segment beyond a position, a version or a stream number.
- **FR-019**: The bytes of version 1 MUST be fixed by tests on the published examples, so that a later release cannot change them unnoticed.
- **FR-020**: A property test MUST cover FR-010 for all three cell types, a fuzz test with a stored seed corpus MUST cover FR-011 and FR-015, and benchmarks MUST cover encoding and decoding and report allocations.

**Out of scope**: segment ids, chunks, page numbers and storage; splitting rows by page, which the caller does; the carrier payload, which names several rows of absolute time ([write.carrier]); what each caller does with a refused segment; compression.

### Key Entities

- **Segment**: a versioned binary record of the cells of one page, written once and never changed.
- **Page start**: the time that the first row offset is relative to. It is part of the key under which a segment is stored, not of the segment.
- **Version**: the first field of a segment, which names its format.
- **Key**: the stream number of a cell and whether a label index follows.
- **Schema**: the source of the type of each stream number, and so of the layout of its payload.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: The two published examples are reproduced exactly in both directions: 35 bytes for five cells in two rows, and 24 bytes for three cells in one row.
- **SC-002**: Storing and reading back loses nothing, for all generated cases of all three cell types, extreme and overflowed values included.
- **SC-003**: The same data always gives the same bytes, whatever the number of writers and the order of folding.
- **SC-004**: No generated or damaged input crashes the application or makes it use memory out of proportion to the size of the input.
- **SC-005**: A caller can tell a newer format, a newer schema and a malformed segment apart, and never receives a part of a segment as if it were the whole.
- **SC-006**: The cost of writing and reading a segment is measured by repeatable benchmarks, so that a later change can be compared.
- **SC-007**: Every acceptance scenario above has a passing test, and `task check` passes.

## Assumptions

**Decided by the amendments of this feature**

- **Zigzag applies to the sum, minimum and last of a gauge only.** The distance between minimum and maximum is never negative, and the published examples write the sum of counters and histograms without zigzag.
- **An unknown stream number refuses the whole segment.** Its payload cannot be skipped without a length, and the published bytes leave no room for one. Returning the cells before it was rejected: the Consolidator would store them as complete, and the rest would be lost. [write.carrier] already treats a payload with an unknown stream this way.
- **An unknown label index is kept.** The payload can be read without it. Folding it into `other` was rejected, because an older aggregator or Consolidator would then destroy the label for good.
- **A stream must stay declared until its last segment expires.** This follows from the refusal, and [schema.streams] did not say it: replacing a retired number by `_` at once would make the history of all streams in the same segments unreadable. That block is amended for this reason, in addition to [example.segment].
- **The time of last is stored in nanoseconds.** [example.segment] names no unit. [ADR 003](../../adrs/003-rows-aggregation.md#consequences) requires an exact time. It costs up to 6 bytes for each gauge cell of a 1-minute row.
- **The decoder accepts one encoding only.** Refusing longer varints and repeated or unordered parts makes damage visible, and lets the fuzz test compare bytes. A later format gets a new version, so this strictness blocks no extension.

**Chosen as conservative defaults**

- The encoder takes the schema too. Without it, a stream missing from the schema would be stored successfully and make its segment unreadable.
- The codec is given the start of the page but not its span. It therefore cannot refuse rows after the end of the page; the caller splits rows by page.
- The memory limit is the length of the input, which the caller already holds. There is no further setting.
- The issue and its blocks give no names for the encoder, the decoder and the errors. The plan chooses them, and exports only these: the aggregator and the Consolidator are packages of their own and need them.
- The plan adds the new terms to [arch.glossary], names the codec as a hot path in [arch.nfr], and records the format in a decision record.
- The issue's words "gauge values that may be negative" are read together with the overflow rule of [model.stream-types]: a wrapped sum of a counter or a histogram needs no zigzag to be carried exactly.
