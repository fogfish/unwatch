# Implementation Plan: Reader

**Branch**: `007-reader` | **Date**: 2026-12-29 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/007-reader/spec.md`

## Summary

Add a `Reader` to the root package. It chooses an archive from the query, the configuration and the clock. It reads the archives from the finest to the chosen one through `Store.Range`, drops duplicates, and folds the rest with `Rows` into an immutable `Snapshot`. `Snapshot.Series` applies the gap rules and a function without further access to the store. `Fetch` is one read followed by one `Series`, and `FetchAll` returns the `Snapshot` itself.

## Technical Context

**Language/Version**: Go, minimum 1.26

**Primary Dependencies**: `github.com/fogfish/faults` v0.3.2 and `github.com/fogfish/gold` v0.0.3, both present; no new one

**Storage**: any `Store` ([storage.port]), read through `Range` only

**Testing**: `task check` (race detector), with `github.com/fogfish/it/v2`; `testing/quick` with the fixed seed of the existing helper `quickly`; the in-memory store of `internal/storetest`

**Target Platform**: any platform Go supports; no cgo

**Project Type**: library, a single module with a flat root package

**Performance Goals**: at most one `Range` per configured archive for each read; no time budget

**Constraints**: no write, no goroutine, no panic on any input; the memory of a read grows with the chunks that the store returns and with the number of points, not with the length of the range

**Scale/Scope**: 500 points by default; some hundreds of chunks for each read; the exported surface is [contracts/api.md](contracts/api.md)

## Constitution Check

*GATE: checked before research and again after design; no violation.*

Binding ADRs: [ADR 001](../../adrs/001-system-architecture.md), [ADR 002](../../adrs/002-stream-identity-and-declarations.md), [ADR 003](../../adrs/003-rows-aggregation.md), [ADR 004](../../adrs/004-segment-format.md), [ADR 005](../../adrs/005-configuration-and-page-keys.md), [ADR 006](../../adrs/006-store-port-and-dynamodb.md) and [ADR 007](../../adrs/007-recorder-and-direct-sink.md).

| Principle | Result | How the design meets it |
| --- | --- | --- |
| I. Documentation, ADRs | Pass, with work | ADR 008 records the API and the rules below. The blocks listed under "Amendments" are amended in the same change |
| II. Glossary | Pass, with work | [arch.glossary] gains the new terms. `xff` keeps the name that [storage.archives] gives it |
| III. Flat package | Pass | Everything is in the root package, as [arch.packages] says. Graduation: see below |
| IV. Functional style | Pass | Values with value receivers. `Reader` has pointer receivers, like `Recorder`, so that a nil one returns an error. A `Snapshot` never changes. No inline comments, functions of at most 25 lines |
| V. Simplicity | Pass | Each export serves a scenario. `Fetch` and `FetchAll` share one path |
| VI. TDD | Pass | Tests first, failing on their assertions. The Reader decodes no bytes itself, so it needs no new fuzz test |
| VII. Dependencies | Pass | None added. The clock is `Config.Clock` |
| VIII. Acceptance tests | Pass | One black-box test for each of the 34 scenarios, and an example for each story |
| IX. Public API | Pass | `NewReader(config, schema, store)`; `Config.XFF` has a documented default and is validated; no functional options; context first |
| X. Citizenship | Pass | No global state changes. The named functions are package variables of an immutable type (R2) |
| XI. Resource bounds | Pass | No goroutine. `MaxPoints` is 500 by default |
| XII. Errors, docs | Pass, with work | One new error, `ErrInvalidQuery`. GoDoc, `doc.go` and README are updated |
| XIII, XIV. Release, security | Pass | Additions only. A new field of `Config` is a MINOR change |

**Graduation** ([ADR 001](../../adrs/001-system-architecture.md#graduation)): the read path is the second independent process beside the write path, and the criterion is three. No package, technology, SDK or interface for consumers is added. ADR 008 states this. The Consolidator will be the third process, so its feature has to check the criterion again.

## Design decisions

The reasons and alternatives are in [research.md](research.md). The types and the exact rules are in [data-model.md](data-model.md).

1. **`FetchAll(ctx, db, from, to, maxPoints)` returns a `Snapshot`** (R1), and `Snapshot.Series(stream, function)` returns `[]Point`.
2. **`Func` is an opaque, comparable struct** (R2). `Rate`, `Sum`, `Average`, `Min`, `Max`, `Last`, `Delta`, `P50`, `P99` and `P999` are its named values, and `Quantile(q)` makes any percentile. The zero `Func` is invalid.
3. **`Query.Stream` takes a declaration or its `With`** (R3), through an unexported interface like the one of `NewSchema`.
4. **Time is counted in rows of the selected archive**, as `int64` numbers since the Unix epoch (R4). No long range can overflow a `time.Duration`.
5. **The smallest sufficient multiple is found by jumping between breakpoints** (R5), not by trying every multiple.
6. **All chunks are read before any is decoded** (R6). A source chunk is recognised by its sort key: the id of the finer archive followed by the segment id.
7. **Segments are merged per archive and coarsened once** (R7), then grouped by stream and row in the `Snapshot`.
8. **The gap rules are applied to rows of the selected archive, then folded to points** (R8). This keeps the series independent of consolidation, and gives `xff` its only meaning.
9. **`Delta` evaluates one more interval before the range** (R9).
10. **A percentile is the geometric middle of its bucket, limited to the minimum and maximum** (R10). Its error is at most 4.43 %.
11. **`Config.XFF`** is above 0 and at most 1, and 0 stands for 0.5 (R11).
12. **An unreadable segment fails the read** (R12). The error names the sort key and the segment id, never the database.

### Assumptions made in this step

- `[]Point` is returned and no `Series` type is added. The issue names only `Reader`, `Fetch`, `Query` and `Point`, and `Snapshot` is needed by FR-023 and FR-024.
- `FetchAll` takes positional times, like `Store.Range`, so no further type for a range is needed.
- For an empty range, `Snapshot.Step` is the step of the finest archive.
- A time before 1970 or from the year 2200 on is refused with `ErrOutOfRange`, unless the range is empty. The store may refuse an earlier time if the pages of an archive are short.
- The range of `FetchAll` reaches back by the longest heartbeat in the schema, that of `Fetch` by the heartbeat of its stream. `Fetch` of a counter or histogram reads nothing before the range. For a gauge with a heartbeat of 24 h, a query of one hour therefore reads about 25 pages; GoDoc says so.
- The heartbeat is that of the schema of the Reader, not of the declaration in the query.
- With `MaxPoints` = 1, a range that crosses a multiple of every short step gets a point that is much longer than the range, because intervals are aligned to the Unix epoch. This follows from FR-003 and FR-006. GoDoc advises at least 2.

- The command that made tasks.md asks for a typed "not implemented" error for each "Not yet" item. No export of [contracts/api.md](contracts/api.md) lets a caller ask for the Consolidator, a user interface or alerting, and none is added for that: it would extend the public API beyond the issue. The items are named as not implemented in `doc.go` and README, as F0006 did for its items of this kind. The only `ErrNotImplemented` of `NewReader` is queue mode.

- Found by the compliance check: the memory of a read is bounded by the chunks and by `MaxPoints` only. The library sets no ceiling of its own, because one would change the public API. A huge `MaxPoints` with a range far into the future asks for tens of millions of points, which is gigabytes. A series that the platform cannot address, which needs a 32-bit address space, is refused with `ErrInvalidQuery` before the store is read, so its allocation does not panic. A series that it can address but has no memory for still ends the process, as any such allocation in Go does.

## Amendments

Written with `tars spec amend … --issue F0007`, together with the glossary and before the code:

| Block | Change |
| --- | --- |
| [read.path] | `FetchAll`, `Snapshot` and `Delta`; the default of `MaxPoints`; no archive satisfies both conditions; a chunk named by an ignored chunk; future intervals are unknown |
| [storage.archives] | `xff` is `Config.XFF`, 0.5 by default, and is the share of unknown rows of the selected archive in a point that combines several |
| [model.stream-types] | A reset gives an unknown difference; which function applies to which type |
| [config.source] | `Config.XFF` serves the Reader, and so does `Clock` |
| [arch.glossary] | reader, query, fetch, function, percentile, point, series, snapshot, delta, unknown limit, invalid query, selected archive, selected step, source chunk, missing row, carried value |
| [arch.nfr] | The bounds and the concurrency of `Reader` and `Snapshot` |

## Project Structure

### Documentation (this feature)

```text
specs/007-reader/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/api.md
├── checklists/requirements.md
├── amend.md             # amendments of the specification, created during the work
└── tasks.md             # created by /speckit-tasks
```

### Source Code (repository root)

```text
reader.go                # Reader, NewReader, Fetch, FetchAll
query.go                 # Query, the stream of a query, its checks
function.go              # Func, its named values, Quantile, which type has which function
quantile.go              # the percentile of a cell
resolution.go            # choice of the archive and the multiple, bounds in rows
collect.go               # reading the archives, dropping duplicates, folding
snapshot.go              # Snapshot, Step, Series, Point
gap.go                   # known, zero, carried and unknown rows; folding rows to a point
config.go                # XFF
errors.go                # ErrInvalidQuery and the reasons; GoDoc of the reused errors
rows.go                  # GoDoc only: duplicates are now removed by the Reader
stream.go                # GoDoc only: a heartbeat makes a read of a gauge dearer
doc.go, README.md        # the Reader is described; the "not implemented" lists are brought up to date

reader_test.go           # story 1, errors, concurrent use; the fixture and the store that observes Range
consolidation_test.go    # story 2, with the test's own consolidation by Rows and the codec
function_test.go         # story 3
quantile_test.go         # the property test of percentiles
gap_test.go              # story 4
snapshot_test.go         # story 5
config_test.go           # XFF
example_test.go          # examples of Fetch, FetchAll and Quantile
bench_test.go            # BenchmarkReaderFetch

adrs/008-reader.md
```

**Structure Decision**: one concept per file in the root package. All tests are in `package unwatch_test`. The store that observes `Range` stays in the test files, because only this feature needs it. Every new source file starts with the license header.

## Order of work

1. ADR 008, Accepted; then the amendments.
2. Stubs of the contract, the fixture and the acceptance tests, which compile and fail on their assertions.
3. `Config.XFF`.
4. Query, function and resolution, then reading and folding (story 1).
5. Dropping duplicates (story 2).
6. Functions and percentiles with their property test (story 3).
7. Gap rules, carried values and `xff` (story 4).
8. `FetchAll` and `Snapshot` (story 5).
9. Examples, benchmark, GoDoc, `doc.go`, README, `task check`, and the compliance checklist.

## Complexity Tracking

No violation to justify.
