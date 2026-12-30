---

description: "Task list for the carrier payload, Drain and Absorb (F0010)"
---

# Tasks: Carrier Payload, Drain and Absorb

**Input**: Design documents from `specs/010-carrier-payload-drain-and-absorb/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/api.md, quickstart.md

**Normative source**: read with one call, `tars spec show write.carrier write.recorder write.binding config.source example.segment arch.failure arch.glossary arch.nfr arch.packages`. A block can be printed several times; the last version printed is the current one. Where a document of this feature and a block differ, the block wins, except for the points that T005–T008 and T026 amend.

**Tests**: required (constitution, Principles VI and VIII). Every test is written before the code it tests, compiles, and fails on an assertion.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an open task)
- **[Story]**: the user story of spec.md (US1–US7). As the constitution asks, the tests of all stories are written in Phase 2d and carry no label; their GoDoc names the scenario
- Paths are relative to the repository root. The state directory is `/Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/F0010/`

## Rules for every task

- Build, test, fuzz and bench only through `task` (`task fmt`, `task build`, `task test`, `task check`, `task cover`, `task fuzz`, `task bench`). Run them in the foreground. Tick a task only after its check has passed. There is no task for a single test.
- Write files with the file tools, not with shell heredocs.
- Every new `.go` file starts with the MIT license header that `errors.go` has, followed by a blank line.
- No inline or block comments; only GoDoc comments. Functions have at most 25 lines. No `TODO`, no `t.Skip`.
- No new module. The only new standard library package of the product code is `hash/crc32`. The root package imports neither a sink nor an SDK.
- The exported surface grows by exactly `specs/010-carrier-payload-drain-and-absorb/contracts/api.md`: `Config.PayloadLimit`, `Drops.Refused`, `Recorder.Drain`, `Recorder.Absorb`, and package `sink/carrier` with `Sink`, `New`, `Sink.Send`. No functional option and no exported error.
- Tests use `github.com/fogfish/it/v2` only, are black-box (`package unwatch_test`, `package carrier_test`), call `t.Parallel()` on the outer test, and carry the GoDoc line `// Scenario X.Y from specs/010-carrier-payload-drain-and-absorb/spec.md` when they prove a scenario. In `package unwatch_test`, `errors` is a stream; the standard package is imported as `stderrors`.
- Stream numbers are a `const` block with `iota`, never literals.
- A stub returns zero values, so a test never indexes a slice before an `it.Then(t).Must(…)` has checked its length. Every test function has at least one assertion that the stubs get wrong: where the expected result is "nothing", the same test also asserts a case with a result.
- The specification changes only through `tars spec amend`. Nothing under the backlog directory is changed.
- Commit messages start with `F0010:`.

## Words used in the tasks

- A **row** of the self-metrics, the memory cap and the payload limit is one cell: one stream or label value of one database in one interval.
- The field `rows` of the payload, and `row` in `payload = version step rows row+ check`, mean one interval with all its cells, as in a segment.

## Done when → test task

| Done when of the issue | Test task, written first | Implemented by |
| --- | --- | --- |
| Drained, absorbed in direct mode and flushed, the `Reader` gives the same counts, sums, gauges and percentiles, labels included | T015 (scenarios 1.1, 1.2, 1.4) | T030, T035, T037, T038 |
| Rows keep the time of the measurement; `Absorb` applies `LateLimit` and the memory cap as `Record` does | T015 (1.3), T016 (5.1–5.4) | T037, T042–T044 |
| In carrier mode a sample without a database is recorded, a binding is ignored; the payload holds no database | T012 (2.1–2.4) | T031–T033, T035 |
| A second `Drain` returns nothing of the first; an empty payload absorbs nothing and counts no drop | T013 (3.1–3.4) | T035, T038 |
| A damaged, too long, unknown-version or unknown-stream payload is dropped whole and counted; `Absorb` neither errs nor panics, confirmed by a fuzz test | T018 (4.1–4.6), T019 (fuzz) | T030, T040, T051 |
| `Drain` and `Absorb` run beside `Record` and a flush under the race detector | T017 (6.1, 6.2) | T035, T038, T047 |
| The README shows both sides; the implemented items leave the lists of README and `doc.go` | T023 (`ExampleRecorder_Absorb`), T024 (red check) | T054, T055 |
| `task check` passes | T025 (red first) | T056, T061 |

## Not yet → task

The request for tasks asks that every "Not yet" item returns a typed "not implemented" error that names the capability. That is done where the public API lets a caller ask for the capability. Queue mode can be asked for, with `Config.Sink: Queue`. Nothing in the contract lets a caller ask for `WrapCarrier` or `Carrier`, and an export that only refuses would break Principle V of the constitution ("exported only when a current spec scenario requires a consumer to use it") and freeze a signature that F0011 designs (spec.md, Assumptions; plan.md, Assumptions made in this step; the same decision as in `specs/008-lambda-middleware/tasks.md`).

| Not yet of the issue | Task | What a caller sees |
| --- | --- | --- |
| Queue mode | T049 (test in T020) | `unwatch.ErrNotImplemented`, whose text names queue mode, also from `NewRecorder` with `carrier.New()` |
| `WrapCarrier` and the `Carrier` type | T050 | the identifiers do not exist, so a use does not compile; named as not implemented in the documentation |

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: a green starting point and the baseline of the hot paths that change

