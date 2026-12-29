# Implementation Plan: Recorder and Direct Sink

**Branch**: `006-recorder-and-direct-sink` | **Date**: 2026-12-29 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/006-recorder-and-direct-sink/spec.md`

## Summary

Add the `Recorder` to the root package. It folds samples into rows under a mutex, and a flush takes the rows out, encodes one segment for each database and page, and hands them to a sink. What the sink could not deliver comes back with its page key and id, and is sent again unchanged. The package `sink/direct` implements the sink on the `Store` port: it calculates the segment id, chooses the chunk, and runs at most 16 updates at the same time.

## Technical Context

**Language/Version**: Go, minimum 1.26

**Primary Dependencies**: `github.com/fogfish/faults` v0.3.2; the standard library. No new dependency

**Storage**: any `unwatch.Store`; the tests use the store in memory of `internal/storetest`

**Testing**: `task check` (race detector), with `github.com/fogfish/it/v2`; `Config.Clock` for the time of samples and `testing/synctest` for time limits and goroutines; `testing/quick` with a fixed seed for the property test

**Target Platform**: any platform Go supports; no cgo

**Project Type**: library, a single module with a flat root package

**Performance Goals**: `Recorder.Record` is a hot path. A sample whose row and bucket already exist allocates no memory

**Constraints**: recording does no I/O and never waits for a flush; a flush ends within `FlushTimeout`; at most `MemoryCap` rows wait to be sent, and a running flush holds at most as many again; no goroutine outlives its flush; the root package does not import the SDK

**Scale/Scope**: up to some hundreds of databases in one flush; 10,000 rows by default; the exported surface is [contracts/api.md](contracts/api.md)

## Constitution Check

Checked before research and again after design. Binding ADRs: [ADR 001](../../adrs/001-system-architecture.md), [ADR 003](../../adrs/003-rows-aggregation.md), [ADR 004](../../adrs/004-segment-format.md), [ADR 005](../../adrs/005-configuration-and-page-keys.md) and [ADR 006](../../adrs/006-store-port-and-dynamodb.md).

| Principle | Result | How the design meets it |
| --- | --- | --- |
| I. Documentation, ADRs | Pass, with work | [write.recorder] and [write.binding] are amended. ADR 007 records the decisions below. More amendments are listed under "Order of work" |
| II. Glossary | Pass, with work | [arch.glossary] is amended with the terms of this feature |
| III. Flat package | Pass | `sink/direct` is a package of [arch.packages] that queue and carrier mode do without. See "Graduation" |
| IV. Functional style | Pass | Only the Recorder and the sink change in place, behind a mutex. Choosing a chunk, calculating an id and grouping rows are pure functions |
| V. Simplicity | Pass | One method between the Recorder and a sink. What was left out is in [research.md](research.md), R10 |
| VI. TDD | Pass | Tests first, failing on their assertions. `Record` has a benchmark. Nothing here decodes bytes, so there is no new fuzz test |
| VII. Dependencies | Pass | No new dependency. The clock is a `Config` field, and the environment name a parameter |
| VIII. Acceptance tests | Pass | One black-box test for each of the 29 scenarios, and an example for the main use |
| IX. Public API | Pass | Required dependencies are parameters, the rest are `Config` fields with a default for zero. No functional option |
| X. Citizenship | Pass | No environment variable is read, and the self-metrics are written nowhere |
| XI. Concurrency, bounds | Pass | Each goroutine ends with its flush. The memory cap is documented and configurable. Nothing needs `Close` |
| XII. Errors, docs | Pass, with work | Errors through `faults`, reusing `ErrInvalidConfig`; GoDoc, `doc.go` and README are updated |
| XIII, XIV. Release, security | Pass | One module, additions to the API only |

**Graduation**: ADR 006 asks to look again when another criterion of ADR 001 is met. None is. The library has one process of its own, the write path. It has three public packages. `NewRecorder` takes the sink it is given, which is an ordinary constructor argument and no composition step. Consumers implement neither interface, because the module has an implementation of each. ADR 007 records this.

## Design decisions

The reasons and alternatives are in [research.md](research.md); the rules and their order are in [data-model.md](data-model.md).

1. **`Sender` is the interface that a sink implements** (R1). It takes a batch of `Delivery` values and returns those that did not arrive.
2. **`NewRecorder(config, schema, sender)` returns an error** (R2), and `Config` gains `MemoryCap`, `DefaultDatabase` and `Clock`.
3. **Rows are held in layers, one for each minute** (R3), so that the oldest ones are found without a search.
4. **The cap counts the rows that wait: those in layers and in kept deliveries** (R4). Rows in flight do not count until they are kept again. [write.recorder] drops the oldest rows beyond the cap, and counting rows that cannot be dropped would drop the newest instead. Memory holds at most twice the cap during a flush. This replaces the count of rows in flight in [research.md](research.md) R4, [data-model.md](data-model.md) and [contracts/api.md](contracts/api.md), which are corrected before any code (task T005).
5. **A flush takes its data out of the Recorder, and one flush runs at a time** (R5). Two flushes can therefore not send the same data.
6. **The segment id is a hash of the environment name and a counter that starts at the clock** (R6).
7. **The sink counts a segment towards its chunk when it assigns it** (R7), and corrects the size by what the update reports.
8. **`ErrMalformedChunk` counts as delivered** (R7), because the segment was written.
9. **At most 16 goroutines, all joined by `Send`** (R8). The Recorder sets the time limit.
10. **Time limits are tested in a `synctest` bubble** (R9).

### Assumptions made in this step

- The names that the issue and the blocks do not fix are chosen here: `Sender`, `Send`, `Delivery`, `Flush`, `Clock` and `direct.Sink`. F0008 builds on `Flush` for its shutdown hook.
- `Flush` returns an error. The issue asks that a metrics failure never fails a request, and a shutdown is not one.
- A clock that shows a time without a page, such as one before 1970, makes a sample `Invalid`. The amendment of [write.recorder] does not say this yet and is completed in the implementation.
- A schema without streams is refused by `NewRecorder`, because it would drop every sample. It usually comes from an error of `NewSchema` that was not checked.
- The memory of the sink for chunks is limited by `MemoryCap` as well, instead of by a setting of its own.
- The "Not yet" items get no function that returns `ErrNotImplemented`, because nothing in the contract asks for them. They stay in the lists of `doc.go` and README. `Config.Sink` with `Queue` keeps its present error.
- `WithDatabase` of a nil context binds `context.Background` and does not panic (Principle IX).

## Project Structure

### Documentation (this feature)

```text
specs/006-recorder-and-direct-sink/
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
recorder.go              # Recorder, NewRecorder, Record
flush.go                 # FlushIfDue, FlushIfEveryCall, Flush
layer.go                 # layers, the memory cap, lateness, grouping into pages
drops.go                 # Drops
binding.go               # WithDatabase and the resolution of a database
sender.go                # Sender, Delivery
config.go                # MemoryCap, DefaultDatabase, Clock
errors.go                # reasons of the new refusals; GoDoc of ErrInvalidConfig
rows.go                  # count and removal of a cell, for the memory cap
doc.go, README.md        # recording is described; the "not implemented" lists are brought up to date

