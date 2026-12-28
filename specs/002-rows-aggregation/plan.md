# Implementation Plan: Rows Aggregation

**Branch**: `002-rows-aggregation` | **Date**: 2026-12-28 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/002-rows-aggregation/spec.md`

## Summary

Add `Rows` to the root package: cells keyed by row, stream number, label and type, at one step, as [write.aggregation] defines them. There is one fold. `Add` makes a cell of one sample and merges it, `Merge` merges cell by cell, and `Coarsen` merges cells under a longer step. The properties of the merge therefore need to hold in one function only. Histogram buckets are found with integer arithmetic, so they are exact for every value.

## Technical Context

**Language/Version**: Go, minimum 1.26

**Primary Dependencies**: `github.com/fogfish/faults` v0.3.2; no new module. The standard packages `iter`, `math/bits` and `math/big` are used

**Storage**: N/A

**Testing**: `go test -race` through `task check`, with `github.com/fogfish/it/v2` v2.2.4; generated cases with the standard `testing/quick` and a fixed seed

**Target Platform**: any platform Go supports; no cgo

**Project Type**: library, a single module with a flat root package

**Performance Goals**: `Add` to a cell and bucket that already exist allocates no memory. No time budget; `task bench` gives the first figures

**Constraints**: no panic on any input a consumer can construct, no global state, no I/O

**Scale/Scope**: tens to hundreds of cells in one `Rows`; the exported surface is [contracts/api.md](contracts/api.md)

## Constitution Check

Checked before research and again after design. Binding ADRs: [ADR 001](../../adrs/001-system-architecture.md) and [ADR 002](../../adrs/002-stream-identity-and-declarations.md).

| Principle | Result | How the design meets it |
| --- | --- | --- |
| I. Documentation, ADRs | Pass, with work | Four blocks are amended in amend.md. ADR 003 records the merge and bucket rules and the API shape, before any code |
| II. Glossary | Pass | [arch.glossary] is amended with the terms of this feature |
| III. Flat package | Pass | Root package only, one file per concept. No graduation criterion is met by this feature |
| IV. Functional style | Pass | `Rows` changes in place, as [write.aggregation] fixes. Below it, changes are confined to unexported functions. Arguments are never changed |
| V. Simplicity | Pass | One fold; two exported types and one error, each needed by a scenario |
| VI. TDD | Pass | Tests come first and fail on their assertions. One test covers concurrent use under `-race`: writers share a `Rows` under a lock, and readers use cells without it. Benchmarks report allocations. Nothing is decoded, so there is no fuzz test |
| VII. Dependencies | Pass | No new module; the time of a sample is an argument, so no clock is read |
| VIII. Acceptance tests | Pass | One black-box test for each of the 30 scenarios, and an example for each story |
| IX. Public API | Pass | A constructor with an error, an iterator for the cells, errors instead of panics. Nil and zero `Rows` are handled |
| X. Citizenship | Pass | The only package variable is a table that never changes |
| XI. Concurrency | Pass | Synchronous, no goroutine. GoDoc says that `Rows` needs a lock when shared |
| XII. Errors, docs | Pass, with work | `ErrInvalidStep` through `faults`; GoDoc on everything; `doc.go` and README are corrected |
| XIII, XIV. Release | Pass | Only additions to the API, so `apidiff` reports nothing incompatible |

## Design decisions

The reasons and alternatives are in [research.md](research.md).

1. **One fold** (R1). A sample becomes a cell of one sample. A merge into a missing cell stores a copy.
2. **A uniform cell** (R2). All types share one set of fields, and a type leaves those it does not have at zero. The merge then needs no case per type. The accessors of `Cell` document which fields a type has.
3. **The key includes the type** (R3), so two streams that share a number by mistake never mix.
4. **Rows are aligned with `time.Truncate`, shifted to the epoch** (R4). This is exact for every step and time, before the epoch too.
5. **Exact buckets** (R5). The power of two comes from the length of `value − 1` in bits, and the eighth from comparing with seven thresholds in 64-bit integers.
6. **Sparse, sorted buckets** (R6), in the order in which the codec writes them.
7. **`Cells()` yields `Cell`** (R7), one exported type that carries its position and its summary. `Buckets()` is an iterator too, so nothing that is read can be changed.
8. **One exported error** (R8), wrapped with the steps that did not fit.

### Assumptions made in this step

- Counts and buckets are `uint64`, as `Point.Count` in [read.percentiles]; sums and values are `int64`.
- `Cell` has no accessor for the URN or the unit, because `Rows` keeps only the number. A reader looks them up in its schema.
- `Rows` has no accessor for its step, because no scenario needs one (Principle V). The codec is in the same package.
- `Rows` must not be changed while its cells are iterated; the GoDoc says so.
- ADR 003 gets the status Accepted: the API is the maintainer's answer, and the issue asks this feature to decide the rest.
- [arch.nfr] names `Rows.Add` and `Rows.Merge` as hot paths, because the Recorder calls `Add` for every sample and the Reader merges every segment. This makes a `benchstat` comparison mandatory for later changes. This feature has no earlier figures to compare with.
- No stub or "not implemented" error is added for encoding, removal of duplicates or percentiles, as in F0001: no function of this feature could return it. The instruction of the task step asked for such errors; a function that returns one would extend the public API, so tasks.md names these capabilities as not implemented and checks that they are absent.

## Project Structure

### Documentation (this feature)

```text
specs/002-rows-aggregation/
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
rows.go             # Rows, NewRows, Add, Merge, Coarsen, Cells; the key; alignment
cell.go             # Cell and its accessors; the merge of two cells
bucket.go           # the bucket of a value, the thresholds, the sorted buckets
errors.go           # ErrInvalidStep and its unexported reasons are added
sample.go           # an unexported method gives the label index of a sample
doc.go, README.md   # aggregation is described and leaves the "not implemented" lists

rows_test.go        # story 1, and the shared helpers; package unwatch_test
bucket_test.go      # story 2
merge_test.go       # story 3
coarsen_test.go     # story 4
cell_test.go        # story 5, and concurrent use
bench_test.go       # benchmarks of Add and Merge
example_test.go     # one more example for each story

adrs/003-rows-aggregation.md
```

**Structure Decision**: a flat root package, as ADR 001 requires. All new test files are in package `unwatch_test`. `example_test.go` declares a variable named `errors`, so tests import that package as `stderrors`, as `schema_test.go` does. Edge cases go into the test file of their story.

## Order of work

1. ADR 003.
2. Stubs of the contract, then all acceptance and property tests, which compile and fail on their assertions.
3. The key, alignment, cells and `Add` (stories 1 and 5), because every other test reads cells.
4. Buckets (story 2), then `Merge` (story 3), then `Coarsen` (story 4).
5. Benchmarks, examples, GoDoc, `doc.go`, README, `task check`, and the compliance checklist.

## Complexity Tracking

No violation needs a justification.
