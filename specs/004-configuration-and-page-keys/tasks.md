---

description: "Task list for configuration and page keys (F0004)"
---

# Tasks: Configuration and Page Keys

**Input**: Design documents from `specs/004-configuration-and-page-keys/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/api.md, quickstart.md, amend.md

**Normative source**: read with one call, `tars spec show config.overview config.freshness config.retention config.source storage.page storage.archives example.key example.item`. Where a document of this feature and a block differ, the block wins.

**Tests**: required (constitution, Principles VI and VIII). Every test is written before the code it tests, compiles, and fails on an assertion.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an open task)
- **[Story]**: the user story of spec.md (US1–US3)
- Paths are relative to the repository root

## Rules for every task

- Build and test only through `task` (`task check`, `task test`, `task cover`). Tick a task only after its check has passed.
- Every new `.go` file starts with the MIT license header that `errors.go` has.
- No inline or block comments; only GoDoc comments. Functions have at most 25 lines. No `TODO`, no `t.Skip`. Methods have value receivers and change nothing.
- Nothing is exported beyond `specs/004-configuration-and-page-keys/contracts/api.md`. No new module. `Config` gets no `json` tags.
- Tests use `github.com/fogfish/it/v2` only, are in package `unwatch_test`, call `t.Parallel()`, and carry the GoDoc line `// Scenario X.Y from specs/004-configuration-and-page-keys/spec.md` when they prove a scenario.
- The test package already has `seed`, `quickly()` and `clock(h, m, s)` in `rows_test.go`, and a fixture variable named `errors`, so import the standard package as `stderrors "errors"`.
- A test never indexes a slice without checking its length first, and calls `err.Error()` only after a `Must` showed that the error matches.
- The specification changes only through `tars spec amend`; the files of the amendments are written under `/Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/F0004/`.
- Commit messages start with `F0004:`.

## Done when → test task

| Done when of the issue | Test task, written first | Implemented by |
| --- | --- | --- |
| The default configuration is valid, and one test for each of rules 1 to 4 of [config.retention] shows the violation refused with the archive named | T011 (scenarios 2.1–2.6) | T021–T024 |
| The table of [example.key] is reproduced for its timestamp in all three archives | T007 (scenario 1.1) | T017–T019 |
| The expiry of [example.item] is reproduced | T008 (scenario 1.2) | T018 |
| A property test shows that sort keys of one archive order as their times do | T009 (scenario 1.3) | T018, T019 |
| `task check` passes | T015 (red first) | T020, T027, T029, T036, T042 |

## Not yet → task

| Not yet of the issue | Task | What a caller sees |
| --- | --- | --- |
| `Sink: Queue` | T025 | `ErrNotImplemented`, naming `Sink` `Queue` and queue mode |
| Rule 5 of [config.retention], the SQS queue | T026 | the same error, naming the check of the SQS message retention |
| The serialised form of [config.source] | T030 | nothing can be asked for it; named as not implemented |
| Read-only archives after a change of step or page | T031 | nothing can be asked for it; named as not implemented |

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: a green starting point. The feature adds no module and no package.

- [X] T001 Run `task check` before any change; it passes. Read `adrs/001-system-architecture.md`, `adrs/002-stream-identity-and-declarations.md`, `adrs/003-rows-aggregation.md` and `adrs/004-segment-format.md`, which plan.md names as binding

---

## Phase 2: Design Preconditions

**⚠️ CRITICAL**: no user story work starts before this phase is complete

### Phase 2a: Domain Vocabulary & Glossary (Principle II)

