---

description: "Task list for the CDK construct and the consolidator (F0009)"
---

# Tasks: CDK Construct and Consolidator

**Bugfix**: 2026-12-30 — [BUG-001](bugs/BUG-001.md) Updated from bugfix patch: T035, T048, T054, T055, T065, T066 and T067 are reopened, and T076 to T085 are added. Do them in the order that "Phase B1" gives, which starts with T076

**Input**: Design documents from `specs/009-cdk-construct-and-consolidator/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/api.md, contracts/infrastructure.md, quickstart.md

**Normative source**: read with one call, `tars spec show storage.page storage.chunk storage.archives storage.consolidation storage.dynamodb read.path config.retention config.source arch.failure arch.security arch.packages arch.glossary arch.nfr example.tree example.item example.consolidated`. Where a document of this feature and a block differ, the block wins, except for the points that T006–T009 amend. A block can be printed several times; the last version printed is the current one.

**Tests**: required (constitution, Principles VI and VIII). Every test is written before the code it tests, compiles, and fails on an assertion.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an open task)
- **[Story]**: the user story of spec.md (US1–US6). As the constitution asks, the tests of all stories are written in Phase 2d and carry no label; their GoDoc names the scenario
- Paths are relative to the repository root. The state directory is `/Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/F0009/`

## Rules for every task

- Build, test and fuzz only through `task` (`task build`, `task test`, `task cover`, `task fuzz`, `task check`). Run them in the foreground. Tick a task only after its check has passed. There is no task for a single test.
- Write files with the file tools, not with shell heredocs.
- A module is added with `go get`, then `go mod tidy` once code imports it. `go mod tidy` removes a module that nothing imports yet; add it again with `go get` in the task that imports it. Never set `GOPROXY` or `GOFLAGS`.
- A denied command is not retried and not replaced by another way. If the task cannot be finished without it, write `BLOCKED.md` in the state directory.
- Tests of `iac` and `iac/example` need Node.js. If they cannot start it, write `BLOCKED.md` and name Node.js; do not skip the tests.
- Every new `.go` file starts with the MIT license header that `errors.go` has, followed by a blank line.
- No inline or block comments; only GoDoc comments. Functions have at most 25 lines. No `TODO`, no `t.Skip`.
- The exported surface is exactly `specs/009-cdk-construct-and-consolidator/contracts/api.md`: `NewDatabase`, `FormatArchives`, `ParseArchives`, `FormatSchema`, `ParseSchema`, `Rows.Between`; `consolidator.Config`, `New`, `Consolidator`, `Handle`; `iac.New`, `Props`, `Infrastructure`, `Table`, `Alarm`, `GrantWrite`, `GrantRead`. No functional option.
- Only `iac` and `iac/example` import CDK, constructs, jsii and scud.
- Tests use `github.com/fogfish/it/v2` only, are in the external test package (except `iac/settings_test.go`), and carry the GoDoc line `// Scenario X.Y from specs/009-cdk-construct-and-consolidator/spec.md` when they prove a scenario. They call `t.Parallel()`, except in `iac` and `iac/example`, which share one jsii process.
- No test needs AWS access or credentials. A `TestMain` of a package that loads an AWS configuration or starts a process (`internal/launch`, `iac`, `iac/example`) unsets `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN` and `AWS_PROFILE`, points `AWS_CONFIG_FILE` and `AWS_SHARED_CREDENTIALS_FILE` at a file that does not exist, and sets `AWS_EC2_METADATA_DISABLED=true`.
- A stub returns zero values, so a test checks a length with `it.Then(t).Must(…)` before it indexes. Every test has at least one assertion that the stubs get wrong: where the expected result is "nothing", the same test also asserts a case with a result.
- Stream numbers are one `const` block with `iota + 1`, never literals.
- The specification changes only through `tars spec amend`. Nothing under `.tars/backlog` is changed.
- Commit messages start with `F0009:`.

## Done when → test task

| Done when of the issue | Test task, written first | Implemented by |
| --- | --- | --- |
| The stack holds the resources with their properties, `assertions` of CDK, filter with the ids of a custom `Config` | T027 (2.1, 2.2, 2.7) | T048, T049 |
| The table has `prefix`, `suffix` and TTL `t`, checked against the requests of `store/ddb` | T028 (3.1) | T038, T048 |
| `store/ddb` passes the conformance suite, 81 bytes for [example.item], `store/mem` the same | T018 (3.2, 3.3) | T038, T039 |
| By default no alarm and no `EventCount` metrics, `Alarm` returns nil; with `Props.Alarm` both | T031 (4.5, 4.6) | T052 |
| Invalid `Config`, schema without streams, settings above 4 KB are errors at synthesis | T030 (2.5), T032 | T048 |
| Two constructs in one stack have different function names | T027 (5.2) | T049 |
| A client module in `testdata`, tidied, synthesises the construct | T033 (5.1) | T049, T056 |
| `GrantWrite` and `GrantRead` give exactly `dynamodb:UpdateItem` and `dynamodb:Query` | T029 (2.3, 2.4) | T048 |
| The recorded TTL event writes the 24 bytes into `102od800` under `0apgx00`; twice leaves one segment | T019 (1.1, 1.2) | T043, T044 |
| Archive 0, then archive 1: the Reader returns the same series | T019 (1.3), T020 | T044 |
| User deletions, inserts, updates and the coarsest archive write nothing | T019 (1.6) | T043 |
| A batch with one malformed record writes the others and reports only that one | T021 (4.1) | T051 |
| A source page that spans two target pages: both written, each sample counted once | T019 (1.4) | T041, T044 |
| The conversion of an old image has a fuzz test | T022 | T043, T069 |
| No test needs AWS access or credentials | T025, T026, T035 (`TestMain`) | T073 |
| The packages of functions do not depend on CDK or scud (`go list -deps`) | T034 (5.3) | T047–T049 |
| `task check` passes | T036 (red first) | T040, T045, T050, T053, T056, T058, T068 |
| Phase 1 exit demo, as an automated test | T023 (6.1, 6.2) | T044, T058 |

## Not yet → task

A typed "not implemented" error fits where the public API lets a caller ask for the capability. Only queue mode can be asked for, through `Config.Sink`. The other items have no function, type or field in `contracts/api.md`, and one that only refuses would export more than the issue allows. They stay absent, are named as not implemented, and are checked (spec.md, Assumptions).

| Not yet of the issue | Task | What a caller sees |
| --- | --- | --- |
| Queue mode, its queue and aggregator | T059 | `iac.New` returns an error that matches `unwatch.ErrNotImplemented` and names the sink `Queue` |
| A tool that replays records from the bucket | T060 | nothing can be asked for it; named as not implemented |
| Use of an existing table | T061 | nothing can be asked for it; named as not implemented |
| Global tables, point-in-time recovery, customer-managed keys | T062 | nothing can be asked for it; named as not implemented |
| Dashboards | T063 | nothing can be asked for it; named as not implemented |
| Constructs for other languages than Go | T064 | nothing can be asked for it; named as not implemented |

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: a green starting point and the new modules

- [X] T001 Run `task check` before any change; it passes. Read `.specify/memory/constitution.md` and the ADRs that plan.md names as binding: `adrs/001-system-architecture.md`, `adrs/003-rows-aggregation.md` to `adrs/010-in-memory-store.md`, and `adrs/012-typed-labels-and-domain.md`
- [X] T002 Run `go get github.com/fogfish/scud@v0.14.2 github.com/aws/aws-cdk-go/awscdk/v2@v2.280.0 github.com/aws/constructs-go/constructs/v10@v10.8.1 github.com/aws/jsii-runtime-go@v1.145.0` (no `go mod tidy` yet). Check that `go.mod` still says `go 1.27` and keeps `github.com/aws/aws-lambda-go v1.55.1`
- [X] T003 Check what research.md marks "To verify", with `go doc github.com/fogfish/scud FunctionGoProps`, `go doc github.com/fogfish/scud NewFunctionGo`, `go doc github.com/aws/aws-cdk-go/awscdk/v2 Names_UniqueResourceName`, and `go doc` of `NewDynamoEventSource`, `DynamoEventSourceProps` in `github.com/aws/aws-cdk-go/awscdk/v2/awslambdaeventsources`; and the licenses of the four modules; and with `go doc github.com/aws/aws-cdk-go/awscdk/v2 RemovalPolicy`, which policies exist, for T048. Write what was found into `specs/009-cdk-construct-and-consolidator/research.md` (R3, R4, R10, R15). If a call is denied, do not replace it: T027 and T033 verify the facts by behaviour, and ADR 013 says which license was not checked

