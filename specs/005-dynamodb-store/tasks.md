---

description: "Task list for the DynamoDB store (F0005)"
---

# Tasks: DynamoDB Store

**Input**: Design documents from `specs/005-dynamodb-store/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/api.md, quickstart.md, amend.md, questions.md

**Normative source**: read with one call, `tars spec show storage.port storage.dynamodb storage.page storage.chunk storage.archives example.item arch.packages`. Where a document of this feature and a block differ, the block wins.

**Tests**: required (constitution, Principles VI and VIII). Every test is written before the code it tests, compiles, and fails on an assertion.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an open task)
- **[Story]**: the user story of spec.md (US1–US3). As in the constitution, the tests of all stories are written in Phase 2d and carry no label; their GoDoc names the scenario
- Paths are relative to the repository root

## Rules for every task

- Build, test and fuzz only through `task` (`task check`, `task test`, `task cover`, `task fuzz`, `task fuzz:list`). Tick a task only after its check has passed. Add modules with `go get` and `go mod tidy` only.
- Every new `.go` file starts with the MIT license header that `errors.go` has.
- No inline or block comments; only GoDoc comments. Functions have at most 25 lines. No `TODO`, no `t.Skip`. Methods have value receivers; pointer receivers only for `*ddb.Store` (the contract), for the in-memory store, for the stub and for `UnmarshalDynamoDBAttributeValue`.
- Nothing public is exported beyond `specs/005-dynamodb-store/contracts/api.md`.
- Tests use `github.com/fogfish/it/v2` only, are in an external test package (`unwatch_test`, `ddb_test`, `item_test`, `storetest_test`), call `t.Parallel()`, and carry the GoDoc line `// Scenario X.Y from specs/005-dynamodb-store/spec.md` when they prove a scenario.
- Package `unwatch_test` already has `seed`, `quickly()` and `clock(h, m, s)` in `rows_test.go`, `day`, `exampleTime` (2026-12-28 09:05:20 UTC) and `defaultArchives()` in `slot_test.go`, and a fixture variable named `errors`, so import the standard package as `stderrors "errors"`.
- A test never indexes a slice without checking its length first, and calls `err.Error()` only after a `Must` showed that the error matches.
- No test creates a real DynamoDB client or loads an AWS configuration.
- "The example item" is database `unwatch.DB(gold.ToIRI[Tenant]("acme"))` (`tenant:acme`; a package that has no `Tenant` type declares `type Tenant struct{}`), archive 0, chunk 0, sort key `00apgx00`, expiry 1798624800.
- The specification changes only through `tars spec amend`; write the files of the amendments under `/Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/F0005/`.
- Commit messages start with `F0005:`.

## Done when → test task

| Done when of the issue | Test task, written first | Implemented by |
| --- | --- | --- |
| `Append` sends one `UpdateItem` without a condition that sets the segment and `t`, and returns the size computed from the returned item | T019 (scenario 1.1 and the returned item) | T032–T034 |
| The same segment id twice leaves one segment | T015 (scenario 1.4), T019 (the stored item of the stub) | T034, T039 |
| `Range` returns every chunk of the pages in range in key order, across several result pages, nothing after `to`; no chunks is no error | T016 (scenarios 2.2, 2.4), T020 (scenarios 2.1, 2.3) | T036 |
| One conformance suite runs against both stores | T017 (in memory), T021 (DynamoDB) | T036, T038, T039 |
| No test needs AWS access | T018 (the stubbed client), T022 (`New` refuses a nil client) | T033 |
| `task check` passes | T026 (red first) | T031, T035, T037, T040, T049 |

## Not yet → task

| Not yet of the issue | Task | What a caller sees |
| --- | --- | --- |
| Creation of the table and its TTL | T041 | nothing can be asked for it; named as not implemented |
| The consolidator | T042 | nothing can be asked for it; named as not implemented |
| A store without TTL events | T043 | nothing can be asked for it; named as not implemented |

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: a green starting point

- [X] T001 Run `task check` before any change; it passes. Read `.specify/memory/constitution.md`, `adrs/001-system-architecture.md`, `adrs/002-stream-identity-and-declarations.md`, `adrs/004-segment-format.md` and `adrs/005-configuration-and-page-keys.md`, which plan.md names as binding

---

## Phase 2: Design Preconditions

**⚠️ CRITICAL**: no implementation starts before this phase is complete

### Phase 2a: Domain Vocabulary & Glossary (Principle II)

