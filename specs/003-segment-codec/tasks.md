---

description: "Task list for the segment codec (F0003)"
---

# Tasks: Segment Codec

**Input**: Design documents from `specs/003-segment-codec/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/api.md, quickstart.md, amend.md

**Normative source**: read with one call, `tars spec show example.consolidated example.segment`. Where a document of this feature and a block differ, the block wins.

**Tests**: required (constitution, Principles VI and VIII). Every test is written before the code it tests, compiles, and fails on an assertion.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an open task)
- **[Story]**: the user story of spec.md (US1–US4)
- Paths are relative to the repository root

## Rules for every task

- Build, test, fuzz and bench only through `task` (`task check`, `task test`, `task cover`, `task fuzz:list`, `task fuzz`, `task bench`). Tick a task only after its check has passed.
- Every new `.go` file starts with the MIT license header that `errors.go` has. The files of the fuzz corpus have none.
- No inline or block comments; only GoDoc comments. Functions have at most 25 lines. No `TODO`, no `t.Skip`.
- Nothing is exported beyond `specs/003-segment-codec/contracts/api.md`. No new module.
- Tests use `github.com/fogfish/it/v2` only, are in package `unwatch_test`, and call `t.Parallel()`, except a test that measures allocations.
- Tests reuse the fixtures of `example_test.go` (`requests`, `errors`, `latency`, `storage`, `Schema()`) and the helpers of `rows_test.go` and `merge_test.go` (`clock`, `rowsOf`, `recordsAt`, `exampleRows`, `snapshot`, `holds`, `quickly`, `batch`, `folded`). Because a fixture is a variable named `errors`, import the standard package as `stderrors "errors"`.
- A test never indexes a slice without checking its length first, and calls `err.Error()` only after a `Must` showed that the error matches. A panic would stop the whole test binary and hide the other failures.
- Commit messages start with `F0003:`.

## Done when → test task

| Done when of the issue | Test task, written first | Implemented by |
| --- | --- | --- |
| The segments of [example.segment] and [example.consolidated] encode to exactly the bytes shown, and decode back | T006 (scenarios 1.1, 1.2), T007 (scenarios 2.1, 2.2) | T016, T017, T019–T021 |
| Decode after encode returns the same rows for every cell type | T007 (property tests) | T019–T021 |
| No input makes the decoder panic or allocate without a bound | T008 (scenarios 3.1, 3.2), T010 (fuzz test) | T023–T025, run in T027 |
| An unknown version is a typed error | T009 (scenario 4.1) | T021, T028 |
| A benchmark covers encode and decode | T011 | run in T037 |
| `task check` passes | T013 (red first) | T030, T038, T044 |

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: a green starting point. The feature adds no module and no package.

- [X] T001 Run `task check` before any change; it passes. Read `adrs/001-system-architecture.md`, `adrs/002-stream-identity-and-declarations.md` and `adrs/003-rows-aggregation.md`, which plan.md names as binding

---

## Phase 2: Design Preconditions

**⚠️ CRITICAL**: no user story work starts before this phase is complete

### Phase 2a: Domain Vocabulary & Glossary (Principle II)

- [X] T002 Check the amendment `arch.glossary` in `specs/003-segment-codec/amend.md` against `specs/003-segment-codec/contracts/api.md`: every exported name of the contract (`Schema.Encode`, `Schema.Decode`, `ErrUnknownVersion`, `ErrUnknownStream`, `ErrMalformedSegment`, `ErrInvalidPage`) has a term. Then run `tars spec lint`. Correct a gap with `tars spec amend arch.glossary --issue F0003`, never by hand

### Phase 2b: Public API Contract Design (Principle IX)

- [X] T003 Write `adrs/004-segment-format.md` with Status Accepted, Context, Decision and Consequences, before any code. Decision: (a) the layout of [example.segment], version 1; (b) zigzag for the sum, minimum and last of a gauge only, every other field the unsigned 64-bit pattern, maximum as `max − min` (research.md, R3); (c) the time of `last` in nanoseconds since the start of its row (R4); (d) one encoding only, and the decoder refuses all other input, completely and without a partial result (R5, R7); (e) announced counts only end loops and never size an allocation (R6); (f) an unknown stream number refuses the segment, an unknown label index is kept; (g) the API of contracts/api.md: two methods of `Schema` and four errors (R1, R2). Consequences: the bytes of version 1 are fixed for ever and a change needs a new version; a stream stays declared until its last segment expires; a new stream is deployed first to what decodes; a segment cut between two rows is not detected
- [X] T004 Check `specs/003-segment-codec/contracts/api.md` and `data-model.md` against the amended blocks, read with `tars spec show example.segment schema.streams arch.glossary arch.nfr`. The contract is the agreed API; correct it before any code if it disagrees

### Phase 2c: External Interface Design (Principle VII)

The feature takes no external effect: the codec works on byte slices, and the page start is an argument. It declares no interface and adds no dependency. There is no task.

### Phase 2d: Acceptance Test Design (Principle VIII)

One test function for each of the 21 scenarios of spec.md, each with the GoDoc line `// Scenario X.Y from specs/003-segment-codec/spec.md`. Every scenario and property test has at least one assertion that the stubs of T005 get wrong, such as that the error is nil and the bytes are not empty.