- [X] T001 Run `task check` before any change; it passes. Read `.specify/memory/constitution.md` and the ADRs that plan.md names as binding: `adrs/001-system-architecture.md`, `adrs/003-rows-aggregation.md`, `adrs/004-segment-format.md`, `adrs/005-configuration-and-page-keys.md` and `adrs/007-recorder-and-direct-sink.md`
- [X] T002 Before any change to the code run `task bench TARGET=BenchmarkRecorderRecord TIME=1s` and `task bench TARGET=BenchmarkSchema TIME=1s` (`Schema.Encode` and `Schema.Decode`, hot paths of [arch.nfr] whose functions for rows T029 shares with the payload) and write both outputs to `bench-before.txt` in the state directory (the baseline for T052)

---

## Phase 2: Design Preconditions

**⚠️ CRITICAL**: no implementation starts before this phase is complete

- [X] T003 Write `adrs/015-carrier-payload.md` with Status Accepted, Date 2026-12-30, Context, Decision and Consequences, in the form of `adrs/007-recorder-and-direct-sink.md`. Decision, from research.md R1–R10 and data-model.md: the layout `version step rows row+ check` (varints in shortest form; version 1, counted apart from the segment; step in whole seconds; number of intervals; rows as in a segment with the first offset from the Unix epoch in steps; CRC-32 IEEE of all bytes before it, 4 bytes big-endian); why both a count and a CRC; the internal marker of `internal/carry` that selects carrier mode; rows of carrier mode under the zero `Database`; `Drain` (nil on any other sink; the oldest rows beyond the limit left out); `Absorb` (decode outside the mutex, completely or not at all); a flush is due by the first sample of any layer; `Config.PayloadLimit`, 262,144 bytes by default; `Drops.Refused`; times up to the year 2262; the API of contracts/api.md. Consequences: the bytes of version 1 do not change; both functions need the same stream numbers and types and the same finest `Step`; why no further criterion of `adrs/001-system-architecture.md#graduation` is met (plan.md, "Graduation")

### Phase 2a: Domain Vocabulary & Glossary (Principle II)

- [X] T004 Amend [arch.glossary]. Print it with `tars spec show arch.glossary`, base the new block on the last version printed, keep every row, and write it, bookmark `<a id="arch.glossary"></a>` first, to `arch.glossary.md` in the state directory. Add rows, each with definition and Go identifier: payload (rows of absolute time, no database, no identity; `Recorder.Drain`, `Recorder.Absorb`); carrier sink (`carrier.Sink`, `carrier.New`); carrier mode (a `Recorder` made with the carrier sink); payload limit (`Config.PayloadLimit`); refused payload (`Drops.Refused`). Extend the self-metrics row with refused payloads and `Drops.Refused`. Run `tars spec amend arch.glossary --issue F0010 --why "Principle II: the glossary names the terms and identifiers of carrier mode" --file <state directory>/arch.glossary.md`

### Phase 2b: Public API Contract Design (Principle IX)

For T005–T008: print the block with `tars spec show ID`, start from the last version printed, keep every sentence that stays true, keep its bookmark first, write the whole block to `ID.md` in the state directory, and apply it with `tars spec amend ID --issue F0010 --why TEXT --file <state directory>/ID.md`.

- [X] T005 Amend [write.carrier]: both examples in their present form (`rec, err := unwatch.NewRecorder(cfg, schema, carrier.New())`, `WrapCarrier` said to be not implemented yet, so that the isolated side calls `rec.Drain()` at the start of an invocation, deferred, and into its response, and the caller calls `rec.Absorb(db, response.Metrics)`); the payload names no database and its bytes are in the block `example.payload` (cite it as a bookmark in the text of the block; this feature adds it in T026); `Config.PayloadLimit`, 262,144 bytes by default, on both sides, `Drain` leaves out the oldest rows beyond it and counts them as `Overflow`, `Absorb` refuses a longer payload without decoding it; a payload is refused whole (longer than the limit, damaged, unknown version, unknown stream, another interval length than the finest archive of the reader, a time without a page) and counted in `Drops.Refused`; `Drain` on a `Recorder` with another sink returns nothing and changes nothing
- [X] T006 Amend [write.recorder]: the row `Refused` (payloads; dropped because `Absorb` could not use them) in the self-metrics table; `Late` also counts in `Drain` and `Absorb`; `Overflow` also counts rows beyond the payload limit; `Unbound` counts rows in `Absorb`; in carrier mode a sample at a time from the year 2262 on is `Invalid`; a flush is due when the first sample of any minute that is held is older than `W`, and absorbed rows count from their absorption; in carrier mode the flushes do nothing
- [X] T007 Amend [write.binding] (one sentence: `Absorb` with the zero database names none, so the default applies, and without one the rows are unbound) and then [config.source] (`PayloadLimit` beside `MemoryCap`: the greatest length in bytes of a carrier payload, 262,144 by default, a negative value refused)
- [X] T008 Amend [arch.failure] (a table row: a payload that `Absorb` cannot use; effect: it is dropped whole and counted, the request goes on; bound: the metrics of one invocation of the isolated function) and then [arch.nfr] (untrusted input: the memory and time of `Absorb` are bounded by the length of the payload, which is judged first, no number in it sizes an allocation, and it is fuzzed; concurrency: `Drain` and `Absorb` are safe for concurrent use with every method of `Recorder`, start no goroutine and wait for no flush; the bytes of a payload belong to whoever got them, and `Absorb` does not keep them). Then run `tars spec lint` (the only missing bookmark that it may report is `example.payload`, which T026 adds)
- [X] T009 Check `specs/010-carrier-payload-drain-and-absorb/contracts/api.md` and `data-model.md` against the amended blocks, read with `tars spec show write.carrier write.recorder write.binding config.source arch.failure arch.glossary arch.nfr`. Correct the two documents before any code where they disagree

