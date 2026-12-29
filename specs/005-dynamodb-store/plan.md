# Implementation Plan: DynamoDB Store

**Branch**: `005-dynamodb-store` | **Date**: 2026-12-29 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/005-dynamodb-store/spec.md`

## Summary

Add the `Store` port and its types to the root package. `Slot.Key` makes a `PageKey` that carries the expiry of its page. The package `store/ddb` implements the port on `dynamo/v4`: `Append` is one `Update`, and `Range` is a `MatchKey` with a cursor before the first page that stops at the first key after the last page. An in-memory store and one conformance suite live in `internal/storetest`.

## Technical Context

**Language/Version**: Go, minimum 1.26

**Primary Dependencies**: `github.com/fogfish/faults` v0.3.2; new and direct: `github.com/fogfish/dynamo/v4` v4.0.0 and `github.com/aws/aws-sdk-go-v2/service/dynamodb`, at v1.37.1 or the version that `go mod tidy` selects. Both are used by `store/ddb` only

**Storage**: DynamoDB, one item for each chunk ([storage.page]). The table exists already

**Testing**: `task check` (race detector), with `github.com/fogfish/it/v2`; `testing/quick` with a fixed seed for the property tests; native fuzzing; a stubbed DynamoDB client in the test files of `store/ddb`

**Target Platform**: any platform Go supports; no cgo

**Project Type**: library, a single module with a flat root package

**Performance Goals**: one request and about one write unit for each append ([storage.chunk]); no hot path

**Constraints**: no read before a write, no condition; no panic on any input or stored item; no test with AWS access; the root package does not import the SDK

**Scale/Scope**: chunks of about 1 KB; ranges of up to some hundreds of chunks; the exported surface is [contracts/api.md](contracts/api.md)

## Constitution Check

Checked before research and again after design. Binding ADRs: [ADR 001](../../adrs/001-system-architecture.md), [ADR 002](../../adrs/002-stream-identity-and-declarations.md), [ADR 004](../../adrs/004-segment-format.md) and [ADR 005](../../adrs/005-configuration-and-page-keys.md).

| Principle | Result | How the design meets it |
| --- | --- | --- |
| I. Documentation, ADRs | Pass, with work | [storage.port] is amended. ADR 006 is written and accepted before the dependency is added |
| II. Glossary | Pass, with work | [arch.glossary] is amended with the terms of this feature |
| III. Flat package | Exception | Two graduation criteria of ADR 001 are met; the maintainer decided not to graduate. See Complexity Tracking |
| IV. Functional style | Pass | Values with value receivers. Only the in-memory store changes in place, behind a lock |
| V. Simplicity | Pass | No layer between `store/ddb` and `dynamo/v4`. Each export is needed by a store or a scenario |
| VI. TDD | Pass | Tests first, failing on their assertions. `NewChunk` and the decoding of an item have fuzz tests |
| VII. Dependencies | Exception | `dynamo/v4` and the AWS SDK, confined to `store/ddb`. See Complexity Tracking |
| VIII. Acceptance tests | Pass | One black-box test for each of the 16 scenarios, and an example for each story |
| IX. Public API | Pass | `ddb.New` takes the client, the table and a `Config` by value, and validates them. No functional options in our API |
| X. Citizenship | Pass, see below | A nil client is refused before `dynamo/v4` sees it, because it would otherwise load the AWS configuration of the environment |
| XI. Resource bounds | Pass | No goroutine. A result page holds at most 100 chunks |
| XII. Errors, docs | Pass, with work | Errors through `faults`; GoDoc, `doc.go` and README are updated. Every new package, the two internal ones included, has a package comment with a usage snippet |
| XIII, XIV. Release, security | Pass | One module, additions to the API only. A stored item is untrusted and is validated |

## Design decisions

The reasons and alternatives are in [research.md](research.md). Fields, checks and their order are in [data-model.md](data-model.md).

1. **`Slot.Key(db, chunk)` makes the `PageKey`** (R1), with the sort key and the expiry of one slot.
2. **`SegmentID` and `PageKey` are structs that only a constructor fills** (R2). Their zero value is refused by `Append`.
3. **A store is created with a `Config`** (R3), calls `Resolve` as ADR 005 asks, and finds the archive of a range in it.
4. **The item type of `store/ddb` holds raw attributes** (R4). It marshals to them and unmarshals without judging them, so our code decodes each item in order.
5. **The cursor is the page prefix of the first page** (R5): archive and page number without a chunk, such as `00apgx`.
6. **Result pages of at most 100 chunks, and a stop at the first key after the last page** (R6).
7. **One function calculates the size** (R7), from the item that the update returned in `store/ddb`, and from the stored chunk in memory. The expiry counts 6 bytes.
8. **`internal/item` holds what both stores share** (R8): argument checks, the span of a range, the size.
9. **`internal/storetest` holds the in-memory store and the conformance suite** (R8).
10. **Two new errors, `ErrInvalidKey` and `ErrMalformedChunk`** (R9); four existing ones are reused.
11. **The client hides a failed condition from `dynamo/v4`** (T056, `client.go`). `Update` of v4.0.0 panics on `ConditionalCheckFailedException` when the update has no condition, as ours. `New` wraps the client of the caller, and `Append` returns the cause of that client unchanged. A `recover` would lose the cause, and a call of the SDK around the library would break "no layer" of ADR 006.

### Assumptions made in this step

- The names not fixed by [storage.port] are chosen here: `Slot.Key`, `NewSegmentID`, `NewChunk`, the accessors, `Database.String` and the two errors.
- `Database.String` and `NewChunk` are exported because a store outside the root package cannot be written without them.
- `Append` may return `ErrMalformedChunk` although the segment was written, when the item holds something foreign. GoDoc says so. Repeating the call is harmless.
- Our error texts name the sort key and not the database, whose name may identify a customer.
- Validation comes before the empty range: a wrong archive or time is an error also when `from` is after `to`.
- Reads are eventually consistent, as [read.path] expects; `dynamo/v4` offers nothing else.
- ADR 006 gets the status Accepted, on the strength of the answer in [questions.md](questions.md).
- The "Not yet" items get no new function that returns `ErrNotImplemented`, because the contract has no entry point for any of them. [tasks.md](tasks.md) keeps them absent, names them in the documentation and checks it.
- **Not verified against AWS**: the documentation does not say whether a start key may name an item that does not exist. [storage.dynamodb] relies on it. The stub refuses a start key outside the key condition, so that the cursor stays inside it. A check on a real table is left to the first deployment.

## Project Structure

### Documentation (this feature)

```text
specs/005-dynamodb-store/
├── spec.md
├── questions.md         # the decision of the maintainer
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
store.go                 # Store
key.go                   # Slot.Key, PageKey, SegmentID
chunk.go                 # Chunk, NewChunk
database.go              # Database.String is added
errors.go                # two errors and their reasons; GoDoc of the reused ones
doc.go, README.md        # the store is described; the "not implemented" lists are brought up to date