- [X] T005 Write stubs of the whole contract that compile and return zero values, without comments inside the bodies: in `segment.go` `func (Schema) Encode(rows *Rows, page time.Time) ([]byte, error)` and `func (Schema) Decode(segment []byte, page time.Time, step time.Duration) (*Rows, error)`, both returning `nil, nil`; in `errors.go` `ErrUnknownVersion = faults.Type("unknown segment version")`, `ErrUnknownStream = faults.Type("unknown stream")`, `ErrMalformedSegment = faults.Type("malformed segment")` and `ErrInvalidPage = faults.Type("invalid page")`
- [X] T006 Write `encode_test.go` for scenarios 1.1–1.6 and the fixtures that the other test files share: `exampleSegment()`, the 35 bytes `01 05 03 02 03 04 01 07 01 03 f4 04 62 b8 02 03 34 01 03 01 0e 01 01 02 02 01 07 01 01 69 69 00 01 35 01` on page `clock(9, 0, 0)` at 1 minute; `consolidatedSegment()`, the 24 bytes `01 04 03 02 04 04 01 07 01 04 dd 05 62 b8 02 04 34 01 01 01 02 01 0e 01` on page `clock(8, 0, 0)` at 15 minutes; `consolidatedRows()`, which is `exampleRows()` coarsened to 15 minutes; and a helper that encodes with `Schema()` and fails on an error. 1.1 and 1.2: `Schema().Encode` gives exactly these bytes. 1.3: `storage` −5 at 09:05:10, 7 at 09:05:20, 20 at 09:05:30 give `01 05 01 08 03 2c 09 19 28 80 d8 8e e1 6f`. 1.4: the example samples added in shuffled orders, and merged from different parts, give equal bytes (a `testing/quick` property over `batch` with page 1969-12-31 00:00 UTC; a batch that folds into rows without cells, an empty one or one of invalid samples only, has no segment and is passed over). 1.5: a row before the page gives `ErrInvalidPage` and nil bytes. 1.6: a stream that the schema does not have, and the same number with another type, give `ErrUnknownStream` and nil bytes, and the text has the number and the type. Edge cases of spec.md: nil `*unwatch.Rows` and `&unwatch.Rows{}` give `ErrInvalidStep`; new rows without cells, a page `clock(9, 0, 30)` and a sample 300 years after the page give `ErrInvalidPage`; a number with a counter cell and a gauge cell gives `ErrUnknownStream`; the zero `unwatch.Schema{}` gives `ErrUnknownStream`; the page in another time zone gives the same bytes; a counter to which only 0 was added is written with sum 0; a histogram of zeros only has 0 buckets; a count that 64 merges of rows into themselves wrapped to 0 is written; the rows are unchanged after `Encode`
- [X] T007 [P] Write `decode_test.go` for scenarios 2.1–2.6 (Done when 1 and 2). 2.1 and 2.2: decoding `exampleSegment()` and `consolidatedSegment()` gives rows whose `snapshot` equals that of `exampleRows()` and `consolidatedRows()`. 2.3: property tests with a fixed seed (a batch that folds into rows without cells, an empty one or one of invalid samples only such as `requests.Add(-1)`, has no segment and is passed over, here and in 2.6), over `batch` and over a second generator of this file that draws random 64-bit values and random times with nanoseconds, with and without labels, for all three types: `snapshot` of the decoded rows equals the original, the time of `last` included; the same after `Coarsen` to 15 minutes and 4 hours; one test checks that the second generator yields all three types and times between whole seconds. 2.4: a gauge of `math.MinInt64` and `math.MaxInt64` keeps min, max and last. 2.5: a counter and a histogram with sum `math.MaxInt64` added twice keep the sum −2. 2.6: decoded A merged with decoded B equals A merged with B. Edge cases: a sample in the furthest row that the time arithmetic reaches, `math.MaxInt64 / int64(time.Minute)` rows of 1 minute after the page, is encoded and decoded unchanged; a page in another time zone gives the same rows; `Decode` with step 0 and a negative step gives `ErrInvalidStep`, with a page `clock(9, 0, 30)` it gives `ErrInvalidPage`, both with nil rows; a wrong step, page or a schema with another type of a number does not panic, for every example; after `Decode`, changing the input does not change the rows, and the input was not changed; goroutines that encode the same rows and decode the same segment with one `Schema` get equal results (Principle VI, concurrent use)
- [X] T008 [P] Write `malformed_test.go` for scenarios 3.1–3.5 (Done when 3), table-driven, each at step 1 minute on page `clock(9, 0, 0)`. A refusal means nil rows and an error that matches `ErrMalformedSegment`, unless said otherwise. 3.1: every prefix and every single-byte change of both example segments, and random byte slices with a fixed seed, give either rows and no error, or nil rows and one of `ErrUnknownVersion`, `ErrUnknownStream`, `ErrMalformedSegment`; also with the zero `Schema`. 3.2, without `t.Parallel()`: `01 00` followed by the uvarint of `math.MaxUint64` (`ff ff ff ff ff ff ff ff ff 01`) as the number of cells, and `01 00 01 06 01 00 00 00` followed by the same as the number of buckets, are refused, and the growth of `runtime.MemStats.TotalAlloc` over the call is at most 64 KiB plus 1,024 bytes for each byte of input. 3.3: the empty input, nil, and the first `n` bytes of `exampleSegment()` for every `n` from 1 to 34 but 22 are refused; the first 22 bytes are accepted and are the row 09:05 (edge case). 3.4: each of these is refused, and the text has a position: version only; a row with 0 cells; a second row with offset 0; cells descending by number and by label; a cell twice; a cell with a label before the cell of the same stream without one; bucket distance 0 after the first bucket; a number in a longer form than needed (`85 00` for 5), for the version, an offset, a count, a key and a field; a number of more than 64 bits; key 0 and key 1 (stream number 0, not `ErrUnknownStream`); a label index of `uint64(math.MaxInt) + 1`; bucket 504 as first index and as a sum of distances; min of a histogram above `math.MaxInt64`; `max − min` that does not fit, for a gauge and a histogram; last below min and above max; time of last equal to the step (`80 b0 9d c2 df 01`); a row index one above `math.MaxInt64 / int64(time.Minute)`, the furthest that the time arithmetic reaches, in the first row and as a sum of rows. 3.5: every accepted input encodes to the same bytes again, shown for the single-byte changes of 3.1 and for a table with a count of 0, a bucket count of 0, bucket counts above the cell count, a sum of 10 bytes, bucket 503, label index 3 and `math.MaxInt`, and a time of last one nanosecond below the step; the table entries themselves are accepted
- [X] T009 [P] Write `version_test.go` for scenarios 4.1–4.4 (Done when 4). 4.1: `exampleSegment()` with version 0 or 2, also followed by nothing or by bytes that are malformed, gives `ErrUnknownVersion`, nil rows, and the text has the version. 4.2: with a schema of `requests`, `errors` and `storage` the example segment gives `ErrUnknownStream`, nil rows, and the text has the number 3 and a position. 4.3: rows of a schema whose `latency` declares `query`, `mutate` and `delete` with a sample `With("delete")`, decoded with `Schema()`, hold label index 3 with all fields, and encoding them with `Schema()` gives the same bytes. 4.4: for one input of each refusal, `stderrors.Is` matches its own error and neither of the other two
- [X] T010 [P] Write `fuzz_test.go` (Done when 3) with `FuzzSchemaDecode(f *testing.F)` over `[]byte`, without `t.Parallel()`. For each input decode at 1 minute on page `clock(9, 0, 0)` and at 15 minutes on page `clock(8, 0, 0)` and check: nil rows with exactly one of the three errors, or rows without an error; accepted input encodes to the same bytes; the growth of `runtime.MemStats.TotalAlloc` over one `Decode` is at most 64 KiB plus 1,024 bytes for each byte of input. Add the seed files under `testdata/fuzz/FuzzSchemaDecode/` in the format of Go (`go test fuzz v1`, then `[]byte("…")` with `\x` escapes): the two examples, the gauge segment of scenario 1.3, a counter with a label, label index 3, a wrapped sum, an empty input, a cut row, version 2, an unknown stream number (9), a longer varint, a row without cells, and the two inputs of scenario 3.2
- [X] T011 [P] Add to `bench_test.go` (Done when 5) `BenchmarkSchemaEncode` and `BenchmarkSchemaDecode`, each with the sub-benchmarks `example` (the example rows) and `page` (5 rows of 1 minute with counters, a gauge and labelled histograms of several buckets). Use `b.ReportAllocs()` and `b.Loop()`, check the error, and set `b.SetBytes` to the length of the segment
- [X] T012 Add to `example_test.go` one example with `// Output:` for each story: `ExampleSchema_Encode` (US1, the 35 bytes of [example.segment] in hexadecimal), `ExampleSchema_Decode` (US2, the cells of those bytes), `ExampleSchema_Decode_malformed` (US3, a cut segment matched with `errors.Is`) and `ExampleSchema_Decode_unknownStream` (US4, an older schema) (depends on T006)
- [X] T013 Run `task check` before any implementation (Done when 6, red state): `fmt`, `vet` and `build` pass, and `test` fails on assertions only, in `encode_test.go`, `decode_test.go`, `malformed_test.go`, `version_test.go`, `fuzz_test.go` and `example_test.go`, with no panic and no compile error. A failure of any other kind is fixed in the stubs or tests first