### Phase 2c: External Interface Design (Principle VII)

- [X] T010 Confirm that `carrier.Sink` needs only the existing interface `unwatch.Sender` of `sender.go`, that consumers implement nothing new, and that no module is added; record this in the Decision section of `adrs/015-carrier-payload.md`

### Phase 2d: Acceptance Test Design (Principle VIII)

Stubs first (T011), then the tests. One test or table row for each of the 26 scenarios of spec.md.

- [X] T011 Write compiling stubs with the GoDoc of contracts/api.md: field `PayloadLimit int` in `config.go` ("PayloadLimit is the greatest length in bytes of a carrier payload that Drain returns and Absorb accepts. The default is 262144."; `Resolve` not changed yet); field `Refused uint64` in `drops.go` ("Refused counts payloads that Absorb dropped whole"); `drain.go` with `func (r *Recorder) Drain() []byte` that returns nil; `absorb.go` with `func (r *Recorder) Absorb(db Database, payload []byte)` that does nothing; `sink/carrier/doc.go` (package comment, one paragraph for now) and `sink/carrier/carrier.go` with `type Sink struct{}`, `func New() Sink` and `func (Sink) Send(ctx context.Context, deliveries []unwatch.Delivery) (kept []unwatch.Delivery, err error)` that returns nil, nil
- [X] T012 Write `drain_test.go`, story 2, with the shared helper `isolated(t, config, timer)`: it sets `config.Clock = timer.now` and returns `unwatch.NewRecorder(config, schema of recordedSchema(), carrier.New())`; reuse `testClock`, `exampleTime`, `bound`, `acme()`, `globex()` of `recorder_test.go` and its neighbours. 2.1: without a default database, record `requests.Add(1)` with `context.Background()`: `Drops()` equals `unwatch.Drops{}` and `Drain()` is not empty. 2.2: the payloads of the same sample recorded unbound, bound to `acme()` and bound to `acme(), globex()` are non-empty and equal byte for byte (once, not twice). 2.3: with `Config.DefaultDatabase: globex()` and a context bound to `acme()` the payload equals the one without binding and default, and holds neither the bytes `acme` nor `globex`. 2.4: with samples older than `W`, `FlushIfDue(ctx)()`, `FlushIfEveryCall(ctx)` (with `FlushInterval: unwatch.EveryInvocation` in a second recorder) and `Flush` with a canceled context report no error, `Drops()` stays zero, and the next `Drain()` has the samples
- [X] T013 Add to `drain_test.go`, story 3 (payloads are compared by absorbing them into a caller made with `recording(t, unwatch.Config{})` and flushing). 3.1: two drains, the first with all samples and the second nil. 3.2: record, drain, record other samples, drain: the second payload has the new ones only. 3.3: a recorder that holds nothing gives nil, while the same recorder gives a payload after a sample. 3.4: absorbing nil and `[]byte{}` leaves `Drops()` zero and writes nothing, while a valid payload of the same test is written. Edge cases: the payload that `Drain` returned does not change when the recorder records and drains again; a recorder that was frozen longer than `LateLimit` (advance the clock 25 h) drains nil and counts the rows as `Late`; in carrier mode a sample at `time.Date(2263, 1, 1, …)` counts as `Invalid` and is in no payload, while one at `exampleTime` is
- [X] T014 Add to `drain_test.go`: the bytes of version 1, scenario 5.5 and story 7. Bytes: at `exampleTime` record `requests.Add(1)` three times, `errors.Add(1)`, and `latency.By.Query.Observe` of 98, 120 and 410; advance one minute; record `requests.Add(1)` and `latency.By.Query.Observe(105)`; `body` is `bytesOf("01 3c 02 81 bd a5 0e 03")` followed by `exampleSegment()[3:]` of `encode_test.go` (40 bytes); assert `hexOf` of the big-endian `crc32.ChecksumIEEE(body)` against the placeholder `"00 00 00 00"` (in the format of `hexOf`), so that the red run of T025 prints the value, and assert that `Drain()` is `body` followed by that checksum. 5.5: build the reference payload of a recorder that holds `requests` in the 5 newest of 20 minutes; a recorder with `PayloadLimit` of exactly that length that holds all 20 drains bytes equal to the reference, counts `Overflow` 15 and drains nil after it; with `PayloadLimit: 4` and one row, `Drain()` is nil, `Overflow` is 1 and the recorder is empty. 7.1: a direct recorder of `recording` with samples for `acme()` and `globex()` drains nil, counts nothing, and `Flush` writes all of them; in the same test a carrier recorder with the same samples drains a non-empty payload. Edge case: a `Sender` that wraps a `carrier.Sink` in a named field is another sink, so its recorder drains nil
- [X] T015 [P] Write `absorb_test.go`, story 1. 1.1: in the test file declare a labelled gauge (`Depth` with labels `Inbox`, `Outbox unwatch.Gauge`, `gateway.GaugeBy[Depth, …]`, number `numUnlisted + 1 + iota`) and `carriedSchema()` = the streams of `recordedSchema()` plus it, with a helper that makes a direct recorder, its store and its `unwatch.NewReader` for that schema; record the same counters, gauges and histograms, unlabelled and labelled, in two minutes into (a) a direct recorder for `acme()` and (b) a carrier recorder whose payload a second direct recorder absorbs into `acme()`; flush both; for every stream, label and function of `counterFunctions()`, `gaugeFunctions()` and `histogramFunctions()` of `reader_test.go` the series of `Fetch` are equal and not all unknown. 1.2: a caller with own samples in the same rows absorbs and flushes: each row read back combines both, and `store.Updates()` has one update for each database and page. 1.3: record in one minute, absorb 5 minutes later: the rows are in the minute of the measurement. 1.4: two payloads absorbed into `acme()` and `globex()`: each holds its own only. Edge cases: `Absorb(unwatch.Database{}, p)` writes to `Config.DefaultDatabase`, and without one counts `Unbound` once for each cell of the payload and writes nothing; the same payload absorbed twice counts twice; rows later than the clock of the caller are recorded at their own time; a label index that the schema does not know is kept; a caller in carrier mode ignores the named database and its next `Drain` has its own and the absorbed rows; a payload absorbed while a `Flush` of the caller is held in the store (`holding`) is written by the next flush; a caller that zeroes the payload slice after `Absorb` reads back the right totals
- [X] T016 Add to `absorb_test.go`, story 5, under a `testClock`, payloads made by carrier recorders with their own clocks. 5.1: caller with `LateLimit: time.Hour`, payload with a row of `exampleTime - 2h` and one of `exampleTime`: `Drops()` equals `unwatch.Drops{Late: 1}` and only the young row is written; a row that started exactly `LateLimit` ago is written. 5.2: caller with `MemoryCap: 2` and one own row of `requests` at 09:05 absorbs a payload with `requests` at 09:03 and `requests` and `errors` at 09:06: `Overflow` is 2 and only the two rows of 09:06 are written. 5.3: rows measured 10 minutes ago are not due when absorbed nor exactly `W` (1 minute) later, and are written by `FlushIfDue` one second after that. 5.4: the caller records at `exampleTime`, absorbs a payload of rows 10 minutes older 50 s later, and `FlushIfDue` 61 s after its own sample writes both
- [X] T017 Add to `absorb_test.go`, story 6, and do not fix the clock beyond what determinism needs. 6.1: a direct caller with a large `MemoryCap`, 8 goroutines that each record and absorb 100 times while another goroutine calls `Flush` and `Drops()` in a loop; after all end and a last `Flush` succeeds, the total read back is exactly what was recorded and absorbed, and `Drops()` is zero. 6.2: 8 goroutines record 100 samples each in one carrier recorder while 2 others drain it and collect the payloads; after a last `Drain`, a caller that absorbs every payload reads back exactly 800
- [X] T018 [P] Write `refused_payload_test.go`, story 4, with the helper `sealed(body)` that appends the big-endian CRC-32 to a copy of the body, and the minimal valid body `01 3c 01 81 bd a5 0e 01 02 01` (`requests` 1 at 09:05). In every case the caller holds own samples, `Drops()` equals `unwatch.Drops{Refused: n}`, and a flush writes its own samples only; each test also absorbs a valid payload that is accepted. 4.1: every truncation to 1…len−1 bytes of a valid payload with two intervals, and each of the 255 other values of every byte. 4.2: `sealed` of the body with version `02`. 4.3: an isolated recorder whose schema also has `unlisted` sends a payload with `requests` and `unlisted`. 4.4: caller with `PayloadLimit` of `len(payload) - 1` refuses, with `len(payload)` accepts. 4.5: an isolated recorder whose finest archive has `Step: 30 * time.Second`. 4.6: random bytes of a fixed seed and of many lengths; afterwards the caller records, absorbs and flushes without error. Edge cases, each `sealed`: header without rows `01 3c 00`; more rows announced than follow; a byte left before the check; a second row with offset 0; a row without cells; a version that is not in shortest form `81 00`; fewer than 4 bytes after the version; a row without a page (caller whose finest archive has `Page: time.Minute`, offset `80 80 80 20`); a refused payload absorbed without any database counts once as `Refused`; a zero `unwatch.Recorder` counts a non-empty payload as `Refused` and an empty one not at all
- [X] T019 [P] Add `FuzzRecorderAbsorb` to `fuzz_test.go` with the arguments `(data []byte, seal bool)`; with `seal` the test appends a correct CRC-32. The recorder is in carrier mode with a fixed clock at `exampleTime`, `PayloadLimit: 128` and one archive `{ID: 0, Step: time.Minute, Page: time.Minute, Retention: 48 * time.Hour}`. Properties: no panic; the growth of `TotalAlloc` around `Absorb` is within `allowance(data)` of `malformed_test.go`; for empty input nothing is counted and `Drain` is nil; otherwise either `Refused` is 1, all other counts are 0 and `Drain` is nil, or `Refused` is 0 and the payload is accepted: after `Drain`, if all counts are 0, the drained bytes equal the input. At the end the recorder still records and drains. Write the seed corpus to `testdata/fuzz/FuzzRecorderAbsorb/` (format `go test fuzz v1`, one `[]byte(...)` line and one `bool(...)` line) with the files `valid` (the example body of data-model.md without CRC, `bool(true)`), `cut-row`, `changed-byte` (`bool(false)`), `unknown-version`, `unknown-stream`, `too-long` (129 bytes), `other-step`, `no-rows`, `no-page`
- [X] T020 [P] Write `sink/carrier/carrier_test.go` (`package carrier_test`): `carrier.New()` and the zero `carrier.Sink{}` are `unwatch.Sender`s; `Send` of two deliveries returns both, in order, in a slice of its own, and an error; `Send` of none returns no error. One test function makes a recorder with `carrier.New()` without store, credentials or environment name, records without a database and drains a non-empty payload, and also asserts that `unwatch.NewRecorder(unwatch.Config{Sink: unwatch.Queue}, schema, carrier.New())` gives nil and an error with `errors.Is(err, unwatch.ErrNotImplemented)` whose text contains `queue mode` (Not yet: queue mode)
- [X] T021 [P] In `config_test.go`, add `PayloadLimit: 262_144` to `defaultConfig()`, which tests of earlier features compare whole with the result of `Resolve` (without it they fail after T028), and add: `Resolve` gives `PayloadLimit` 262144 for 0, keeps 1 and `1 << 30`, and refuses −1 with `ErrInvalidConfig` naming `PayloadLimit` (use `refusedConfig`). Add to `memory_test.go`: a nil recorder drains nil and `Absorb` of a valid payload does nothing; the zero `unwatch.Recorder` drains nil and counts a non-empty payload as `Refused`
- [X] T022 [P] In `bench_test.go`, add to `BenchmarkRecorderRecord` the cases `counter in carrier mode` and `histogram in carrier mode`, and add `TestRecordAllocationsInCarrierMode`: after a first `Record` with a bound and an unbound context, `testing.AllocsPerRun` is 0 and `Drain()` is not empty
- [X] T023 [P] Write examples with `// Output:` blocks. In `example_test.go`: `ExampleRecorder_Absorb` (US1, both sides as the README shows them: record in carrier mode, drain, absorb into a tenant, flush into the store in memory, print what `Reader.Fetch` returns), `ExampleRecorder_Drain` (US3: the second drain is empty), `ExampleRecorder_Absorb_refused` (US4: a damaged payload, `Drops().Refused`), `ExampleRecorder_Absorb_limits` (US5: `Late` and `Overflow`), `ExampleRecorder_Absorb_concurrent` (US6: the total after goroutines absorbed), `ExampleRecorder_Drain_otherSink` (US7). In `sink/carrier/example_test.go`: `ExampleNew` (US2: record without a database, the payload is not empty, nothing is counted as dropped)
- [X] T024 Red check of the documentation with `grep -n`: the list "Not implemented yet" of `README.md` still has "the carrier sink", "`Drain` and `Absorb`" and "the carrier payload of rows of absolute time", the one of `doc.go` has the same, and `README.md` has no `carrier.New()`, `.Drain()` or `.Absorb(`. T054 and T055 turn each of these around
- [X] T025 Run `task check` before any implementation (red state): `fmt`, `vet` and `build` pass, and `test` fails in the packages `unwatch` and `sink/carrier` only, on assertions only, with no panic, deadlock or compile error. A failure of any other kind is fixed in the stubs or tests first. Take the CRC that the test of T014 prints, put it in place of the placeholder in `drain_test.go` and of `xx xx xx xx` in `specs/010-carrier-payload-drain-and-absorb/data-model.md`, and remove the sentence there that says it is filled in later
- [X] T026 Add the block `example.payload` after [example.segment]: write `example.payload.md` in the state directory with the bookmark `<a id="example.payload"></a>` first, a heading "A.5 A carrier payload" (first check with `tars spec list --match` that no block has the number A.5, and take the next free one otherwise), the layout and field table of data-model.md, the hexadecimal example with the CRC of T025, what is refused and in which order, and that version 1 does not change. Run `tars spec amend example.payload --issue F0010 --after example.segment --why "The issue asks for the bytes of the carrier payload" --file <state directory>/example.payload.md`, then `tars spec lint`

