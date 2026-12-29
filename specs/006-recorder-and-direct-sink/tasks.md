---

description: "Task list for the Recorder and the direct sink (F0006)"
---

# Tasks: Recorder and Direct Sink

**Input**: Design documents from `specs/006-recorder-and-direct-sink/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/api.md, quickstart.md, amend.md

**Normative source**: read with one call, `tars spec show write.recorder write.binding write.direct storage.chunk storage.page storage.port arch.failure config.freshness`. Where a document of this feature and a block differ, the block wins.

**Tests**: required (constitution, Principles VI and VIII). Every test is written before the code it tests, compiles, and fails on an assertion.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an open task)
- **[Story]**: the user story of spec.md (US1–US5). As the constitution asks, the tests of all stories are written in Phase 2d and carry no label; their GoDoc names the scenario
- Paths are relative to the repository root

## Rules for every task

- Build, test and benchmark only through `task` (`task build`, `task test`, `task cover`, `task check`, `task bench`). Run them in the foreground. Tick a task only after its check has passed. No module is added.
- Write files with the file tools, not with shell heredocs.
- Every new `.go` file starts with the MIT license header that `errors.go` has.
- No inline or block comments; only GoDoc comments. Functions have at most 25 lines. No `TODO`, no `t.Skip`. Methods have value receivers; pointer receivers only for types that change in place (`Recorder`, `direct.Sink`, `Rows`, the stores of `internal/storetest` and the clock of a test).
- Nothing public is exported beyond `specs/006-recorder-and-direct-sink/contracts/api.md`.
- The root package never imports `sink/direct` or the AWS SDK. `sink/direct` imports no SDK either.
- Tests use `github.com/fogfish/it/v2` only, are in an external test package (`unwatch_test`, `direct_test`, `item_test`, `storetest_test`), call `t.Parallel()` on the outer test only, and carry the GoDoc line `// Scenario X.Y from specs/006-recorder-and-direct-sink/spec.md` when they prove a scenario.
- Time of samples comes from `Config.Clock`, controlled by the test. Time limits, hanging stores, parallelism and goroutine leaks are tested inside `synctest.Test` of `testing/synctest`. No test sleeps in real time or needs a network or credentials.
- No stub and no unfinished code may make a test panic or deadlock: inside a bubble, call `synctest.Wait` and then assert on what the store observed; do not receive from a channel that only finished code would send on.
- Package `unwatch_test` already has `seed`, `quickly()` and `clock(h, m, s)` in `rows_test.go`, `day`, `exampleTime` (2026-12-28 09:05:20 UTC) and `defaultArchives()` in `slot_test.go`, and a fixture variable named `errors`, so import the standard package as `stderrors "errors"`.
- The specification changes only through `tars spec amend`; write the files of the amendments under `/Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/F0006/`.
- Commit messages start with `F0006:`.

## Done when → test task

| Done when of the issue | Test task, written first | Implemented by |
| --- | --- | --- |
| Nothing is written before `W` has passed, and a flush after it writes one segment per database and page | T013 (scenarios 1.1, 1.2) | T035–T037 |
| A sample bound to two databases is recorded once in each, a nested binding replaces the outer one, and an unbound sample without a default is dropped and counted | T015 (scenarios 2.1, 2.2, 2.4) | T029, T036, T039 |
| An update that fails after it was applied is resent with the same id and is not counted twice, and the other updates of that flush are not resent | T016 (scenario 3.1), T020 | T041 |
| A flush ends within `FlushTimeout` against a store that hangs, and its data is kept | T017 (scenario 3.4) | T042 (the limit), T041 (the data) |
| Beyond the memory cap the oldest rows are dropped and counted | T018 (scenarios 4.1, 4.2) | T045 |
| A chunk that approaches 1 KB makes the next update use the next chunk | T022 (scenario 5.1) | T048, T049 |
| Tests use a controlled clock and pass under the race detector | T013 (the clock), T026 (red first) | T060 |
| `task check` passes | T026 (red first) | T034, T038, T040, T043, T047, T050, T060, T066 |

## Not yet → task

The command that asked for this list wants a typed "not implemented" error naming the capability for every item. Such an error exists where the public API lets a caller ask for the capability: queue mode, through `Config.Sink`. The other items have no function or field in `contracts/api.md` through which a caller could ask, and adding one only to return an error would extend the public API beyond the issue (spec.md, Assumptions; plan.md, Assumptions made in this step). They stay absent, are named as not implemented, and are checked.

| Not yet of the issue | Task | What a caller sees |
| --- | --- | --- |
| The queue sink | T051 | `ErrNotImplemented` that names queue mode, from `NewRecorder` and `direct.New` |
| The carrier sink | T052 | nothing can be asked for it; named as not implemented |
| `Drain` and `Absorb` | T053 | nothing can be asked for it; named as not implemented |
| The explicit database of the slog handler | T054 | nothing can be asked for it; named as not implemented |
| The Lambda middleware | T055 | nothing can be asked for it; named as not implemented |

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: a green starting point

- [X] T001 Run `task check` before any change; it passes. Read `.specify/memory/constitution.md`, `adrs/001-system-architecture.md`, `adrs/003-rows-aggregation.md`, `adrs/004-segment-format.md`, `adrs/005-configuration-and-page-keys.md` and `adrs/006-store-port-and-dynamodb.md`, which plan.md names as binding

---

## Phase 2: Design Preconditions

**⚠️ CRITICAL**: no implementation starts before this phase is complete

