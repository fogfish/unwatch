# Research: Segment Codec

No question was left open in the technical context. Each entry records a design choice that the specification leaves to the plan.

## R1. Shape of the API

- **Decision**: `func (Schema) Encode(rows *Rows, page time.Time) ([]byte, error)` and `func (Schema) Decode(segment []byte, page time.Time, step time.Duration) (*Rows, error)`.
- **Rationale**: Both directions need the schema, because the number of a stream alone decides the layout of its payload. As the receiver it cannot be forgotten, and the two methods stand side by side in the documentation. The remaining arguments have distinct types, so they cannot be swapped.
- **Alternatives considered**:
  - Functions `Encode` and `Decode` of the package: the names say too little in a flat package, and the carrier payload will need its own pair.
  - A method of `Rows` for encoding: decoding would then need a different shape.
  - A `Codec` type built from a schema: a constructor and a type without any state of their own.
  - `encoding.BinaryMarshaler`: it has no place for the schema, the page start and the step.
  - No schema on encoding: a stream missing from the schema would be stored without an error, and make the segment unreadable.

## R2. Errors

- **Decision**: `ErrUnknownVersion`, `ErrUnknownStream`, `ErrMalformedSegment` and `ErrInvalidPage`, each wrapped with a reason. `ErrInvalidStep` is reused for nil or zero `Rows` and for a step that is not positive.
- **Rationale**: Callers act differently on the first three: wait for a newer release, deploy the newer schema, or give up the segment. `ErrInvalidPage` is a mistake of the caller and not of the data. The existing pattern of `errors.go` fits: `reason.With(ErrX, arguments)` keeps `errors.Is` working.
- **Alternatives considered**: One error with a code needs a type assertion, against Principle XII. An error for each reason would export details that no scenario needs.

## R3. Signed values

- **Decision**: Zigzag for the sum, minimum and last of a gauge. All other fields are converted to `uint64` with their bits unchanged. The maximum is written as `uint64(max) − uint64(min)`.
- **Rationale**: Go defines unsigned subtraction and the conversion modulo 2^64. The distance is therefore exact for every pair with min ≤ max, and a negative sum of a counter returns unchanged. The published bytes show no zigzag on counters and histograms.
- **Check on decoding**: The distance must not exceed `uint64(MaxInt64) − uint64(min)`, which is exact by the same rule.
- **Alternatives considered**: Zigzag for the sums of counters and histograms would double them and break the published bytes.

## R4. Time of the last gauge sample

- **Decision**: Nanoseconds since the start of the row, unsigned. The decoder requires a value below the step.
- **Rationale**: ADR 003 requires an exact time, and `time.Duration` counts nanoseconds. A sample always lies inside its row, also after coarsening.
- **Cost**: Up to 6 bytes at a step of 1 minute, and up to 7 at 15 minutes and 4 hours.
- **Alternatives considered**: Seconds or milliseconds lose the exact time. A unit chosen for each value saves bytes only for round times, and measured times are not round.

## R5. One encoding only

- **Decision**: The decoder refuses everything that the encoder does not write: a varint that is not shortest, rows, cells or buckets that do not strictly ascend, an empty row, and values out of range.
- **Rationale**: Input → rows → bytes gives the input again, which a fuzz test can check without knowing the content. Strict order also makes a duplicate impossible, so a cell never replaces another silently.
- **How**: `binary.Uvarint` accepts longer forms. A varint of more than one byte whose last byte is zero is not shortest.
- **Alternatives considered**: Merging duplicates accepts input that no writer produces and hides damage. Extensions do not need tolerance, because the version changes with the format.

## R6. Bounds on memory and time

- **Decision**: No allocation is sized by a number in the segment. Cells and buckets are added one by one, after their bytes were read.
- **Rationale**: A cell takes at least 2 bytes and a bucket at least 2, so memory is proportional to the input. A cell has at most 504 buckets, because the index strictly ascends up to 503. An announced count of 2^64 − 1 fails at the first missing byte.
- **Evidence**: The fuzz test compares the bytes allocated by one call with a bound that is linear in the length of the input. Go runs fuzz seeds after all other tests of the package, so parallel tests do not disturb the measurement. A separate acceptance test covers the largest announced counts and does not run in parallel.
- **Alternatives considered**: Reserving `min(count, remaining bytes / 2)` is also safe and may save allocations. It is left until a benchmark asks for it.

## R7. No partial result

- **Decision**: `Decode` returns nil rows with every error, and `Encode` a nil slice.
- **Rationale**: A Consolidator that stored a part would lose the rest for good, because the source is already deleted ([storage.consolidation]).
- **Alternatives considered**: Returning the rows read so far beside the error is easy to misuse, because an ignored error looks like success.

## R8. Position of a row

- **Decision**: The distance of a row from the page start is `row.Sub(page)`, accepted only if it is not negative and `page.Add(distance)` equals the row. The offset is the distance divided by the step. The decoder keeps the running row index below `MaxInt64 / step` before it multiplies.
- **Rationale**: `Sub` returns the largest duration instead of failing when the distance does not fit. Adding it back detects this. The limit on the index prevents an overflow of the product.
- **Page start**: It must equal the start of its own row, found with the same function that aligns samples. That also removes the time zone and the monotonic clock, so decoded rows have the same keys as folded ones and can be merged.
- **Alternatives considered**: Passing the page span would also catch rows after the end of the page. The configuration of archives does not exist yet, and only the caller knows the span.
