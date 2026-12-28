# Implementation Plan: Segment Codec

**Branch**: `003-segment-codec` | **Date**: 2026-12-28 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/003-segment-codec/spec.md`

## Summary

Add two methods to `Schema` in the root package. `Encode` writes `Rows` as a segment, and `Decode` reads a segment into new `Rows`, in the format of [example.segment]. The encoder walks the cells in their fixed order, so equal rows give equal bytes. The decoder accepts only what the encoder writes. This one rule covers damaged input, and gives the fuzz test a strong property: accepted input encodes to the same bytes again.

## Technical Context

**Language/Version**: Go, minimum 1.26

**Primary Dependencies**: `github.com/fogfish/faults` v0.3.2; no new module. `encoding/binary` provides the varints

**Storage**: N/A; the codec works on byte slices

**Testing**: `task check` (race detector), with `github.com/fogfish/it/v2` v2.2.4; `testing/quick` with a fixed seed for the property tests; native fuzzing through `task fuzz`

**Target Platform**: any platform Go supports, 32-bit included; no cgo

**Project Type**: library, a single module with a flat root package

**Performance Goals**: no time budget; `task bench` gives the first figures and the allocations

**Constraints**: no panic on any input; memory and time bounded by the length of the segment; bytes fixed for ever by version 1

**Scale/Scope**: segments of tens of bytes to some hundred kilobytes, schemas of tens of streams; the exported surface is [contracts/api.md](contracts/api.md)

## Constitution Check

Checked before research and again after design. Binding ADRs: [ADR 001](../../adrs/001-system-architecture.md), [ADR 002](../../adrs/002-stream-identity-and-declarations.md) and [ADR 003](../../adrs/003-rows-aggregation.md).

| Principle | Result | How the design meets it |
| --- | --- | --- |
| I. Documentation, ADRs | Pass, with work | Four blocks are amended in amend.md. ADR 004 records the format and the API before any code. The consequences that ADR 003 places on this codec are met (decisions 3 and 4) |
| II. Glossary | Pass | [arch.glossary] is amended with the terms of this feature |
| III. Flat package | Pass | Root package only, as [arch.packages] places the codec. No graduation criterion is met by this feature |
| IV. Functional style | Pass | Both methods leave their arguments unchanged. The buffer and the reading position change in unexported code only |
| V. Simplicity | Pass | Two methods and four errors, each needed by a scenario; no option, no interface for versions |
| VI. TDD | Pass | Tests come first and fail on their assertions. The decoder has a native fuzz test with seeds under `testdata/fuzz/`. Benchmarks report allocations |
| VII. Dependencies | Pass | Standard library only |
| VIII. Acceptance tests | Pass | One black-box test for each of the 21 scenarios, and an example for each story |
| IX. Public API | Pass | Errors and no panics, also for nil `Rows` and the zero `Schema`. GoDoc states ownership of the slices |
| X. Citizenship | Pass | No state, no output. Error texts hold positions and numbers, never recorded values |
| XI. Resource bounds | Pass, see below | The bound is the length of the slice that the caller passes |
| XII. Errors, docs | Pass, with work | Errors through `faults`; GoDoc, `doc.go` and README are updated |
| XIII, XIV. Release, security | Pass | Only additions to the API. Counts are never used to allocate |

**Principle XI** asks for documented, consumer-configurable limits on untrusted input. `Decode` reads no stream: it gets a complete slice, so the caller sets the limit by the length it accepts. GoDoc says so. A separate setting would repeat it.

## Design decisions

The reasons and alternatives are in [research.md](research.md). The layout and all checks are in [data-model.md](data-model.md).

1. **Methods of `Schema`** (R1): `Encode(rows, page)` and `Decode(segment, page, step)`. The schema decides the type of each payload in both directions.
2. **Four exported errors** (R2): unknown version, unknown stream, malformed segment, and invalid page. The last one is for rows and a page start that do not fit together; a step that is not positive stays `ErrInvalidStep`.
3. **Three zigzag fields; everything else is the unsigned 64-bit pattern** (R3). This carries sums that wrapped around and any distance between minimum and maximum.
4. **Nanoseconds for the time of last** (R4), as ADR 003 requires.
5. **One encoding only** (R5). Rows, cells and buckets must strictly ascend, and varints must be shortest. Ascending order also proves that nothing is repeated.
6. **Announced counts only end loops** (R6). They never size an allocation, and the first missing byte stops the loop.
7. **All-or-nothing** (R7): the first error ends the reading, and no rows are returned.
8. **Exact time arithmetic** (R8). A distance is checked by adding it back, because the subtraction of times silently stops at about 292 years. The decoder refuses a row index above `MaxInt64 / step` and accepts one equal to it, because the encoder writes that row. This replaces "below" in R8, which would refuse a segment that `Encode` wrote.

### Assumptions made in this step

- The names above are chosen here, because neither the issue nor its blocks give any.
- Rows without cells give `ErrInvalidPage`: they make no page. A separate exported error would be a permanent promise for a case that a caller can test beforehand with `Cells`.
- A row in a segment that lies too far from the page start is malformed on decoding, and `ErrInvalidPage` on encoding, because there the caller chose both.
- The decoder checks ranges but not plausibility. For example, it does not compare the buckets with minimum and maximum, because counts may have wrapped around.
- The type of a stream is found by a linear search in the schema, which has tens of streams. A benchmark can justify more later.
- [arch.nfr] names `Encode` and `Decode` as hot paths, because the Reader decodes every segment of a query. Later changes then need a `benchstat` comparison. This feature has no earlier figures.
- ADR 004 gets the status Accepted, as ADR 003 did: the issue asks this feature to decide the format.
- No stub or "not implemented" error is added for segment ids, storage or the carrier payload, as in F0001 and F0002.

## Project Structure

### Documentation (this feature)

```text
specs/003-segment-codec/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/api.md
├── checklists/requirements.md
├── amend.md             # amendments of the specification
└── tasks.md             # created by /speckit-tasks
```

### Source Code (repository root)

```text
segment.go          # Schema.Encode, Schema.Decode: version, rows, keys, order
payload.go          # the three payloads, written and read
varint.go           # reading of varints with a position, and the shortest-form rule
errors.go           # the four errors and their unexported reasons are added
doc.go, README.md   # encoding is described and leaves the "not implemented" lists