### Phase 2a: Domain Vocabulary & Glossary (Principle II)

- [X] T002 Amend [arch.glossary]. Print it with `tars spec show arch.glossary`; base the new block on the last version printed (the one of F0005, which holds all earlier terms), keep every row, and write it, bookmark `<a id="arch.glossary"></a>` first, to `arch.glossary.md` in the state directory. Add rows, each with its definition and Go identifier: recorder (`Recorder`, `NewRecorder`); record (`Recorder.Record`); flush, and its three calls (`Recorder.Flush`, `Recorder.FlushIfDue`, `Recorder.FlushIfEveryCall`); binding (`WithDatabase`); default database (`Config.DefaultDatabase`); sender, what a sink implements (`Sender`, `Sender.Send`); delivery, a segment on its way to a page (`Delivery`); kept segment, a delivery that did not arrive (result of `Sender.Send`); self-metrics (`Drops`, `Recorder.Drops`, its five fields); memory cap (`Config.MemoryCap`); clock (`Config.Clock`); direct sink (`direct.Sink`, `direct.New`); environment name (argument of `direct.New`); flush counter. Run `tars spec amend arch.glossary --issue F0006 --why "Principle II: the glossary names the terms and identifiers of the Recorder and the direct sink" --file …/arch.glossary.md`, then `tars spec lint`

### Phase 2b: Public API Contract Design (Principle IX)

- [X] T003 Amend [arch.nfr]: print it with `tars spec show arch.nfr`, base the new block on the last version printed (the one of F0005), keep every bullet, and write it to `arch.nfr.md` in the state directory. Add: `Recorder.Record` is a hot path and a sample whose row and bucket exist allocates no memory; at most `Config.MemoryCap` rows wait in a `Recorder` to be sent, a running flush holds at most as many again, and the direct sink remembers at most `MemoryCap` pages; `Recorder` and `direct.Sink` change in place and are safe for concurrent use; only a due flush and `Send` start goroutines, `Send` at most 16, and none outlives its flush, which replaces the sentence that the package starts no goroutine; a flush ends within `FlushTimeout` when the store respects its context. Run `tars spec amend arch.nfr --issue F0006 --why "the Recorder adds a hot path, resource bounds and goroutines" --file …/arch.nfr.md`, then `tars spec lint`
- [X] T004 Amend three more blocks, each printed with `tars spec show` first, written whole with its bookmark to a file of its own in the state directory, then applied with `tars spec amend ID --issue F0006 --why … --file …`: [config.source] adds `MemoryCap` (default 10,000 rows) and `Clock` (nil is `time.Now`), and says that `DefaultDatabase` belongs to one function and is not shared; [storage.page] says that the flush counter of the Recorder's segment id starts at the clock's Unix nanoseconds, so a restarted process repeats no id; [write.recorder] (base it on the version in `specs/006-recorder-and-direct-sink/amend.md`) says that `Invalid` also counts a sample recorded while the clock shows a time that has no page, and that the rows a running flush is sending do not count against the memory cap until they are kept again. Run `tars spec lint`
- [X] T005 Check `specs/006-recorder-and-direct-sink/contracts/api.md` and `data-model.md` against the blocks, read with `tars spec show write.recorder write.binding storage.chunk storage.page arch.glossary arch.nfr`. The contract is the agreed API; correct it before any code if it disagrees. Correct also what still counts rows in flight against the memory cap (plan.md, decision 4; spec.md, FR-016): in `data-model.md` the row `held` of "Recorder", the rule "Overflow" and the diagram "Flush"; `research.md` R4; in `contracts/api.md` the GoDoc of `MemoryCap` and the guarantee "Memory"

### Phase 2c: External Interface Design (Principle VII)

- [X] T006 Write `adrs/007-recorder-and-direct-sink.md` with Status Accepted, Date, Context, Decision and Consequences, from research.md R1–R10: the `Sender` interface and `Delivery`; `NewRecorder(config, schema, sender)` and the three new `Config` fields; layers and the cap that counts the waiting rows, not those in flight; one flush at a time; the segment id and its counter; the choice of chunk; 16 goroutines joined by `Send` and the time limit set by the Recorder; tests with `Config.Clock` and `testing/synctest`; and why the graduation criteria of ADR 001 are not newly met (plan.md, "Graduation"). No new dependency

### Phase 2d: Acceptance Test Design (Principle VIII)

Stubs and the observing store first (T007–T010), then the tests. One test for each of the 29 scenarios of spec.md, and an example for each story. Every test function and every example has at least one assertion that the stubs get wrong: where the expected result is "nothing happens", the same test also asserts what happens afterwards.