- [X] T002 Amend [arch.glossary]. Print it with `tars spec show arch.glossary`; base the new block on the last version printed (the one of F0004, which holds all earlier terms), keep every row, and write it, bookmark `<a id="arch.glossary"></a>` first, to `arch.glossary.md` in the state directory. Add rows, each with its definition and Go identifier: store (`Store`); DynamoDB store (`ddb.Store`, `ddb.New`); append (`Store.Append`); range (`Store.Range`); size, the bytes of the names and values of a stored chunk (result of `Store.Append`); page key (`PageKey`, `Slot.Key`, `PageKey.Database`); segment id (`SegmentID`, `NewSegmentID`, `SegmentID.String`); invalid key (`ErrInvalidKey`); malformed chunk, a stored item that the store does not write (`ErrMalformedChunk`). Extend the rows: `chunk` with `Chunk`, `NewChunk`, `Chunk.Number`, `Chunk.Segments`, `Slot.Key`; `sort key` with `PageKey.SortKey`, `Chunk.SortKey`; `expiry` with `PageKey.Expiry`, `Chunk.Expiry`; `page number` with `Chunk.Page`; `archive` with `Chunk.Archive`; `database` with `Database.String`. Run `tars spec amend arch.glossary --issue F0005 --why "Principle II: the glossary names the terms and identifiers of the store" --file …/arch.glossary.md`, then `tars spec lint`

### Phase 2b: Public API Contract Design (Principle IX)

- [X] T003 Amend [arch.nfr]: print it with `tars spec show arch.nfr`, base the new block on the last version printed (the one of F0004), keep every bullet, and write it, bookmark `<a id="arch.nfr"></a>` first, to `arch.nfr.md` in the state directory. Add: a stored item is untrusted, is validated as a whole and causes no panic; a store is safe for concurrent use and starts no goroutine; `PageKey` and `SegmentID` are immutable; a `Chunk` joins `Rows` and `Config` as the exceptions to immutability, and is safe to share while nobody changes its bytes; the DynamoDB store reads at most 100 chunks in one result page. Run `tars spec amend arch.nfr --issue F0005 --why "the store adds guarantees for untrusted items, concurrency and resource bounds" --file …/arch.nfr.md`, then `tars spec lint`
- [X] T004 Check `specs/005-dynamodb-store/contracts/api.md` and `data-model.md` against the blocks, read with `tars spec show storage.port storage.page example.item arch.glossary arch.nfr` ([storage.port] is already amended in `amend.md`). The contract is the agreed API; correct it before any code if it disagrees

### Phase 2c: External Interface Design (Principle VII)

- [X] T005 Write `adrs/006-store-port-and-dynamodb.md` with Status Accepted, Date, Context, Decision and Consequences, before any module is added (FR-019). Context quotes the answer in `specs/005-dynamodb-store/questions.md`. Decision: (a) the dependencies on DynamoDB and the AWS SDK are essential; the library does not graduate, stays one module, and `store/ddb` is a package of it; (b) this is the exception to Principles III and VII and to item 6 and the graduation criteria "technology SDK" and "two or more interchangeable technologies" of ADR 001; it covers the DynamoDB client and the AWS SDK in the packages that [arch.packages] places in the root module and that need them, not `unwatch/otel` or `unwatch/iac`; the root package never imports them; (c) `store/ddb` calls the interface of `dynamo/v4` directly, with no layer between; (d) the `Store` port of [storage.port], with the expiry in the page key; (e) the stored format: attributes `db`, `page`, `t` and one for each segment id, permanent within a major version; (f) the size rule of research.md R7. For each of the two modules state, from research.md R10: why the standard library is insufficient, version, license (`dynamo/v4` MIT; the AWS SDK for Go v2 Apache-2.0, confirmed in T006), maintenance and transitive footprint
- [X] T006 After T005: run `go get github.com/fogfish/dynamo/v4@v4.0.0` and `go get github.com/aws/aws-sdk-go-v2/service/dynamodb@v1.37.1`. Confirm the license that ADR 006 states and put the versions and the number of modules that `go.mod` really gained into it. `go mod tidy` runs only in T010, after `store/ddb` imports the modules

### Phase 2d: Acceptance Test Design (Principle VIII)

Stubs first (T007–T010), then the tests. One test for each of the 16 scenarios of spec.md, and an example for each story. Every test function and every example has at least one assertion that the stubs get wrong, and no stub can make a test panic.