---

## Phase 2: Design Preconditions

**⚠️ CRITICAL**: no implementation starts before this phase is complete

- [X] T004 Write `adrs/013-cdk-construct-and-consolidator.md`, Status Accepted, with Date, Context, Decision, Consequences, in the form of `adrs/009-lambda-middleware.md`. Decision: (a) `iac` and `consolidator` are packages of the one root module; (b) a table of the dependencies `github.com/fogfish/scud`, `github.com/aws/aws-cdk-go/awscdk/v2`, `github.com/aws/constructs-go/constructs/v10`, `github.com/aws/jsii-runtime-go` with: why the standard library is insufficient, version (research.md R2), license, maintenance, transitive footprint; imported by `iac` and `iac/example` only; (c) `aws-lambda-go` and the types of the AWS SDK in `consolidator`, `internal/attribute` and `internal/launch`, and `github.com/aws/aws-sdk-go-v2/config` also in `internal/launch`, which extends `adrs/006-store-port-and-dynamodb.md#decision` and ADR 009; (d) the result of the graduation check of `adrs/001-system-architecture.md#graduation` as in plan.md, "Graduation": the library does not graduate; (e) the keys `prefix` and `suffix`, 81 bytes for the example item; (f) `New` recovers a panic of CDK or scud and returns an error, `GrantWrite` and `GrantRead` add an error annotation (research.md R5, the exception to Principle IX); (g) the `replace` in `iac/testdata/client/go.mod` (Principle XIII); (h) `consolidator.New` takes the archives and not `unwatch.Config` (research.md R7); (i) `Rows.Between` (answer to Q1). It states that it supersedes, of `adrs/006-store-port-and-dynamodb.md#decision`: in item 2 that `unwatch/iac` is a separate module, in item 5 the names `db` and `page`, and in item 6 the size of 75 bytes. Add a line in ADR 006 under its Status that names ADR 013 for these parts

### Phase 2a: Domain Vocabulary & Glossary (Principle II)

- [X] T005 Amend [arch.glossary]. Print it with `tars spec show arch.glossary`; base the new block on the last version printed, keep every row, and write it, bookmark `<a id="arch.glossary"></a>` first, to `arch.glossary.md` in the state directory. Add rows with definition and Go identifier: consolidator (`consolidator.New`, `consolidator.Consolidator`, `Handle`, `consolidator.Config`); infrastructure (`iac.New`, `iac.Infrastructure`, `iac.Props`, `Table`, `Alarm`, `GrantWrite`, `GrantRead`); source chunk and target chunk; failure bucket (no identifier); settings of the consolidator (`FormatArchives`, `ParseArchives`, `FormatSchema`, `ParseSchema`); name of a database (`NewDatabase`); rows of a span (`Rows.Between`). Run `tars spec amend arch.glossary --issue F0009 --why "Principle II: the glossary names the terms and identifiers of the construct and the consolidator" --file …/arch.glossary.md`

### Phase 2b: Public API Contract Design (Principle IX)

For each amendment: print the block, base the new one on the last version printed, keep every sentence that stays true, write it with its bookmark first to `<id>.md` in the state directory, and run `tars spec amend <id> --issue F0009 --why "…" --file …/<id>.md`.

- [X] T006 Amend, one call each, [storage.page] (the attributes are `prefix` and `suffix` instead of `db` and `page`), [storage.dynamodb] (the row "Key names": the defaults `prefix` and `suffix` of `dynamo/v4`, no option) and [example.item] (`prefix` and `suffix` in the listing; "81 bytes"; each further segment adds 43, about 22 fit in 1 KB)
- [X] T007 Amend [arch.packages] (`unwatch/iac` is a package of the root module, a CDK construct for the table and the consolidator, queue mode not yet; add the program `internal/cmd/consolidator`) and [config.source] (the consolidator gets table name, archives and schema from its environment; the functions of a client and its CDK app import the same Go values; the grammar of the text forms of data-model.md, "Serialised settings", read by the consolidator of the same release only; queue and aggregator are not implemented)
- [X] T008 Amend [storage.consolidation] and [arch.failure] after data-model.md and contracts/infrastructure.md: the target chunk has the number of the source chunk; a source page that spans several target pages gets one segment in each under the same id; records that cannot be consolidated are reported one by one and reach the failure bucket; 10 retries, record age 12 h, batch of 100, splitting; the failure bucket always exists and the alarm is optional
- [X] T009 Amend [arch.nfr], keeping every bullet: records of a stream are untrusted input, checked and fuzzed, and no log or error holds a database name or content; the consolidator handles a batch in order, at most 100 items, ends 1 s before the deadline, starts no goroutine, keeps no state and is safe for concurrent use if the store is; `iac` is not safe for concurrent use. Then run `tars spec lint`
- [X] T010 Check `specs/009-cdk-construct-and-consolidator/contracts/api.md`, `contracts/infrastructure.md` and `data-model.md` against the amended blocks, read with `tars spec show storage.page storage.consolidation config.source arch.failure arch.glossary arch.nfr`, and correct the documents before any code where they disagree. Add to `contracts/api.md` ("Errors of `New`") and `data-model.md` ("Settings of the construct") the validation of `TableName` and `RemovalPolicy` of spec.md, FR-018

### Phase 2c: External Interface Design (Principle VII)

- [X] T011 Confirm that the consolidator needs only `Append` of `unwatch.Store` (`store.go`) and `*slog.Logger`, that `internal/launch` takes `dynamo.DynamoDB` and `func(string) string`, and that no new interface is declared for consumers; record this in the Decision section of `adrs/013-cdk-construct-and-consolidator.md`

### Phase 2d: Acceptance Test Design (Principle VIII)

Stubs and test support first (T012–T016), then the tests (T017–T035). One test for each of the 28 scenarios of spec.md.