### Phase 2e: Dependency, Compatibility & Graduation Review (Principles III, XIII, XIV)

- [X] T014 Check that `go.mod` and `go.sum` are unchanged (`git diff --exit-code go.mod go.sum`), that the feature stays in the one root package so no graduation criterion of `adrs/001-system-architecture.md` is met, and that `specs/003-segment-codec/contracts/api.md` only adds to the API of F0001 and F0002, so `apidiff` in CI has no incompatible change to report

**Checkpoint**: glossary, ADR, contract, red tests, fuzz test and benchmarks exist

---

## Phase 3: User Story 1 - Store rows in a compact segment (Priority: P1) 🎯 MVP

**Goal**: rows and a page start become the bytes of version 1

**Independent Test**: `encode_test.go` and `ExampleSchema_Encode`

- [X] T015 [US1] Add to `errors.go` the unexported `faults.SafeN` reasons of the encoder, used as `reason.With(ErrX, …)`: a page start that is not a multiple of the step (page start, step), rows without cells (page start, step), a row before the page or too far after it (page start, row) as `ErrInvalidPage`; a number and type that the schema does not have as `ErrUnknownStream`. A step that is not positive reuses `errStepNotPositive` with `ErrInvalidStep`
- [X] T016 [P] [US1] Write `payload.go` with the appending of the three payloads of data-model.md, one small function for each type: counter `sum`; gauge `count, sum, min, max − min, last, time of last`; histogram `count, sum, min, max − min, number of buckets`, then `distance, count` of each bucket, where the first distance is the index itself. Sum, min and last of a gauge use `binary.AppendVarint` (zigzag); every other field uses `binary.AppendUvarint` of the unchanged 64 bits; `max − min` is `uint64(max) − uint64(min)`; the time of last is `lastAt.Sub(row)` in nanoseconds
- [X] T017 [US1] Implement `Schema.Encode` in `segment.go` with the checks in the order of data-model.md, "Checks of the encoder": nil or zero rows; page start equal to `rows.rowOf(page)`; at least one cell; then the keys sorted by `key.compare`, each row at a distance `d = row.Sub(page)` with `d >= 0` and `page.Add(d)` equal to the row; each cell's number and type in the schema, found by a linear search. Write the version 1, then for each row its offset (from the page start for the first, from the previous row for the others) and its number of cells, then for each cell `key = number × 2`, plus 1 with a label index, the label index if present, and the payload. Never check a label index against the schema. Return nil bytes with every error, and change nothing in `rows` (depends on T015, T016)
- [X] T018 [US1] Run `task test`: scenarios 1.1–1.6, the edge cases of `encode_test.go` and `ExampleSchema_Encode` pass. Tests of later stories may still fail