- [X] T007 Write compiling stubs of the root contract, returning zero values: in `config.go` the fields `MemoryCap int`, `DefaultDatabase Database` and `Clock func() time.Time` with their GoDoc (if the fields of `Config` carry struct tags, `DefaultDatabase` and `Clock` are excluded with `-`); `binding.go` with `func WithDatabase(ctx context.Context, databases ...Database) context.Context` returning `ctx`; `sender.go` with `type Sender interface { Send(ctx context.Context, deliveries []Delivery) (kept []Delivery, err error) }` and `type Delivery struct { Database Database; Slot Slot; Segment []byte; Key PageKey; ID SegmentID }` (unexported fields come with the code that needs them); `drops.go` with `type Drops struct { Invalid, Undeclared, Unbound, Late, Overflow uint64 }`; `recorder.go` with `type Recorder struct{}`, `NewRecorder(config Config, schema Schema, sender Sender) (*Recorder, error)` returning `&Recorder{}, nil`, `Record(ctx, samples ...Sample)` doing nothing and `Drops()` returning `Drops{}`; `flush.go` with `FlushIfDue(ctx) (wait func())` returning a function that does nothing, `FlushIfEveryCall(ctx)` doing nothing and `Flush(ctx) error` returning nil
- [X] T008 Write stubs in `sink/direct/direct.go` and `sink/direct/doc.go` (package `direct`): `type Sink struct{}`, `func New(store unwatch.Store, environment string, config unwatch.Config) (*Sink, error)` returning `&Sink{}, nil`, `func (*Sink) Send(ctx context.Context, deliveries []unwatch.Delivery) ([]unwatch.Delivery, error)` returning `nil, nil`; the package comment has its purpose and a minimal usage snippet. In `internal/item/item.go` add `func Base(db unwatch.Database, expiry time.Time) int` returning 0
- [X] T009 Write `internal/storetest/observe_test.go` (package `storetest_test`) and a stub `internal/storetest/observe.go`: `type Update struct { Key unwatch.PageKey; ID unwatch.SegmentID; Segment []byte }`; `type Plan func(ctx context.Context, update Update) (apply bool, err error)`; `func Observe(store unwatch.Store) *Observer`, itself an `unwatch.Store`; `(*Observer) Script(plan Plan)`; `(*Observer) Updates() []Update` (every `Append` attempt in order of arrival, bytes copied); `(*Observer) Peak() int` (the most `Append` calls running at once). Tests: without a plan `Append` and `Range` pass through; with a plan the observed store is written only if `apply` is true, a non-nil `err` is returned with size 0, and nil returns the result of the store; a plan may block on a channel or on `ctx.Done()`; `Updates` and `Peak` under concurrent calls
- [X] T010 Implement `internal/storetest/observe.go` so that `observe_test.go` passes, and update the package comment in `internal/storetest/doc.go`
- [X] T011 [P] Add to `config_test.go`: `Resolve` fills `MemoryCap` 10,000 for zero and keeps a set value; a negative one is `ErrInvalidConfig` with `MemoryCap` in the text; `DefaultDatabase` is kept; a nil `Clock` stays nil and a set one is kept (compare the time it returns); resolving twice gives an equal result for a nil `Clock`
- [X] T012 [P] Add to `internal/item/item_test.go`: `Base` of `tenant:acme` and `time.Unix(1798624800, 0)` is 32, and `Size` of a chunk is `Base` plus, for each segment, the length of its id and of its bytes (75 for the example item with one 35-byte segment)
- [X] T013 Write `recorder_test.go`. Helpers for the root tests: declared streams (a counter, a counter with labels, a gauge, a histogram) and their schema, reusing fixtures of the package where they exist; a controlled clock, safe for concurrent use, with `now`, `advance` and `set`, starting at `exampleTime`; a fixture that joins `storetest.NewMemory`, `storetest.Observe`, `direct.New` and `unwatch.NewRecorder` on one `Config`; a function that reads the store with `Range` and decodes the segments with the schema into values by database, row and stream. Scenarios: 1.1 samples at one time, `FlushIfDue` before the oldest is older than `W`: no update, and after the clock passes `W` the next due flush writes them; 1.2 samples of two databases (bound with `WithDatabase`), one of them in two pages, a due flush after `W`: exactly three updates, one for each database and page, decoding to the recorded counter, gauge and histogram values (Done when 1); 1.3 a second due flush with nothing new sends nothing. Also SC-001: with a sample each second for three minutes across the start of a page, and a due flush before each, there is one update for each flush and two only for the flush that crosses the page
- [X] T014 Add to `recorder_test.go`: 1.4 with `FlushInterval: unwatch.EveryInvocation`, `FlushIfDue` writes nothing and `FlushIfEveryCall` writes everything before it returns; 1.5 with an interval above 0, `FlushIfEveryCall` sends nothing and a later `Flush` does; 1.6 `Flush` writes samples younger than `W` before it returns; 1.7 in a bubble, a due flush blocked by the plan: `Record` returns while it is blocked, `wait` may be called twice, and after release a later flush writes the new samples, each exactly once; 1.8 in a bubble, 40 databases with a plan that blocks: `Peak` is 16 after `synctest.Wait`, and all 40 are written after release. Edge cases: the oldest sample exactly `W` old is not due, one nanosecond older is; a cancelled or nil context does not stop `Record`; `Flush` with a cancelled context writes nothing, returns an error that matches `context.Canceled`, and keeps the data for the next flush; `Flush` called while a due flush is blocked sends what the running one leaves behind, and no sample goes out under two ids; `FlushIfDue` never returns nil, also with nothing to do
- [X] T015 [P] Write `binding_test.go` (Done when 2): 2.1 a request bound to two databases, one sample: each holds it once; 2.2 a nested binding replaces the outer one, and samples recorded with the outer context still go to the outer databases; 2.3 with `DefaultDatabase`, an unbound sample goes to the default and a bound one only to the bound database; 2.4 without a default an unbound sample is dropped, `Drops().Unbound` is 1 and the next flush holds only the bound samples; 2.5 goroutines of different databases record at the same time and each database holds exactly its own. Edge cases: a database named twice receives the sample once; a zero database is ignored; a binding that names no database, also inside another binding, leaves the request unbound, so only the default applies; changing the slice given to `WithDatabase` afterwards changes nothing
- [X] T016 [P] Write `failure_test.go`, scenarios of the failing store: 3.1 (Done when 3) a plan that applies one update of a flush of three and then returns an error: `Flush` returns an error that matches it with `errors.Is`, the next flush sends only that update with the same page key, id and bytes, and the decoded store counts each sample once; 3.2 a kept segment and newer due samples of the same page: the kept one is sent unchanged and the newer ones as a segment with another id; 3.3 a kept segment and newer samples that are not older than `W`: `FlushIfDue` sends only the kept segment
- [X] T017 Add to `failure_test.go`, in bubbles: 3.4 (Done when 4) a plan that blocks until `ctx.Done()` and 40 databases: `Flush` returns after exactly `FlushTimeout` of bubble time with an error that matches `context.DeadlineExceeded`, at most 16 updates were attempted, and a later flush to a working store writes all the data once; 3.5 a store that always fails: `Record`, `FlushIfDue` with its `wait` and `FlushIfEveryCall` neither panic nor report anything, `Flush` returns the cause, and after the store recovers everything is there; 3.6 a context with a deadline earlier than `FlushTimeout`: the flush ends at that deadline and keeps its data
- [X] T018 [P] Write `memory_test.go`: 4.1 (Done when 5) `MemoryCap: 3`, rows of 5 successive minutes, then `Flush`: the store holds the 3 newest and `Drops().Overflow` is 2; 4.2 a kept segment with the oldest rows, newer rows beyond the cap: the segment is dropped as a whole and `Overflow` grows by the number of its rows. Edge cases: a row and a kept segment that are equally old, the row goes first; while a segment is being sent (blocked plan), rows recorded meanwhile stay, up to the whole cap, and leave it untouched, and when it fails and is kept the cap applies to it again and it is dropped first; `Drops` never goes down and reading it does not reset it
- [X] T019 Add to `memory_test.go`: 4.3 rows and a kept segment, then the clock jumps past `LateLimit`: `Flush` sends none of them, `Late` grows by the number of their rows, and younger rows are sent; a row exactly `LateLimit` old is sent; 4.4 a negative value for a counter and a sample of a stream that the schema does not have, beside valid ones: `Invalid` and `Undeclared` grow by 1 each and the valid ones are written; 4.5 `NewRecorder` with `MemoryCap: -1`, with a schema without streams (`unwatch.Schema{}`) and with a nil sender gives `ErrInvalidConfig`, naming the field or argument, and a nil Recorder. Not yet: `NewRecorder` with `Config{Sink: unwatch.Queue}` gives nil and an error that matches `unwatch.ErrNotImplemented` with `errors.Is` and whose text names queue mode. Edge cases: a sample with several faults counts once, under the first of `Invalid`, `Undeclared`, `Unbound`; a clock before 1970 makes a sample `Invalid`; a clock that goes backwards fails nothing and puts the sample into the minute it showed; the zero `unwatch.Recorder` drops samples as `Invalid`, flushes without error and does not panic
- [X] T020 Add to `failure_test.go` two `testing/quick` properties with a fixed seed, each against a simple model in the test. SC-003: random counter samples of several databases, clock steps, flushes and plans that fail before or after applying, with a cap and a late limit that nothing reaches: the store counts every sample at most once at any moment, and exactly once after a last `Flush` to a working store. SC-004 and SC-005: with a small cap, unbound and invalid samples and no failures: the stored rows plus `Overflow` equal the recorded rows, and the dropped samples equal `Invalid` plus `Unbound`
- [X] T021 Write `sink/direct/direct_test.go` (package `direct_test`), with deliveries made by hand (slots from `Archive.At` of the resolved configuration). Assert `var _ unwatch.Sender = (*direct.Sink)(nil)`. The contract of `Sender`: each delivery is one `Append` with its segment; a new delivery gets a `Key` of its database and page at chunk 0 and an `ID`; a kept one comes back with key and id and is resent with both unchanged; only undelivered ones are returned, in the given order, with an error that matches the first cause and states their number but holds neither segment bytes nor a database name; the given slice and bytes are not changed; no deliveries give no kept and no error; in a bubble, 40 deliveries reach `Peak` 16, and a hanging store with a context timeout returns all of them as kept with no goroutine left; a done context attempts nothing; a delivery with a zero database or slot comes back with `unwatch.ErrInvalidKey`; concurrent `Send` calls are safe. `New` with a nil store or an empty environment name gives `ErrInvalidConfig` naming the argument and a nil sink; `New` with `Config{Sink: unwatch.Queue}` gives a nil sink and an error that matches `unwatch.ErrNotImplemented` and names queue mode
- [X] T022 [P] Write `sink/direct/chunk_test.go`, reading chunks back with `Range` and measuring them with `item.Size`. 5.1 (Done when 6) with `tenant:acme` and 100-byte segments, nine go to chunk 0 and the tenth and later ones to chunk 1; and after another writer filled the chunk directly in the store, the sink moves once an update reports a size that leaves no room; 5.2 another page and another database start at chunk 0; 5.3 a failed update to a chunk is resent to that chunk after the page has moved on. Edge cases: a first segment of 100 bytes and a second of 876 stay in chunk 0 (exactly 1,024), 877 moves; a segment above 1 KB goes into an empty chunk and the next one after it; with 1,000-byte segments the page reaches chunk 1295 and stays there; a plan that applies and returns `unwatch.ErrMalformedChunk` counts as delivered and the page moves on; with `MemoryCap: 2` and three pages the sink forgets and starts at chunk 0 again. SC-006 as a `testing/quick` property with a fixed seed: from one writer no chunk exceeds 1,024 bytes, unless it holds a single segment
- [X] T023 [P] Write `sink/direct/identity_test.go`: every id has 8 characters of `0-9a-z`; two sends of one sink use different ids; 5.4 two sinks of different environments, same clock and same number of sends, write the same database and page and both segments are there under different ids; 5.5 a second sink with the same name, created after the clock moved on, overwrites none of the first one's segments. Two sinks with the same name and the same clock give the same id, which shows that it is calculated
- [X] T024 [P] Add to `bench_test.go` `BenchmarkRecorderRecord` with `b.ReportAllocs()`, for a counter and a histogram sample whose row and bucket exist, one bound database and one default; and `TestRecordAllocations` (no `t.Parallel`), which asserts with `testing.AllocsPerRun` that such a `Record` allocates nothing and then flushes and asserts the stored count, so that it fails on the stubs
- [X] T025 [P] Add examples with `// Output:`, each with a fixed clock and the in-memory store so that the output is the same on every run: in `example_test.go` `ExampleRecorder` (US1: two databases, the clock passes `W`, a due flush, print what the store holds), `ExampleWithDatabase` (US2: a binding to two databases and a nested one), `ExampleRecorder_Flush` (US3: a failed flush, then the recovered one counts once), `ExampleRecorder_Drops` (US4: a cap of 3 rows); in `sink/direct/example_test.go` `ExampleNew` (US5: print the sort key of each update of repeated flushes of one page)
- [X] T026 Run `task check` before any implementation (red state): `fmt`, `vet` and `build` pass, and `test` fails on assertions only, in the tests of T011–T025 except those of the observing store, with no panic, deadlock or compile error. A failure of any other kind is fixed in the stubs or tests first