- [X] T002 Amend [arch.glossary]. Print it with `tars spec show arch.glossary`; base the new block on the last version printed (the one of F0003, which holds all earlier terms), keep every row, and write it, bookmark `<a id="arch.glossary"></a>` first, to `arch.glossary.md` in the state directory. Add rows, each with its definition and Go identifier: configuration (`Config`); sink (`Sink`, `Direct`, `Queue`); flush interval, with "every invocation" (`Config.FlushInterval`, `EveryInvocation`); flush timeout (`Config.FlushTimeout`); window (`Config.Window`); late limit (`Config.LateLimit`); effective settings (`Config.Resolve`); invalid config (`ErrInvalidConfig`); not implemented (`ErrNotImplemented`); archive (`Archive`, `Config.Archives`, `Archive.ID`); page (`Archive.Page` for its span); page number (`Slot.Page`); retention (`Archive.Retention`); slot, the place of a time in an archive (`Slot`, `Archive.At`); chunk (argument of `Slot.SortKey`); sort key (`Slot.SortKey`); expiry (`Slot.Expiry`); out of range (`ErrOutOfRange`). Extend the rows `step` with `Archive.Step` and `row` with `Slot.Row`. Run `tars spec amend arch.glossary --issue F0004 --why "Principle II: the glossary names the terms and identifiers of configuration and page keys" --file …/arch.glossary.md`, then `tars spec lint`

### Phase 2b: Public API Contract Design (Principle IX)

- [X] T003 Amend [example.key]: copy the block with its table and figure unchanged, bookmark `<a id="example.key"></a>` first, and add that the chunk, like the archive and the page number, is in lower-case base 36 padded with `0`, so it is between 0 and 1295, `00` to `zz`. Run `tars spec amend example.key --issue F0004 --why "stored keys are permanent, so the base of the chunk is fixed" --file …/example.key.md`, then `tars spec lint`. Also amend [arch.nfr] (Principle I): print it with `tars spec show arch.nfr`, base the new block on the last version printed (the one of F0003), keep every bullet, and write it, bookmark `<a id="arch.nfr"></a>` first, to `arch.nfr.md` in the state directory. Change only the first sentence of "Concurrency guarantees" and the sentence about `Rows` so that they say: every value of package `unwatch` is immutable and safe for concurrent use, except `Rows` and `Config`; `Rows` changes in place, as before; the owner of a `Config` can change its fields and its copies share the list of archives, `Resolve` only reads them, and goroutines may share a `Config` while nobody changes it. Run `tars spec amend arch.nfr --issue F0004 --why "Config is a plain struct that its owner can change, so it is not an immutable value" --file …/arch.nfr.md`, then `tars spec lint`
- [X] T004 Write `adrs/005-configuration-and-page-keys.md` with Status Accepted, Context, Decision and Consequences, before any code. Decision: (a) the zero value of every field of `Config` is its default, and `EveryInvocation` (−1 ns) is the only negative interval accepted (research.md, R2); (b) `Config.Resolve` defaults and validates in one step (R1); (c) the conditions on a single archive and the neighbours, as [config.retention] says; (d) `Archive.At` returns a `Slot`, and checks its archive first (R3, R7); (e) whole Unix seconds in `int64`, rounded down, and no key before 1970 or above page number 60466175 (R4); (f) the sort key is archive (1), page number (5) and chunk (2) in lower-case base 36 padded with `0` (R5); (g) the errors `ErrInvalidConfig`, `ErrNotImplemented` and `ErrOutOfRange` (R6). Consequences: the text of a sort key is permanent once stored; up to 36 archives and 1,296 chunks; a change of `Step` or `Page` needs a new id; a `Window` of 0 needs a constant in queue mode
- [X] T005 Check `specs/004-configuration-and-page-keys/contracts/api.md` and `data-model.md` against the amended blocks, read with `tars spec show config.freshness config.retention example.key arch.glossary`. The contract is the agreed API; correct it before any code if it disagrees

### Phase 2c: External Interface Design (Principle VII)

The feature takes no external effect: every value follows from the arguments, with no clock, environment or time zone. It declares no interface and adds no dependency. There is no task.

### Phase 2d: Acceptance Test Design (Principle VIII)