- [X] T007 Write compiling stubs of the root contract, returning zero values: `store.go` with `type Store interface { Append(ctx context.Context, key PageKey, id SegmentID, segment []byte) (size int, err error); Range(ctx context.Context, db Database, archive int, from, to time.Time) iter.Seq2[Chunk, error] }`; `key.go` with `type PageKey struct{ db Database; sortKey string; expiry int64 }` and its `Database() Database`, `SortKey() string`, `Expiry() time.Time`, `func (Slot) Key(db Database, chunk int) (PageKey, error)`, `type SegmentID struct{ text string }`, `NewSegmentID(text string) (SegmentID, error)`, `String() string`; `chunk.go` with `type Chunk struct`, `NewChunk(sortKey string, expiry time.Time, segments map[SegmentID][]byte) (Chunk, error)`, `SortKey() string`, `Archive() int`, `Page() int64`, `Number() int`, `Expiry() time.Time`, `Segments() iter.Seq2[SegmentID, []byte]` (an empty, non-nil sequence); `database.go` with `func (Database) String() string`; `errors.go` with `ErrInvalidKey = faults.Type("invalid key")` and `ErrMalformedChunk = faults.Type("malformed chunk")`
- [X] T008 Write stubs in `internal/item/item.go` (package `item`): `func CheckAppend(ctx context.Context, key unwatch.PageKey, id unwatch.SegmentID, segment []byte) error`; `type Span struct{ First, Last string; Empty bool }`; `func NewSpan(archives []unwatch.Archive, db unwatch.Database, archive int, from, to time.Time) (Span, error)`; `func Size(db unwatch.Database, chunk unwatch.Chunk) int`; add `internal/item/doc.go` with the package comment: purpose and a minimal usage snippet (Principle XII)
- [X] T009 Write stubs in `internal/storetest/memory.go` (package `storetest`): `type Memory struct{}`, `func NewMemory(config unwatch.Config) (*Memory, error)` returning `&Memory{}, nil`, `Append` returning `0, nil`, `Range` returning an empty, non-nil sequence; add `internal/storetest/doc.go` with the package comment: purpose and a minimal usage snippet (Principle XII)
- [X] T010 Write stubs in `store/ddb/ddb.go` and `store/ddb/item.go` (package `ddb`): import `github.com/fogfish/dynamo/v4/service/ddb` under another name, such as `dynamo`; `type Store struct{}`, `func New(client dynamo.DynamoDB, table string, config unwatch.Config) (*Store, error)` returning `&Store{}, nil`, `Append` returning `0, nil`, `Range` returning an empty, non-nil sequence; add `store/ddb/doc.go` with the package comment. Run `go mod tidy`; `go.mod` then lists both modules of T006 as direct
- [X] T011 [P] Write `key_test.go`. `Slot.Key`: the slot of `exampleTime` in archive 0 with `tenant:acme` and chunk 0 gives that database, sort key `00apgx00` and expiry 1798624800 in UTC; chunk 1295 is accepted and keys of two chunks differ; the zero `Database` and the zero `unwatch.Slot{}` give `ErrInvalidKey` and the zero `PageKey`; chunk −1 and 1296 give `ErrOutOfRange`. `NewSegmentID`: `4k9x02ma` (8) and `0apgx00` (7) are accepted and `String` returns them; `""`, 6 and 9 characters, `4K9X02MA`, `4k9x02m-`, `db`, `page`, `t` and `id` give `ErrInvalidKey` and the zero `SegmentID`. `Database.String` is `tenant:acme`, and `""` for the zero value
- [X] T012 [P] Write `chunk_test.go`: `NewChunk("00apgx00", time.Unix(1798624800, 0), …)` with two segments gives archive 0, page number 499569, chunk 0, that expiry in UTC, and `Segments` in the order of the ids with unchanged bytes, stopping when the caller stops; a key that starts with `z` gives archive 35. `ErrMalformedChunk`, with the sort key in the text, for: a sort key that is not 8 characters of `0-9a-z` (short, long, uppercase; a 1000-byte one gives a text shorter than 200 bytes, because it is quoted and cut to 16 bytes), an expiry at or before the Unix epoch (and the zero `time.Time`), nil or empty segments, a zero id, an empty segment. No error text holds the bytes of a segment. The zero `Chunk` gives zero values, no segments and no panic
- [X] T013 [P] Write `internal/item/item_test.go` (package `item_test`). `CheckAppend`, in this order: a zero key or id gives `ErrInvalidKey`; an empty segment `ErrMalformedSegment`; a done context its error; else nil. `NewSpan` with `defaultArchives()` literals, in this order: a zero database `ErrInvalidKey`; an id that is not configured `ErrInvalidConfig` with `archive 7` in the text; `from` or `to` before 1970 or after the last page (`time.Unix(60466176*3600, 0)` in archive 0) `ErrOutOfRange`; `from` after `to`, also within one page, `Empty`; else `First` and `Last` are the first 6 characters of the sort keys of `from` and `to` (`00apgx` for `exampleTime`), and `to` exactly at the start of a page includes that page. `Size`: 75 for the example item with one 35-byte segment `4k9x02ma`, 118 with a second one `b71qzz0e`
- [X] T014 Run `task build`: the module compiles with all stubs. Fix anything it reports before the next test task
- [X] T015 Write the append cases of the conformance suite in `internal/storetest/conform.go`: `func Conform(t *testing.T, open func(t *testing.T) unwatch.Store)` runs one `t.Run` subtest for each case, each on an empty store that has the default archives, reading chunks back with `Range`. Declare `type Tenant struct{}` there for `tenant:acme`. Cases: scenario 1.2, a 35-byte segment `4k9x02ma` appended to the example item gives size 75; 1.3, a second 35-byte segment `b71qzz0e` gives 118 and the chunk holds both; 1.4, the same segment again under the same id gives the same size and the chunk holds it once; the same key with a later expiry gives the chunk the new expiry
- [X] T016 Add to `internal/storetest/conform.go` the other cases of data-model.md, "Conformance suite": 2.1 several pages and chunks come in key order, bytes unchanged; 2.2 the pages of `from` and `to` are included, `to` exactly at the start of a page too, and no neighbour; 2.4 nothing in range and `from` after `to` yield nothing and no error; 2.5 another archive and another database are not yielded; 2.7 the caller stops early, and the same sequence iterated twice reads anew; 3.4 changing the bytes after `Append` and after `Range` changes nothing stored; 3.3 many goroutines append different segments to one chunk and all are there; each refused argument with its error and no stored chunk (zero `PageKey`, zero `SegmentID`, empty segment, zero database, archive 7, a time before 1970) and a cancelled context for both operations matching `context.Canceled`, each `Range` error yielded once with the zero `Chunk`; a property with `testing/quick` and a fixed seed, that any appends (two databases, three archives, chunks 0–3, few ids) and any range give the chunks and segments of a simple model in the test, in key order
- [X] T017 Write `internal/storetest/memory_test.go` (package `storetest_test`): run `storetest.Conform` with `storetest.NewMemory(unwatch.Config{})` (scenarios 3.1, 3.3, 3.4), and check that `NewMemory` refuses a `Config` with `Sink: unwatch.Queue` with `ErrNotImplemented`
- [X] T018 Write `store/ddb/stub_test.go` (package `ddb_test`): a stubbed client, safe for concurrent use, that implements all seven methods of the `DynamoDB` interface of `dynamo/v4` (only `UpdateItem` and `Query` do anything) and keeps one table in memory. `UpdateItem` applies the `SET` assignments, resolved through the expression attribute names and values, creates a missing item and returns the whole item (`ALL_NEW`). `Query` answers `db = … and begins_with(page, …)` in key order, honours `ExclusiveStartKey` and `Limit`, returns `LastEvaluatedKey` when more items may follow, and returns an error for a start key outside the key condition (plan.md, Assumptions). It copies all bytes in and out, logs every request, can cut result pages below `Limit`, can fail a chosen request with a given error, and lets a test put or read a raw item
- [X] T019 Write `store/ddb/append_test.go`. Scenario 1.1 (Done when 1): appending to the example item sends exactly one request, an `UpdateItem` with key `db` = `tenant:acme` and `page` = `00apgx00`, both `S`, that sets the segment under its id (`B`) and `t` to `N` `1798624800`, with no `ConditionExpression`, and no `Query` or `GetItem`. The size is computed from the returned item: with another 35-byte segment already in the stub item, appending 35 bytes returns 118. Appending the same id twice leaves one segment attribute in the stub item and the same size (Done when 2). Scenario 1.5: a failing client gives 0 and an error that matches its cause. A foreign attribute already in the item gives `ErrMalformedChunk` although the segment is written, with the sort key and neither the database nor the segment in the text. A zero key, zero id, empty segment or cancelled context sends no request
- [X] T020 Write `store/ddb/range_test.go`. Scenario 2.1: pages with one and several chunks and result pages of 2 items give every chunk once, in key order, bytes unchanged. 2.3: a chunk after `to` in the same result page ends the reading, and only one `Query` is logged. 2.6: the second `Query` fails; the chunks of the first are yielded, then the error once, matching the cause, then nothing. 2.7: the caller stops after the first chunk and only one `Query` is logged. Also: the first `Query` for `from` = `exampleTime` in archive 0 has the key condition of `tenant:acme` and `0`, the start key `00apgx`, `Limit` 100 and no consistent read; an empty range, an unknown archive and a cancelled context send no request; and a `testing/quick` property with a fixed seed, that any split into result pages gives the same chunks. Foreign items, each `ErrMalformedChunk` with the sort key and neither the database nor segment bytes in the text: a damaged sort key inside the range, no `t`, `t` of type `S`, `t` = `1.5`, `t` above `int64`, an extra attribute of type `S`, an attribute name that is no segment id, an empty segment, an item without a segment; good chunks before it are yielded first, and a damaged item after `to` does not fail the range
- [X] T021 Write `store/ddb/conform_test.go`: assert `var _ unwatch.Store = (*ddb.Store)(nil)`; run `storetest.Conform` with `ddb.New(newStub(), "unwatch", unwatch.Config{})` (scenario 3.1, Done when 4); scenario 3.2, the same appends to this store and to `storetest.NewMemory` report equal sizes and give equal chunks for the same range, both compared with 75 and 118
- [X] T022 Add to `store/ddb/append_test.go` the test of Done when 5 and of the constructor: `ddb.New(nil, "unwatch", unwatch.Config{})` and an empty table name give `ErrInvalidConfig` and a nil store, so no AWS configuration of the environment is ever loaded; an invalid archive gives `ErrInvalidConfig`; `Sink: unwatch.Queue` gives `ErrNotImplemented`
- [X] T023 [P] Add `FuzzNewChunk(sortKey string, expiry int64, id string, segment []byte)` to `fuzz_test.go`: with an id that `NewSegmentID` accepts, the result is either `ErrMalformedChunk` or a chunk whose `SortKey`, `Expiry` and segment equal the input and whose `Archive`, `Page` and `Number` give the sort key again; no panic. Write the seed corpus, with at least one valid input, under `testdata/fuzz/FuzzNewChunk/`
- [X] T024 [P] Write `store/ddb/fuzz_test.go` with `FuzzRange(sortKey, expiry, name string, value []byte, kind uint8)`: the stub holds one item made of these (`kind` selects the attribute type of `t` and of the other attribute among `S`, `N`, `B` and others); reading the archive yields either nothing, or one chunk equal to the item, or one `ErrMalformedChunk`; a seed with a valid item must yield one chunk. Never panic. Write the seed corpus under `store/ddb/testdata/fuzz/FuzzRange/`
- [X] T025 [P] Add examples with `// Output:`: `ExampleSlot_Key` to `example_test.go` (prints `tenant:acme 00apgx00 1798624800`); in `store/ddb/example_test.go` `ExampleStore_Append` (US1, a 35-byte segment on the example item through the stub; prints `00apgx00 75`), `ExampleStore_Range` (US2, appends and reads back; prints `00apgx00 4k9x02ma 35`) and `ExampleNew` (US3, the store used as an `unwatch.Store`; prints the size and the number of chunks, `75 1`)
- [X] T026 Run `task check` before any implementation (Done when 6, red state): `fmt`, `vet` and `build` pass, and `test` fails on assertions only, in every test package of T011–T025, with no panic and no compile error. A failure of any other kind is fixed in the stubs or tests first

