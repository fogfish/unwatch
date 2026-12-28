---

description: "Task list for rows aggregation (F0002)"
---

# Tasks: Rows Aggregation

**Input**: Design documents from `specs/002-rows-aggregation/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/api.md, quickstart.md, amend.md

**Normative source**: read with one call, `tars spec show write.aggregation model.stream-types storage.archives example.segment example.consolidated`. Where a document of this feature and a block differ, the block wins.

**Tests**: required (constitution, Principles VI and VIII). Every test is written before the code it tests, compiles, and fails on an assertion.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an open task)
- **[Story]**: the user story of spec.md (US1–US5)
- Paths are relative to the repository root

## Rules for every task

- Build, test and bench only through `task` (`task check`, `task test`, `task cover`, `task bench`). Tick a task only after its check has passed.
- Every new `.go` file starts with the MIT license header that `errors.go` has.
- No inline or block comments; only GoDoc comments. Functions have at most 25 lines. No `TODO`, no `t.Skip`.
- Nothing is exported beyond `specs/002-rows-aggregation/contracts/api.md`. No new module.
- Tests use `github.com/fogfish/it/v2` only, call `t.Parallel()`, and are in package `unwatch_test`.
- Tests and examples use the fixtures of `example_test.go` (`requests`, `errors`, `latency`, `storage`, numbered by a `const` block with `iota`). Because one is a variable named `errors`, import the standard package as `stderrors "errors"`.
- A test never indexes a slice without checking its length first. A panic would stop the whole test binary and hide the other failures.
- Commit messages start with `F0002:`.

## Done when → test task

| Done when of the issue | Test task, written first | Implemented by |
| --- | --- | --- |
| `Merge` is associative and commutative for the three cell types, `last` of a gauge included | T008 | T016, T020, T023 |
| `Coarsen` after `Merge` equals `Merge` after `Coarsen`, and two steps equal one | T009 | T026 |
| 98, 105, 120 and 410 give the buckets 52, 53, 55 and 69 | T007, T009 (scenario 4.1) | T019, T020 |
| a benchmark covers `Add` and `Merge` | T011 | T017, T023, run in T037 |
| `task check` passes | T013 (red first) | T030, T038, T044 |

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: a green starting point. The feature adds no module and no directory of code.

- [X] T001 Run `task check` before any change; it passes. Read `adrs/001-system-architecture.md` and `adrs/002-stream-identity-and-declarations.md`, which plan.md names as binding

---

## Phase 2: Design Preconditions

**⚠️ CRITICAL**: no user story work starts before this phase is complete

### Phase 2a: Domain Vocabulary & Glossary (Principle II)

- [X] T002 Check the amendment `arch.glossary` in `specs/002-rows-aggregation/amend.md` against `specs/002-rows-aggregation/contracts/api.md`: every exported name of the contract (`Rows`, `NewRows`, `Add`, `Merge`, `Coarsen`, `Cells`, `Cell` and its accessors, `ErrInvalidStep`) has a term. Then run `tars spec lint`. Correct a gap with `tars spec amend arch.glossary --issue F0002`, never by hand

### Phase 2b: Public API Contract Design (Principle IX)

- [X] T003 Write `adrs/003-rows-aggregation.md` with Status Accepted, Context, Decision and Consequences, before any code. Decision: (a) one associative and commutative merge of two cells serves `Add`, `Merge` and `Coarsen` (research.md, R1); (b) `last` is the sample with the latest time, and at equal times the largest value; (c) every overflowing addition wraps around; (d) the bucket rules of [model.stream-types]: an exact power in the lower bucket, 1 in bucket 0, 0 in no bucket, found with integer arithmetic (R5); (e) the API of contracts/api.md: `Add` takes a `Sample`, steps are checked with the one error `ErrInvalidStep`, cells are read by the iterator `Cells`, as the maintainer answered on 2026-12-28 (spec.md, Assumptions); (f) `Rows` is the one type that changes in place and needs a lock when shared. Consequences: stored buckets cannot be re-bucketed; F0003 must carry wrapped sums and store the time of `last` exactly (spec.md, "Found, but not changed here")
- [X] T004 Check `specs/002-rows-aggregation/contracts/api.md` and `data-model.md` against the amended `write.aggregation`, `model.stream-types` and `arch.nfr` (`tars spec show write.aggregation model.stream-types arch.nfr`). The contract is the agreed API; correct it before any code if it disagrees

### Phase 2c: External Interface Design (Principle VII)

The feature takes no external effect: the time of a sample is an argument, so no clock is read. It declares no interface and adds no dependency. There is no task.

### Phase 2d: Acceptance Test Design (Principle VIII)

One test function for each of the 30 scenarios of spec.md, each with the GoDoc line `// Scenario X.Y from specs/002-rows-aggregation/spec.md`. Every scenario and property test has at least one assertion that the stubs of T005 get wrong, such as that the result is not empty.