### Phase 2e: Dependency, Compatibility & Graduation Review (Principles III, XIII, XIV)

- [X] T027 Check that `go.mod` and `go.sum` are unchanged, that no root package file imports `sink/…`, that the changes of the API are additions only (no signature of an exported function changed), that `Config{}` still resolves to a working instance with the new default, and that no criterion of `adrs/001-system-architecture.md#graduation` is met beyond what ADR 013 and ADR 015 decide

**Checkpoint**: ADR, glossary, amendments, contract and red tests exist

---

## Phase 3: Foundational (Blocking Prerequisites)

**Purpose**: the setting and the codec that both operations share

- [X] T028 In `config.go`, add `defaultPayloadLimit = 262_144`, fill it in `withDefaults` with `cmp.Or`, refuse a negative value in `checkSettings` with `errPayloadLimit = faults.Safe1[int]("PayloadLimit %d is negative")` of `errors.go` wrapped with `ErrInvalidConfig`, and name `PayloadLimit` in the GoDoc of `Resolve`
- [X] T029 In `segment.go`, extract from `Schema.readRows` the reading of one interval (offset, then cells), which returns its index, so that the loop over a segment (until the data ends) and the loop over a payload (by the announced number) share it. `appendRows` is used as it is. Change no bytes and no behaviour of `Encode` and `Decode`; `task test` shows the segment tests and `FuzzSchemaDecode` seeds unchanged and passing
- [X] T030 Write `carrier.go` with the codec of the payload (data-model.md, "Payload, version 1"): `const payloadVersion = 1`; an unexported function that encodes merged `*Rows` and their keys, sorted by `key.compare`, as `version`, step in seconds, number of intervals, `appendRows` from `time.Unix(0, 0).UTC()` and the CRC-32 (IEEE, big-endian) of all bytes before it; an unexported decoder that returns new `*Rows` of the finest step or an error, and checks in this order: version is 1; at least 4 bytes are left and they are the CRC of the rest; the step is that of the finest archive; the number of intervals is not 0 and not more than follow; each interval and cell by the rules of a segment, unknown stream refused and unknown label index kept; no byte is left before the check; `finest.At` accepts the latest row. An announced number only ends a loop and never sizes an allocation. Reasons are unexported errors in `errors.go`. The length limit is judged by the caller of the decoder

