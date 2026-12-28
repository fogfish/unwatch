# Implementation Plan: Configuration and Page Keys

**Branch**: `004-configuration-and-page-keys` | **Date**: 2026-12-28 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/004-configuration-and-page-keys/spec.md`

## Summary

Add `Config` and `Archive` to the root package. `Config.Resolve` fills in the defaults and validates in one step, so no one can use settings that were not checked. `Archive.At` turns a timestamp into a `Slot`, which gives the page number, the row, the expiry and the sort key of a chunk. Everything is integer arithmetic on Unix seconds, without a clock or stored state.

## Technical Context

**Language/Version**: Go, minimum 1.26

**Primary Dependencies**: `github.com/fogfish/faults` v0.3.2; no new module. `strconv` provides base 36

**Storage**: N/A; the feature calculates keys and stores nothing

**Testing**: `task check` (race detector), with `github.com/fogfish/it/v2` v2.2.4; `testing/quick` with a fixed seed for the property tests

**Target Platform**: any platform Go supports, 32-bit included; no cgo

**Project Type**: library, a single module with a flat root package

**Performance Goals**: none; a key is calculated once per page of a flush or a query, not once per sample

**Constraints**: no panic on any input; the text of a sort key is permanent once stored

**Scale/Scope**: up to 36 archives, 60,466,176 pages for each and 1,296 chunks for each page; the exported surface is [contracts/api.md](contracts/api.md)

## Constitution Check

Checked before research and again after design. Binding ADRs: [ADR 001](../../adrs/001-system-architecture.md), [ADR 002](../../adrs/002-stream-identity-and-declarations.md), [ADR 003](../../adrs/003-rows-aggregation.md) and [ADR 004](../../adrs/004-segment-format.md).

| Principle | Result | How the design meets it |
| --- | --- | --- |
| I. Documentation, ADRs | Pass, with work | [config.freshness] and [config.retention] are amended. [example.key] and [arch.nfr] are amended and ADR 005 written before any code |
| II. Glossary | Pass, with work | [arch.glossary] is amended with the terms of this feature |
| III. Flat package | Pass | Root package only. No graduation criterion is met |
| IV. Functional style | Pass | All methods have value receivers and change nothing |
| V. Simplicity | Pass | One method for the configuration, one for the slot; each export is used by a scenario |
| VI. TDD | Pass | Tests come first and fail on their assertions. Nothing is parsed, so no fuzz test is due; there is no new hot path |
| VII. Dependencies | Pass | Standard library only |
| VIII. Acceptance tests | Pass | One black-box test for each of the 18 scenarios, and an example for each story |
| IX. Public API | Pass, see below | The zero value of each field is its default, with an explicit sentinel. Errors name the field or the archive |
| X. Citizenship | Pass | No environment, no output, no package state. The default archives are made anew by a function |
| XI. Resource bounds | Pass | No goroutine, no buffer |
| XII. Errors, docs | Pass, with work | Errors through `faults`; GoDoc, `doc.go` and README are updated |
| XIII, XIV. Release, security | Pass | Only additions to the API |

**Principle IX** wants the constructor to validate `Config`. No constructor takes one yet, so `Resolve` holds the check, and later constructors call it. `Archive` is not a `Config`: its fields have no defaults, as [config.retention] says, and GoDoc repeats it.

## Design decisions

The reasons and alternatives are in [research.md](research.md). All checks and their order are in [data-model.md](data-model.md).

1. **`Config.Resolve` defaults and validates** (R1).
2. **`EveryInvocation` is −1 ns, and the only negative interval accepted** (R2).
3. **`Archive.At` returns a `Slot`** (R3). The name `Page` is taken by a field, and `PageKey` by [storage.port].
4. **Whole Unix seconds in `int64`** (R4). It cannot overflow after validation, and rounds down before 1970 too.
5. **Base 36 for all parts of the key, the chunk included** (R5).
6. **Three exported errors** (R6): `ErrInvalidConfig`, `ErrNotImplemented` and `ErrOutOfRange`.
7. **`At` checks its archive first** (R7), with the function that `Resolve` uses.
8. **Rule 4 subtracts the hour from the retention** (R8), so that it cannot overflow.
9. **`Config` joins `Rows` as an exception in the concurrency guarantee** of [arch.nfr] (Principle I). Its owner can change its fields, and its copies share the list of archives, so it is safe to share only while nobody changes it. `doc.go` says the same, as [contracts/api.md](contracts/api.md) does.

### Assumptions made in this step

- The names `Resolve`, `At`, `Slot`, its methods and the three errors are chosen here, because neither the issue nor its blocks give any.
- The start of a page is not exported, because no scenario needs it. `Schema.Encode` needs it, so the feature that joins the two adds it.
- `Config` gets no `json` tags: the serialised form is out of scope.
- `ErrNotImplemented` is a general name, so that later features can use it too.
- Only `Sink: Queue` returns it, and its text also names rule 5 of [config.retention]. Nothing in the contract could be asked for the serialised form or for read-only archives, and a function that only refuses would extend the public API and fix a shape that a later issue has to design. Both are named as not implemented in `README.md` and GoDoc.
- ADR 005 gets the status Accepted, as ADR 004 did: the issue asks this feature to decide the sentinel, and the blocks fix the key.
- The base of the chunk is written into [example.key], in addition to the amendments of spec.md, because stored keys are permanent.

## Project Structure

### Documentation (this feature)

```text
specs/004-configuration-and-page-keys/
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
config.go           # Sink, EveryInvocation, Config, its defaults and checks
archive.go          # Archive, its checks by itself and against its neighbour
slot.go             # Archive.At, Slot, the text of the sort key
errors.go           # the three errors and their unexported reasons are added
doc.go, README.md   # both parts are described; the "not implemented" lists and the concurrency sentence of doc.go are brought up to date

config_test.go      # stories 2 and 3; package unwatch_test
slot_test.go        # story 1, with the property test
example_test.go     # one more example for each story

adrs/005-configuration-and-page-keys.md
```

**Structure Decision**: a flat root package, as ADR 001 requires, with one file for each concept. All tests are in package `unwatch_test`. Every new source file starts with the license header.

## Order of work

1. ADR 005, and the amendments of [arch.glossary], [example.key] and [arch.nfr].
2. Stubs of the contract, then all acceptance and property tests, which compile and fail on their assertions.
3. `Archive.At` and `Slot` (story 1), checked against the published table and expiry.
4. The checks of `Resolve` (story 2), one rule at a time.
5. The defaults and the sentinel (story 3).
6. Examples, GoDoc, `doc.go`, README, `task check`, and the compliance checklist.

## Complexity Tracking

No violation needs a justification.