- [X] T005 Write stubs of the whole contract that compile and return zero values, without comments: in `rows.go` the types and methods `Rows`, `NewRows` (returns `&Rows{}, nil`), `Add`, `Merge`, `Coarsen` (returns `&Rows{}, nil`) and `Cells`; in `cell.go` `Cell` with `Row`, `Number`, `Label`, `Type`, `Sum`, `Count`, `Min`, `Max`, `Last` and `Buckets`; in `errors.go` `ErrInvalidStep = faults.Type("invalid step")`. Signatures exactly as in contracts/api.md. `Cells` and `Buckets` return an iterator that yields nothing, never a nil function, so no test panics
- [X] T006 Write `rows_test.go` for scenarios 1.1–1.7 and the helpers that all other test files share: a time on 2026-12-28 UTC, rows built from a list of (sample, time), a function that adds the example rows of spec.md at a step of 1 minute, and a `snapshot(rows)` that turns `Cells()` into a slice of comparable values (row, number, label index and whether labelled, type, sum, count, min, max, last, time of last, buckets as a slice of pairs). 1.1: exactly five cells with the fields the scenario lists (buckets are asserted in 4.1). 1.2: 09:05:00 and the last nanosecond before 09:06 are in row 09:05, 09:06:00 in row 09:06. 1.3: step of 7 days, row 2026-12-24 00:00. 1.4: 1969-12-31 23:59:30 is in row 23:59. 1.5: four cells of `latency`: no label, then indexes 0, 1, 2. 1.6: gauge −5, 20, 7: count 3, sum 22, min −5, max 20, last 20 at 09:05:30. 1.7: after one valid sample, `requests.Add(-1)`, `latency.Observe(-1)` and `unwatch.Sample{}` change nothing. Edge cases of spec.md: the same instant in two time zones gives one row and one `last`; a time with a monotonic reading (`time.Now()`) falls into one cell; a gauge observed only above zero never reports 0 as min, max or last; a counter to which only 0 was added has a cell with sum 0; two gauge samples of equal time and value change count and sum only
- [X] T007 [P] Write `bucket_test.go` for scenarios 2.1–2.5 (Done when 3). 2.1: 98, 105, 120, 410 give the buckets 52, 53, 55, 69 with count 1 each and no other. 2.2: 1, 2, 4, 1,024 give 0, 7, 15, 79; 3 and 1,025 give 12 and 80. 2.3: 0, 0, 5 give count 3, sum 5, min 0, max 5, and bucket counts that add up to 1. 2.4: `math.MaxInt64` is in bucket 503. 2.5: a `testing/quick` property with a fixed seed: of two values of 1 or more, the larger is not in a lower bucket. Add the boundary test (research.md, R5): for each bucket `i` from 0 to 502 compute `u = floor(2^((i+1)/8))` with three `math/big` square roots of `2^(i+1)`, and check through the public API that the bucket of `u` is not above `i` and that of `u+1` is
- [X] T008 [P] Write `merge_test.go` for scenarios 3.1–3.8 (Done when 1). Write a generator for `testing/quick` with a fixed seed that draws samples of all three types from few instants, streams, labels and values, so that cells and times collide: instants in several minutes, several 15-minute and 4-hour windows and before the epoch; values include `math.MinInt64`, `math.MaxInt64`, −1, 0, 1 and exact powers of two. The quick properties of 3.2 (A with B equals B with A) and 3.3 (both groupings of A, B, C) compare snapshots, `last` and its time included, and also compare the result with rows to which all samples were added directly. 3.1: equals direct adding and the merged-in rows are unchanged. 3.4: gauge 10 and 30 at one time give last 30 in either order. 3.5: 1 minute with 15 minutes returns `ErrInvalidStep` (`stderrors.Is`), the text has both steps, both unchanged. 3.6: sums that overflow wrap, and 3.2 and 3.3 hold for them. 3.7: gauge `math.MaxInt64`, 1, −1 give sum `math.MaxInt64` in any grouping. 3.8: after a merge, samples added to one, histogram buckets included, do not show in the other. Edge cases: rows without cells are neutral; merging rows into themselves doubles every sum, count and bucket, and 64 such merges wrap a count of 1 to 0; a merge creates no cell without samples; duplicate content counts twice. Add one test of the generator: its cases contain equal gauge times with different values, overflowing sums and all three types
- [X] T009 Write `coarsen_test.go` for scenarios 4.1–4.6 (Done when 2 and 3), with the generator of T008. 4.1: the example rows at 15 minutes are one row 09:00 with `requests` 4, `errors` 1, and `latency:query` (label index 1) with count 4, sum 733, min 98, max 410 and one sample in each of 52, 53, 55, 69 ([example.consolidated]). 4.2: quick property, merge then coarsen equals coarsen then merge. 4.3: quick property, 1 minute → 15 minutes → 4 hours equals 1 minute → 4 hours. 4.4: last of a gauge over several rows is the latest sample with its own time. 4.5: rows of 15 minutes refuse 20 minutes, 1 minute, 0 and a negative step with `ErrInvalidStep`, the text has both steps, the result is nil. 4.6: coarsening, also to the own step, leaves the original unchanged, and later samples of one do not show in the other. Edge case: a gap stays a gap
- [X] T010 [P] Write `cell_test.go` for scenarios 5.1–5.4. 5.1: `NewRows(0)` and `NewRows(-time.Minute)` return nil and `ErrInvalidStep`, and the text has the step. 5.2: new rows have no cells; also a nil `*unwatch.Rows` and `&unwatch.Rows{}`: `Add` does nothing, `Cells` yields nothing, `Merge` (as receiver and as argument) and `Coarsen` return `ErrInvalidStep`, nothing panics. 5.3: samples added in a shuffled order are read in the order of row, number, label, the cell without a label first; each cell has exactly the fields of its type, the others are zero, and `Buckets` yields nothing outside histograms. 5.4: changing the values that were received, and reading again, shows the rows unchanged; a `Cell` kept across a later `Add` does not change, buckets included. Edge cases: the zero `unwatch.Cell{}` answers every method without a panic with an empty type; an iteration that stops early works; a counter and a gauge that share one number stay two cells, counter first, in either merge order. Concurrent use (Principle VI): add one sample of each type to a `Rows` and keep its cells; then, with `sync.WaitGroup.Go`, writers add samples to the same cells and buckets under one `sync.Mutex`, while readers without the lock call every accessor and `Buckets` of the kept cells and find them unchanged; after the wait, the rows equal those that one writer filled with the same samples, and have three cells
- [X] T011 [P] Write `bench_test.go` (Done when 4): `BenchmarkRowsAdd` with one sub-benchmark for a counter, a gauge and a histogram, each adding to a cell and bucket that exist, and `BenchmarkRowsMerge`, merging rows of several cells of all three types into rows that already hold them. Use `b.ReportAllocs()` and `b.Loop()`, and check the error of `Merge`
- [X] T012 Add to `example_test.go` one example with `// Output:` for each story: `ExampleRows_Add` (US1, the example rows as cells), `ExampleCell_Buckets` (US2, 98, 105, 120, 410), `ExampleRows_Merge` (US3, two writers), `ExampleRows_Coarsen` (US4, the output of [example.consolidated]) and `ExampleNewRows` (US5, a refused step and the order of cells)
- [X] T013 Run `task check` before any implementation (Done when 5, red state): `fmt`, `vet` and `build` pass, and `test` fails on assertions only, with no panic and no compile error. A failure of any other kind is fixed in the stubs or tests first