---

## Phase 4: User Story 2 - The isolated function needs no AWS and no database (Priority: P1)

**Goal**: a recorder records without a store and without a database

**Independent Test**: scenarios 2.1–2.4 in `drain_test.go`, `sink/carrier/carrier_test.go` and `ExampleNew` (they read the payload, so they close with T035)

- [X] T031 [US2] Write `internal/carry/carry.go`: package comment; `type Marker struct{}` with the unexported method `carries()`; `func Carries(sink any) bool`, which asks for that method. In `sink/carrier/carrier.go` embed it under an unexported alias (`type marker = carry.Marker`, `type Sink struct{ marker }`), so that no exported field or signature names a type of `internal/`. `Send` returns a copy of all deliveries and an unexported `faults` error, and nil, nil for none. Complete `sink/carrier/doc.go`: purpose, the isolated function and its caller, that every caller must absorb, that a `Sender` which wraps a `Sink` does not select carrier mode
- [X] T032 [US2] In `recorder.go`, add the field `carries`, set once by `NewRecorder` with `carry.Carries(sender)`. In carrier mode `Record` uses one fixed list with the zero `Database`, made once, and looks at neither the context nor `Config.DefaultDatabase`; a sample whose row the arithmetic of a segment cannot reach from the Unix epoch (from the year 2262 on, `checkReach` of `segment.go`) counts as `Invalid`. `Record` stays free of allocations and the direct mode is unchanged
- [X] T033 [US2] In `flush.go`, make `due` false and `flush` return nil in carrier mode, before the context is looked at, so that `FlushIfDue`, `FlushIfEveryCall` and `Flush` send nothing, report nothing and keep the data
- [X] T034 [US2] Run `task test`: `TestRecordAllocations`, the tests of earlier features and the `Send` tests of T020 pass; tests that read a payload still fail on assertions, none panics