**Checkpoint**: the published bytes are produced

---

## Phase 4: User Story 2 - Read a segment back without loss (Priority: P1)

**Goal**: an encoded segment becomes rows equal to the original

**Independent Test**: `decode_test.go` and `ExampleSchema_Decode`

- [X] T019 [P] [US2] Write `varint.go` with an unexported reader over the segment that holds the position in bytes and the first error. It reads an unsigned number with `binary.Uvarint` and a zigzag number from it, never reads past the end, and after an error returns 0 and stays failed. A truncated number is `ErrMalformedSegment` with the position; its reason is added to `errors.go`. The reader never changes or returns a part of the input
- [X] T020 [US2] Add to `payload.go` the reading of the three payloads into a `summary`, the reverse of T016: the sum of a counter or a histogram is the same 64 bits as a signed number; `max = min + distance` in `uint64`; the time of last is `row.Add(nanoseconds)` in UTC and only a gauge has it; bucket indexes are the running sum of the distances, appended to a new slice; fields that a type does not have stay zero. The number of buckets only ends the loop, which stops at the first error, and never sizes an allocation (depends on T019)
- [X] T021 [US2] Implement `Schema.Decode` in `segment.go`: refuse a step that is not positive (`ErrInvalidStep`) and a page start that is not the start of a row (`ErrInvalidPage`), in this order; read the version first and refuse any but 1 (`ErrUnknownVersion`, with the version); then rows until the input ends, at least one. The row index is the running sum of the offsets, and the row is the aligned page start plus index × step. The key gives the number (`key >> 1`) and whether a label index follows; no label is −1. Find the type by comparing the number as `uint64` with the schema, and refuse a positive number that it does not have (`ErrUnknownStream`, with number and position) before reading anything else of the cell. Store each cell in the `cells` of new `Rows` without sizing by an announced count. Return nil rows with every error; add the reasons to `errors.go` (depends on T020)
- [X] T022 [US2] Run `task test`: scenarios 2.1–2.6, the edge cases of `decode_test.go` and `ExampleSchema_Decode` pass