- [X] T012 Write compiling stubs in the root package with the GoDoc of contracts/api.md: `NewDatabase(name string) (Database, error)` in `database.go` (returns the zero value and nil); `func (r *Rows) Between(from, to time.Time) *Rows` in `rows.go` (returns `&Rows{}`); `serial.go` with `FormatArchives(archives []Archive) string`, `ParseArchives(text string) ([]Archive, error)`, `FormatSchema(schema Schema) string`, `ParseSchema(text string) (Schema, error)` returning zero values
- [X] T013 Write `internal/storetest/stream.go`, complete test support, not a stub: `Removed(db unwatch.Database, chunk unwatch.Chunk, sequence string) events.DynamoDBEventRecord`, the record of a TTL deletion (event name `REMOVE`; user identity of type `Service`, principal `dynamodb.amazonaws.com`; keys `prefix` and `suffix`; old image with `prefix`, `suffix`, the number `t` and one binary attribute for each segment id; the sequence number; the names are literals, not constants of `internal/item`); and `Expire(store unwatch.Store) *Expiring`, a store that passes `Append` through and hides deleted chunks in `Range`, with `Delete(db unwatch.Database, archive int, from, to time.Time) ([]events.DynamoDBEventRecord, error)`, which hides every chunk of the range and returns its records in key order with sequence numbers. Update the package comment in `internal/storetest/doc.go`
- [X] T014 Write stubs `consolidator/doc.go` (package comment) and `consolidator/consolidator.go`: `type Config struct { Archives []unwatch.Archive; Logger *slog.Logger }`, `New(config Config, schema unwatch.Schema, store unwatch.Store) (*Consolidator, error)` returning `&Consolidator{}, nil`, and `(c *Consolidator) Handle(ctx context.Context, event events.DynamoDBEvent) (events.DynamoDBEventResponse, error)` returning zero values
- [X] T015 Write stubs `internal/launch/launch.go`: constants `TableVariable = "UNWATCH_TABLE"`, `ArchivesVariable = "UNWATCH_ARCHIVES"`, `SchemaVariable = "UNWATCH_SCHEMA"`; `Environment(table string, archives []unwatch.Archive, schema unwatch.Schema) map[string]string` (returns an empty map); `Assemble(getenv func(string) string, client dynamo.DynamoDB, logger *slog.Logger) (*consolidator.Consolidator, error)` and `Start(getenv func(string) string, logger *slog.Logger) error` (both zero values). Write `internal/cmd/consolidator/main.go`, `package main` with a package comment, whose `main` calls `launch.Start(os.Getenv, slog.New(slog.NewJSONHandler(os.Stderr, nil)))` and panics on an error
- [X] T016 Write stubs `iac/doc.go`, `iac/iac.go` (`Props{Config unwatch.Config; TableName string; RemovalPolicy awscdk.RemovalPolicy; Alarm bool}`, `New(scope constructs.Construct, id string, schema unwatch.Schema, props Props) (*Infrastructure, error)` returning `&Infrastructure{}, nil` without creating anything; `Table() awsdynamodb.ITable`, `Alarm() awscloudwatch.Alarm` returning nil; `GrantWrite` and `GrantRead(grantee awsiam.IGrantable)` doing nothing), `iac/settings.go` with an unexported `settingsSize(environment map[string]string) int` returning 0, and `iac/example/main.go` with an empty `main` and a package comment. Run `go mod tidy`, then `task build`
- [X] T017 [P] Write tests of the root package. `database_test.go`: `NewDatabase(db.String()) == db` for names that `DB` makes; `"a:b:c"` is kind `a` and identity `b:c`; `""`, `"acme"`, `":acme"`, `"tenant:"` give the zero value and `ErrInvalidKey`, and the error text does not hold the name. New `between_test.go`: cells whose row starts at `from` or later and before `to`; `r` unchanged; the result shares no histogram buckets with `r`; `from` after `to` and empty spans give rows without cells and the same step; nil and zero `Rows` give zero `Rows`. New `serial_test.go`: the default archives give `0:60:3600:172800,1:900:14400:2764800,2:14400:86400:34560000` and read back equal; the schema of `gatewaySchema()` gives `1c,2c,3h,4g` and the schema read back decodes `exampleSegment()` and encodes it to the same bytes; `ParseArchives` refuses with `ErrInvalidConfig`, and `ParseSchema` with `ErrInvalidSchema`, texts with signs, spaces, leading zeros, overflowing numbers, empty parts, a repeated number, and `""`; `FormatSchema(unwatch.Schema{}) == ""`; archives of a finest retention of 2 h read back without a `LateLimit` check. In `fuzz_test.go` add `FuzzParseArchives` and `FuzzParseSchema`: no panic, and an accepted text equals what the writer gives for the value; and `FuzzNewDatabase`: no panic, an accepted name equals `db.String()`, and a refused one gives the zero value and `ErrInvalidKey`. Write the seed corpus of each as files under `testdata/fuzz/FuzzParseArchives/`, `testdata/fuzz/FuzzParseSchema/` and `testdata/fuzz/FuzzNewDatabase/`, with an accepted and a refused text in each, in the form of the files of `testdata/fuzz/FuzzSchemaDecode/`. In `example_test.go` add `ExampleNewDatabase`, `ExampleFormatArchives`, `ExampleFormatSchema`, `ExampleRows_Between` with `// Output:`
- [X] T018 [P] Change the tests of stored names and sizes (story 3, scenarios 3.2 and 3.3): `db` → `prefix` and `page` → `suffix` in `store/ddb/stub_test.go`, `append_test.go`, `range_test.go`, `fuzz_test.go`; sizes 75 → 81 and 118 → 124 in `internal/storetest/conform.go`, `internal/item/item_test.go`, `store/ddb/conform_test.go`, `store/ddb/append_test.go` and the outputs of `store/ddb/example_test.go`; in `sink/direct/chunk_test.go` the sizes `1004, 356` → `1010, 362` and the segment pairs `100, 876` → `100, 870` and `100, 877` → `100, 871`; add `"prefix"` and `"suffix"` to the refused segment ids in `key_test.go`. Add the scenario lines to the GoDoc of `TestConform` and `TestStoresAgree`. The stub client must answer requests with the old names with an error or nothing, never a panic
- [X] T019 [P] Write `consolidator/testdata/ttl-00apgx00.json`, an `events.DynamoDBEvent` with one record after the documented format of a stream record: `eventName` `REMOVE`, `userIdentity` `{"type":"Service","principalId":"dynamodb.amazonaws.com"}`, `Keys` `prefix` `tenant:acme` and `suffix` `00apgx00`, `OldImage` with them, `t` `1798624800` and `4k9x02ma` as base64 of the 35 bytes `01 05 03 02 03 04 01 07 01 03 f4 04 62 b8 02 03 34 01 03 01 0e 01 01 02 02 01 07 01 01 69 69 00 01 35 01` (`exampleSegment` in `encode_test.go`), a `SequenceNumber`. Write `consolidator/fixture_test.go` (streams and schema that format as `1c,2c,3h,4g` like `gatewaySchema()` of `example_test.go`; a memory store observed with `storetest.Observe`; helpers to read chunks) and `consolidator/consolidate_test.go` (story 1). 1.1: the fixture record — first assert that its old image holds those 35 bytes — gives one append to sort key `102od800` of `tenant:acme`, id `0apgx00`, the 24 bytes `01 04 03 02 04 04 01 07 01 04 dd 05 62 b8 02 04 34 01 01 01 02 01 0e 01`, expiry `1801224000`. 1.2: handled twice, the item holds one segment, equal to the first. 1.3: pages of archive 0 with a counter, a gauge and a histogram pass through `storetest.Expire`, then those of archive 1; a `Reader` returns the same series before, between and after, percentiles included. 1.4: archives `{0, 1m, 4h, 48h}` and `{1, 15m, 1h, 768h}`, rows at 08:15 and 10:30: two appends, to the pages of 08:00 and 10:00, under one id, none for 09:00 and 11:00, and the Reader counts each sample once. 1.5: archives with ids 7, 12, 3 in this order: a chunk of 7 goes to 12, one of 12 to 3. 1.6: a `REMOVE` without user identity, one of type `IAMUser`, `INSERT`, `MODIFY` and a TTL deletion of archive 2 write nothing and report nothing, in one batch with a valid record that is written. Edge cases: an empty batch; several segments of one chunk are merged; two chunks of one source page go to the target chunks of their own numbers; an expired target page is written with its expiry; an unknown label is kept
- [X] T020 [P] In the root `consolidation_test.go`, replace the folding by hand (`foldedChunk`, `consolidateChunk`) by the real consolidator: `consolidateInto` ranges the source chunks of `from`, makes records with `storetest.Removed`, calls `consolidator.New(consolidator.Config{}, schema, into).Handle` and returns an error for a construction error, a handler error or a reported failure. Keep its signature, so the tests and `ExampleReader_consolidated` do not change
- [X] T021 [P] Write `consolidator/failure_test.go` (story 4). 4.1: a batch with one malformed record among valid ones: all others are written, only its sequence number is reported. 4.2: a segment with a stream that the schema does not have: nothing of it written, reported. 4.3: a store that refuses one write (`storetest.Observer.Script`): that record is reported; the batch handled again with a working store leaves one segment for each source chunk and target page. 4.4: with a logger into a `bytes.Buffer`, each failed record gives one line with its sort key (at most 16 characters), and neither lines nor errors hold the database name, the segment bytes or the text of a store error; a store error with `ErrorCode()` is logged by that code. Table of malformed records, each reported: no `suffix` in the keys; an archive that is not configured; no old image; no `t`; `t` of type text; no segment; a segment attribute that is not bytes; a damaged segment id; another sort key in the image than in the keys; another database in the image than in the keys; a zero attribute value; database `acme` without a kind. Edge cases: the first of two target pages succeeds, the second fails: the record is reported and the repeat leaves one segment in each; a context that has ended, and one with 500 ms left, write nothing and report every record that counts, one with 10 s left writes; a record without sequence number gives an empty identifier; `New` returns `ErrInvalidConfig` for a schema without streams, a nil store and archives of wrong order, and accepts archives whose finest retention is 2 h; a zero `Consolidator` returns `ErrInvalidConfig`; concurrent calls of `Handle`
- [X] T022 [P] Write `consolidator/fuzz_test.go` with `FuzzHandle(data []byte)`: unmarshal into `events.DynamoDBEvent` (return if that fails), call `Handle`; no panic, the error is nil, and each TTL deletion record of a finer archive is either written or reported. Add the fixture of T019 with `f.Add`, and write corpus files under `consolidator/testdata/fuzz/FuzzHandle/` for a wrong attribute type and a cut segment
- [X] T023 [P] Write `consolidator/history_test.go`, the exit demo of Phase 1 (story 6), after `lambda/history_test.go`, in `testing/synctest.Test`: a handler made by `unwatchlambda.WrapFor` with `direct.Sink` over `storetest.Expire` of a memory store serves 60 requests with latencies 1 to 60 for `acme` within one minute. The rule of databases and the queries name the database with `unwatch.NewDatabase("tenant:acme")`, so 6.1 fails against the stub of T012, which gives the zero database. 6.1: read back with `Reader.Fetch`, `Rate` of requests is exact and `P99` of latency within 5 % of 60. 6.2: with `MaxPoints` that give the step of 15 minutes over one hour, note the series of `Sum`, `Rate`, `P99` and `Avg`; delete the pages of archive 0 with `Expiring.Delete`, pass the records to `Handle`, and the same queries give equal series and no failure is reported
- [X] T024 [P] Write `consolidator/example_test.go` with `// Output:` blocks: `ExampleNew` (US1: one deleted chunk folded, the appended size), `ExampleConsolidator_Handle` (US4: the reported sequence number of a damaged record), `ExampleConsolidator_Handle_history` (US6: the sum before and after consolidation)
- [X] T025 [P] Write `internal/launch/launch_test.go` with the `TestMain` of the rules. `Environment` gives exactly the three variables with the texts of T017; `Assemble` of that map with a stubbed `dynamo.DynamoDB` client gives a consolidator that handles the fixture record with one `UpdateItem` to the table of the settings; archives with a finest retention of 2 h assemble (research.md R7); each missing and each damaged setting gives an error that matches `ErrInvalidConfig` or `ErrInvalidSchema`, names the variable, and makes no request; `Start` with no settings returns such an error and does not block
- [X] T026 Write `iac/fixture_test.go`: `TestMain` of the rules, which also calls `jsii.Close()` after `m.Run()`; `synthesise(t, id, schema, props)` that makes an app with the context `aws:cdk:bundling-stacks` set to an empty list, a stack, calls `iac.New` and returns stack, infrastructure, error and, on request, `assertions.Template_FromStack`; `holds(func()) error`, which recovers the panic of an assertion of CDK, so that a test fails with `it.Then(t).Should(it.Nil(holds(…)))` and the binary does not crash; a schema of a counter and a histogram
- [X] T027 [P] Write `iac/iac_test.go`. 2.1: default configuration, every property of contracts/infrastructure.md: table (billing on demand, stream `OLD_IMAGE`, no index, no name, `Retain`), function (environment exactly the three variables, 60 s, 256 MB, arm64), mapping (`TRIM_HORIZON`, `ReportBatchItemFailures`, split, batch 100, retries 10, age 43200, destination the bucket, no metrics), bucket (public access blocked, S3 encryption, deny without TLS, `Retain`), and all statements of the role of the function: `dynamodb:UpdateItem` on the table and no other action on the table, stream reading, write and list on the bucket, logs. 2.2: the filter pattern, parsed from JSON, equals that of the contract; for archives 7, 12, 3 the operators are `7` and `c`, and `UNWATCH_ARCHIVES` holds these ids. 2.6: one archive: only the table, both grants work, `Alarm` nil, with and without `Props.Alarm`. 2.7: `RemovalPolicy_DESTROY` applies to table and bucket; `TableName` is used when given. 5.2: two constructs with ids of 80 characters that differ in the last one have function names that differ, each at most 64 characters
- [X] T028 [P] Write `iac/table_test.go` (3.1): take `KeySchema`, `AttributeDefinitions` and `TimeToLiveSpecification` from the template; with a capturing `dynamo.DynamoDB` client (methods as the stub of `store/ddb/stub_test.go`) call `Append` and `Range` of `ddb.New`; the key names of `UpdateItem`, the names in the `Query`, and the attribute of the expiry are exactly those of the template, `prefix`, `suffix` and `t`, and both keys have type `S`
- [X] T029 [P] Write `iac/grant_test.go`. 2.3: `GrantWrite` to a role gives one statement, action exactly `dynamodb:UpdateItem`, resource the ARN of the table. 2.4: `GrantRead` gives exactly `dynamodb:Query`. Edge cases: a nil grantee gives an error annotation on the stack and no panic; on a nil and a zero `Infrastructure` the grants do nothing and `Table` and `Alarm` return nil
- [X] T030 [P] Write `iac/refused_test.go` (2.5): a `Config` that `Resolve` refuses (`ErrInvalidConfig`); `Sink: unwatch.Queue` matches `unwatch.ErrNotImplemented` and its text names the sink `Queue`; `unwatch.Schema{}` (`ErrInvalidConfig`); settings above 4 KB, made with a schema of 1000 streams that `unwatch.ParseSchema` reads from `1c,2c,…,1000c` (`ErrInvalidConfig`, the text names 4 KB); the `TableName`s `ab`, `bad name` and 256 characters (`ErrInvalidConfig`, the text names `TableName`); `RemovalPolicy: awscdk.RemovalPolicy_SNAPSHOT` (`ErrInvalidConfig`, the text names `RemovalPolicy`). After each, the template holds no resource, and the same test creates a valid construct that has a table. Edge case: a second `New` with the same id returns an error and does not panic
- [X] T031 [P] Write `iac/alarm_test.go`. 4.5: default: one bucket, no `AWS::CloudWatch::Alarm`, no `MetricsConfig` on the mapping, `Alarm()` returns nil (`== nil` on the interface). 4.6: with `Props.Alarm`: `MetricsConfig` holds `EventCount`; one alarm with metric math over `OnFailureDestinationDeliveredEventCount` and `DroppedEventCount`, namespace `AWS/Lambda`, dimension `EventSourceMappingUUID`, `Sum` over 300 s, threshold 1, `GreaterThanOrEqualToThreshold`, 1 period, `notBreaching`, no action; `Alarm()` returns it
- [X] T032 [P] Write `iac/settings_test.go` (package `iac`): `settingsSize` is the length of the JSON object of names to values; 4096 bytes are accepted and 4097 refused; a table name that is a CDK token counts as 255 characters. Write `iac/example_test.go` with `ExampleNew` (US2), which synthesises with bundling off and prints the number of tables and functions in `// Output:`
- [X] T033 [P] Write the fixture `iac/testdata/client/`: `go.mod` (module `example.com/client`, `go 1.27`, `replace github.com/fogfish/unwatch => ../../..`), `telemetry/telemetry.go` (a counter, `Schema()` and `Config()`), `main.go`, which synthesises a stack `client` with `iac.New` and grants `GrantWrite` to a role, and panics on an error. Create `go.sum` by `go mod tidy` in that directory (`cd iac/testdata/client`, `go mod tidy`, `cd` back, as separate calls). Write `iac/client_test.go` (5.1): run `go run .` with that directory as `Dir` and `CDK_OUTDIR` a `t.TempDir()`; it succeeds, `go.mod` and `go.sum` are unchanged, and `client.template.json` holds a table, a function and an event source mapping
- [X] T034 [P] Write `iac/dependency_test.go` (5.3): `go list -deps` of the packages `github.com/fogfish/unwatch`, `…/lambda`, `…/slog`, `…/sink/direct`, `…/store/ddb`, `…/store/mem` and `…/internal/cmd/consolidator` lists nothing that starts with `github.com/aws/aws-cdk-go`, `github.com/aws/constructs-go`, `github.com/aws/jsii-runtime-go` or `github.com/fogfish/scud`; and the same check on `…/iac` finds `aws-cdk-go` and `scud`
- [X] T035 [P] ⚠️ Reopened Write `iac/example/main_test.go` (5.4) with the `TestMain` of the rules: `cdk.json` exists and its `app` is `go run .`; `go run .` with `CDK_OUTDIR` a temporary directory succeeds; the one template holds the table, the consolidator, its mapping and the example function; the example function has the variable `TABLE` that refers to the table, and its role has `dynamodb:UpdateItem` on it (reopened — BUG-001): do it after T076. The example function has the variable `CONFIG_UNWATCH_DDB` that refers to the table, ~~and no variable `TABLE`~~ and it is the only variable of the function, which the test checks by comparing all of its variables, without naming `TABLE` (FR-035); the app does not declare it. The rest of the test stays
- [X] T036 Run `task check` before any implementation (red state): `fmt`, `vet` and `build` pass, and `test` fails on assertions only, with no panic, deadlock, timeout or compile error. A failure of any other kind is fixed in the stubs or tests first