### Phase 2e: Dependency, Compatibility & Graduation Review (Principles III, XIII, XIV)

- [X] T027 Check that `go.mod` gained only the two direct modules of ADR 006 and their indirect ones, has no `replace`, and that the module stays single; that the graduation criteria met are exactly those that `adrs/006-store-port-and-dynamodb.md` excepts; and that `specs/005-dynamodb-store/contracts/api.md` only adds to the present API, so `apidiff` in CI has no incompatible change to report

**Checkpoint**: glossary, amendments, ADR, contract and red tests exist

---

## Phase 3: Foundational (Blocking Prerequisites)

**Purpose**: the root types and the code that both stores share. Blocks all stories

- [X] T028 In `key.go`, `database.go` and `errors.go` implement: `Database.String` returns the stored name, `""` for zero. `Slot.Key` checks, in this order: "The database is not zero: `ErrInvalidKey`"; "The slot was made by `Archive.At`, so its expiry is after the epoch: `ErrInvalidKey`"; "The chunk is from 0 to 1295: `ErrOutOfRange`, from `SortKey`"; with an error the `PageKey` is zero. `PageKey.Expiry` is `time.Unix(…, 0).UTC()`. `NewSegmentID`: "7 or 8 characters, each of `0-9a-z`: `ErrInvalidKey`". Unexported `faults` reasons in `errors.go`; the GoDoc of `ErrInvalidKey`, `ErrInvalidConfig`, `ErrOutOfRange` and `ErrMalformedSegment` names the new uses of research.md R9
- [X] T029 In `chunk.go` implement `NewChunk` and `Chunk`, all errors `ErrMalformedChunk` with the sort key in the text, checked in this order: "The sort key has 8 characters of `0-9a-z`. The text of a wrong one is quoted and cut to 16 bytes"; "The expiry is after the Unix epoch"; "There is at least one segment, no id is zero, and no segment is empty". Archive, page number and chunk are the base-36 values of characters 1, 2–6 and 7–8. `NewChunk` keeps the map and the bytes that it is given; `Segments` yields in the order of the ids; the zero `Chunk` gives zero values and does not panic. Reasons in `errors.go`
- [X] T030 In `internal/item/item.go` implement the checks of data-model.md. `CheckAppend`: "Key not zero, id not zero: `ErrInvalidKey`", "Segment not empty: `ErrMalformedSegment`", "The context is not done: its error". `NewSpan`: database not zero `ErrInvalidKey`; archive id configured `ErrInvalidConfig` with `archive N`; `from` and `to` have a slot (`Archive.At`, `ErrOutOfRange`); `First` and `Last` are `Slot.SortKey(0)` without its last two characters; `Empty` when `from` is after `to` (compare the times). `Size`: "`db` 2 + its length", "`page` 4 + 8", "`t` 1 + (digits + 1) / 2, rounded down, + 1", and for each segment the length of its id plus the length of the segment. Error texts hold neither segment bytes nor the database name
- [X] T031 Run `task test`: `key_test.go`, `chunk_test.go`, `internal/item/item_test.go`, the seeds of `FuzzNewChunk` and `ExampleSlot_Key` pass. Tests of the stores may still fail