**Checkpoint**: what is stored is read back without loss

---

## Phase 5: User Story 3 - Survive any input (Priority: P1)

**Goal**: the decoder accepts exactly what the encoder writes

**Independent Test**: `malformed_test.go`, `FuzzSchemaDecode` and `ExampleSchema_Decode_malformed`

- [X] T023 [US3] In `varint.go` refuse a number of more than 64 bits and a number that is not in its shortest form (more than one byte with a last byte of 0, research.md, R5), with `ErrMalformedSegment`, the position and the reason from `errors.go`
- [X] T024 [US3] In `payload.go` refuse the values of data-model.md, "Payloads": min of a histogram or `max − min` that does not fit into an `int64` (`max − min` above `uint64(math.MaxInt64) − uint64(min)`); a gauge `last` below min or above max; a time of last that is not below the step; a bucket distance of 0 after the first bucket; a bucket above 503, checked without overflow of the running sum. Accept any count, 0 included, any sum, and bucket counts above the cell count. Reasons in `errors.go` (depends on T023)
- [X] T025 [US3] In `segment.go` refuse what data-model.md, "Segment", lists: no row; an offset of 0 after the first row; a row index above `math.MaxInt64 / step`, checked before the offset is added to it and before it is multiplied (an index equal to the limit is accepted, because `Encode` writes it), and a row whose distance does not add back to the same time; 0 cells; a stream number of 0; keys and labels that do not strictly ascend within a row, where no label comes first; a label index that does not fit into an `int`. The number of cells only ends the loop, which stops at the first error. Reasons, each with the position, in `errors.go`; no error text holds a value of the segment (depends on T023)
- [X] T026 [US3] Run `task test`: scenarios 3.1–3.5 of `malformed_test.go`, the seeds of `FuzzSchemaDecode` in `fuzz_test.go` and `ExampleSchema_Decode_malformed` pass
- [X] T027 [US3] Run `task fuzz:list DIR=.`, which prints `FuzzSchemaDecode`, then `task fuzz DIR=. TARGET=FuzzSchemaDecode TIME=60s`; it ends without a failing input. Fix the decoder for any finding and keep the saved input under `testdata/fuzz/FuzzSchemaDecode/` as a seed