### Phase 2e: Dependency, Compatibility & Graduation Review (Principles III, XIII, XIV)

- [X] T014 Check that `go.mod` and `go.sum` are unchanged (`git diff --exit-code go.mod go.sum`), that the feature stays in the one root package so no graduation criterion of `adrs/001-system-architecture.md` is met, and that the contract only adds to the API of F0001, so `apidiff` in CI has no incompatible change to report

**Checkpoint**: glossary, ADR, contract, red tests and benchmarks exist

---

## Phase 3: User Story 1 - Fold samples into rows (Priority: P1) 🎯 MVP

**Goal**: one cell for each row, stream and label, read back through `Cells`

**Independent Test**: `rows_test.go` and `ExampleRows_Add`

- [X] T015 [US1] Add to `sample.go` an unexported method that gives the label index of a selection: −1 without a label, 0 for `other`, otherwise the position in the declared labels plus 1. It does not call `table` of `label.go`, which allocates
- [X] T016 [P] [US1] Implement in `cell.go` the unexported key (row, number, label index, stream type) and summary (sum `int64`, count `uint64`, min, max, last `int64`, time of last, buckets), and `Cell` as the two together. The one merge of two summaries: sum and count add and wrap, min takes the smaller, max the larger, `last` is that of the later time and at equal times the larger value. Unused fields stay zero, so no case per type is needed. Implement the accessors `Row`, `Number`, `Label` (`0, false` without a label), `Type`, `Sum`, `Count`, `Min`, `Max`, `Last`
- [X] T017 [US1] Implement in `rows.go` `Rows` (step, map of key to summary), `NewRows` storing the step, the alignment to the Unix epoch (research.md, R4: with `shift` the remainder of the epoch by the step, `at.Add(-shift).Truncate(step).Add(shift)`, in UTC), `Add` (ignores an invalid sample and a nil or zero `Rows`; builds the summary of one sample as data-model.md lists it, with the time of last in UTC without a monotonic reading for a gauge only, and merges it into its key; a missing key stores a copy) and `Cells` (yields copies sorted by row, number, label, type). `Add` to an existing cell allocates nothing (depends on T015, T016)
- [X] T018 [US1] Run `task test`: scenarios 1.1–1.7 and `ExampleRows_Add` pass. Tests of later stories may still fail

