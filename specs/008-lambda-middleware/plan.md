# Implementation Plan: Lambda Middleware

**Branch**: `008-lambda-middleware` | **Date**: 2026-12-29 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/008-lambda-middleware/spec.md`

## Summary

Add the package `unwatch/lambda` with `Wrap`, `WrapFor`, `OnShutdown` and `Start`. `Wrap` calls the existing `FlushIfDue` and `FlushIfEveryCall` of the `Recorder` around the handler, with a context that ends 100 ms before the invocation does. The root package does not change. An end-to-end test, from the wrapped handler to the `Reader`, is the exit demo of Phase 1.

## Technical Context

**Language/Version**: Go, minimum 1.26

**Primary Dependencies**: new: `github.com/aws/aws-lambda-go` v1.55.1; `github.com/aws/aws-sdk-go-v2/config` v1.28.5 becomes direct, for the example only. Present: `github.com/fogfish/faults`, and `github.com/fogfish/gold` in tests and the example

**Storage**: none of its own; the tests use `internal/storetest`, the example `store/ddb`

**Testing**: `task check` (race detector), with `github.com/fogfish/it/v2` and `testing/synctest`; `Start` in a child process against a local stand-in of the runtime

**Target Platform**: AWS Lambda on Linux; the package builds wherever its dependency does; no cgo

**Project Type**: library, a public sub-package of the single module

**Performance Goals**: none; the middleware adds one derived context and, when a flush is due, one goroutine per invocation

**Constraints**: the outcome of the handler is unchanged; no flush in the last 100 ms of an invocation; no panic of its own; no goroutine left behind

**Scale/Scope**: four exported functions, [contracts/api.md](contracts/api.md)

## Constitution Check

*GATE: checked before research and again after design; the deviations are justified under Complexity Tracking.*

Binding ADRs: [ADR 001](../../adrs/001-system-architecture.md), [ADR 005](../../adrs/005-configuration-and-page-keys.md), [ADR 006](../../adrs/006-store-port-and-dynamodb.md), [ADR 007](../../adrs/007-recorder-and-direct-sink.md) and [ADR 008](../../adrs/008-reader.md).

| Principle | Result | How the design meets it |
| --- | --- | --- |
| I. Documentation, ADRs | Pass, with work | ADR 009 comes before the code; the blocks under "Amendments" change in the same branch |
| II. Glossary | Pass, with work | [arch.glossary] gains the terms of this feature |
| III. Flat package | Pass | A sub-package with its own vocabulary, which only Lambda functions need, as [arch.packages] lists it |
| IV. Functional style | Pass | Functions that return functions; no state, no inline comments, at most 25 lines each |
| V. Simplicity | Pass | Four exports, all named by the issue; the reserve is not configurable |
| VI. TDD | Pass | Tests first, failing on their assertions. Nothing is decoded, so no fuzz test. No hot path is added, so no benchmark |
| VII. Dependencies | Deviation, by ADR | `aws-lambda-go` is a library of a cloud provider. See Complexity Tracking |
| VIII. Acceptance tests | Pass | One black-box test for each of the 23 scenarios, and an example for each exported function |
| IX. Public API | Deviation, by ADR | `Start` blocks and takes no context. Otherwise: context first; no options; the generics are the types of the handler. `Wrap` has no error result, so a nil handler is reported at the call |
| X. Citizenship | Deviation, by ADR | `Start` enables the signal handling of `aws-lambda-go`. The rest of the package has no such effect |
| XI. Concurrency | Pass | The only goroutine is that of `FlushIfDue`, joined before the return and checked by `synctest` |
| XII. Errors, docs | Pass, with work | One unexported reason on `unwatch.ErrInvalidConfig`; GoDoc, `doc.go` of both packages and README |
| XIII, XIV. Release, security | Pass | Additions only, MINOR; the `go` directive stays |

**Graduation** ([ADR 001](../../adrs/001-system-architecture.md#graduation)): the middleware is part of the write path and no further process. It is the fourth public package. The criterion "technology SDK" was met and decided in ADR 006. ADR 009 states this.

## Design decisions

The reasons and alternatives are in [research.md](research.md), and the order of events in [data-model.md](data-model.md).

1. **One derived context for all flushes of an invocation** (R1). The handler keeps the original.
2. **The reserve is an unexported constant of 100 ms** (R2).
3. **One deferred function waits and then flushes**, without `recover` (R3).
4. **Nil arguments never panic** (R4). The error of a nil handler matches `unwatch.ErrInvalidConfig`.
5. **`WrapFor` is `Wrap` around a binding handler** (R5).
6. **`Start` is `lambda.StartWithOptions` with `Wrap` and `OnShutdown`** (R6), and is tested in a child process (R7).
7. **The example function is a program in `lambda/example`** (R10).

### Assumptions made in this step

- ADR 009 is written as Accepted. The maintainer named `aws-lambda-go` in the issue, and [arch.packages] places the package in the root module, so the ADR records a decision that exists. `aws-sdk-go-v2/config` is within the exception of ADR 006.
- The shutdown flush is not shortened to the 500 ms that Lambda gives. A kill at that moment has the same effect as giving up, and `FlushTimeout` bounds it elsewhere.
- The runtime library may end the process after a panic of the handler. With `W` above 0, samples younger than `W` are then lost, which [arch.failure] already accepts for a crash. The implementation confirms the behaviour before GoDoc states it.
- The parts of the runtime library that R7 lists were not read in this step, and are verified before the test of `Start` is written.
- (Tasks step) The items under "Not yet" get no stub that returns a "not implemented" error, although the request for tasks asks for one. [contracts/api.md](contracts/api.md) has nothing through which a caller could ask for them, and a stub would add exports that the issue excludes. tasks.md, "Not yet → task", documents and checks their absence.
- (Tasks step) Where the source of the runtime library cannot be read, the test of `Start` verifies the runtime paths by behaviour: its stand-in fails on every request that it does not know.
- (Analyze step) Principle IX asks for a context as the first parameter of an exported function that blocks, and, where that cannot be met, for escalation to the maintainers and a record in an ADR. `Start` keeps the signature that [write.middleware] fixes, `Start(rec, handler)`: a context parameter would change the public API that the issue and that block give. ADR 009 records the exception, and the final message of this step tells the maintainer.

## Amendments

Written with `tars spec amend … --issue F0008`, after ADR 009 and before the code:

| Block | Change |
| --- | --- |
| [write.middleware] | The reserve: 100 ms, what it is for, and that nothing is sent when less is left; the code of `Wrap` with the derived context |
| [arch.glossary] | middleware, wrapped handler, reserve, rule of databases, shutdown flush |
| [arch.nfr] | Under "Time", the end of a flush during an invocation; under "Concurrency guarantees", the functions of `unwatch/lambda` |

Each amendment starts from the newest version of its block, so that it keeps what earlier features added.

## Project Structure

### Documentation (this feature)

```text
specs/008-lambda-middleware/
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
lambda/
├── doc.go               # package comment: use, the reserve, what is not implemented
├── wrap.go              # Wrap, WrapFor, the flush context, the nil handler
├── start.go             # Start, OnShutdown
├── fixture_test.go      # streams, recorder, observing sender, shared by the tests
├── wrap_test.go         # story 1
├── outcome_test.go      # story 2
├── deadline_test.go     # story 3
├── binding_test.go      # story 4
├── history_test.go      # story 5, the exit demo of Phase 1
├── shutdown_test.go     # story 6, scenarios 2 and 3
├── start_test.go        # story 6, scenario 1; TestMain; unix only
├── example_test.go      # an example for each exported function
└── example/main.go      # a complete function in direct mode