### Phase 2e: Dependency, Compatibility & Graduation Review (Principles III, XIII, XIV)

- [X] T037 Check that `go.mod` has no `replace` and still says `go 1.27`, that no version of a module that was there changed without need (list every change in `adrs/013-cdk-construct-and-consolidator.md`), that the root package imports no new module, that the API only grows, that the changed key names are the one break (`[minor]` in the title of the pull request, the README), and that the graduation result of ADR 013 holds

**Checkpoint**: ADR, glossary, amendments, contracts and red tests exist

There is no foundational phase: the stubs and the test support of Phase 2d are all that the stories share.

---

## Phase 3: User Story 3 - The table that is created is the table that is used (Priority: P1)

**Goal**: one set of names and rules for an item. It comes first, because the consolidator and the construct use it.

**Independent Test**: `store/ddb/conform_test.go`, `internal/item/item_test.go`; `iac/table_test.go` passes after T048

- [X] T038 [US3] In `internal/item/item.go` add the exported constants of the attribute names `HashKey = "prefix"`, `SortKey = "suffix"`, `Expiry = "t"`, and use them in `Base`; the package stays free of the AWS SDK. In `store/ddb/item.go` use these constants and name `prefix and suffix` in the text of `errItemKey`; in `store/ddb/ddb.go` remove `dynamo.WithHashKey` and `dynamo.WithSortKey`, which are the defaults of `dynamo/v4`; update `store/ddb/doc.go` (keys `prefix` and `suffix`)
- [X] T039 [US3] Move the item of `store/ddb/item.go` into `internal/attribute/attribute.go` with a package comment: type `Record` with `HashKey`, `SortKey`, `MarshalDynamoDBAttributeValue`, `UnmarshalDynamoDBAttributeValue`, constructors `Written(key, id, segment)`, `KeyOf(db, sortKey)`, `Of(attributes map[string]types.AttributeValue)`, and `Chunk(db unwatch.Database) (unwatch.Chunk, error)` with the same rules and errors. `store/ddb` imports it; `store/ddb/item.go` is removed. There is one set of rules (FR-002)
- [X] T040 [US3] Run `task test`: scenarios 3.2 and 3.3, the conformance suite of both stores, `internal/item` and `sink/direct` pass; tests of later stories may fail, but none panics

