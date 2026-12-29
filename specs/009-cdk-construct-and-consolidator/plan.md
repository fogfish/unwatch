# Implementation Plan: CDK Construct and Consolidator

**Branch**: `009-cdk-construct-and-consolidator` | **Date**: 2026-12-29 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/009-cdk-construct-and-consolidator/spec.md`

**Bugfix**: 2026-12-30 — [BUG-001](bugs/BUG-001.md) Updated from bugfix patch: the grants also pass the name of the table, and `ddb.FromEnvironment` reads it. See "Bugfix BUG-001" under the design decisions

## Summary

Add `unwatch/consolidator`, the handler that folds each chunk that TTL deleted into the next archive, and `unwatch/iac`, a CDK construct that creates the table, deploys the handler and connects them. The root package gains what the two need: a text form of archives and schema, `NewDatabase` and `Rows.Between`. The keys of the table become `prefix` and `suffix`. One automated test, from a wrapped handler over consolidation to the `Reader`, closes Phase 1.

## Technical Context

**Language/Version**: Go 1.27, the minimum of `go.mod`

**Primary Dependencies**: new, for `iac` and `iac/example` only: `github.com/fogfish/scud` v0.14.2, `github.com/aws/aws-cdk-go/awscdk/v2` v2.280.0, `github.com/aws/constructs-go/constructs/v10` v10.8.1, `github.com/aws/jsii-runtime-go` v1.145.0. Present: `aws-lambda-go`, `aws-sdk-go-v2`, `dynamo/v4`, `faults`, `gold`

**Storage**: DynamoDB through the port `unwatch.Store`; the failure bucket is written by Lambda, never by this code

**Testing**: `task check` (race detector), `github.com/fogfish/it/v2`, the CDK `assertions` package, native fuzzing. Tests of `iac` need Node.js

**Target Platform**: the consolidator on AWS Lambda, Linux arm64; `iac` on the machine that synthesises

**Project Type**: library; two public sub-packages and one internal program in the single module

**Performance Goals**: none set; one update for each chunk and target page, and no read

**Constraints**: settings within 4 KB; no log or error with a database name or content; no CDK or scud in a function; no AWS access in tests

**Scale/Scope**: batches of up to 100 chunks; 6 new exports in the root package, 4 identifiers in `consolidator`, 7 in `iac`; 2 in `store/ddb` (BUG-001)

## Constitution Check

*GATE: checked before research and again after design; the deviations are justified under Complexity Tracking. No unresolved clarification is left.*

Binding ADRs: [001](../../adrs/001-system-architecture.md), [003](../../adrs/003-rows-aggregation.md), [004](../../adrs/004-segment-format.md), [005](../../adrs/005-configuration-and-page-keys.md), [006](../../adrs/006-store-port-and-dynamodb.md), [007](../../adrs/007-recorder-and-direct-sink.md), [008](../../adrs/008-reader.md), [009](../../adrs/009-lambda-middleware.md), [010](../../adrs/010-in-memory-store.md) and [012](../../adrs/012-typed-labels-and-domain.md).

| Principle | Result | How the design meets it |
| --- | --- | --- |
| I. Documentation, ADRs | Pass, with work | ADR 013 comes before the code and supersedes parts of ADR 006; the blocks under "Amendments" change in the same branch |
| II. Glossary | Pass, with work | [arch.glossary] gains the terms and every new identifier |
| III. Flat package | Pass, by ADR | Two sub-packages with their own vocabulary, as [arch.packages] lists them; helpers under `internal/` |
| IV. Functional style | Pass | Small functions over values; appends happen at the edge |
| V. Simplicity | Pass | The exports are those that the issue and the answer to Q1 name; numbers of the mapping are not configurable |
| VI. TDD | Pass | Tests first. Fuzz tests for the event, for both text forms and for `NewDatabase`, each with a seed corpus under `testdata/fuzz/`. No hot path is added |
| VII. Dependencies | Deviation, by ADR | CDK and scud, decided by the maintainer; `aws-lambda-go` and the SDK types in `consolidator` |
| VIII. Acceptance tests | Pass | One black-box test for each of the 28 scenarios, and for each of 3.4 to 3.7 (BUG-001) |
| IX. Public API | Deviation, by ADR | `New` validates the whole of `Props`, returns errors and turns panics into them. `GrantWrite` and `GrantRead` report through annotations, because the issue fixes their signatures |
| X. Citizenship | ~~Pass~~ Deviation, by ADR (BUG-001) | ~~Only the program reads the environment~~ Only the program and `ddb.FromEnvironment` read the environment, the latter by the exception that the maintainer approved and ADR 014 records, and the logger is supplied. `New` starts the build that scud does, which is its purpose |
| XI. Concurrency | Pass | No goroutine; a batch is handled in order, within the deadline of the invocation |
| XII. Errors, docs | Pass, with work | Existing error constants only; GoDoc, `doc.go`, README |
| XIII. Modules | Pass, by ADR | One module. The `replace` is in a test fixture, which is never released |
| XIV. Compatibility | Pass, with work | The API only grows. The stored format breaks, which 0.x allows when it is announced: `[minor]` in the title of the pull request, and the README |

**Graduation** ([ADR 001](../../adrs/001-system-architecture.md#graduation)), to be recorded in ADR 013:

- *Three independent processes that share state but should not share code*: consolidation is the third process, after recording and reading. The three share their code on purpose, because equal results depend on one merge ([ADR 003](../../adrs/003-rows-aggregation.md#decision)). The criterion is not met in full.
- *Technology SDK, nested module*: met, and decided by the maintainer for this feature as ADR 006 did for DynamoDB.
- *More than a handful of packages*: the public packages become eight, which can be read as met. A function imports three or four of them, and a CDK app one. No client has to implement an interface.
- *Composition step*: `iac` wires AWS resources, not components of the library.

The library does not graduate, as the maintainer recommends.

## Design decisions

The reasons and alternatives are in [research.md](research.md), and the exact rules in [data-model.md](data-model.md).

1. **`Rows.Between` splits rows by page** (R1), as the maintainer answered. Target pages come from the rows that exist.
2. **Archives and schema are short texts with one spelling each** (R12), through `FormatArchives`, `ParseArchives`, `FormatSchema` and `ParseSchema`.
3. **`internal/item` owns the attribute names, and `internal/attribute` the one set of rules for an item** (R6). `iac`, the store and the consolidator use them.
4. **`consolidator.New(config, schema, store)` follows `NewReader`.** Its own `Config` has the archives and a logger, which avoids the `LateLimit` trap (R7) and a new field in `unwatch.Config`.
5. **The sort key of a record is taken from its keys**, before the old image is judged. So the coarsest archive is always ignored, and a record without an image can still be named.
6. **Every record of a batch is tried in every attempt** (R11), and handling ends 1 s before the deadline.
7. **Errors of a client are logged by their code only** (R14).
8. **`internal/launch` holds the settings and the start of the program**, and `iac` imports it (R8).
9. **`iac.New` checks everything it can first, then creates resources, and recovers a panic** (R5). Everything includes `Props.TableName`, unless it is a token, against the naming rule of DynamoDB, and `Props.RemovalPolicy` against the policies that a table and a bucket can have; `SNAPSHOT` is not one. Both give `unwatch.ErrInvalidConfig` with the name of the field (spec.md, FR-018, as Principle IX asks).
10. **The function name comes from the path of the construct** (R4).
11. **The mapping**: batches of 100, 10 retries, a record age of 12 h, splitting on (R11).
12. **The alarm is a sum of two metrics of the mapping** (R9).

### Bugfix BUG-001: the grants pass the name of the table

The facts about CDK v2.280.0 come from the prototype that issue B0012 describes.

13. **`store/ddb` owns the name of the variable**, as the constant `TableVariable`, and `iac` imports it. `iac` reaches `store/ddb` through `internal/launch` already, so no dependency is added. `store/ddb` imports neither `iac` nor `internal/launch`.
14. **`ddb.FromEnvironment` judges the variable first, then calls `New`.** A missing and an empty variable are the same error. `New` does not change.
15. **A grant recognises its grantee by type assertion**: first an unexported interface with only `AddEnvironment(*string, *string, *awslambda.EnvironmentOptions) awslambda.Function`, which `awslambda.Function` has and a version, an alias, an imported function and a role have not; then `awslambda.IFunction`, for the warning; anything else gets the permission alone.
16. **A mark on the node of the function names its deployment**: `Node().AddMetadata` with the key `unwatch:table` and the `Addr()` of the node of the construct, read back with `Node().Metadata()`. CDK replaces a variable silently, so it does not find two deployments itself. The mark is judged before anything is changed, so a refused grant leaves neither permission nor variable. It is set once, and needs no mutable package-level state (Principle X).
17. **The mark is on functions that take the variable only.** An alias or an imported function is never configured by a grant, so grants of two constructs on it give two permissions and two warnings.
18. **The name of the table is the token of `Table().TableName()`**, which becomes a `Ref` in the template. A panic of CDK in any of these steps becomes an error annotation, as before (decision 9).

### Assumptions made in this step

- ADR 013 is written as Accepted, because it records decisions that the maintainer made in the issue and in the answer to Q1.
- [arch.nfr] is amended too, although the issue does not list it: Principle I requires the guarantees of new packages there, and earlier features did the same.
- The stream of the table is on also with a single archive. It costs nothing without a reader, and the table keeps one shape.
- `lambda/example` moves its schema and configuration into `lambda/example/telemetry`, and takes the table name ~~from the variable `TABLE`~~ with `ddb.FromEnvironment` (BUG-001).
- The recorded event is written after the documentation (R16), since no AWS account is available.
- Node.js is pinned as `24.x`, in the way that the workflows pin Go.
- The source of scud and CDK could not be read again in this session, so R3, R4, R10 and R15 list what the implementation verifies first.

### Assumptions made in the analyze step

- The validation of `TableName` and `RemovalPolicy` (decision 9) goes into contracts/api.md and data-model.md with the check of the documents against the amendments, before any code.
- Since a table name above 255 characters is now refused by its name, the 4 KB limit is tested with a schema of many streams, read by `ParseSchema`.
- The test of scenario 6.1 names its database with `NewDatabase`, so it fails against the stubs as Principle VIII asks. The behaviour that it proves does not change.

## Amendments

Written with `tars spec amend … --issue F0009`, after ADR 013 and before the code. Each starts from the newest version of its block, so that it keeps what earlier features added.

| Block | Change |
| --- | --- |
| [storage.page] | key names `prefix` and `suffix` |
| [storage.dynamodb] | the default key names of `dynamo/v4`, no option |
| [example.item] | key names; 81 bytes; about 22 segments in 1 KB |
| [arch.packages] | `iac` in the root module; the program `internal/cmd/consolidator` |
| [config.source] | who gets settings from the environment and who shares Go values; the text forms |
| [storage.consolidation] | target chunk, several target pages, records that cannot be consolidated, optional alarm and mandatory destination |
| [arch.failure] | bounded retries, bucket, optional alarm |
| [arch.glossary] | consolidator, infrastructure, failure bucket, settings, and `NewDatabase`, `FormatArchives`, `ParseArchives`, `FormatSchema`, `ParseSchema`, `Rows.Between`, `consolidator.*`, `iac.*` |
| [arch.nfr] | records of a stream as untrusted input; bounds and concurrency of the consolidator |

For BUG-001, written with `--issue B0012` in the patch step, into [the amendments of B0012](../012-grants-of-iac-do-not-give-the-table-name-to-the/amend.md):

| Block | Change |
| --- | --- |
| [config.source] | the grants give the functions of a client the name of the table, and only that; `ddb.FromEnvironment` reads it |
| [arch.glossary] | table variable, grant; `ddb.TableVariable`, `ddb.FromEnvironment` |

## Project Structure

### Documentation (this feature)

```text
specs/009-cdk-construct-and-consolidator/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── questions.md             # the question of this step and its answer
├── contracts/api.md         # exported Go API
├── contracts/infrastructure.md  # the synthesised template
├── checklists/
├── amend.md                 # amendments of the specification, created during the work
└── tasks.md                 # created by /speckit-tasks
```

### Source Code (repository root)

```text
database.go                  # NewDatabase
rows.go                      # Rows.Between
serial.go                    # the four functions of the text forms
errors.go, config.go, store.go, segment.go, doc.go   # reasons and GoDoc
serial_test.go, between_test.go, database_test.go, fuzz_test.go, key_test.go, example_test.go
consolidation_test.go        # runs against the real Consolidator
testdata/fuzz/               # corpus of the text forms and of NewDatabase