**Checkpoint**: the port and its types work; the stories can start

---

## Phase 4: User Story 1 - Append a segment for one write unit (Priority: P1) 🎯 MVP

**Goal**: one unconditional update stores a segment and reports the size of the item

**Independent Test**: `store/ddb/append_test.go` and `ExampleStore_Append`, with the stubbed client

- [X] T032 [US1] In `store/ddb/item.go` write the item type, named `record` so that it does not shadow package `item`: a struct that holds `map[string]types.AttributeValue`; `MarshalDynamoDBAttributeValue` returns it as a map value; `UnmarshalDynamoDBAttributeValue` keeps the map and never fails; the hash and sort key methods that `dynamo/v4` requires return `db` and `page` as plain strings. Write the decoding of a map into `unwatch.Chunk` for a requested database, all `unwatch.ErrMalformedChunk` with the sort key in the text: "`db` and `page` are of type S, and `db` is the requested database"; "`t` is of type N and a decimal whole number that fits into an `int64`"; "Every other attribute is of type B, with a name that `NewSegmentID` accepts"; "`NewChunk` accepts the parts"
- [X] T033 [US1] In `store/ddb/ddb.go` implement `New`: a nil client, then an empty table name, give `unwatch.ErrInvalidConfig` (unexported reasons in this file), before `dynamo/v4` sees the client, which would else load the AWS configuration of the environment; then `config.Resolve()`, whose error is returned; keep the resolved archives and create the `dynamo/v4` store of the table with `WithHashKey("db")`, `WithSortKey("page")` and the client
- [X] T034 [US1] In `store/ddb/ddb.go` implement `Append`: `item.CheckAppend`; a record of `db` = `key.Database().String()`, `page` = `key.SortKey()`, `t` = expiry in Unix seconds (`N`) and the segment under `id.String()` (`B`); one `Update` of `dynamo/v4` with no option, so with no condition and no read; decode the returned item (T032) and return `item.Size`. A failed request is annotated with an unexported error that keeps the cause matchable, and returns size 0. The segment bytes are not kept
- [X] T035 [US1] Run `task test`: `store/ddb/append_test.go` and `ExampleStore_Append` pass. Conformance cases and examples that need `Range` may still fail