sink/direct/
├── doc.go
├── direct.go            # Sink, New, Send
├── chunk.go             # the chunk of each page
└── identity.go          # the segment id and the start of the flush counter

internal/item/item.go    # the size of an item without segments becomes a function of its own
internal/storetest/observe.go   # a store that records updates, fails before or after applying, or hangs
internal/storetest/doc.go       # names the observer
internal/item/item_test.go      # the size of an empty chunk

recorder_test.go, binding_test.go, failure_test.go, memory_test.go   # stories 1 to 4, package unwatch_test
config_test.go           # defaults and refusal of the new fields
bench_test.go, example_test.go
sink/direct/chunk_test.go, identity_test.go, direct_test.go, example_test.go   # story 5 and the contract of Sender
internal/storetest/observe_test.go

adrs/007-recorder-and-direct-sink.md
```

**Structure Decision**: the root package holds the Recorder and the interface of a sink, and never imports a sink. The tests of stories 1 to 4 use the direct sink over the store in memory, because the results of the issue are about what is stored. All tests are black-box, and every new source file starts with the license header.

## Order of work

1. ADR 007, Accepted. Amend [arch.glossary], [arch.nfr] (the hot path, the goroutines, the memory cap), [config.source] (the new fields), [storage.page] (where the flush counter starts) and [write.recorder] (the unusable clock, and rows in flight outside the cap). The tasks step chose [config.source] over [config.overview]: the block of the latter includes sections 9.1 to 9.3, so replacing it would copy the pending amendment of [config.freshness].
2. Stubs of the contract and the observing store, then the acceptance and property tests, which compile and fail on their assertions.
3. `Config` fields, binding, `Drops`.
4. `sink/direct`: identity, chunk, `Send` (story 5), tested with deliveries made by hand.
5. The Recorder: layers and `Record`, then the flushes with their time limit (stories 1 and 2), then kept deliveries (story 3), then the cap and lateness (story 4). The time limit and the guard of the zero `Recorder` come with the first flush, because the tests of all stories already exist: a later test must not panic or deadlock the run that checks an earlier story.
6. The property test for SC-003 and SC-004: random samples, failures and flushes against a simple model.
7. Benchmark, examples, GoDoc, `doc.go`, README, the import check of [quickstart.md](quickstart.md), `task check`, and the compliance checklist.

## Complexity Tracking

No violation to justify. The exception of ADR 006 is not extended: this feature adds no dependency on the AWS SDK.