doc.go, README.md        # the middleware is described and leaves the "not implemented" lists
errors.go                # GoDoc only: ErrInvalidConfig names the nil handler of the middleware
go.mod, go.sum
adrs/009-lambda-middleware.md
```

**Structure Decision**: a sub-package in the place that [arch.packages] gives it. Tests are in `package lambda_test`. `lambda/example` is a program and cannot be imported. Every new source file starts with the license header.

## Order of work

1. `go get` of the runtime library, and the checks that R6 and R7 ask for.
2. ADR 009, then the amendments.
3. Stubs of the contract, the fixture and the acceptance tests, which compile and fail on their assertions.
4. `Wrap`: flush and join (story 1), outcome (story 2), reserve (story 3).
5. `WrapFor` (story 4).
6. The end-to-end test (story 5).
7. `OnShutdown` and `Start` (story 6).
8. The example function, examples, GoDoc, `doc.go`, README, `task check` and the compliance checklist.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| Principle VII: a dependency on a library of a cloud provider | `Start` and the shutdown option exist only there, and the issue names it. ADR 009 extends the exception of ADR 006 to it, for `unwatch/lambda` and the example | An own runtime client copies what AWS maintains; a separate module contradicts [arch.packages] |
| Principle IX: `Start` blocks and takes no context | It is the whole `main` of a function, and [write.middleware] fixes `Start(rec, handler)`. The runtime library gives each invocation its own context. ADR 009 records the exception | A context parameter changes the signature that the specification fixes, and it could not stop the runtime library through the calls that R6 names |
| Principle X: `Start` leads to signal handling, and to reads of the environment | The shutdown flush needs SIGTERM. The application asks for it by calling `Start` as its `main`; `Wrap` and `OnShutdown` alone touch nothing | Without it the last samples of a retired environment are always lost ([write.recorder]) |