**Checkpoint**: counters and gauges fold, and every cell can be read

---

## Phase 4: User Story 2 - Place values in histogram buckets (Priority: P1)

**Goal**: exact exponential buckets at scale 3

**Independent Test**: `bucket_test.go` and `ExampleCell_Buckets`

- [X] T019 [P] [US2] Implement in `bucket.go` the bucket of a value (research.md, R5): none for 0, 0 for 1, otherwise `e = bits.Len64(v−1) − 1`, `v << (62 − e)` compared with seven thresholds `floor(2^(62+j/8))`, `j` = 1–7, and `8e + k` with `k` the number of thresholds below it. The thresholds are computed once at package initialisation as three nested `math/big` square roots of `2^(496+j)` and never changed. Add the sorted slice of (index, count) and its merge: binary search, counts of one index add and wrap, a new index is inserted in order, the argument is not changed and not retained, and no memory is allocated when every index exists
- [X] T020 [US2] Use the buckets in `cell.go` and `rows.go`: the summary of one histogram sample has one bucket with count 1, or none for 0; the merge of summaries merges the buckets; a stored or returned summary never shares its bucket slice; `Cell.Buckets` yields index and count in ascending order (depends on T019)
- [X] T021 [US2] Run `task test`: scenarios 2.1–2.5, the boundary test and `ExampleCell_Buckets` pass

**Checkpoint**: what a segment will store is fixed

---

## Phase 5: User Story 3 - Merge rows of many writers (Priority: P1)

**Goal**: a merge whose result does not depend on order or grouping

**Independent Test**: `merge_test.go` and `ExampleRows_Merge`