**Checkpoint**: carrier mode records

---

## Phase 5: User Story 3 - Metrics never leak into another call (Priority: P1)

**Goal**: `Drain` returns everything once and leaves the recorder empty

**Independent Test**: `drain_test.go` and `ExampleRecorder_Drain` (read-back parts close with T038)

- [X] T035 [US3] In `drain.go`, implement `Drain`: nil for a nil recorder and, before the data is looked at, for one that is not in carrier mode (the zero one included); otherwise under the mutex drop what is late and detach all layers, and outside it merge their rows into one `Rows` of the finest step and encode it with the codec of T030; nil if nothing was taken. It returns no error, starts no goroutine, does no I/O and waits for no flush; the bytes belong to the caller
- [X] T036 [US3] Run `task test`: scenarios 2.1–2.4, 3.3, the test of the bytes of version 1, `ExampleNew` and `TestRecordAllocationsInCarrierMode` pass

**Checkpoint**: an isolated function produces its payload

---

## Phase 6: User Story 1 - Metrics of an isolated function reach the history (Priority: P1) 🎯 MVP

**Goal**: the caller merges a payload into the database it chooses

**Independent Test**: `absorb_test.go`, story 1, and `ExampleRecorder_Absorb`

- [X] T037 [US1] In `layer.go`, add the merge of decoded `Rows` into the layers for one database: group the sorted keys by row (`cellsOfRow`), find or make the layer with `layerAt(slot, now)`, so that a layer made here has the time of absorption as that of its first sample and a layer that exists keeps its own, fold the cells into the rows of the database, and add the new rows to `held`
- [X] T038 [US1] In `absorb.go`, implement `Absorb`: nothing for a nil recorder or an empty payload; decode outside the mutex; the database is the zero one in carrier mode, else `db`, else the default, else none; under the mutex, without a database add the number of cells to `Unbound`, otherwise merge with T037. It neither changes nor keeps the payload
- [X] T039 [US1] Run `task test`: scenarios 1.1–1.4, 2.x, 3.1–3.4, the edge cases of T015 and `ExampleRecorder_Absorb` and `ExampleRecorder_Drain` pass

**Checkpoint**: the feature delivers its value: record, drain, absorb, read back

---

## Phase 7: User Story 4 - A bad payload never harms the caller (Priority: P1)

**Goal**: a payload that cannot be used is dropped whole and counted

**Independent Test**: `refused_payload_test.go`, `FuzzRecorderAbsorb`, `ExampleRecorder_Absorb_refused`

- [X] T040 [US4] In `absorb.go`, refuse a payload longer than `PayloadLimit` before any byte of it is read, and count each refusal, of length or of the decoder, once as `Refused` under the mutex and in no other count; the zero recorder refuses every non-empty payload and uses none of its unset fields
- [X] T041 [US4] Run `task test`: scenarios 4.1–4.6, the edge cases of T018, the seed corpus of `FuzzRecorderAbsorb` and `ExampleRecorder_Absorb_refused` pass, and so does T021 for the zero recorder

**Checkpoint**: untrusted bytes cannot harm the caller

---

## Phase 8: User Story 5 - Absorbed rows obey the limits of the caller (Priority: P2)