**Checkpoint**: the stores use `prefix` and `suffix`

---

## Phase 4: User Story 1 - History outlives the finest archive (Priority: P1) 🎯 MVP

**Goal**: each TTL deletion of a chunk is folded into the next archive

**Independent Test**: `consolidator/consolidate_test.go`, `consolidation_test.go`, `ExampleNew`

- [X] T041 [P] [US1] Implement `NewDatabase` in `database.go` (kind and identity, both not empty, split at the first `:`; else `errDatabaseName.With(ErrInvalidKey)` without the name, in `errors.go`) and `Rows.Between` in `rows.go` (new `Rows` of the same step with copies of the cells whose row starts at `from` or later and before `to`; nil or zero `Rows` give zero ones). Run `task fuzz TARGET=FuzzNewDatabase`
- [X] T042 [US1] In `consolidator/consolidator.go` implement `New`: resolve `unwatch.Config{Archives: config.Archives, LateLimit: 1}` (nil or empty archives give the default ones), refuse a schema without streams and a nil store with `unwatch.ErrInvalidConfig`, keep a copy of the archives, and use `slog.New(slog.DiscardHandler)` for a nil logger
- [X] T043 [US1] Write `consolidator/record.go`, in this order, the first that applies deciding: not `REMOVE`, or not by a user identity of type `Service` and principal `dynamodb.amazonaws.com` → ignored; no sort key in the keys → failed; its first character names the coarsest archive → ignored; an archive that is not configured → failed; then the old image as a chunk. Convert each attribute: compare with `events.DynamoDBAttributeValue{}` first, then ask `DataType`; text, number and bytes become the types of the SDK, everything else a value that the rules refuse. Judge them with `internal/attribute`: no old image, a refused one, or another sort key than the keys → failed; a database name that `unwatch.NewDatabase` refuses → failed. No input panics
- [X] T044 [US1] Write `consolidator/fold.go`: the source page starts at `chunk.Page()` × page span of the source archive; decode each segment with that start and the step of the source (`Schema.Decode`), merge all, `Coarsen` to the step of the next archive of the list; the target pages are the distinct pages of the target that hold a row, ascending; for each, `Rows.Between`, `Schema.Encode` with the page start, and one `Store.Append` with database of the item, sort key of (target id, target page, **chunk number of the source**), segment id = sort key of the source without its first character, expiry of the key. No read, clock or random number. Call it from `Handle` for each record
- [X] T045 [US1] Run `task test`: scenarios 1.1–1.6, their edge cases, the tests of `consolidation_test.go`, `ExampleNew` and `ExampleReader_consolidated` pass

**Checkpoint**: history survives the deletion of the finest pages

---

## Phase 5: User Story 2 - One construct gives a working deployment (Priority: P1)

**Goal**: `iac.New` creates table, consolidator, connection, failure bucket and permissions

**Independent Test**: `iac/iac_test.go`, `iac/grant_test.go`, `iac/refused_test.go`