**Checkpoint**: segments are stored at about one write unit each

---

## Phase 5: User Story 2 - Read the chunks of a time range (Priority: P1)

**Goal**: every chunk of the pages in a range, in key order, over any number of result pages

**Independent Test**: `store/ddb/range_test.go` and `ExampleStore_Range`, with the stubbed client

- [X] T036 [US2] In `store/ddb/ddb.go` implement `Range`, as data-model.md "Operations" says: when iteration starts, `item.NewSpan` (yield its error once with the zero `Chunk`); nothing if `Empty`; then repeat: check the context before each request; `MatchKey` with the database and the archive character, a `Cursor` at `First` for the first request and the returned cursor later, and `Limit` 100 (a constant); for each record, if `page` is a text of at least 6 characters and `page[:6] > Last`, end without another request; else decode it and yield the chunk, or yield the error and end; end when the caller stops or no cursor is returned. Each iteration reads anew; no goroutine
- [X] T037 [US2] Run `task test`: `store/ddb/range_test.go`, `store/ddb/conform_test.go` but for the comparison with the in-memory store (scenario 3.2), `ExampleStore_Range`, `ExampleNew` and the seeds of `FuzzRange` pass

**Checkpoint**: the DynamoDB store stores and reads

---

## Phase 6: User Story 3 - Exchange the store (Priority: P2)

**Goal**: a store in memory behaves as the DynamoDB store, and one suite proves it

**Independent Test**: `internal/storetest/memory_test.go` and `store/ddb/conform_test.go`

- [X] T038 [US3] In `internal/storetest/memory.go` implement `NewMemory` (`Config.Resolve`) and `Append`: `item.CheckAppend`; under a mutex, the map of database and sort key to expiry and segments replaces the expiry and the segment of that id with a clone of the bytes; return `item.Size` of the stored chunk
- [X] T039 [US3] In `internal/storetest/memory.go` implement `Range`: `item.NewSpan`; nothing if `Empty`; the context check; under the lock copy, with cloned bytes, the chunks of the database whose first 6 key characters are from `First` to `Last`, in key order, built with `NewChunk`; release the lock, then yield them, so that a caller may append while it reads
- [X] T040 [US3] Run `task check`: every test passes, with the race detector, both stores pass the same suite, and no case of `conform.go` is made for one of them