### Phase 2e: Dependency, Compatibility & Graduation Review (Principles III, XIII, XIV)

- [X] T027 Check that `go.mod` and `go.sum` are unchanged, that no graduation criterion of ADR 001 is newly met (as ADR 007 says), and that `contracts/api.md` only adds to the present API, so `apidiff` in CI has no incompatible change to report

**Checkpoint**: glossary, amendments, ADR, contract and red tests exist

---

## Phase 3: Foundational (Blocking Prerequisites)

**Purpose**: the settings, the binding and a direct sink that delivers to chunk 0. Blocks all stories

- [X] T028 In `config.go`, `Resolve` fills `MemoryCap` 10,000 for zero, refuses a negative one with `ErrInvalidConfig` naming `MemoryCap`, and keeps `DefaultDatabase` and `Clock` as they are (nil stays nil). Add the unexported reason to `errors.go`; the GoDoc of `ErrInvalidConfig` names the new uses
- [X] T029 In `binding.go` implement `WithDatabase`: it stores, under an unexported empty struct type, a new slice of the databases without zero values and duplicates, in the given order, also when that slice is empty. An unexported function returns the databases of a context: the bound list if not empty, else the given default list, and copes with a nil context. It allocates nothing
- [X] T030 In `internal/item/item.go` implement `Base` ("`db` 2 + its length", "`page` 4 + 8", "`t` 1 + (digits + 1) / 2, rounded down, + 1") and make `Size` use it
- [X] T031 [P] In `sink/direct/identity.go` write the segment id: the first 8 bytes of SHA-256 over the environment name, a zero byte and the flush counter as 8 bytes, read as a number, modulo 36^8, written as 8 characters of base 36 and given to `unwatch.NewSegmentID`
- [X] T032 In `sink/direct/direct.go` implement `New`: a nil store, then an empty environment name, give `unwatch.ErrInvalidConfig` with the name of the argument; then `config.Resolve()`, whose error is returned; keep the store, the name, `MemoryCap`, and a counter that starts at the Unix nanoseconds of `Clock` (nil is `time.Now`)
- [X] T033 In `sink/direct/direct.go` implement `Send` as data-model.md "Direct sink" says: copy the deliveries; under the mutex add 1 to the counter and give each delivery without a key `Slot.Key(db, 0)` and the id of this call (chunk choice comes in T048); release the lock; start at most 16 goroutines that take the deliveries in order, keep a delivery without an attempt when the context is done or it has no key, call `Store.Append` once otherwise, and treat `unwatch.ErrMalformedChunk` as delivered; join them all; return the kept ones in order and the first cause annotated with `faults` and their number. The error text holds neither segment bytes nor a database name
- [X] T034 Run `task test`: `config_test.go`, `internal/item/item_test.go`, `sink/direct/direct_test.go` and `identity_test.go` pass. Tests of the Recorder and of chunks may still fail

