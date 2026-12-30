# Implementation Plan: Carrier Middleware for Isolated Functions

**Branch**: `011-carrier-middleware-for-isolated-functions` | **Date**: 2026-12-30 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/011-carrier-middleware-for-isolated-functions/spec.md`

## Summary

`unwatch/lambda` gains the type `Carrier`, which a response embeds, and the function `WrapCarrier`, which wraps the handler of an isolated function. The middleware empties the recorder before and after each invocation and attaches the drained payload to a successful response. If the response would then be longer than Lambda returns, it goes out without metrics. An end-to-end test for two tenants is the exit demo of Phase 2.

## Technical Context

**Language/Version**: Go, the version of `go.mod`

**Primary Dependencies**: `github.com/aws/aws-lambda-go`, already required, in the example and the tests; `encoding/json` and `io` of the standard library in the middleware. No new module

**Storage**: none on the isolated side; `store/mem` in the tests and in the example of the caller

**Testing**: `task check` (race detector), with `github.com/fogfish/it/v2`; `lambda.NewHandler` for the real encoding; `testing/synctest` for time; `go build` on packages in `testdata` for the compiler check

**Target Platform**: AWS Lambda; the tests run on any platform Go supports

**Project Type**: library, a single module with a flat root package

**Performance Goals**: no hot path is touched. A response with metrics is encoded once more to measure it

**Constraints**: no I/O, goroutine, environment or credentials in the middleware; outcome of the handler unchanged; the root package does not change except for documentation

**Scale/Scope**: one type with one method, one function; the exported surface is [contracts/api.md](contracts/api.md)

## Constitution Check

Checked before research and again after design. Binding ADRs: [ADR 001](../../adrs/001-system-architecture.md), [ADR 006](../../adrs/006-store-port-and-dynamodb.md), [ADR 009](../../adrs/009-lambda-middleware.md) and [ADR 015](../../adrs/015-carrier-payload.md).

| Principle | Result | How the design meets it |
| --- | --- | --- |
| I. Documentation, ADRs | Pass, with work | A new ADR 016 supersedes decision 1 of ADR 009 in part and extends its decision 5 (R9). It is accepted before the code. The amendments are listed under "Order of work" |
| II. Glossary | Pass, with work | [arch.glossary] gains the carrier and the response limit, and its entry of the middleware names `WrapCarrier` |
| III. Flat package | Pass | No new public package. The new files are in `unwatch/lambda`. See "Graduation" |
| IV. Functional style | Pass | Small functions. `Attach` changes only the middleware's own copy of a response that embeds `Carrier` by value |
| V. Simplicity | Pass | Two exported names and one method, all fixed by [write.middleware]. No setting and no counter |
| VI. TDD | Pass | Tests first, failing on their assertions. Nothing new parses bytes, so there is no new fuzz test: `Absorb` has one |
| VII. Dependencies | Pass | No new module. The runtime library stays within `unwatch/lambda` and its examples |
| VIII. Acceptance tests | Pass | One black-box test for each scenario, and an example of the middleware |
| IX. Public API | Pass | The constraint makes a wrong response type a compile error. No functional option. No nil argument panics |
| X. Citizenship | Pass | Nothing is logged or read from the environment |
| XI. Concurrency, bounds | Pass | No goroutine. One invocation at a time for each recorder is documented (R7) |
| XII. Errors, docs | Pass, with work | No new error. GoDoc, `doc.go`, `lambda/doc.go` and README are updated |
| XIII, XIV. Release, security | Pass | Additions only |

**Graduation**: no criterion of [ADR 001](../../adrs/001-system-architecture.md#graduation) is newly met. There is no further process, public package of the library, SDK, module or interface for consumers. `isolated/work` belongs to the example, as `telemetry` does. ADR 016 records this.

## Design decisions

The reasons and alternatives are in [research.md](research.md); the order of the steps is in [data-model.md](data-model.md).

1. **`Carrier` is a plain struct with the field `Metrics` and the method `Attach`** (R1). It has no JSON method of its own, because embedding would promote it to the whole response.
2. **The compiler checks the response type** through the constraint of [write.middleware], and a test runs the compiler (R2).
3. **The response limit is 6,291,456 bytes and is measured** by encoding the response as the runtime does (R3). Above it, all metrics of the invocation are discarded.
4. **A response that is an `io.Reader` gets no metrics**, because the field would stop the runtime from streaming it (R4).
5. **The recorder is emptied at the start, on return and on panic** (R6), and the middleware replaces whatever the handler left in the field.
6. **The example is two programs with a shared package**, and the caller runs without AWS (R8).

### Assumptions made in this step

- The limit of 6,291,456 bytes is not compared with the AWS documentation, because this run has no web access. It is one constant, and a reviewer should confirm it.
- The rule for streams is simpler than the first text of the specification, which spoke only of responses that the runtime streams. FR-014 and the edge case in [spec.md](spec.md) are changed to match.
- `Carrier` can be embedded as a pointer, which the compiler accepts. The GoDoc asks for embedding by value, and a nil pointer gives a response without metrics instead of a panic.
- The caller of the example is a program on the in-memory store and not a deployable function: the client of the Lambda API would be a new dependency.
- The "Not yet" items get no stub, because no function lets a caller ask for them.

## Project Structure

### Documentation (this feature)

```text
specs/011-carrier-middleware-for-isolated-functions/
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
lambda/
├── carrier.go                 # Carrier, Attach, WrapCarrier, the response limit
├── doc.go                     # carrier mode; the "not implemented" list
├── carrier_test.go            # stories 1 to 4
├── carrier_limit_test.go      # story 5 and streams
├── carrier_history_test.go    # scenario 1.1, the exit demo
├── carrier_compile_test.go    # scenario 1.3
├── example_test.go            # ExampleWrapCarrier
├── testdata/
│   ├── embedded/              # builds
│   ├── missing/               # does not build: no Carrier
│   └── pointer/               # does not build: pointer response
└── example/
    ├── telemetry/telemetry.go # package comment only: more programs use it
    ├── isolated/main.go       # the isolated Lambda function
    ├── isolated/work/         # its request, response, recorder, handler; work_test.go
    └── caller/                # main.go, main_test.go

doc.go, README.md              # both sides with the middleware; the "not implemented" lists
sink/carrier/doc.go            # the isolated function uses the middleware
adrs/016-carrier-middleware.md
```

**Structure Decision**: the middleware is one concept and one file of `unwatch/lambda`, beside `wrap.go`, whose handling of a nil handler it shares. All tests are black-box, and every new source file, also in `testdata`, starts with the license header.

## Order of work

1. ADR 016, Accepted. Amend [write.carrier] (both sides with the middleware, no "not implemented"), [write.middleware] (the response limit, streams, one invocation at a time, no "not implemented"), [arch.failure] (metrics that make the response too long), [arch.glossary] and [arch.nfr]. Each new block starts from the latest version that `tars spec show` prints.
2. Stubs of the contract, then the acceptance tests, which compile and fail on their assertions.
3. `Carrier` and `Attach` (story 4), then `WrapCarrier` without the limit (stories 1 to 3).
4. The response limit and the rule for streams (story 5).
5. The end-to-end test for two tenants, with the traffic and the readers of `lambda/history_test.go`.
6. The example (story 6), with a check that the isolated side does not depend on the AWS SDK.
7. GoDoc, `doc.go`, `lambda/doc.go`, README, the checks of [quickstart.md](quickstart.md), `task check`, and the compliance checklist.

## Complexity Tracking

No violation to justify.