One test function for each of the 18 scenarios of spec.md. Every test function and every example has at least one assertion that the stubs of T006 get wrong.

- [X] T006 Write stubs of the whole contract of `contracts/api.md` that compile and return zero values, without comments inside the bodies: in `config.go` `type Sink int`, `const Direct, Queue`, `const EveryInvocation time.Duration = -1`, `type Config struct` (`Sink Sink`; `FlushInterval`, `FlushTimeout`, `Window`, `LateLimit time.Duration`; `Archives []Archive`) and `func (Config) Resolve() (Config, error)` returning `Config{}, nil`; in `archive.go` `type Archive struct` (`ID int`; `Step`, `Page`, `Retention time.Duration`); in `slot.go` `type Slot struct{}`, `func (Archive) At(t time.Time) (Slot, error)`, `Page() int64`, `Row() int64`, `Expiry() time.Time` and `SortKey(chunk int) (string, error)`; in `errors.go` `ErrInvalidConfig = faults.Type("invalid config")`, `ErrNotImplemented = faults.Type("not implemented")` and `ErrOutOfRange = faults.Type("out of range")`
- [X] T007 Write `slot_test.go` with the fixtures `day = 24 * time.Hour`, `exampleTime = time.Unix(1798448720, 0).UTC()` (2026-12-28 09:05:20) and `defaultArchives()`, which returns as literals the three of [storage.archives]: `{ID: 0, Step: time.Minute, Page: time.Hour, Retention: 2 * day}`, `{ID: 1, Step: 15 * time.Minute, Page: 4 * time.Hour, Retention: 32 * day}`, `{ID: 2, Step: 4 * time.Hour, Page: day, Retention: 400 * day}`. Then the table test of scenario 1.1 (Done when 2): for `exampleTime` and chunk 0 the three archives give page number, row and sort key `499569, 5, "00apgx00"`; `124892, 4, "102od800"`; `20815, 2, "200g2700"`
- [X] T008 Add to `slot_test.go` the test of scenario 1.2 (Done when 3): for `exampleTime` in archive 0 `Expiry().Unix()` is 1798624800, and `Expiry()` equals `time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)` with location UTC
- [X] T009 Add to `slot_test.go` the property test of scenario 1.3 (Done when 4), run for each default archive with `testing/quick` and `quickly()`. Generate a first time over the whole valid range (Unix seconds from 0 to below `60466176 × page`, with nanoseconds) and a second one that is either independent or within two pages of the first, so that both equal and different pages occur. With the same chunk, the comparison of the two sort keys as text equals the comparison of `unix / page seconds` of the two times, computed in the test; the keys are equal exactly when the page numbers are. The same test function also asserts that the generated pairs held at least one pair in one page and one in different pages; the generator gets no test of its own, because that would pass against the stubs
- [X] T010 Add to `slot_test.go` scenarios 1.4–1.6 and the edge cases. 1.4: chunks 0, 1, 35, 36 and 1295 of one page give keys in this order, and all are below chunk 0 of the next page. 1.5: the first nanosecond of a page and the last one (the next page start minus 1 ns) give the same page number with row 0 and row `page/step − 1`, the next nanosecond gives the next page and row 0, for each default archive; the expiry is equal for all times of one page. 1.6: `exampleTime` in `time.FixedZone` gives an equal `Slot`, with sort key `00apgx00`. Edge cases: a time of 1969-12-31 23:59:59.999999999 UTC, the zero `time.Time` and `time.Unix(60466176*3600, 0)` in archive 0 give `ErrOutOfRange`, `time.Unix(0, 0)` and the last second of page 60466175 are accepted; chunk −1 and 1296 give `ErrOutOfRange` and `""`; `At` of the zero `Archive`, and of an archive with id −1 or 36, step 0, step 500 ms, a page of 30 s, retention 0 or a step that does not divide its page, gives `ErrInvalidConfig` and the zero `Slot`, without a panic; archive id 35 gives a key that starts with `z`; the zero `unwatch.Slot{}` gives page 0, row 0 and no panic. The cases that the stubs already meet (the accepted times and the zero `Slot`) are asserted in the same test function as a refusal
- [X] T011 [P] Write `config_test.go` for scenarios 2.1–2.6 (Done when 1). 2.1: `unwatch.Config{}.Resolve()` returns no error and `Archives` equal to `defaultArchives()`, and a configuration with these three written out is accepted too. Then one refusal for each rule, each `ErrInvalidConfig` with a zero `Config`, with the named text in the error: 2.2 rule 1, archive 0 with step 7 min, page 1 h, retention 2 days as the only archive, `archive 0`; 2.3 rule 2, the default archives with step 2 h in archive 1, `archive 1`; 2.4 rule 3, retention 32 days in archive 2, `archive 2`; 2.5 rule 3, a page of 2 days in archive 1, `archive 0`; 2.6 rule 4, `LateLimit` 47 h, `archive 0`, and 46 h is accepted
- [X] T012 Add to `config_test.go` scenario 2.7 and the validation edge cases of spec.md. 2.7: `Sink: unwatch.Queue` gives an error that matches `ErrNotImplemented` and not `ErrInvalidConfig`, a zero `Config`, and a text that contains `Sink`, `Queue` and `SQS` (the two Not yet items); it is reported first when the archives are wrong too. Edge cases, each `ErrInvalidConfig` with the field name or `archive N` in the text: a negative `FlushTimeout`, `Window` and `LateLimit`; `Window` 301 s, while 300 s is accepted; `Sink(2)` and `Sink(-1)`; id −1, id 36 and an id used twice; step 0, step 1.5 s, page 0, page 30 s, retention 0 and retention 1.5 s; archives in the wrong order; steps of 4 and 6 minutes with pages of 1 hour (names the coarser). Accepted: `Archives: []unwatch.Archive{}` gives the default archives, and one archive alone that satisfies rules 1 and 4. A `LateLimit` of `math.MaxInt64` is refused by rule 4
- [X] T013 Add to `config_test.go` scenarios 3.1–3.5. 3.1: `Config{}` resolves to `Sink` `Direct`, `FlushInterval` 60 s, `FlushTimeout` 1 s, `Window` 300 s, `LateLimit` 24 h and `defaultArchives()`, and resolving the result again gives an equal one. 3.2: only `FlushInterval` 5 min is set; it stays, and all others have their defaults. 3.3: `EveryInvocation` is accepted and stays `EveryInvocation`, distinct from the default and any positive interval. 3.4: `FlushInterval` −1 min is refused with `ErrInvalidConfig` and the text contains `FlushInterval`. 3.5: for a source with `defaultArchives()` the result has three archives; after a change of an archive in the result the source is unchanged, and after a change in the source the result is unchanged. Also a test of concurrent use: goroutines call `Resolve` on one `Config{}` and `At` with 2026-12-28 09:05:20 UTC on one archive 0, and the test goroutine asserts that every collected result has the published values (`FlushInterval` 60 s, three archives, sort key `00apgx00`), not only that the results are equal, so that it fails against the stubs
- [X] T014 [P] Add to `example_test.go` one example with `// Output:` for each story: `ExampleArchive_At` (US1, archive 0 at 2026-12-28 09:05:20 UTC prints `00apgx00 1798624800`), `ExampleConfig_Resolve_invalid` (US2, a `LateLimit` of 47 h matched with `errors.Is`, prints `true`) and `ExampleConfig_Resolve` (US3, only `FlushInterval` set to 5 min; prints the effective `FlushInterval`, `LateLimit` and number of archives)
- [X] T015 Run `task check` before any implementation (Done when 5, red state): `fmt`, `vet` and `build` pass, and `test` fails on assertions only, in `slot_test.go`, `config_test.go` and `example_test.go`, with no panic and no compile error. A failure of any other kind is fixed in the stubs or tests first