store/ddb/
├── doc.go
├── ddb.go               # Store, New, Append, Range
├── client.go            # the client that hides a failed condition from dynamo/v4
└── item.go              # the item type, its marshaller, its decoding

internal/item/
├── doc.go               # package comment
└── item.go              # checks, span and size, shared by both stores
internal/storetest/
├── doc.go               # package comment
├── memory.go            # the in-memory store
└── conform.go           # the conformance suite

key_test.go, chunk_test.go, example_test.go, fuzz_test.go   # package unwatch_test
store/ddb/stub_test.go                                      # the stubbed client: a small table with result pages
store/ddb/append_test.go, range_test.go, conform_test.go, fuzz_test.go, example_test.go
internal/item/item_test.go
internal/storetest/memory_test.go                           # story 3

adrs/006-store-port-and-dynamodb.md
```

**Structure Decision**: the root package holds the port and its types. `store/ddb` is the package of [arch.packages]. The rest is internal and can be published later. All tests are black-box, and every new source file starts with the license header.

## Order of work

1. ADR 006, Accepted; then the amendments of [arch.glossary] and [arch.nfr].
2. `go get` of the two modules, and `go mod tidy` once `store/ddb` imports them.
3. Stubs of the contract, the stubbed client, then the acceptance, conformance and property tests, which compile and fail on their assertions.
4. The root types: `PageKey`, `SegmentID`, `Chunk`.
5. `internal/item`, then the in-memory store against the conformance suite.
6. `Append` of `store/ddb` (story 1), then `Range` (story 2), then the conformance suite against it (story 3).
7. Fuzz tests with their seed corpus, each fuzzed with `task fuzz`.
8. Examples, GoDoc, `doc.go`, README, the import check of [quickstart.md](quickstart.md), `task check`, and the compliance checklist.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
| --- | --- | --- |
| Principle VII and item 6 of ADR 001: a technology SDK in the module | [storage.dynamodb] and decision 8 of [arch.decisions] fix `dynamo/v4`. The maintainer calls the dependency essential | An own client of the DynamoDB protocol would repeat signing, retries and encoding of the SDK |
| Principle III: two storage technologies and an SDK without graduation | The maintainer rejects a structure of many packages. The second store serves tests only | A nested module needs two releases for one change of the port. The capability layout would restructure four delivered features |