**Checkpoint**: deliveries reach a store; the stories can start

---

## Phase 4: User Story 1 - Record in memory, write about once a minute (Priority: P1) 🎯 MVP

**Goal**: samples are folded into rows in memory and written once the oldest is older than `W`, one update for each database and page

**Independent Test**: `recorder_test.go` and `ExampleRecorder`

- [X] T035 [US1] In `recorder.go` implement `NewRecorder` as data-model.md "Construction" says (`Config.Resolve`, at least one stream, a sender that is not nil) and the `Recorder` state: the effective settings, the finest archive (smallest `Step`), the schema, the sender, a prebuilt default database list, a mutex, the layers, the count `held` of the waiting rows (those of layers and kept deliveries), the drops and a channel of capacity 1 for the running flush. In `layer.go` write the layers: one for each interval of the finest step that has samples, aligned to the Unix epoch as `Archive.At` does (not with `time.Truncate`), oldest first, with its start, its slot, the time of its first sample and one `Rows` for each database; and the pure grouping of taken layers by database and page, merged with `Rows.Merge`
- [X] T036 [US1] In `recorder.go` implement `Record`: read the clock once; under the mutex find or make the layer of that time and add each sample to the `Rows` of each database from `binding.go`, counting new rows in `held`. No I/O, no wait for a flush, no allocation when the row and bucket exist. The zero `Recorder`, which has no archive, counts every sample as `Invalid` and returns before it reads the clock or a map, so that the test of T019 cannot panic the test run of the package
- [X] T037 [US1] In `flush.go` implement the flow of data-model.md "Flush" without kept deliveries and time limits: `FlushIfDue` checks under the mutex whether `now - first > W` of the oldest layer and `W` is not `EveryInvocation`; if not, it returns a function that does nothing and starts no goroutine; else it runs the flush in one goroutine and returns a function that waits for it and may be called again. `FlushIfEveryCall` flushes everything only for `EveryInvocation`; `Flush` flushes everything. A flush takes the channel, takes the layers under the mutex and lowers `held` by their rows, and without the mutex encodes one segment for each database and page with `Schema.Encode` (page start from the Unix epoch) into deliveries ordered by page and database name and calls `Sender.Send`. If `Encode` failed, the rows are dropped, counted as `Undeclared` and the error returned. The flushes of the zero `Recorder` do nothing and return no error
- [X] T042 [US1] In `flush.go`: each flush runs under `context.WithTimeout(ctx, FlushTimeout)`, which covers the wait for a running flush; check `ctx.Err()` before waiting, and end with the error of the context without taking data; `Sender.Send` gets that context. It comes before the first test run, because the hanging stores of `failure_test.go` would otherwise deadlock the test run of the package
- [X] T038 [US1] Run `task test`: all of `recorder_test.go`, scenario 1.7 and the edge cases on a cancelled context and two flushes included, `ExampleRecorder` and `TestRecordAllocations` pass; tests of later stories may fail, but none panics or deadlocks