### Phase 2e: Dependency, Compatibility & Graduation Review (Principles III, XIII, XIV)

- [X] T016 Check that `go.mod` and `go.sum` are unchanged (`git diff --exit-code go.mod go.sum`), that the feature stays in the one root package so no graduation criterion of `adrs/001-system-architecture.md` is met, and that `specs/004-configuration-and-page-keys/contracts/api.md` only adds to the present API, so `apidiff` in CI has no incompatible change to report

**Checkpoint**: glossary, amendments, ADR, contract and red tests exist

---

## Phase 3: User Story 1 - Derive a storage key from a timestamp (Priority: P1) 🎯 MVP

**Goal**: a timestamp and an archive give page number, row, sort key and expiry

**Independent Test**: `slot_test.go` and `ExampleArchive_At`

- [X] T017 [US1] In `archive.go` write the check of one archive by itself, an unexported method used by `At` and later by `Resolve`: `ID` from 0 to 35; `Step` a positive whole number of seconds; `Page` a whole number of seconds and at least 1 minute; `Retention` a positive whole number of seconds; `Step` divides `Page` (rule 1). Add to `errors.go` the unexported `faults.SafeN` reasons, each with `archive %d` and the value, used as `reason.With(ErrInvalidConfig, …)`
- [X] T018 [US1] In `slot.go` implement `Archive.At` and the methods `Page`, `Row` and `Expiry` as data-model.md, "Slot", says: check the archive first (T017); take `t.Unix()`, and refuse a negative value and a page number above 60466175 with `ErrOutOfRange`; page number `seconds / page`, row `(seconds mod page) / step`, expiry `(page number + 1) × page + retention`, all in `int64`. `Slot` keeps the archive id, page number, row and expiry in unexported fields; `Expiry` is `time.Unix(…, 0).UTC()`. With an error the `Slot` is zero. Reasons in `errors.go`
- [X] T019 [US1] In `slot.go` implement `Slot.SortKey(chunk int)`: refuse a chunk outside 0 to 1295 with `ErrOutOfRange` and `""`; otherwise join the id, the page number and the chunk, each through `strconv.FormatInt(value, 36)` and padded on the left with `0` to 1, 5 and 2 characters. Reason in `errors.go`
- [X] T020 [US1] Run `task test`: scenarios 1.1–1.6, the edge cases of `slot_test.go` and `ExampleArchive_At` pass. Tests of later stories may still fail