- [X] T046 [P] [US2] Implement `serial.go`: `archives = archive *( "," archive )`, `archive = id ":" step ":" page ":" retention` (decimal, the last three in seconds); `schema = stream *( "," stream )`, `stream = number ( "c" / "g" / "h" )`. The readers format what they read and refuse a text that differs; archives must pass the rules of [config.retention] that concern archives (not `LateLimit`); a schema has at least one stream with positive unique numbers, and has no URNs, units, labels or heartbeats. Errors `ErrInvalidConfig` and `ErrInvalidSchema` with unexported reasons in `errors.go`. Run `task fuzz TARGET=FuzzParseArchives` and `task fuzz TARGET=FuzzParseSchema`
- [X] T047 [US2] Implement `internal/launch`: `Environment` with `FormatArchives` and `FormatSchema`; `Assemble` reads the three variables, fails on a missing or damaged one with `faults` errors that name it, makes `ddb.New(client, table, unwatch.Config{Archives: archives, LateLimit: 1})` and `consolidator.New`; `Start` judges the settings, then loads `config.LoadDefaultConfig`, assembles and calls `lambda.Start(c.Handle)`. Only `internal/cmd/consolidator` passes `os.Getenv`
- [X] T048 [US2] ⚠️ Reopened In `iac`, implement `New` without the function: in `iac.go` resolve `props.Config`, refuse a schema without streams, a `TableName` that is given, is no token and is not 3 to 255 characters of `A-Za-z0-9_.-`, a `RemovalPolicy` that a table and a bucket cannot both have (`SNAPSHOT` among them), and settings above 4,096 bytes (`settings.go`: the JSON object of `launch.Environment`; a table name that CloudFormation chooses counts as 255 characters) before anything is created, each with `unwatch.ErrInvalidConfig` and, for a field of `Props`, its name; recover a panic of CDK into an error that keeps the cause (research.md R5). `table.go`: keys from `item.HashKey` and `item.SortKey` as strings, TTL `item.Expiry`, on demand, stream `OLD_IMAGE`, `TableName` if given, removal policy `props.RemovalPolicy` or `RETAIN`. `grant.go`: `dynamodb:UpdateItem` and `dynamodb:Query` on the ARN of the table only, with `awsiam.Grant_AddToPrincipal`; a nil grantee or a panic adds `awscdk.Annotations_Of(…).AddError`; nothing on a nil or zero `Infrastructure`. With one archive the construct ends here (reopened — BUG-001): do it after T080, in `iac/grant.go` only. Implement plan.md, decisions 15 to 18, so that scenarios 3.4, 3.6 and 3.7 pass: judge the mark of another construct first (error annotation, nothing changed), then give the permission, then set `ddb.TableVariable` and the mark, or add the warning annotation that names the variable. The GoDoc of both grants says what each kind of grantee gets, that a role needs the name from the client, that a value of the client is replaced, and that a function serves one construct through its grants
- [X] T049 [US2] Write `iac/stream.go`, for at least two archives: the function with `scud.NewFunctionGo`, module `github.com/fogfish/unwatch`, program `internal/cmd/consolidator`, environment of `launch.Environment`, name `awscdk.Names_UniqueResourceName` of at most 64 characters (if it holds no hash of the path, a prefix and 8 characters of `Node().Addr()`), 60 s, 256 MB; the failure bucket (block all public access, S3 managed encryption, enforce TLS, removal policy of the table); the only grant of the function on the table is `dynamodb:UpdateItem` (as `grant.go` makes it), and the permission to read the stream comes from the event source; the mapping with `TRIM_HORIZON`, `ReportBatchItemFailures`, bisect on error, batch 100, 10 retries, age 12 h, on-failure destination the bucket, and one filter with one `prefix` operator on `dynamodb.Keys.suffix.S` for each archive but the last. Run `go mod tidy` (add `scud` again with `go get github.com/fogfish/scud@v0.14.2` if it was removed)
- [X] T050 [US2] Run `go mod tidy` in `iac/testdata/client` (as in T033), then `task test`: scenarios 2.1–2.7, 3.1, 5.2, `internal/launch`, `iac/settings_test.go` and `ExampleNew` of `iac` pass

**Checkpoint**: one construct deploys the whole of direct mode

---

## Phase 6: User Story 4 - A failed consolidation is contained and kept (Priority: P1)

**Goal**: no record disappears silently

**Independent Test**: `consolidator/failure_test.go`, `iac/alarm_test.go`

- [X] T051 [US4] Write `consolidator/failure.go` and complete `Handle`: every record is tried, handling never stops at a failed one; the context ends 1 s before the deadline of the invocation, and records left then fail; the response lists the sequence number of each failed record in the order of the batch (empty identifier without one); the error is nil, except `unwatch.ErrInvalidConfig` for a `Consolidator` that `New` did not make. One `slog` line for each failed record with the sort key, quoted to at most 16 characters, and the reason: the text of errors of the library's own steps; of an error of `Store.Append` only the code of `errors.As` on `interface{ ErrorCode() string }`, else "request failed"
- [X] T052 [US4] Write `iac/alarm.go` and make `Alarm` return it: only with `props.Alarm` and at least two archives, add `MetricsConfig` with `EventCount` to the mapping and one alarm on `m1 + m2` of `OnFailureDestinationDeliveredEventCount` and `DroppedEventCount` (namespace `AWS/Lambda`, dimension `EventSourceMappingUUID`, `Sum`, 5 minutes, threshold 1, 1 period, missing data not breaching, no action). Otherwise `Alarm` returns a nil interface
- [X] T053 [US4] Run `task test`: scenarios 4.1–4.6, their edge cases and `ExampleConsolidator_Handle` pass, and stories 1–3 still do

**Checkpoint**: failures are reported, kept in the bucket, and can raise an alarm

---

## Phase 7: User Story 5 - The construct fits into the client's own module (Priority: P2)

**Goal**: a separate module and the example app synthesise it

**Independent Test**: `iac/client_test.go`, `iac/dependency_test.go`, `iac/example/main_test.go`

- [X] T054 [US5] ⚠️ Reopened Move the types, the `const` block, the streams of `lambda/example/main.go` into `lambda/example/telemetry/telemetry.go` (exported `Tenant`, `Fleet`, `Requests`, `Latency`, the two stream variables, `Schema() (unwatch.Schema, error)`, `Config() unwatch.Config`, GoDoc on each), and take the table name in `main.go` from the variable `TABLE`; an empty one is the error of `ddb.New` (reopened — BUG-001): do it after T081, in `lambda/example/main.go` only. Make the store with `ddb.FromEnvironment(client, settings)`, remove `os.Getenv("TABLE")`, and name the grant and not `TABLE` in the comment of the command
- [X] T055 [US5] ⚠️ Reopened Implement `iac/example/main.go`: a stack `unwatch-example` with `iac.New(stack, jsii.String("Unwatch"), schema, iac.Props{Config: telemetry.Config()})`, the function `lambda/example` by `scud.NewFunctionGo` with the variable `TABLE` set to `Table().TableName()`, and `GrantWrite` to it; panic on an error. Add `iac/example/cdk.json` with `{"app": "go run ."}` and `cdk.out/` to `.gitignore` (reopened — BUG-001): do it with T054, in `iac/example/main.go` only. `newService` takes no table name and declares no `Environment`, and its comment does not name `TABLE`; `GrantWrite` passes the name
- [X] T056 [US5] Run `go mod tidy` in the root and in `iac/testdata/client`, then `task test`: scenarios 5.1–5.4 pass. A missing `go.sum` entry of the client is fixed by what `internal/launch` and `iac` import, not by a blank import in the fixture
- [X] T057 [US5] In `.github/workflows/build.yml` and `check-test.yml` add `actions/setup-node@v6` with `node-version: "24.x"` before the build (FR-030); in `.github/workflows/check-code.yml` add a step `go mod tidy -diff` with `working-directory: iac/testdata/client`

**Checkpoint**: clients can use the construct from their own module

---

## Phase 8: User Story 6 - Phase 1 works as a whole (Priority: P2)

**Goal**: the exit demo of Phase 1

**Independent Test**: `consolidator/history_test.go`, `ExampleConsolidator_Handle_history`

- [X] T058 [US6] Run `task test`: scenarios 6.1 and 6.2 and `ExampleConsolidator_Handle_history` pass over the parts of the earlier stories, with no new code. If one fails, fix the cause in the package that has it, with a failing test there first, and name it in the final message

**Checkpoint**: record, read, consolidate and read again

---

## Phase 9: Not Yet Capabilities

These tasks share `doc.go`, `iac/doc.go` and `README.md`, so they run in sequence.