encode_test.go      # story 1; package unwatch_test
decode_test.go      # story 2, with the property tests
malformed_test.go   # story 3, with the bound on memory
version_test.go     # story 4
fuzz_test.go        # FuzzSchemaDecode
testdata/fuzz/FuzzSchemaDecode/   # seeds: the examples, each type, each refusal
bench_test.go       # benchmarks of Encode and Decode are added
example_test.go     # one more example for each story

adrs/004-segment-format.md
```

**Structure Decision**: a flat root package, as ADR 001 requires. All tests are in package `unwatch_test` and reuse the helpers of `rows_test.go` and the generator of `merge_test.go`. Every new source file starts with the license header.

Chosen while the tests were written:

- The test helper `Schema()` of F0001 is renamed to `gatewaySchema()`, because `go vet` reads `ExampleSchema_Encode` as an example of that function and finds no method `Encode`. No public name changes.
- The tests fix the words of the reasons in error texts: `version N`, `number N`, `position N`, and the name of the stream type.

## Order of work

1. ADR 004.
2. Stubs of the contract, then all acceptance and property tests, which compile and fail on their assertions.
3. Varints and the encoder (story 1), checked against the published bytes.
4. The decoder for valid input (story 2) and the property tests.
5. The refusals (stories 3 and 4), then the fuzz test with its seeds, run with `task fuzz`.
6. Benchmarks, examples, GoDoc, `doc.go`, README, `task check`, and the compliance checklist.

## Complexity Tracking

No violation needs a justification.