**Goal**: late limit, memory cap, flush deadline and payload limit hold

**Independent Test**: `absorb_test.go`, story 5, scenario 5.5 in `drain_test.go`, `ExampleRecorder_Absorb_limits`

- [X] T042 [US5] In `layer.go`, let the merge of T037 leave out every interval that started more than `LateLimit` before now and add its cells to `Late`; one that started exactly `LateLimit` ago is kept
- [X] T043 [US5] In `absorb.go`, apply `trim` once, after all rows are merged, so that the oldest rows beyond `MemoryCap` count as `Overflow`, absorbed or not. In `dropOldest` of `layer.go`, remove an emptied oldest layer by re-slicing (clear the element first) and not by shifting all others, so that a payload with many intervals costs no quadratic time
- [X] T044 [US5] In `flush.go`, make `overdue` true when the first sample of any layer is older than `W`, with one reading of the clock, and update the GoDoc of `FlushIfDue`
- [X] T045 [US5] In `drain.go`, when the encoding is longer than `PayloadLimit`, find by binary search the smallest number of oldest keys (order of time, stream number and label) to leave out, encoding each candidate; add that number to `Overflow` under the mutex; nil if no row is left. What is left out does not return to the recorder
- [X] T046 [US5] Run `task test`: scenarios 5.1–5.5, `ExampleRecorder_Absorb_limits` and all tests of `specs/006-recorder-and-direct-sink` still pass

**Checkpoint**: both sides are bounded

---

## Phase 9: User Story 6 - Safe under concurrent use (Priority: P2)

**Goal**: nothing is lost or counted twice under concurrent use

**Independent Test**: scenarios 6.1 and 6.2 under the race detector

- [X] T047 [US6] Run `task test` (race detector): 6.1, 6.2 and `ExampleRecorder_Absorb_concurrent` pass with no report. A race or a lost sample is fixed in `drain.go`, `absorb.go` or `layer.go`: every access to `layers`, `held`, `kept` and `drops` is under the mutex, and decoding and encoding are outside it on data that nobody else holds

**Checkpoint**: parallel invocations are safe

---

## Phase 10: User Story 7 - A drain never mixes databases (Priority: P3)

**Goal**: `Drain` of a recorder with another sink changes nothing

**Independent Test**: scenario 7.1 in `drain_test.go`, `ExampleRecorder_Drain_otherSink`

- [X] T048 [US7] Check in `drain.go` that the test for carrier mode comes before the lock and before `dropLate`, so that a `Drain` in direct mode changes and counts nothing; run `task test`: scenario 7.1, its edge case and `ExampleRecorder_Drain_otherSink` pass. No new code is expected

**Checkpoint**: all seven stories work

---

## Phase 11: Not Yet Capabilities

- [X] T049 Queue mode: check that `Config.Resolve` in `config.go` still returns `ErrNotImplemented` with `errQueueMode` of `errors.go`, before every other check (the new one of `PayloadLimit` included), that the tests of T020, `TestNewRecorderRefusesQueueMode` and `TestConfigRefusesQueue` pass, and that `sink/queue` does not exist. No new code is expected
- [X] T050 `WrapCarrier` and `Carrier`: check that no identifier `WrapCarrier` or `Carrier` is declared in any `.go` file, that `lambda/doc.go`, `doc.go` and `README.md` name both as not implemented, and that `sink/carrier/doc.go` says so too, so that nobody expects the response field `_metrics`

---

## Phase 12: Polish & Cross-Cutting Concerns

- [X] T051 Run `task fuzz TARGET=FuzzRecorderAbsorb TIME=60s`. A failure is fixed in `carrier.go` or `absorb.go`, and its input stays in `testdata/fuzz/FuzzRecorderAbsorb/`
- [X] T052 Run `task bench TARGET=BenchmarkRecorderRecord TIME=1s` and `task bench TARGET=BenchmarkSchema TIME=1s` and compare both with `bench-before.txt` of the state directory: `Record` has 0 allocations in every case, carrier cases included; `Schema.Encode` and `Schema.Decode` have no more allocations for each operation than before; no case shows a clear loss of time. Put the numbers before and after into the final message, for the `benchstat` comparison of the pull request
- [X] T053 [P] Complete the GoDoc: `Drain` and `Absorb` (the guarantees of contracts/api.md: no error, panic or I/O, ownership, concurrency, what counts where), `Drops` and each of its fields (`Refused`; the wider `Unbound`, `Late` and `Overflow`; `Invalid` from 2262 in carrier mode) in `drops.go`, `Recorder` and `NewRecorder` (carrier mode) in `recorder.go`, `Config.PayloadLimit`, the sentence about the carrier payload in the GoDoc of `Schema.Encode` in `segment.go`
- [X] T054 [P] Update `doc.go`: describe carrier mode with both sides and a snippet that matches contracts/api.md, and remove "the carrier payload of rows of absolute time" and "the carrier sink, Drain and Absorb" from what is not implemented; keep `WrapCarrier`, the `Carrier` type and queue mode
- [X] T055 [P] Update `README.md`: a section "Functions without a route to AWS" with the isolated function (`carrier.New()`, `rec.Drain()` at the start, deferred and into the response) and its caller (`rec.Absorb(tenant, response.Metrics)`), as `ExampleRecorder_Absorb` compiles them; say that every caller must absorb, give the payload limit and `Drops().Refused`, and that a new stream is deployed to the caller first; remove "the carrier sink", "`Drain` and `Absorb`" and "the carrier payload of rows of absolute time" from "Not implemented yet", keep the others. Repeat the `grep -n` of T024 with the reverse result
- [X] T056 Validate `specs/010-carrier-payload-drain-and-absorb/quickstart.md`: run `task check` and `task cover` (`Drain`, `Absorb`, `carrier.New` and `carrier.Sink.Send` are covered), and check with `go list -deps ./sink/carrier` that no line has `aws` or `dynamo` (if the call is not allowed, check the imports of `sink/carrier` and `internal/carry` by reading the files and say so in the final message)