**Checkpoint**: all three stories work

---

## Phase 7: Not Yet Capabilities

The contract has no function or field through which a caller could ask for any of these, so no function can return an error for them, and adding one would extend the public API beyond the issue (spec.md, Assumptions; plan.md, Assumptions made in this step). Each stays absent, is named as not implemented, and is checked. These tasks share `README.md` and `doc.go`, so they run in sequence.

- [X] T041 Creation of the table and its TTL: say in `store/ddb/doc.go` that the package neither creates the table nor switches on its TTL, which the CDK construct will do and which is not implemented yet, and name the table it needs (hash key `db`, sort key `page`, both text, TTL attribute `t`); add "creation of the DynamoDB table and its TTL" to the section `Not implemented yet` of `README.md` and to that list of `doc.go`; check that `store/ddb` calls no table operation
- [X] T042 Consolidator: add "consolidation of pages" to the lists of what is not implemented in `doc.go` and `README.md`, and say in the GoDoc of `Store` in `store.go` that an expired chunk is yielded until it is deleted and that nothing consolidates it yet; check that no package `consolidator` exists
- [X] T043 A store without TTL events: add "a store without TTL events, with the scheduled job that calls the Consolidator" to the lists in `doc.go` and `README.md`, and say in the GoDoc of `Store` in `store.go` that the port expects TTL events; check that only `store/ddb` and `internal/storetest` implement `Store`

---

## Phase 8: Polish & Cross-Cutting Concerns

- [X] T044 [P] Complete `doc.go` and `store/ddb/doc.go`: describe `Store`, `Slot.Key`, `NewSegmentID` and the DynamoDB store with a short snippet; state the concurrency and ownership guarantees of [arch.nfr] as T003 amends it; remove "storage of segments" from what is not implemented and keep segment ids, meaning their calculation, and choosing chunks
- [X] T045 [P] Complete `README.md`: the introduction names the store; a short section shows `ddb.New` with a client that the caller supplies, `Slot.Key`, `Append` and `Range`; narrow "choosing chunks and storing pages" and "segment ids" in `Not implemented yet` to what is still absent. No example reads the environment inside the library
- [X] T046 Give every exported identifier of `store.go`, `key.go`, `chunk.go`, `database.go`, `errors.go`, `store/ddb/*.go` and `internal/*/*.go` a GoDoc comment that starts with its name and states behaviour, errors, ownership and concurrency safety as contracts/api.md says, including that `Append` may return `ErrMalformedChunk` although the segment was written, and that repeating the call is harmless. Bring the package comments of `internal/item/doc.go` and `internal/storetest/doc.go`, snippet included, in line with the code
- [X] T047 Run `task fuzz:list` and `task fuzz:list DIR=store/ddb`, then `task fuzz TARGET=FuzzNewChunk TIME=30s` and `task fuzz DIR=store/ddb TARGET=FuzzRange TIME=30s`: no failure. A failure is fixed and its input stays in the corpus
- [X] T048 Validate `specs/005-dynamodb-store/quickstart.md`: search the non-test `.go` files of the root package, `internal/item` and `internal/storetest` for imports of `aws` and `dynamo`; there are none (FR-014, SC-006). Run `task cover` and check that every exported function of the contract is covered
- [X] T049 Run `task check` as `Taskfile.yml` defines it and fix what it reports without weakening a test

---

## Phase N: Constitution Compliance Verification

Check each item of the implementation checklist in `.specify/memory/constitution.md`; a task is ticked only when its check holds.