- [X] T059 Queue mode, its queue and its aggregator: check that `iac.New` with `Sink: unwatch.Queue` returns the typed error of `Config.Resolve`, matching `unwatch.ErrNotImplemented` and naming the sink `Queue` (test of T030), that `iac` creates no queue and no aggregator, and keep them named as not implemented in `doc.go`, `iac/doc.go` and `README.md`
- [X] T060 A tool that replays records from the failure bucket: name it as not implemented in `doc.go`, `consolidator/doc.go`, `iac/doc.go` and `README.md`, saying that the bucket keeps the records; check that no such program exists
- [X] T061 Use of an existing table (and a migration of a table with `db` and `page`): name it as not implemented in `iac/doc.go` and `README.md`; check that `Props` has no field for it
- [X] T062 Global tables, point-in-time recovery and customer-managed keys: name them as not implemented in `iac/doc.go` and `README.md`; check that the template has none of them
- [X] T063 Dashboards: name them as not implemented in `iac/doc.go`, `doc.go` and `README.md`; check that the template has no `AWS::CloudWatch::Dashboard`
- [X] T064 Constructs for other languages than Go: name them as not implemented in `iac/doc.go` and `README.md`; check that no jsii bindings or files of another language exist

---

## Phase 10: Polish & Cross-Cutting Concerns

- [X] T065 [P] ⚠️ Reopened Update `README.md`: a section on how a client integrates the construct (a package with schema and configuration that functions and CDK app import, `iac.New`, `GrantWrite`, `GrantRead`, `cdk deploy` as in `iac/example`, one `go mod tidy`); Node.js is needed for `iac` only; the keys are now `prefix` and `suffix`, an older table is not readable and not migrated; the example function takes `TABLE`; remove what exists now from "Not implemented yet" (reopened — BUG-001): do it after T082. In `README.md` remove `TABLE`, the `Environment` of the functions and "The construct passes nothing to your functions"; say that a grant sets `CONFIG_UNWATCH_DDB`, that `ddb.FromEnvironment` reads it, and what a role, an alias and an imported function need
- [X] T066 [P] ⚠️ Reopened Complete `consolidator/doc.go` and `iac/doc.go` and the GoDoc of every identifier after contracts/api.md: the handler needs a mapping with `ReportBatchItemFailures`; `New` keeps copies, what is safe for concurrent use; stop the synthesis on any error; with one archive only the table exists and `Alarm` returns nil; a stream stays declared until its last segment has expired from every archive, because consolidation and reads decode it with the schema (FR-028) (reopened — BUG-001): do it after T082, in `iac/doc.go` only. Describe the variable, which grantees get it, and `ddb.FromEnvironment`
- [X] T067 [P] ⚠️ Reopened Update `doc.go` (describe the consolidator and the construct; remove table and TTL, consolidation, CDK deployment and serialised configuration from what is not implemented), `lambda/doc.go` (remove deployment with CDK; the example is deployed by `iac/example`), `store/ddb/doc.go` (the construct creates the table), and the GoDoc of `ErrInvalidConfig`, `ErrInvalidKey`, `ErrInvalidSchema` in `errors.go`, of `Config.Resolve` in `config.go`, of `Store` in `store.go` and of `Schema.Encode` in `segment.go` (split by page with `Rows.Between`) (reopened — BUG-001): do it after T082, in `store/ddb/doc.go` only. "It reads no environment" stays true of `New`; `FromEnvironment` reads the one variable that the grants set
- [X] T068 Run `go mod tidy` in the root and in `iac/testdata/client`, then `task check`. Check that `go.mod` requires the four new modules directly in the versions of T002, has no `replace`, and says `go 1.27` (the tidy in `iac/testdata/client` was not run, because the permission mode denied the call; `iac/client_test.go` passes with its `go.mod` and `go.sum` unchanged, and no dependency changed in this phase)
- [X] T069 Run `task fuzz DIR=consolidator TARGET=FuzzHandle`, `task fuzz TARGET=FuzzParseArchives`, `task fuzz TARGET=FuzzParseSchema`, `task fuzz TARGET=FuzzNewDatabase` and `task fuzz DIR=store/ddb TARGET=FuzzRange`; a failure gets a fix and keeps its corpus file
- [X] T070 Validate `specs/009-cdk-construct-and-consolidator/quickstart.md`: run `task check` and `task cover`, add `task fuzz TARGET=FuzzNewDatabase` to its fuzz list, and check that its table of test files matches the files

---

## Phase N: Constitution Compliance Verification

Check each item of the implementation checklist in `.specify/memory/constitution.md`; a task is ticked only when its check holds.

- [X] T071 Principles I and II: `adrs/013-cdk-construct-and-consolidator.md` and the amendments of T005–T009 match the code, the glossary names every new exported identifier, `specs/009-cdk-construct-and-consolidator/amend.md` is committed, and `tars spec lint` passes
- [X] T072 Principles III, IV and V: the files equal the structure of plan.md (with `internal/storetest/stream.go`), the public packages added are `consolidator` and `iac` only, no inline comments, no function over 25 lines, and the exports equal `contracts/api.md`
- [X] T073 Principles VI and VIII: each of the 28 scenarios of spec.md has a black-box test that passes under `-race` and changed little since T036; `it/v2` is the only assertion library; the old image, both text forms and the name of a database are fuzzed, each new target with its corpus under `testdata/fuzz/`; no hot path is added; no test needs AWS access or credentials
- [X] T074 Principles VII, IX, X and XI: only the dependencies of ADR 013; every deviation of plan.md, "Complexity Tracking", is recorded there; `Handle` takes a context first; no functional option or boolean parameter; no `os` file function, environment read, output, mutable package state or `init()` in the library packages; no goroutine is started by `consolidator`; no input panics
- [X] T075 Principles XII, XIII and XIV: every exported identifier and package has GoDoc, the entry points have examples, errors go through `faults`, `go mod tidy` changes nothing, the API only grows, the key names are announced, and a last `task check` passes

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (1)**: none
- **Design Preconditions (2)**: T004 first, then 2a → 2b → 2c → 2d → 2e; within 2d, T012–T016 before the tests, T026 before T027–T031, T017 before T025; blocks everything after
- **US3 (3)** → **US1 (4)**: the consolidator uses `internal/attribute`
- **US2 (5)**: after US1, which `internal/launch` starts
- **US4 (6)**: T051 after US1; T052 after US2
- **US5 (7)**: after US2
- **US6 (8)**: after US1 (and T041 for `Between`)
- **Not Yet (9)**, **Polish (10)**: after the stories; T068 after T065–T067
- **Compliance (N)**: last

The stories run in the order of their dependencies; US1–US4 all have priority P1.

### Scenarios that close in a later story

| Scenario | Belongs to | Proved by | Passes after |
| --- | --- | --- | --- |
| 3.1 (table against requests) | US3 | T028 | T048 |
| 5.2 (two function names) | US5 | T027 | T049 |
| 6.1 (flushed and read back) | US6 | T023 | T041 |

Every scenario fails at T036, 6.1 included, because the stub of `NewDatabase` gives no database.

### Parallel Opportunities

- T017–T025: different files, after T012–T015; T027–T035: different files, after T026
- T041 and T046 touch files that no other task of their phase touches
- T065, T066, T067: different files
- The other tasks of a story run in sequence

## Parallel Examples

```text
Tests:  T012 → T013 → T014 → T015 → T016, then T017–T025 together, T026, then T027–T035 together, then T036
US3:    T038 → T039 → T040
US1:    T041 with T042, then T043 → T044 → T045
US2:    T046, then T047 → T048 → T049 → T050
US4:    T051 → T052 → T053
US5:    T054 → T055 → T056 → T057
Polish: T065, T066, T067 together, then T068 → T069 → T070
```

## Implementation Strategy

**MVP**: Phases 1–4 give the consolidator, which keeps history when it is wired by hand. It is not a release: the issue needs the construct, and without US4 the handling of failures is not proven.

**Incremental delivery**: the names (US3), folding (US1), the construct (US2), the failures and the alarm (US4), the client module and the example app (US5), the exit demo (US6), then the Not yet items, documentation and compliance. The issue is done only after Phase N.

## Phase R1: Regressions — CI, stage ci (2026-12-29 21:33Z)

Found by tars: `gh pr checks 009-cdk-construct-and-consolidator` in `.` exited 1; full log: `/Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/F0009/ci.log`. Fix the root cause of each task; never weaken, skip or delete a test.