**Checkpoint**: metrics reach the store about once a minute

---

## Phase 5: User Story 2 - Bind samples to a database (Priority: P1)

**Goal**: each sample goes to the databases of its request, or to the default, or is dropped and counted

**Independent Test**: `binding_test.go` and `ExampleWithDatabase`

- [X] T039 [US2] In `recorder.go` and `drops.go`: `Record` counts a sample without any database in `Unbound` and keeps the other samples of the call; a sample counts once, however many databases are missing; `Recorder.Drops` returns a copy of the counts under the mutex
- [X] T040 [US2] Run `task test`: `binding_test.go` and `ExampleWithDatabase` pass, with the race detector

**Checkpoint**: no sample can reach a database that its request did not name

---

## Phase 6: User Story 3 - Survive a failing store without double counts (Priority: P1)

**Goal**: what did not arrive is kept and resent unchanged, and no flush takes longer than `FlushTimeout`

**Independent Test**: `failure_test.go` without the properties of T020, and `ExampleRecorder_Flush`

- [X] T041 [US3] In `flush.go`, `layer.go` and `sender.go`: give `Delivery` the unexported number of rows and the start of its oldest row; put what `Send` returns back into the kept deliveries, oldest first, and add their rows to `held` again; every flush that sends takes the kept ones first; `FlushIfDue` sends kept ones even when nothing is due, and then leaves the layers; `Flush` returns the error of `Send`, the other calls return none
- [X] T043 [US3] Run `task test`: scenarios 3.1–3.6 and `ExampleRecorder_Flush` pass

**Checkpoint**: a failing store loses nothing and counts nothing twice

---

## Phase 7: User Story 4 - Bounded memory and visible loss (Priority: P2)

**Goal**: at most `MemoryCap` rows, nothing older than `LateLimit`, and every dropped sample or row is counted

**Independent Test**: `memory_test.go` and `ExampleRecorder_Drops`

- [X] T044 [US4] In `layer.go` and `flush.go`: whenever a flush takes data, first drop every layer and kept delivery whose oldest row started more than `LateLimit` before now, add their rows to `Late` and lower `held`
- [X] T045 [US4] In `layer.go` and `rows.go`: unexported methods of `Rows` that count the cells and remove one; after each new row, and after kept deliveries are put back, while `held` is above the cap drop the older of one row of the oldest layer and the whole oldest kept delivery (equally old: the row), add the rows to `Overflow`; never touch deliveries that are being sent; remove empty layers
- [X] T046 [US4] In `recorder.go`: `Record` counts, in this order and only the first that applies, a sample with `Valid` false or a clock without a slot as `Invalid`, a stream number and type that the schema does not have as `Undeclared`, then `Unbound`; the zero `Recorder` stays as T036 and T037 made it
- [X] T047 [US4] Run `task test`: `memory_test.go`, the properties of T020 and `ExampleRecorder_Drops` pass

**Checkpoint**: memory is bounded and every loss is visible

---

## Phase 8: User Story 5 - Keep each write at about one unit (Priority: P2)

**Goal**: the direct sink moves to the next chunk before its own writes exceed 1 KB

**Independent Test**: `sink/direct/chunk_test.go` and `ExampleNew`