- [X] T050 Principles I and II: `adrs/006-store-port-and-dynamodb.md` and the amendments in `specs/005-dynamodb-store/amend.md` match the code, the glossary names every exported identifier, [arch.nfr], `doc.go` and the GoDoc state the same guarantees, and `tars spec lint` passes
- [X] T051 Principles III, IV and V: the structure equals that of plan.md with one file for each concept, no inline comments, no function over 25 lines, arguments unchanged, no layer between `store/ddb` and `dynamo/v4`, and the exported identifiers equal `specs/005-dynamodb-store/contracts/api.md`
- [X] T052 Principles VI and VIII: each of the 16 scenarios of `specs/005-dynamodb-store/spec.md` has a black-box test that passes under `-race` and changed little since T026; the unit tests of T011–T025 were written before the code, compiled and failed on assertions at T026, and changed little since; `it/v2` is the only assertion library; `NewChunk` and the decoding of an item have fuzz tests with a seed corpus; there is no new hot path, so no benchmark
- [X] T053 Principle VII: the only new direct dependencies are those of ADR 006, imported by `store/ddb` alone (and its tests); no `os` file function, clock read, cgo or `unsafe` in the new code; no test loads an AWS configuration or creates a real client
- [X] T054 Principles IX, X and XI: naming, construction, `Config`, context as the first parameter, errors and ownership follow Principle IX; no functional option or boolean parameter in our API, `Config` is passed by value and copied, errors match with `errors.Is`, no panic reachable through the API; no `os.Exit`, `log.Fatal*` or `log.Panic*`, environment read, output, mutable package variable, `init()` or goroutine outside tests; the stores start no goroutine and hold nothing that needs `Close`, and a result page holds at most 100 chunks
- [X] T055 Principles XII, XIII and XIV: every package, `internal/item` and `internal/storetest` included, has a package comment with its purpose and a minimal usage snippet, every exported identifier has GoDoc, the primary entry points (`Slot.Key`, `ddb.New`, `Append`, `Range`) have examples, errors go through `faults` and those a caller branches on are exported, `go mod tidy` leaves `go.mod` and `go.sum` unchanged, there is no `replace`, only additions to the API, and a last `task check` passes (Done when 6)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (1)**: none
- **Design Preconditions (2)**: after Setup, in the order 2a → 2b → 2c → 2d → 2e. T005 comes before T006 (FR-019); T007–T010 before the tests; blocks everything after
- **Foundational (3)**: after Phase 2; blocks all stories
- **US1 (4)** → **US2 (5)**: `Range` decodes items with the function that US1 writes, and the example of US2 appends through the store
- **US3 (6)**: its in-memory store needs only Phase 3, and may be written before US1 and US2, as the order of work in plan.md suggests; scenario 3.1 closes only when both stores are complete
- **Not Yet (7)**, **Polish (8)**: after the stories
- **Compliance (N)**: last

### Scenarios that close in a later story

| Scenario | Belongs to | Proved by | Passes after |
| --- | --- | --- | --- |
| 1.2, 1.3, 1.4 (conformance cases, which read back with `Range`) | US1 | T015 | T036 for DynamoDB, T039 in memory |
| 3.2 | US3 | T021 | T039 |

### Parallel Opportunities

- T011, T012 and T013: three test files in different packages or files
- T023, T024 and T025 beside each other: different files; T024 and T025 need the stub of T018
- T038–T039 (US3) beside T032–T036 (US1, US2): different packages
- T044 beside T045: `doc.go` files and `README.md`

## Parallel Example: Acceptance Tests

```text
Task: T011 key_test.go
Task: T012 chunk_test.go
Task: T013 internal/item/item_test.go
Then: T015, T016 conform.go in sequence; T018 stub_test.go, then T019–T022 in store/ddb
```

## Implementation Strategy

**MVP**: Phases 1–4 store segments with one unconditional write. It is a checkpoint and not a release: what is stored cannot be read before US2.

**Incremental delivery**: reading (US2), then the in-memory store that later tickets test with (US3), then the Not yet items, documentation and compliance. The issue is done only after Phase N.

---

## Phase 9: Convergence

- [X] T056 CRITICAL: make `Append` of `store/ddb` return an error, and not panic, when the client fails with `*types.ConditionalCheckFailedException`: `Update` of `dynamo/v4` v4.0.0 then dereferences the `ConditionExpression` that our unconditional update does not set. First add a test to `store/ddb/append_test.go` that fails on an assertion (it recovers the panic): size 0 and an error that matches the cause with `errors.Is`. Fix it without a condition and without a read, per US1/AC5, FR-015 and Constitution IX (contradicts)
- [X] T057 Assert in `TestChunkZero` of `chunk_test.go` that the `Expiry` of the zero `unwatch.Chunk` is the zero `time.Time`, per T012 and Constitution VI (partial)
- [X] T058 Test in `store/ddb` that `Range` of a `ddb.Store` that `New` did not make yields `unwatch.ErrInvalidConfig` once, with no panic, per contracts/api.md "What `ddb.Store` guarantees in addition" (partial)
- [X] T059 Test in `store/ddb` that an item whose `db` is not the requested database, returned by a client of the test, gives `unwatch.ErrMalformedChunk` with the sort key and without the database name, per data-model.md "Decoding an item", check 1 (partial)

---

## Phase 10: Convergence

- [X] T060 Assert in `store/ddb` that the error text of a failed request holds neither the bytes of the segment nor the name of the database: for `Append` in `TestAppendWithAFailingClient` and `TestAppendWithAFailedCondition` of `append_test.go`, and for `Range` in `TestRangeWithAFailingClient` of `range_test.go`, with a segment such as `secret` that the text of the client's error cannot hold by chance. `dynamo/v4` composes part of that text: if an assertion fails, replace that part in `store/ddb` and keep the cause matchable with `errors.Is`, per FR-015, contracts/api.md "What every `Store` guarantees" and Constitution X (partial)