- [X] T022 [US3] Add to `errors.go` the unexported `faults.Safe2[time.Duration, time.Duration]` reason for steps that differ, used as `reason.With(ErrInvalidStep, …)`
- [X] T023 [US3] Implement `Rows.Merge` in `rows.go`: return the error when the steps differ or either `Rows` is nil or zero (a nil one has step 0), before any change; otherwise merge every summary of the other rows into the same key with the function `Add` uses, copying a missing one. The argument stays unchanged, and merging rows into themselves is safe (depends on T022)
- [X] T024 [US3] Run `task test`: scenarios 3.1–3.8, the edge cases, the check of the generator and `ExampleRows_Merge` pass

**Checkpoint**: many writers fold into one result

---

## Phase 6: User Story 4 - Coarsen rows to a longer step (Priority: P1)

**Goal**: rows of a longer step that agree with the merge

**Independent Test**: `coarsen_test.go` and `ExampleRows_Coarsen`

- [X] T025 [US4] Add to `errors.go` the unexported `faults.Safe2[time.Duration, time.Duration]` reason for a step that is not a positive multiple of the present one, wrapping `ErrInvalidStep`
- [X] T026 [US4] Implement `Rows.Coarsen` in `rows.go`: refuse a nil or zero receiver, a step that is not positive and one that is no multiple of the present step, returning nil and the error; otherwise return new `Rows` and merge each summary into the key whose row of the new step contains the old row start. The receiver is unchanged and nothing is shared (depends on T025)
- [X] T027 [US4] Run `task test`: scenarios 4.1–4.6 and `ExampleRows_Coarsen` pass

**Checkpoint**: stories 1–4 work

---

## Phase 7: User Story 5 - Create rows and read their cells (Priority: P2)

**Goal**: a refused step, a fixed order and cells that cannot change the rows

**Independent Test**: `cell_test.go` and `ExampleNewRows`

- [X] T028 [US5] Add to `errors.go` the unexported `faults.Safe1[time.Duration]` reason for a step that is not positive, and return it from `NewRows` in `rows.go` with nil `Rows`
- [X] T029 [US5] Complete in `rows.go` and `cell.go` what `cell_test.go` still finds: `Cells` on a nil or zero `Rows` yields nothing and stops when the caller stops; the zero `Cell` answers every method without a panic; each `Cell` owns a copy of its buckets
- [X] T030 [US5] Run `task check`: every test and example passes

**Checkpoint**: all five stories work

---

## Phase 8: Not Yet Capabilities

The issue leaves these out. The task prompt asks for a task that returns a typed "not implemented" error for each. The contract, fixed by the issue and the maintainer's answers, has no function that could be asked for any of them, so no function can return such an error, and adding one would extend the public API and fix the shape a later issue has to design (plan.md, Assumptions; spec.md, Assumptions; as in F0001). Each stays absent, is named as not implemented, and is checked.

- [X] T031 Segment encoding: keep "encoding of samples" in the section `Not implemented yet` of `README.md`, and remove "aggregation of samples" from it; check that no type has `Encode`, `Decode`, `MarshalBinary` or `UnmarshalBinary`
- [X] T032 Removal of duplicates: add "removal of duplicates" to that section of `README.md`, and state in the GoDoc of `Rows.Merge` in `rows.go` that it does not remove duplicates, which segment ids do on read; check that the root package has no segment id
- [X] T033 Percentiles and other read functions: add "percentiles and other read functions" to that section of `README.md`; check that `Cell` and `Rows` compute no percentile, average or rate

---

## Phase 9: Polish & Cross-Cutting Concerns