- [X] T048 [US5] In `sink/direct/chunk.go` write the chunks of the pages, keyed by `Slot.Key(db, 0)`: chunk number, expected size and whether it has a segment. Choosing, with `need` = 8 + length of the segment, as data-model.md says: "page not known → 0"; "expected size + need ≤ 1,024 → the current one"; "the current chunk has no segment → the current one"; "the current chunk is 1295 → 1295"; "otherwise the next one, at the size of an item without segments" (`item.Base`). The chosen chunk's expected size grows by `need`
- [X] T049 [US5] In `sink/direct/direct.go`: `Send` chooses the chunk of each delivery without a key under the mutex; after an update, raise the expected size to the reported one if that is larger and the chunk is still current; after `unwatch.ErrMalformedChunk`, mark the page full if the chunk is still current; a delivery that already has a key changes no choice; after all goroutines ended, forget all pages if more than `MemoryCap` are remembered
- [X] T050 [US5] Run `task check`: every test passes, with the race detector

**Checkpoint**: all five stories work

---

## Phase 9: Not Yet Capabilities

These tasks share `doc.go` and `README.md`, so they run in sequence.

- [X] T051 Queue sink: check that `NewRecorder` and `direct.New` with `Config{Sink: unwatch.Queue}` return the typed error of `Config.Resolve`, `unwatch.ErrNotImplemented`, and that the queue cases of T019 and T021 pass. If the text does not name queue mode, correct the reason in `errors.go`. Say in `doc.go` and `README.md` that the queue sink is not implemented yet
- [X] T052 Carrier sink: add "the carrier sink" to the lists of what is not implemented in `doc.go` and `README.md`; check that no package `sink/carrier` or `sink/queue` exists and that no type implements `Sender` but `direct.Sink`
- [X] T053 `Drain` and `Absorb`: add them to the lists in `doc.go` and `README.md`; check that `Recorder` has no such method
- [X] T054 Explicit database of the slog handler: add "the slog handler, and with it the explicit database of a sample" to the lists in `doc.go` and `README.md`, and say in the GoDoc of `WithDatabase` in `binding.go` that a nested binding serves a caller that names a database explicitly
- [X] T055 Lambda middleware: add "the Lambda middleware" to the lists in `doc.go` and `README.md`, and say in the GoDoc of `Recorder` that the application calls `FlushIfDue`, `FlushIfEveryCall` and `Flush` itself; check that no package `lambda` exists

---

## Phase 10: Polish & Cross-Cutting Concerns

- [X] T056 [P] Complete `doc.go` and `sink/direct/doc.go`: describe recording, binding, flushing, what is dropped and counted, and the direct sink, each with a short snippet that matches contracts/api.md; state the concurrency, memory and time guarantees of [arch.nfr] as T003 amends it; remove "the Recorder", "choosing chunks" and the calculation of segment ids from what is not implemented
- [X] T057 [P] Complete `README.md`: the introduction names the Recorder; a quick start shows `direct.New`, `unwatch.NewRecorder`, `FlushIfDue`, `Record` with `WithDatabase`, `wait`, `FlushIfEveryCall` and the shutdown `Flush`, with a store that the caller supplies; narrow `Not implemented yet` to what is still absent
- [X] T058 Give every exported identifier of `recorder.go`, `flush.go`, `drops.go`, `binding.go`, `sender.go`, `config.go`, `sink/direct/*.go` and `internal/*/*.go` a GoDoc comment that starts with its name and states behaviour, errors, ownership and concurrency safety as contracts/api.md says
- [X] T059 Validate `specs/006-recorder-and-direct-sink/quickstart.md`: run `task bench TARGET=BenchmarkRecorderRecord TIME=1s` (no allocation; keep the figures for the pull request, as the new baseline), search the non-test `.go` files of the root package and `sink/direct` for imports of `aws` and `dynamo` (there are none), and run `task cover` to check that every exported function of the contract is covered
- [X] T060 Run `task check` as `Taskfile.yml` defines it and fix what it reports without weakening a test

---

## Phase N: Constitution Compliance Verification

Check each item of the implementation checklist in `.specify/memory/constitution.md`; a task is ticked only when its check holds.

- [X] T061 Principles I and II: `adrs/007-recorder-and-direct-sink.md` and the amendments in `specs/006-recorder-and-direct-sink/amend.md` match the code, the glossary names every exported identifier, [arch.nfr], `doc.go` and the GoDoc state the same guarantees, and `tars spec lint` passes
- [X] T062 Principles III, IV and V: the structure equals that of plan.md with one file for each concept, no inline comments, no function over 25 lines, arguments unchanged, and the exported identifiers equal `specs/006-recorder-and-direct-sink/contracts/api.md`
- [X] T063 Principles VI and VIII: each of the 29 scenarios of `specs/006-recorder-and-direct-sink/spec.md` has a black-box test that passes under `-race` and changed little since T026; the unit tests were written before the code, compiled and failed on assertions at T026; `it/v2` is the only assertion library; `Record` has a benchmark that reports allocations; no new function decodes untrusted bytes, so there is no new fuzz test
- [X] T064 Principles VII, IX and X: no new dependency, `os` file function, cgo or `unsafe`; the wall clock is read only as the default of `Config.Clock` and by the context of a flush; required dependencies are parameters and settings are `Config` fields with a documented zero; no functional option or boolean parameter; no `os.Exit`, `log.Fatal*` or `log.Panic*`, environment read, output, mutable package variable or `init()`; no error text holds segment bytes or a database name
- [X] T065 Principle XI: only `FlushIfDue` and `Send` start goroutines, each joined or ended with its flush, and the bubble tests show that none leaks; the cap bounds rows and remembered pages; nothing needs `Close`
- [X] T066 Principles XII, XIII and XIV: every package has a package comment with its purpose and a usage snippet, every exported identifier has GoDoc, the primary entry points have examples, errors go through `faults`, `go mod tidy` leaves `go.mod` and `go.sum` unchanged, there is no `replace`, only additions to the API, and a last `task check` passes

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (1)**: none
- **Design Preconditions (2)**: after Setup, in the order 2a → 2b → 2c → 2d → 2e. T007–T010 before the tests; blocks everything after
- **Foundational (3)**: after Phase 2; blocks all stories
- **US1 (4)** → **US2 (5)** → **US3 (6)** → **US4 (7)**: they share `recorder.go`, `flush.go` and `layer.go`, and each builds on the flush of the one before
- **US5 (8)**: needs only Phase 3, and may be done at any time after it
- **Not Yet (9)**, **Polish (10)**: after the stories
- **Compliance (N)**: last