**Checkpoint**: no input stops the application

---

## Phase 6: User Story 4 - Read data of another release (Priority: P2)

**Goal**: a newer format, a newer schema and damage are told apart

**Independent Test**: `version_test.go` and `ExampleSchema_Decode_unknownStream`

- [X] T028 [US4] Complete in `segment.go` and `errors.go` what `version_test.go` still finds: the version is checked before any other byte is judged, so bytes after an unknown version do not change the error; `ErrUnknownStream` is decided from the number alone, as soon as the key is read; each error text holds the version, or the number and the position
- [X] T029 [US4] Check in `segment.go` that a label index that the schema does not know is kept by `Decode` and written by `Encode` as it is, and is not folded into `other` (scenario 4.3)
- [X] T030 [US4] Run `task check`: every test, `version_test.go` included, every seed under `testdata/fuzz/` and every example passes

**Checkpoint**: all four stories work

---

## Phase 7: Not Yet Capabilities

The issue leaves these out. The task prompt asks for a task that returns a typed "not implemented" error for each. The contract has no function that could be asked for any of them, so no function can return such an error, and adding one would extend the public API and fix the shape that a later issue has to design (plan.md, Assumptions made in this step; as in F0001 and F0002). Each stays absent, is named as not implemented, and is checked.

- [X] T031 Segment ids: keep "removal of duplicates" in the section `Not implemented yet` of `README.md`, add "segment ids" to it, and say in the GoDoc of `Schema.Encode` in `segment.go` that the segment has no id; check that no type or function of the root package makes or reads one
- [X] T032 Chunks and storage: add "chunks and storage of segments" to that section of `README.md`; check that no function of the root package joins chunks, numbers pages or takes a store
- [X] T033 Carrier payload: add "the carrier payload of rows of absolute time" to that section of `README.md`, and say in the GoDoc of `Schema.Encode` in `segment.go` that a segment holds the rows of one page, relative to its start, and is not the carrier payload; check that nothing in the root package writes or reads rows of absolute time

---

## Phase 8: Polish & Cross-Cutting Concerns

- [X] T034 [P] Correct `doc.go`: describe encoding with a short snippet of `Encode` and `Decode`; say that the page start, the step and the schema are not stored, and that the caller limits the length of a segment that it accepts; replace "recording and encoding of samples" in the list of what is not implemented by "recording of samples", and add segment ids, storage and the carrier payload
- [X] T035 Give `Schema.Encode` and `Schema.Decode` in `segment.go` and the four errors in `errors.go` GoDoc comments that start with their names and state behaviour, errors, concurrency safety and ownership, as contracts/api.md says: results belong to the caller, arguments are not changed or kept, no panic on any input, memory and time bounded by the length of the segment, an unknown label index is kept, a wrong page, step or type is not detected, and a segment cut between two rows is accepted
- [X] T036 [P] Complete `README.md`: the introduction names encoding, a short paragraph shows `Encode` and `Decode` with the fixtures of the quick start, and "encoding of samples" leaves the section `Not implemented yet`
- [X] T037 Validate `specs/003-segment-codec/quickstart.md`: `task check`, `task cover` (every exported function covered), `task fuzz DIR=. TARGET=FuzzSchemaDecode TIME=60s`, and `task bench DIR=. TARGET=Schema TIME=1s`: each benchmark reports `ns/op`, `B/op` and `allocs/op`. Report the figures in the final message of the step; there are no earlier figures to compare with
- [X] T038 Run `task check` as `Taskfile.yml` defines it and fix what it reports without weakening a test

---

## Phase N: Constitution Compliance Verification

Check each item of the implementation checklist in `.specify/memory/constitution.md`; a task is ticked only when its check holds.