- [X] T034 [P] Correct `doc.go`: describe aggregation with a short snippet of `NewRows`, `Add`, `Coarsen` and `Cells`; say that `Rows` changes in place and needs a lock when shared, and that every other value is immutable and safe for concurrent use; list as not implemented: recording, encoding, removal of duplicates, percentiles and other read functions, slog attributes and the OpenTelemetry mapping
- [X] T035 Give every exported identifier in `rows.go`, `cell.go` and `errors.go` a GoDoc comment that starts with its name and states behaviour, errors, concurrency safety and ownership. `Rows` says that it changes in place, is not safe for concurrent use without a lock, and must not be changed while `Cells` is iterated; the accessors of `Cell` say which types have the field
- [X] T036 [P] Complete `README.md`: the introduction names aggregation, and a short paragraph shows `NewRows`, `Add`, `Merge`, `Coarsen` and `Cells` with the fixtures of the quick start
- [X] T037 Validate `specs/002-rows-aggregation/quickstart.md`: `task check`, `task cover` (every exported function covered), and `task bench DIR=. TARGET=Rows TIME=1s`: each benchmark reports `ns/op`, `B/op` and `allocs/op`, and `BenchmarkRowsAdd` reports `0 allocs/op` (the budget of `arch.nfr`). Report the figures in the final message of the step; there are no earlier figures to compare with
- [X] T038 Run `task check` and fix what it reports without weakening a test

---

## Phase N: Constitution Compliance Verification

Check each item of the implementation checklist in `.specify/memory/constitution.md`; a task is ticked only when its check holds.

- [X] T039 Principles I and II: `adrs/003-rows-aggregation.md` and the amendments in `specs/002-rows-aggregation/amend.md` match the code, the glossary names every exported identifier, and `tars spec lint` passes
- [X] T040 Principles III, IV and V: one flat root package, one file per concept, no inline comments, no function over 25 lines, mutation only of `Rows`, arguments never changed, and the exported identifiers equal contracts/api.md
- [X] T041 Principles VI and VIII: each of the 30 scenarios of spec.md has a black-box test that passes under `-race` and changed little since T013; the concurrent-use test of `cell_test.go` passes under `-race`; `it/v2` is the only assertion library; `Add` and `Merge` have benchmarks; nothing decodes bytes, so no fuzz test is due
- [X] T042 Principle VII: no new dependency, no technology SDK, no `os` file function, no clock read, no cgo or `unsafe`
- [X] T043 Principles IX, X and XI: no functional option or boolean parameter, no panic reachable through the API, no `os.Exit`, output, environment read, `init()` or goroutine outside tests; the only package variable of the feature is the threshold table, which never changes
- [X] T044 Principles XII, XIII and XIV: every exported identifier has GoDoc, errors go through `faults`, `go.mod` and `go.sum` are unchanged, and a last `task check` passes (Done when 5)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (1)**: none
- **Design Preconditions (2)**: after Setup, in the order 2a → 2b → 2d → 2e (2c has no task); blocks all stories
- **US1 (3)** → **US2 (4)** → **US3 (5)** → **US4 (6)** → **US5 (7)**: every story reads cells through US1, merged and coarsened histograms need the buckets of US2, and all of them edit `rows.go` or `cell.go`
- **Not Yet (8)**, **Polish (9)**: after the stories
- **Compliance (N)**: last

### Scenarios that close in a later story

| Scenario | Belongs to | Passes after |
| --- | --- | --- |
| Buckets in the properties of 3.2 and 3.3 | US3 | T020 |
| `NewRows` refusal used by `ExampleNewRows` and 5.1 | US5 | T028 |

The nil and zero cases of 5.2 need `Merge` and `Coarsen`, and so pass after T026.

### Parallel Opportunities

- T007, T008, T010 and T011 after T006: four test files; T009 follows T008
- T016 beside T015: `cell.go` and `sample.go`
- T019 beside T016 or T017: `bucket.go` is new
- T034 beside T036

## Parallel Example: Acceptance Tests

```text
Task: T007 bucket_test.go (US2)
Task: T008 merge_test.go (US3)
Task: T010 cell_test.go (US5)
Task: T011 bench_test.go
```

T009 uses the generator of T008, so it is written after it. The implementation of the stories runs in sequence, because they share `rows.go` and `cell.go`.

## Implementation Strategy

**MVP**: Phases 1–3 fold counters and gauges into readable rows. It is a checkpoint and not a release: histograms have no buckets and rows cannot be merged yet.

**Incremental delivery**: buckets (US2), merge (US3), coarsening (US4), refusals and reading edge cases (US5), then documentation and compliance. The issue is done only after Phase N.
