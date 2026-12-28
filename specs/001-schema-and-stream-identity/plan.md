# Implementation Plan: Schema and Stream Identity

**Branch**: `001-schema-and-stream-identity` | **Date**: 2026-12-28 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/001-schema-and-stream-identity/spec.md`

## Summary

Create the Go module and its root package with typed stream declarations, a checked schema, samples and the database name, as [schema.streams] and [model.stream-types] define them. Declarations are immutable generic values that only store data. `NewSchema` is the one place that checks them and returns errors. Identity comes from `gold`, called through a single guarded function, because `gold` panics on some types.

## Technical Context

**Language/Version**: Go, minimum 1.26 (research R1)

**Primary Dependencies**: `github.com/fogfish/gold` v0.0.3, `github.com/fogfish/faults` v0.3.2

**Storage**: N/A

**Testing**: `go test -race` through `task check`, with `github.com/fogfish/it/v2` v2.2.4

**Target Platform**: any platform Go supports; no cgo

**Project Type**: library, a single module with a flat root package

**Performance Goals**: none set for this feature. Making a sample does not compute a URN

**Constraints**: no panic on any input a consumer can construct, no global state, no I/O

**Scale/Scope**: tens of streams in a schema; the exported surface is [contracts/api.md](contracts/api.md)

## Constitution Check

Checked before research and again after design. Binding ADR: [ADR 001](../../adrs/001-system-architecture.md).

| Principle | Result | How the design meets it |
| --- | --- | --- |
| I. Documentation, ADRs | Pass, with work | Blocks are amended in amend.md. ADR 002 records the `gold` dependency and the builder shape, before any code |
| II. Glossary | Pass, with work | ARCHITECTURE.md has no glossary. `tars spec amend` adds one as a new block after [arch.decisions], before any code |
| III. Flat package | Pass | Root package only, one file per concept. No graduation criterion is met by this feature |
| IV. Functional style | Pass | Immutable values, no comments except GoDoc, functions up to 25 lines |
| V. Simplicity | Pass | Every exported name serves a scenario; no `MustSchema`, no label struct |
| VI. TDD | Pass | Tests come first and fail on their assertions. No fuzzing, since nothing is decoded; no hot path is named |
| VII. Dependencies | Pass, with work | `gold` is given by the maintainer; ADR 002 comes before the import |
| VIII. Acceptance tests | Pass | One black-box test for each of the 24 scenarios, and an example for each story |
| IX. Public API | Pass | Builder steps, no options, no exported interface, errors instead of panics |
| X. Citizenship | Pass | No global registry, environment, output or logging |
| XI. Concurrency | Pass | Immutable values, no goroutines |
| XII. Errors, docs | Pass, with work | `ErrInvalidSchema` through `faults`; GoDoc on everything; README gets installation, quick start and Go versions |
| XIII, XIV. Release | Pass, with a gap | One module, no `replace`. No release exists, so `apidiff` has nothing to compare |

**Gap outside this issue**: the constitution requires GitHub Actions workflows with `staticcheck`, `apidiff` and `govulncheck`. The repository has none, and the issue's scope does not include them. They need a ticket of their own.

## Design decisions

The reasons and alternatives are in [research.md](research.md).

1. **Declarations store and never check** (R4). They never read a type name, so package variables cannot panic, and `gold.Register` in `init` is early enough. The function that computes the URN and the stream type are not stored by the constructors: the methods of each generic stream type supply them, so the zero value of a declaration works like one with the number zero. A selection or sample without that function, the zero value, has no stream and computes no URN.
2. **Every call to `gold` that reads a type name is guarded** (R3, R4). Unexported generic functions in `urn.go` resolve the URN of a stream and the kind of a database, and turn a panic of `gold` into an error. `NewSchema` reports it; `URN` returns an empty URN; `DB` returns the zero `Database`.
3. **`NewSchema` survives nil** as well: a nil interface or a nil pointer to a stream is caught by the same kind of guard and reported by position.
4. **Three stream types and three selections** (R5, R7), so wrong operations do not compile.
5. **An unexported parameter interface** for `NewSchema` (R6).
6. **The position in `Labels()` is the label index** (R8), with `other` at 0.
7. **One exported error** (R9). Tests match it with `errors.Is` and check the text only for the URN and the reason.

### Assumptions made in this step

- ADR 002 gets the status Accepted, because the maintainer called the dependency given and selected the builder shape (questions.md, round 1).
- [schema.streams] was amended once more: a Go type without a usable name is a seventh reason to refuse a schema. The spec has a scenario for it, 2.8.
- `Sample` is a plain struct. Passing it to `slog`, as [adapter.slog] shows, is out of scope, and that issue must decide how `slog` accepts it.
- No "not implemented" error or stub exists for recording, aggregation, encoding, slog or OpenTelemetry, because the contract has no function that could return it (spec.md, Assumptions).
- Constant values: units `item`, `byte`, `ms`, `us`, `permille`; stream types `counter`, `gauge`, `histogram` (tasks.md, T007).
- No file of package `unwatch_test` imports `errors` under that name, not only `example_test.go`: a package variable `errors` conflicts with the import in every file of the package.
- Decisions 1 and 2 were corrected after the analysis of the artifacts: as first written, a zero declaration or selection would call a nil function, and `DB` would call `gold` unguarded, both against Principle IX. Where research.md (R4), data-model.md or contracts/api.md say otherwise, these decisions win, and tasks.md (T004) corrects the three files.

## Project Structure

### Documentation (this feature)

```text
specs/001-schema-and-stream-identity/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/api.md
├── checklists/requirements.md
├── amend.md             # amendments of the specification
├── questions.md         # answers of the maintainer
└── tasks.md             # created by /speckit-tasks
```

### Source Code (repository root)

```text
go.mod, go.sum
doc.go              # package comment and a short usage
stream.go           # the three stream types, their constructors and steps, StreamType
unit.go             # Unit
label.go            # valid labels, resolution to other
urn.go              # the guarded calls to gold
sample.go           # selections and Sample
schema.go           # declaration, Stream, Schema, NewSchema and its checks
database.go         # Database, DB
errors.go           # ErrInvalidSchema and the unexported reasons

identity_test.go    # story 1, package unwatch_test
schema_test.go      # story 2, package unwatch_test
label_test.go       # story 3, package unwatch_test
sample_test.go      # story 4, package unwatch_test
database_test.go    # story 5, package unwatch_test
example_test.go     # the declarations of [schema.streams], package unwatch_test

adrs/               # ADR 002 is added here
README.md           # installation, quick start, Go versions
```

**Structure Decision**: a flat root package, as ADR 001 requires. Edge cases of the spec go into the test file of their story. The example declares a variable named `errors`, so `example_test.go` must not import the package of that name.

## Order of work

1. ADR 002 and the glossary amendment.
2. `go.mod`, stubs of the contract, and all acceptance tests, which compile and fail.
3. Identity (story 1), the schema (story 2), then the label indexes (story 3), which are read through a schema.
4. Samples (story 4), then the database (story 5).
5. GoDoc, README, `task check`, and the compliance checklist.

## Complexity Tracking

No violation needs a justification.