**Checkpoint**: the published keys and expiry are reproduced

---

## Phase 4: User Story 2 - Refuse a configuration that would lose data (Priority: P1)

**Goal**: a mistake is refused by `Config.Resolve`, with the field or the archive named

**Independent Test**: scenarios 2.1–2.7 of `config_test.go` and `ExampleConfig_Resolve_invalid`

- [X] T021 [US2] In `config.go` fill in the defaults in unexported functions that `Resolve` uses, without changing the receiver: a zero `FlushInterval` becomes 60 s, `FlushTimeout` 1 s, `Window` 300 s, `LateLimit` 24 h; nil or empty `Archives` become the three of [storage.archives], made anew on each call; `Sink` zero is `Direct`. No package variable holds the archives
- [X] T022 [US2] In `config.go` refuse with `ErrInvalidConfig`, in this order: a sink that is neither `Direct` nor `Queue`; `FlushInterval` negative and not `EveryInvocation`; a negative `FlushTimeout`; `Window` negative or above 300 s, in direct mode too; a negative `LateLimit`. Each reason names the field. Nothing is clamped or ignored. With any error `Resolve` returns `Config{}`. Reasons in `errors.go`
- [X] T023 [US2] Check the archives in `config.go` and `archive.go`: first each one by itself in list order with the function of T017, refusing an id already used; then each pair of neighbours in list order, in this order: the coarser `Step` is a larger multiple of the finer `Step` (names the coarser); the coarser `Step` divides the finer `Page` (rule 2, coarser); the coarser `Retention` is above the finer `Retention` (rule 3, coarser); the finer `Retention` is above the coarser `Page` (rule 3, finer). Each reason contains `archive N` with the id; reasons in `errors.go`
- [X] T024 [US2] In `config.go` check rule 4 last: refuse when `LateLimit >= Archives[0].Retention - time.Hour` (research.md, R8), naming the finest archive; reason in `errors.go`
- [X] T025 [US2] Not yet `Sink: Queue`: `Resolve` in `config.go` returns `ErrNotImplemented`, before every other check, with a reason in `errors.go` that names the capability, such as `Sink Queue: queue mode is not implemented`
- [X] T026 [US2] Not yet rule 5 of [config.retention]: extend the reason of T025 in `errors.go` to name it too, `Sink Queue: queue mode, with its check of the SQS message retention against LateLimit, is not implemented`. No field and no check for the SQS retention is added, because only `Sink: Queue` could use one and it is refused
- [X] T027 [US2] Run `task test`: scenarios 2.1–2.7, the validation edge cases and `ExampleConfig_Resolve_invalid` pass