internal/item/               # attribute names; size with the new names
internal/attribute/          # moved from store/ddb/item.go: the item as attributes, its rules
internal/launch/             # settings to and from the environment; start of the program
internal/cmd/consolidator/main.go
internal/storetest/          # conform.go: sizes; stream.go: a deleted chunk as a stream record, a store that hides deleted chunks

store/ddb/                   # default key names; uses internal/attribute
sink/direct/chunk_test.go    # sizes with the new names

consolidator/
├── doc.go
├── consolidator.go          # Config, New, Handle
├── record.go                # which records count; the old image as a chunk
├── fold.go                  # chunk to target pages
├── failure.go               # the reason that is logged
├── consolidate_test.go      # story 1
├── failure_test.go          # story 4
├── history_test.go          # story 6, the exit demo of Phase 1
├── fuzz_test.go, example_test.go, fixture_test.go
└── testdata/                # ttl-00apgx00.json, fuzz corpus

iac/
├── doc.go
├── iac.go                   # Props, New, Infrastructure, accessors
├── table.go                 # the table
├── stream.go                # function, mapping, filter, failure bucket
├── alarm.go
├── grant.go
├── settings.go              # the environment and its size
├── iac_test.go, table_test.go, grant_test.go, alarm_test.go, refused_test.go
├── client_test.go, dependency_test.go, example_test.go, settings_test.go, fixture_test.go
├── testdata/client/         # a separate module: go.mod, go.sum, telemetry/, main.go
└── example/                 # main.go, main_test.go, cdk.json