---

## Phase N: Constitution Compliance Verification

Check each item of the implementation checklist in `.specify/memory/constitution.md`; a task is ticked only when its check holds.

- [X] T057 Principles I and II: `adrs/015-carrier-payload.md` and the amendments of T004–T008 and T026 match the code, the glossary names every new exported identifier, [arch.nfr], `doc.go` and the GoDoc state the same guarantees, `specs/010-carrier-payload-drain-and-absorb/amend.md` is committed, and `tars spec lint` passes
- [X] T058 Principles III, IV and V: the files equal the structure of plan.md, `sink/carrier` is the only new public package, no inline comments, no function over 25 lines, one codec of rows for segments and payloads, and the exported identifiers equal contracts/api.md
- [X] T059 Principles VI and VIII: each of the 26 scenarios of spec.md has a black-box test that passes under `-race` and changed little since T025; `it/v2` is the only assertion library; `Absorb` has its fuzz test and seed corpus; each hot path that changed has its comparison (T052)
- [X] T060 Principles VII, IX, X and XI: no new module and no SDK; no functional option or boolean parameter; no `os` file function, environment read, output, mutable package state, `init()`, cgo or `unsafe` in the new code; no goroutine is started; `PayloadLimit` is documented and configurable
- [X] T061 Principles XII, XIII and XIV: every exported identifier and each package has GoDoc, the entry points have examples, errors go through `faults`, `go.mod` and `go.sum` are unchanged, the API only grows, the length of a payload is judged before its content, and a last `task check` passes

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (1)**: none
- **Design Preconditions (2)**: T003 first, then 2a → 2b → 2c → 2d → 2e. T011 before the tests; T025 before T026. Blocks everything after
- **Foundational (3)**: after Phase 2; T029 before T030
- **Stories**, in this order, which follows spec.md's priorities and, among the four of P1, their dependencies: **US2 (4)** → **US3 (5)** → **US1 (6)** → **US4 (7)** → **US5 (8)** → **US6 (9)** → **US7 (10)**. US2 needs no other story; US3 needs carrier mode; US1 needs a payload; US4 and US5 need `Absorb`; US6 needs both operations; US7 only checks `Drain`
- **Not Yet (11)**, **Polish (12)**: after the stories
- **Compliance (N)**: last

### Scenarios that close in a later story

| Scenario | Belongs to | Proved by | Passes after |
| --- | --- | --- | --- |
| 2.1–2.4 (they read the payload) | US2 | T012 | T035 |
| 3.1, 3.2, 3.4 (read back through a caller) | US3 | T013 | T038 |
| edge case: the zero recorder counts `Refused` | US4 | T021 | T040 |
| 5.5 (payload limit of `Drain`) | US5 | T014 | T045 |

### Parallel Opportunities

- T015, T018, T019, T020, T021, T022: different test files, after T011 (T015 and T019 use helpers of existing test files only)
- T012 → T013 → T014 share `drain_test.go`, and T015 → T016 → T017 share `absorb_test.go`: in sequence
- T053, T054, T055: different files
- The stories run in sequence: they share `drain.go`, `absorb.go` and `layer.go`

## Parallel Examples

```text
Tests:  T011, then together T012→T013→T014, T015→T016→T017, T018, T019, T020, T021, T022; then T023, T024, T025, T026
US2:    T031 → T032 → T033 → T034
US3:    T035 → T036
US1:    T037 → T038 → T039
US4:    T040 → T041
US5:    T042 → T043, T044 → T045 → T046
Polish: T051 → T052, then T053, T054, T055 together, then T056
```

## Implementation Strategy

**MVP**: Phases 1–6: an isolated function records and drains, and its caller absorbs and reads back. It is a checkpoint and not a release: without US4 a bad payload is not counted, and without US5 absorbed rows ignore the limits of the caller.

**Incremental delivery**: carrier mode (US2), then `Drain` (US3), then `Absorb` (US1), then refusal (US4), the limits (US5), concurrency (US6), the check of the other sink (US7), then the Not yet items, documentation and compliance. The issue is done only after Phase N.

## Phase 13: Convergence

- [X] T062 In `README.md`, section "Record and write", complete the sentence on what `rec.Drops()` counts: add the payloads that `Absorb` refused (`Refused`) and, beside the rows beyond the memory cap, those beyond the payload limit, as the paragraph on `Drops` in `doc.go` does; then run `task check` per FR-015 and FR-027 (partial)

## Phase R1: Regressions — CI, stage ci (2026-12-30 14:36Z)

Found by tars: `gh pr checks 010-carrier-payload-drain-and-absorb` in `.` exited 1; full log: `/Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/F0010/ci.log`. Fix the root cause of each task; never weaken, skip or delete a test.

- [x] R1-01 `sink/carrier/carrier.go:22:6: type marker is unused (U1000)`
- [x] R1-02 `sink/carrier/carrier.go:27:19: field marker is unused (U1000)`