**Checkpoint**: no configuration that would lose data is accepted

---

## Phase 5: User Story 3 - Set only what differs from the defaults (Priority: P2)

**Goal**: an empty configuration works, and its effective settings are the caller's own

**Independent Test**: scenarios 3.1–3.5 of `config_test.go` and `ExampleConfig_Resolve`

- [X] T028 [US3] Complete in `config.go` what scenarios 3.1–3.5 still find: the returned `Archives` share no memory with the list of the receiver (`slices.Clone`), `Resolve` neither changes nor keeps that list, `EveryInvocation` is returned as it is, and resolving a result again gives an equal one
- [X] T029 [US3] Run `task check`: every test of `config_test.go`, `slot_test.go` and `example_test.go` passes, with the race detector

**Checkpoint**: all three stories work

---

## Phase 6: Not Yet Capabilities

T025 and T026 return the typed error for the two items that a caller can ask for. The contract has no function or field that could be asked for the two below, so no function can return an error for them, and adding one would extend the public API and fix a shape that a later issue has to design (plan.md, Assumptions made in this step; as in F0001 to F0003). Each stays absent, is named as not implemented, and is checked.

- [X] T030 Serialised form of [config.source]: add "the serialised form of the configuration for the environment variable" to the section `Not implemented yet` of `README.md`, and say in the GoDoc of `Config` in `config.go` that it has no serialised form yet; check that no field has a `json` tag and that nothing in the root package encodes, decodes or reads a `Config` from the environment
- [X] T031 Read-only archives: add "read-only archives kept after a change of step or page" to that section of `README.md`, and say in the GoDoc of `Archive` in `archive.go` that a change of `Step` or `Page` needs a new id and that the old archive cannot yet be kept as read-only; check that `Archive` has the four fields of the contract only

---

## Phase 7: Polish & Cross-Cutting Concerns

- [X] T032 [P] Correct `doc.go`: describe `Config`, `Resolve` and `Archive.At` with a short snippet; say that a zero field means its default, that `EveryInvocation` flushes on every invocation, and that a sort key is permanent once stored; add to the list of what is not implemented queue mode, the serialised configuration and read-only archives, and keep "storage of segments"; replace the sentence that every value but `Rows` is immutable with the guarantee of [arch.nfr] as T003 amends it
- [X] T033 Give every exported identifier of `config.go`, `archive.go`, `slot.go` and `errors.go` a GoDoc comment that starts with its name and states behaviour, defaults, errors, ownership and concurrency safety as contracts/api.md says: each field of `Config` states its default, `Archive` says that its fields have no defaults, `Resolve` neither changes nor keeps the list of archives and the caller owns the result, no method panics, no clock or time zone is used
- [X] T034 [P] Complete `README.md`: the introduction names configuration and page keys, a short section shows `Config{}.Resolve()` and `Archive.At` with the example time, its sort key `00apgx00` and expiry 1798624800, and "chunks and storage of segments" in `Not implemented yet` is narrowed to what is still absent (choosing chunks and storing pages), with queue mode added
- [X] T035 Validate `specs/004-configuration-and-page-keys/quickstart.md`: `task check`, and `task cover` with every exported function covered
- [X] T036 Run `task check` as `Taskfile.yml` defines it and fix what it reports without weakening a test