lambda/example/main.go, lambda/example/telemetry/telemetry.go, lambda/doc.go
.github/workflows/           # Node.js in build and check-test; tidy of the fixture in check-code
README.md, go.mod, go.sum, .gitignore   # cdk.out is ignored
adrs/013-cdk-construct-and-consolidator.md, adrs/006-store-port-and-dynamodb.md   # 006: what 013 supersedes
```

Files of BUG-001:

```text
adrs/014-table-name-of-the-functions.md   # new: the exception to Principle X, the grants
store/ddb/environment.go                  # new: TableVariable, FromEnvironment
store/ddb/environment_test.go             # new; the example goes into example_test.go
store/ddb/doc.go
iac/grant.go, iac/grant_test.go, iac/doc.go
iac/example/main.go, iac/example/main_test.go, lambda/example/main.go
README.md
```

**Structure Decision**: two public sub-packages in the places that [arch.packages] gives them, `iac` now in the root module. A directory `testdata` with its own `go.mod` is outside the module of the library. Acceptance tests are in external test packages. Every new source file starts with the license header.

## Order of work

1. `go get` of the four modules, and the checks marked "To verify" in [research.md](research.md).
2. ADR 013, then the amendments.
3. The key names and the sizes, with the conformance suite: `internal/item`, `internal/attribute`, `store/ddb` (story 3).
4. The root package: `NewDatabase`, `Rows.Between` and the text forms, with their fuzz tests.
5. The consolidator: folding (story 1), then failures (story 4), then the tests of the Reader against it.
6. The end-to-end test (story 6).
7. `internal/launch` and the program.
8. The construct: table and grants, then function, mapping and bucket, then errors and alarm (stories 2 to 4).
9. The client module, the dependency test and the example app (story 5).
10. Workflows, README, GoDoc, the lists of what is not implemented, `task check` and the compliance checklist.
11. BUG-001: the failing tests of the grants and of the example, ADR 014, the stub and the tests of `ddb.FromEnvironment`, then the code, the example app, and the documentation.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| Principle VII: CDK, constructs, jsii and scud as direct dependencies | The maintainer decided it in the issue. ADR 013 records it with the dependency table. Only `iac` and `iac/example` import them, and a test checks that | A separate module needs a `replace` or a release in two steps, and its construct could build another version of the consolidator |
| Principle VII: `aws-lambda-go` and the types of the AWS SDK in `consolidator` and `internal/launch` | The handler receives the events of Lambda, and the rules for an item are written on the types of the SDK. ADR 013 extends the exceptions of ADR 006 and ADR 009 | A second set of rules for the types of the events could differ from the store |
| Principle IX: `GrantWrite` and `GrantRead` have no error result | The issue fixes their signatures, which are those of CDK itself. A failure becomes an annotation that stops the deployment | A panic would cross the public API, and silence would deploy a function without access |
| Principle XIII: a `replace` in `iac/testdata/client/go.mod` | The fixture must use the library of the working tree. It is not released | A published version cannot test the change that is being made |
| Principle X: `ddb.FromEnvironment` reads one environment variable (BUG-001) | The maintainer approved it on 2026-12-30, for this function only, and ADR 014 records it. The application asks for the read by calling the function, as it does with `Start` ([ADR 009](../../adrs/009-lambda-middleware.md#decision), item 6) | Without it every client reads the variable itself, and the name of the variable is again an agreement that the compiler does not check |
| Principle IX: a grant that cannot pass the name, or that would replace the table of another construct, reports by annotation (BUG-001) | The signatures of the grants stay, as in [ADR 013](../../adrs/013-cdk-construct-and-consolidator.md#decision), item 6 | A separate `GrantWriteTo` leaves `GrantWrite` on a function compiling, and so the bug |