- [X] T039 Principles I and II: `adrs/004-segment-format.md` and the amendments in `specs/003-segment-codec/amend.md` match the code, the glossary names every exported identifier, and `tars spec lint` passes
- [X] T040 Principles III, IV and V: one flat root package, one file per concept (`segment.go`, `payload.go`, `varint.go`), no inline comments, no function over 25 lines, arguments never changed, mutation confined to unexported code, and the exported identifiers equal `specs/003-segment-codec/contracts/api.md`
- [X] T041 Principles VI and VIII: each of the 21 scenarios of `specs/003-segment-codec/spec.md` has a black-box test that passes under `-race` and changed little since T013; `FuzzSchemaDecode` has its corpus under `testdata/fuzz/`; `Encode` and `Decode` have benchmarks that report allocations; the concurrent-use test passes; `it/v2` is the only assertion library
- [X] T042 Principle VII: `go.mod` has no new dependency; the root package has no technology SDK, `os` file function, clock read, cgo or `unsafe`
- [X] T043 Principles IX, X and XI: no functional option or boolean parameter in `segment.go`, no panic reachable through the API, no `os.Exit`, output, environment read, mutable package variable, `init()` or goroutine outside tests; no allocation in `segment.go` or `payload.go` is sized by a number of the segment
- [X] T044 Principles XII, XIII and XIV: every exported identifier has GoDoc, errors go through `faults` in `errors.go`, `go.mod` and `go.sum` are unchanged, and a last `task check` passes (Done when 6)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (1)**: none
- **Design Preconditions (2)**: after Setup, in the order 2a → 2b → 2d → 2e (2c has no task); blocks all stories
- **US1 (3)** → **US2 (4)** → **US3 (5)** → **US4 (6)**: the decoder is tested on bytes that the encoder writes, the refusals extend the decoder, and all four edit `segment.go` or `errors.go`
- **Not Yet (7)**, **Polish (8)**: after the stories
- **Compliance (N)**: last

### Scenarios that close in a later story

| Scenario | Belongs to | Passes after |
| --- | --- | --- |
| 3.1 and 3.5, which encode what was accepted | US3 | T025 |
| 4.1–4.4, which the decoder of US2 mostly meets already | US4 | T028 |

### Parallel Opportunities

- T007, T008, T009, T010 and T011 after T006: separate test files that share its fixtures
- T016 beside T015: `payload.go` and `errors.go`
- T019 is a new file, `varint.go`
- T034 beside T036: `doc.go` and `README.md`

## Parallel Example: Acceptance Tests

```text
Task: T007 decode_test.go (US2)
Task: T008 malformed_test.go (US3)
Task: T009 version_test.go (US4)
Task: T010 fuzz_test.go
Task: T011 bench_test.go
```

The implementation of the stories runs in sequence, because they share `segment.go`, `payload.go` and `errors.go`.

## Implementation Strategy

**MVP**: Phases 1–3 write segments with the published bytes. It is a checkpoint and not a release: the format is permanent once written, and nothing can read it yet.

**Incremental delivery**: decoding (US2), refusals and fuzzing (US3), other releases (US4), then documentation and compliance. The issue is done only after Phase N.

## Phase 9: Convergence

- [X] T045 Correct the GoDoc of `Cell.Label` in `cell.go`: a cell that `Schema.Decode` returned may hold a label index for which `Stream.Labels` has no position, because a newer schema wrote the segment, so a caller checks the length before indexing; then run `task check` per FR-014, US4/AC3 and Constitution XII (partial)

## Phase 10: Convergence

- [X] T046 CRITICAL: correct the advice on retiring a stream in the section `Stream numbers` of `README.md`, in the package comment in `doc.go` and in the GoDoc of `Counter` in `stream.go`, which say to keep a retired stream as `_` with no condition: a stream stays declared, with its type, until the last segment that holds it has expired, also when nothing records it any more, and only then is it removed from the schema and its constant replaced by `_`, because `Schema.Decode` refuses a whole segment with a number that the schema does not have; then run `task check` per [schema.streams], FR-013 and Constitution XII (contradicts)
- [X] T047 Add to `malformed_test.go` a test that decodes `exampleSegment()` at 1 minute on a page in the last minute that `time.Time` holds, such as `time.Unix(math.MaxInt64-62135596800, 0).Truncate(time.Minute)`, and expects nil rows and `ErrMalformedSegment` with a position, so that the refusal in `rowAfter` of `segment.go` runs and no row time saturates; then run `task check` and `task cover` per spec.md Edge Cases (a row too far from the page start) and plan: design decision 8 (partial)