---

## Phase N: Constitution Compliance Verification

Check each item of the implementation checklist in `.specify/memory/constitution.md`; a task is ticked only when its check holds.

- [X] T037 Principles I and II: `adrs/005-configuration-and-page-keys.md` and the amendments in `specs/004-configuration-and-page-keys/amend.md` match the code, the glossary names every exported identifier, [arch.nfr], `doc.go` and the GoDoc of `Config` state the same concurrency guarantee, and `tars spec lint` passes
- [X] T038 Principles III, IV and V: one flat root package, one file per concept (`config.go`, `archive.go`, `slot.go`), no inline comments, no function over 25 lines, value receivers and unchanged arguments, and the exported identifiers equal `specs/004-configuration-and-page-keys/contracts/api.md`
- [X] T039 Principles VI and VIII: each of the 18 scenarios of `specs/004-configuration-and-page-keys/spec.md` has a black-box test that passes under `-race` and changed little since T015; `it/v2` is the only assertion library; nothing parses untrusted bytes, so no fuzz test is due, and there is no new hot path, so no benchmark
- [X] T040 Principle VII: `go.mod` has no new dependency; the root package has no technology SDK, `os` file function, clock read, cgo or `unsafe`
- [X] T041 Principles IX, X and XI: no functional option or boolean parameter, the zero value of each `Config` field is its default, errors name the field or the archive, no panic reachable through the API, no `os.Exit`, output, environment read, mutable package variable, `init()` or goroutine outside tests
- [X] T042 Principles XII, XIII and XIV: every exported identifier has GoDoc, errors go through `faults` in `errors.go`, `go.mod` and `go.sum` are unchanged, and a last `task check` passes (Done when 5)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (1)**: none
- **Design Preconditions (2)**: after Setup, in the order 2a → 2b → 2d → 2e (2c has no task); blocks all stories
- **US1 (3)** → **US2 (4)** → **US3 (5)**: `Resolve` checks an archive with the function that US1 writes for `At`, and US3 builds on the defaults that US2 needs for its scenarios
- **Not Yet (6)**, **Polish (7)**: after the stories
- **Compliance (N)**: last

### Scenarios that close in an earlier or later story

| Scenario | Belongs to | Passes after |
| --- | --- | --- |
| 3.1–3.4, which the defaults and field checks of US2 already meet | US3 | T022 |

### Parallel Opportunities

- T011 and T014 beside T007–T010: other files than `slot_test.go`; they use its fixtures, so the package compiles once T007 is written
- T032 beside T034: `doc.go` and `README.md`

## Parallel Example: Acceptance Tests

```text
Task: T007–T010 slot_test.go (US1), in sequence
Task: T011–T013 config_test.go (US2, US3), in sequence
Task: T014 example_test.go
```

The implementation of the stories runs in sequence, because they share `config.go`, `archive.go` and `errors.go`.

## Implementation Strategy

**MVP**: Phases 1–3 derive the published keys. It is a checkpoint and not a release: a key is permanent once stored, and no archive is validated as a whole yet.

**Incremental delivery**: validation (US2), then ownership and the sentinel (US3), then the Not yet items, documentation and compliance. The issue is done only after Phase N.