### Scenarios that close in a later story

| Scenario | Belongs to | Proved by | Passes after |
| --- | --- | --- | --- |
| 1.8 (16 updates at once) | US1 | T014 | T037, on the `Send` of T033 |
| 2.4 (`Unbound`) | US2 | T015 | T039 |
| SC-003, SC-004, SC-005 | US3, US4 | T020 | T045 |

### Parallel Opportunities

- T011 beside T012: different packages
- T015, T016, T018: three test files that use the helpers of T013
- T022, T023: two test files of `sink/direct`
- T031 beside T028–T030: different packages
- US5 (T048, T049) beside US1–US4: different package
- T056 beside T057: `doc.go` files and `README.md`

## Parallel Examples

```text
US1: T035 → T036 → T037 → T042 in sequence (one package, shared state), then T038
US2: T039, then T040
US3: T041, then T043
US4: T044 → T045 → T046, then T047
US5: T048 → T049, then T050; beside any of US1–US4
Tests: T013 first, then T015, T016, T018, T022, T023 together
```

## Implementation Strategy

**MVP**: Phases 1–4 record and write once a minute. It is a checkpoint and not a release: without US3 a failed update loses its data, and without US4 memory and lateness are unchecked.

**Incremental delivery**: binding and the `Unbound` count (US2), then the failing store (US3), then the bounds (US4), then the cost of a write (US5), then the Not yet items, documentation and compliance. The issue is done only after Phase N.

---

## Phase 11: Convergence

- [X] T067 CRITICAL: make `Send` in `sink/direct/direct.go` take a nil context as `context.Background` instead of panicking in a worker goroutine, as the `Recorder` does; write the test in `sink/direct/direct_test.go` first (a nil context delivers every segment), say so in the GoDoc of `Send`, and pass `task check` per Constitution IX and spec.md Assumptions (contradicts)
- [X] T068 Correct the consequence of `adrs/007-recorder-and-direct-sink.md` about a forgotten page: it starts at chunk 0 and moves on one chunk at a time, so it can cost one dearer write for each chunk that is already full, not one in total per T061 and [storage.chunk] (partial)

---

## Phase 12: Convergence

The behaviour of these tasks exists, so each test passes on the present code. A test that fails has found a defect, which the same task corrects.

- [X] T069 CRITICAL: add to `recorder_test.go`, in a `synctest` bubble, a test of a `Flush` whose context deadline passes while it waits for a due flush that the plan holds: it returns at that deadline with an error that matches `context.DeadlineExceeded`, attempts no update of its own, and a later `Flush` writes every sample exactly once; pass `task check` per Constitution VI, FR-011 and SC-002 (partial)
- [X] T070 CRITICAL: add to `recorder_test.go` a test that gives `FlushIfDue`, `FlushIfEveryCall` and `Flush` a nil context, each with data that the call has to send: nothing panics and the store holds every sample; pass `task check` per Constitution VI and contracts/api.md "What a `Recorder` guarantees" (partial)
- [X] T071 CRITICAL: add to `recorder_test.go` a test of a `Recorder` and a direct sink made with a nil `Config.Clock`: a recorded sample is flushed and read back in a row between the times of `time.Now` before and after the recording; pass `task check` per Constitution VI and IX and data-model.md "Settings added to `Config`" (partial)

---

## Phase 13: Convergence

`NewRecorder` and `direct.New` return a nil pointer with their error. A consumer who records on anyway must not get a panic. Write each test first. Here the present code panics.

- [X] T072 CRITICAL: make the exported methods of a nil `*unwatch.Recorder` safe in `recorder.go` and `flush.go`, as those of nil `Rows` are: `Record` does nothing, `Drops` returns the zero `Drops`, `FlushIfDue` returns a function that does nothing, `FlushIfEveryCall` does nothing and `Flush` returns nil; write the test in `memory_test.go` first, say so in the GoDoc of `Recorder`, and pass `task check` per Constitution IX, FR-003 and the statement of `doc.go` that no function of the package panics (contradicts)
- [X] T073 CRITICAL: make `Send` of a nil `*direct.Sink` in `sink/direct/direct.go` behave as that of the zero `Sink`: every delivery is kept with `unwatch.ErrInvalidConfig`, and no deliveries give no kept and no error. Today it panics, and when the nil result of `direct.New` is given to `NewRecorder`, which takes it as a sender, the panic is on the goroutine of a due flush and ends the process. Write the tests in `sink/direct/direct_test.go` first (`Send` with and without deliveries, and a `Recorder` with that sink whose `FlushIfDue` and `Flush` do not panic), say so in the GoDoc of `Sink`, and pass `task check` per Constitution IX and FR-003 (contradicts)