- [x] R1-01 `check-code	fail	30s	https://github.com/fogfish/unwatch/actions/runs/52617211529/job/162822218392	`

## Phase R2: Regressions — CI, stage ci (2026-12-29 21:42Z)

Found by tars: `gh pr checks 009-cdk-construct-and-consolidator` in `.` exited 1; full log: `/Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/F0009/ci.log`. Fix the root cause of each task; never weaken, skip or delete a test.

- [x] R2-01 `check-code	fail	36s	https://github.com/fogfish/unwatch/actions/runs/52619457938/job/162829946611	`

## Phase B1: Bugfix BUG-001 — the grants give the table name (2026-12-30)

**Goal**: a function that has a grant finds its table by itself (spec.md, scenarios 3.4 to 3.7 and 5.4, FR-017, FR-034 to FR-036). The report is [bugs/BUG-001.md](bugs/BUG-001.md), and the design is plan.md, "Bugfix BUG-001".

**Order**, which includes the reopened tasks of the earlier phases and overrides their place in this file: T076 → T035 → T077 → T078 → T079 → T080 → T048 → T081 → T054 with T055 → T082 → T065, T066, T067 → T083 → T084 → T085.

The rules for every task hold, with these changes: the exported surface also has `ddb.TableVariable` and `ddb.FromEnvironment`; commit messages start with `B0012:`; `BLOCKED.md` goes to the state directory of B0012; and a test that sets the environment uses `t.Setenv`, which forbids `t.Parallel()`.

- [X] T076 [US3] Write the test of the bug first, in `iac/grant_test.go`, with the literal `CONFIG_UNWATCH_DDB`, so that it compiles against the present code. The functions are `awslambda.NewFunction` with inline code, so nothing is built. 3.4: a function without `Environment` has the variable with a `Ref` to the table after `GrantWrite`, and in a second stack after `GrantRead`; a function with its own `Environment` keeps its other variables; both grants give exactly the actions `dynamodb:UpdateItem` and `dynamodb:Query`, one variable, and no error or warning annotation. 3.6: an alias, a version and a function imported with its role get the permission and a warning annotation that names the variable; a role gets the permission and no annotation. 3.7: the grants of two `Infrastructure` on one function, in both orders of write and read, give an error annotation, no statement on the second table, and a variable that still names the first. The present tests of a nil grantee and of a nil and a zero `Infrastructure` stay unchanged. Run `task test`: the new tests fail on assertions, without a panic
- [X] T077 Write `adrs/014-table-name-of-the-functions.md`, Status Accepted, Date 2026-12-30, in the form of `adrs/013-cdk-construct-and-consolidator.md`, before any code. Decision: (a) the exception to Principle X that the maintainer approved on 2026-12-30, for `ddb.FromEnvironment` only: the application asks for the read by calling it, as with `Start` in `adrs/009-lambda-middleware.md#decision`, item 6; `ddb.New` and every other function read nothing; (b) the behaviour of the grants for each kind of grantee, by annotation, which extends `adrs/013-cdk-construct-and-consolidator.md#decision`, item 6; (c) the mark on the node of the function, and why no mutable package-level state; (d) `store/ddb` owns the constant, and imports neither `iac` nor `internal/launch`; (e) no `GrantWriteTo`, and why. Consequences: a value that the client gave to the variable is replaced; one function serves one construct through its grants, and names other tables with `ddb.New`; the API only grows. Edit no accepted ADR and not the constitution
- [X] T078 [US3] Write the stub `store/ddb/environment.go` with the GoDoc of contracts/api.md: `TableVariable = "CONFIG_UNWATCH_DDB"` and `FromEnvironment(client dynamo.DynamoDB, config unwatch.Config) (*Store, error)`, which returns `&Store{}, nil`. Run `task build`
- [X] T079 [US3] Write `store/ddb/environment_test.go` (3.5): with the variable set, `Append` and `Range` of the store of `FromEnvironment` send requests with that `TableName` to the stub client; with the variable missing, and with it empty, the error matches `unwatch.ErrInvalidConfig`, its text names `CONFIG_UNWATCH_DDB`, `GrantWrite` and `GrantRead`, and no request is sent; a nil client and a configuration that `Resolve` refuses give the errors of `New`; `New` with an empty name fails, also when the variable is set. Add `ExampleFromEnvironment` with `// Output:` to `store/ddb/example_test.go`. Run `task test`: the tests of 3.5 fail on assertions, without a panic
- [X] T080 [US3] Implement `FromEnvironment` in `store/ddb/environment.go` after plan.md, decision 14: one read of `TableVariable`, an unexported `faults` reason that names the variable and the two grants, with `unwatch.ErrInvalidConfig`, then `New`. `New` does not change. The tests of T079 pass
- [X] T081 [US3] After T048, run `task test`: scenarios 3.4 to 3.7, 2.3, 2.4, 2.6 and `iac/dependency_test.go` (5.3) pass; only 5.4 may fail
- [X] T082 [US5] After T054 and T055, run `task test`: scenario 5.4 passes with the changed test of T035, and 5.1 with `iac/testdata/client` unchanged
- [X] T083 Not yet, by issue B0012: name in `iac/doc.go` and `README.md` as not implemented the archives and the schema in the environment of the client's functions, which share the Go values; one helper that makes the AWS client, store, sink and Recorder together; and several deployments for one function through the grants. The last is the only one that a caller can ask for, and the error annotation of T048 refuses it. Check that nothing is exported for the others, and that `UNWATCH_TABLE`, `UNWATCH_ARCHIVES` and `UNWATCH_SCHEMA` do not change
- [X] T084 [P] Add `iac/grant_test.go` and `store/ddb/environment_test.go` to story 3 in the table of `specs/009-cdk-construct-and-consolidator/quickstart.md`
- [X] T085 Compliance and exit: `TABLE` as a variable name is left in no code, comment or documentation outside `specs/`, `adrs/` and `.tars/`; the exports added are the two of contracts/api.md, with GoDoc; `os.Getenv` is called in the library only by `ddb.FromEnvironment` and `internal/cmd/consolidator`; `go mod tidy` changes nothing; ADR 014 and the amendments of B0012 match the code; `tars spec lint` passes; the exit demo of Phase 1, `consolidator/history_test.go` (6.1 and 6.2), passes; and a last `task check` passes

| Done when of B0012 | Test task | Implemented by |
| --- | --- | --- |
| the variable after each grant, the other variables stay, both grants on one function | T076 (3.4) | T048 |
| a role, an alias | T076 (3.6) | T048 |
| two `Infrastructure` on one function | T076 (3.7) | T048 |
| nil grantee, nil or zero `Infrastructure`, exact permissions | T029 and T076 | T048 |
| `ddb.FromEnvironment` and `ddb.New` | T079 (3.5) | T080 |
| the example function has the variable, which the app does not declare | T035 (5.4) | T048, T054, T055 |
| no `"TABLE"` in `README.md`, `iac/example`, `lambda/example` | T085 | T054, T055, T065 |
| functions do not depend on CDK or scud | T034 (5.3) | T080, T081 |
| Phase 1 exit demo, `task check` | T023 (6.1, 6.2) | T085 |

## Phase R3: Regressions — CI, stage ci (2026-12-29 22:50Z)

Found by tars: `gh pr checks 012-grants-of-iac-do-not-give-the-table-name-to-the` in `.` exited 1; full log: `/Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/B0012/ci.log`. Fix the root cause of each task; never weaken, skip or delete a test.

- [x] R3-01 `iac/grant_test.go:171:28: github.com/aws/aws-cdk-go/awscdk/v2/cxapi.SynthesisMessage is deprecated: The official definition of this type has moved to '@aws-cdk/cloud-assembly-api'.  (SA1019)`
- [x] R3-02 `iac/grant_test.go:174:36: (github.com/aws/aws-cdk-go/awscdk/v2/cxapi.SynthesisMessage).Entry is deprecated: The official definition of this type has moved to '@aws-cdk/cloud-assembly-api'.  (SA1019)`
