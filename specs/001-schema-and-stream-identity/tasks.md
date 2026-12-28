---

description: "Task list for schema and stream identity (F0001)"
---

# Tasks: Schema and Stream Identity

**Input**: Design documents from `specs/001-schema-and-stream-identity/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/api.md, quickstart.md

**Normative source**: [schema.streams] and [model.stream-types], read with `tars spec show schema.streams model.stream-types`.

**Tests**: required (constitution, Principles VI and VIII). Every test is written before the code it tests, compiles, and fails on an assertion.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an open task)
- **[Story]**: the user story of spec.md (US1–US5)
- Paths are relative to the repository root

## Rules for every task

- Build and test only through `task` (`task check`, `task test`, `task cover`, `task deps`).
- No inline or block comments; only GoDoc comments. Functions have at most 25 lines. No `TODO`, no `t.Skip`.
- Nothing is exported beyond `specs/001-schema-and-stream-identity/contracts/api.md`.
- Tests use `github.com/fogfish/it/v2` only, call `t.Parallel()`, and are in package `unwatch_test`.
- The fixtures declare a package variable `errors`. No file of package `unwatch_test` may import the package `errors` under that name; import it as `stderrors "errors"`.
- A test never indexes a slice without checking its length first. A panic would stop the whole test binary and hide the other failures.
- Commit messages start with `F0001:`.

## Done when → test task

| Done when of the issue | Test task | Implemented by |
| --- | --- | --- |
| `latency.URN("query")` is `urn:gateway:latency:query` | T009 | T017–T019 |
| duplicate number, zero number and duplicate label are refused, and the error names the stream | T010 | T021–T023 |
| an undeclared label resolves to `other`, and appending keeps the indexes | T011 | T018, T019, T025 |
| the declarations of [schema.streams] compile as a Go example | T008 | T019 |
| `task check` passes | T015 (red first) | T041, T048 |

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: the Go module and the mandated libraries

- [X] T001 Write `go.mod` with exactly `module github.com/fogfish/unwatch` and `go 1.26`
- [X] T002 Add the mandated libraries to `go.mod` with `go get github.com/fogfish/faults@v0.3.2` and `go get github.com/fogfish/it/v2@v2.2.4`; do not run `go mod tidy` yet, because nothing imports them (T015 does)

---

## Phase 2: Design Preconditions

**⚠️ CRITICAL**: no user story work starts before this phase is complete

### Phase 2a: Domain Vocabulary & Glossary (Principle II)

- [X] T003 Add the glossary as the new block `arch.glossary`, added by this feature. Write `/Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/F0001/glossary.md` with first line `<a id="arch.glossary"></a>`, heading `## Glossary` and a table of term, definition and Go identifier for: namespace (type parameter `N`), stream (`CounterStream`, `GaugeStream`, `HistogramStream`; `Stream` in a schema), stream type (`StreamType`), counter, gauge, histogram, number (`Stream.Number`), URN (`URN`), label (`Labels`), other, label index (position in `Stream.Labels`), unit (`Unit`), heartbeat (`Heartbeat`), schema (`Schema`, `NewSchema`), selection (`CounterSelection`, `GaugeSelection`, `HistogramSelection`), sample (`Sample`), database (`Database`, `DB`). Then run `tars spec amend arch.glossary --issue F0001 --after arch.decisions --why "Principle II requires a glossary" --file /Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/F0001/glossary.md` and `tars spec lint`; commit `specs/001-schema-and-stream-identity/amend.md`

### Phase 2b: Public API Contract Design (Principle IX)

- [X] T004 Check `specs/001-schema-and-stream-identity/contracts/api.md` against `tars spec show schema.streams` and spec.md: builder steps, no options, no `Config` (the feature has no setting of the library), one exported error `ErrInvalidSchema`. It is the agreed API; correct the contract before any code if it disagrees. Add to it, and to `data-model.md`, what spec.md says of the zero values of the stream and selection types and of `DB` for a kind without a usable name, and correct R4 of `research.md` to plan.md, decisions 1 and 2

### Phase 2c: External Interface Design (Principle VII)

The feature takes no external effect, so it declares no interface. It adds one dependency.

- [X] T005 Add the dependency to `go.mod` with `go get github.com/fogfish/gold@v0.0.3`, then run `task deps`; nothing imports it before T006 is done
- [X] T006 Write `adrs/002-stream-identity-and-declarations.md` with Status Accepted, Context, Decision and Consequences. Decision: (a) identity is built with `github.com/fogfish/gold`, given by the maintainer (specs/001-schema-and-stream-identity/questions.md, round 1) and decision 7 of [arch.decisions]; (b) declarations are builder steps, not options; a config struct stays the way to configure the library. Record why the standard library is insufficient (it has no typed URN), the MIT license, version v0.0.3 of 2026-11-19, maintenance by the author of Unwatch, and the transitive modules `golem/optics` v0.14.0 and `golem/hseq` v1.3.0 (research.md, R2). Read the `LICENSE` files of the two transitive modules; if they cannot be read, state in the ADR that they were not checked

### Phase 2d: Acceptance Test Design (Principle VIII)

One test function for each of the 24 scenarios of spec.md, each with the GoDoc line `// Scenario X.Y from specs/001-schema-and-stream-identity/spec.md`. Every test function has at least one assertion that the stubs of T007 get wrong.

- [X] T007 Write stubs of the whole contract that compile and return zero values, without comments, in `unit.go` (`Unit`, `Item = "item"`, `Byte = "byte"`, `Millisecond = "ms"`, `Microsecond = "us"`, `PerMille = "permille"`), `errors.go` (`ErrInvalidSchema = faults.Type("invalid schema")`), `stream.go` (`StreamType`, `TypeCounter = "counter"`, `TypeGauge = "gauge"`, `TypeHistogram = "histogram"`, the three stream types with constructors and methods), `sample.go` (three selections and `Sample`), `schema.go` (unexported interface `declaration` with one method returning `Stream`, implemented by the three stream types; `Stream`, `Schema`, `NewSchema`, accessors) and `database.go` (`Database`, `DB`). Signatures exactly as in contracts/api.md; no stub panics
- [X] T008 Write `example_test.go`: the declarations of [schema.streams] copied without a change (types `Gateway`, `Requests`, `Errors`, `Latency`, `Storage`; variables `requests`, `errors`, `latency`, `storage`), the identity types `Tenant` and `Instance`, its function `Schema()`, and `func Example()` that prints, with an `// Output:` block, the lines `urn:gateway:requests`, `urn:gateway:errors`, `urn:gateway:latency`, `urn:gateway:storage`, `urn:gateway:latency:query` and, for `latency.URN("delete")`, `urn:gateway:latency:other` (scenario 1.1, Done when 4). All other test files use these fixtures
- [X] T009 [P] Write `identity_test.go` for scenarios 1.2–1.5 (Done when 1; `Example` of T008 is scenario 1.1). 1.2: `latency.URN("query")` is `urn:gateway:latency:query`. 1.3: `latency.URN()` is `urn:gateway:latency`. 1.4: `latency.URN("delete")` is `urn:gateway:latency:other`. 1.5: after `Labels`, `Heartbeat` and `Unit` the new declaration differs and the original does not, seen through `URN` for labels and through `NewSchema(…).Streams()` for unit and heartbeat. Add table cases for an empty label value, two label values, `Query` and `urn:a:b`, all resolving to `other`
- [X] T010 [P] Write `schema_test.go` for scenarios 2.1–2.8 (Done when 2). Refusals match `unwatch.ErrInvalidSchema` with `errors.Is`, return an empty schema, and their text contains what the table of contracts/api.md lists: for a duplicate number both URNs and the number; for a zero and a negative number the URN and the number; for a duplicate label, in one `Labels` step and in two, the URN and the label. Also: labels `""`, `"a:b"`, `"urn:a:b"` and `"other"`; duplicate URN; negative heartbeat; a stream type `[]string`, a generic type, and a type given the name `""` or `"a:b"` with `gold.Register` (position from 1 and number); a nil interface and a nil pointer to a stream (position); the zero value of each of the three stream types (refused as number not positive, the text has its URN, no panic); two mistakes report the first stream; a schema without streams is valid; `Streams()` of a changed returned slice or a changed argument slice is unaffected; goroutines that read one schema and derive declarations at once pass under the race detector
- [X] T011 [P] Write `label_test.go` for scenarios 3.1–3.3 (Done when 3), reading indexes from `NewSchema(latency…).Streams()[0].Labels()` after a length check. 3.1: the list is `other`, `query`, `mutate`. 3.2: after `.Labels("delete")` it is `other`, `query`, `mutate`, `delete`, and the original declaration still has three. 3.3: `latency.With("delete").Observe(1).URN()` is `urn:gateway:latency:other` and position 0 is `other`. Also: a changed argument slice of `Labels` and a changed returned list have no effect; two declarations derived from one do not share labels; a stream without labels lists `other` only; a table with many appended labels keeps every earlier index
- [X] T012 [P] Write `sample_test.go` for scenarios 4.1–4.6, reading `URN`, `Value` and `Valid` of each sample. 4.5: `requests.Add(-1)` and `latency.Observe(-1)` are invalid and keep the value `-1`; 4.6: `storage.Observe(-1)` is valid. Also: zero is valid for all three types; `math.MinInt64` and `math.MaxInt64` are kept; `With` on a stream without labels and `With("")` give `other`; the zero `unwatch.Sample{}` is invalid with an empty URN; `Add` or `Observe` of each zero selection, such as `unwatch.CounterSelection{}`, gives an invalid sample with an empty URN; a zero declaration, such as `unwatch.CounterStream[Gateway, Requests]{}`, answers `URN`, `With` and `Add` without a panic, and its `Add(-1)` is invalid; a sample of a stream with a `[]string` type has an empty URN and nothing panics
- [X] T013 [P] Write `database_test.go` for scenarios 5.1–5.2 with the types `Tenant` and `Instance` of T008. 5.1: two `unwatch.DB(gold.ToIRI[Tenant]("acme"))` are equal and differ from `unwatch.Database{}`. 5.2: the databases of tenant `acme` and instance `acme` differ. Also: `gold.IRI[Tenant]("acme")` equals `gold.ToIRI[Tenant]("acme")`; an empty identity gives `unwatch.Database{}`; so do the identities `gold.IRI[[]string]("acme")`, `gold.IRI[struct{}]("acme")` and one of a generic type, without a panic
- [X] T014 Add to `example_test.go` one example with `// Output:` for each further story: `ExampleNewSchema` (stories 2 and 3: number and labels of each stream of `Schema()`), `ExampleCounterStream_Add` (story 4: URN, value, validity) and `ExampleDB` (story 5: two databases of one tenant are equal, those of a tenant and an instance are not)
- [X] T015 Run `go mod tidy`, then `task check`, before any implementation (Done when 5, red state): `fmt`, `vet` and `build` pass, and `test` fails on assertions only, with no panic and no compile error. A failure of any other kind is fixed in the stubs or tests first

### Phase 2e: Dependency, Compatibility & Graduation Review (Principles III, XIII, XIV)

- [X] T016 Check `go.mod` and the tree: direct requirements are `gold`, `faults` and `it/v2` only; no `replace`, `vendor/` or `go.work`; one root package, no SDK, no nested module, so no graduation criterion of `adrs/001-system-architecture.md` is met; no release tag exists, so `apidiff` has nothing to compare

**Checkpoint**: contract, ADR, glossary and red tests exist

---

## Phase 3: User Story 1 - Declare typed streams with a stable identity (Priority: P1) 🎯 MVP

**Goal**: every stream and label value has one typed URN

**Independent Test**: `identity_test.go` (1.1–1.4) and `Example`

- [X] T017 [US1] Implement in `urn.go` the unexported generic function that calls `gold.ToURN[N, S]` with the optional label. It turns a panic of `gold` into an error by `recover`, and returns an error when the name of `N` or of `S` is empty or contains `:` (research.md, R3 and R4; read the source of `gold` for the exact behaviour). Add beside it the function for the kind of a database, guarded by the same rule, for T030. No other code calls `gold` where it reads a type name
- [X] T018 [P] [US1] Implement in `label.go` the unexported constant for `other`, the validity rule (not empty, contains no `:`, is not `other`) and the resolution: exactly one value that is declared and valid is itself; anything else, including several values, is `other`. An invalid label never reaches `gold`
- [X] T019 [US1] Implement in `stream.go` one unexported description held by all three stream types (number, unit, labels, heartbeat), the constructors, and the steps `Unit`, `Labels` (appends into a new slice, never sharing memory) and `Heartbeat` with value receivers. A declaration only stores: it never calls `gold`, so `gold.Register` in `init` is early enough. `URN()` is the stream, `URN(v…)` the resolved label, and empty when T017 returns an error. The constructors set neither the function that computes the URN nor the stream type: the methods of each stream type supply them, so the zero value of a declaration works like one with the number zero (plan.md, decision 1) (depends on T017, T018)
- [X] T020 [US1] Run `task test`: `Example` and scenarios 1.1–1.4 pass. The unit and heartbeat assertions of 1.5 wait for T022

**Checkpoint**: identity works without a schema

---

## Phase 4: User Story 2 - Collect streams into a checked schema (Priority: P1)

**Goal**: `NewSchema` refuses every mistake and names the stream

**Independent Test**: `schema_test.go`

- [X] T021 [US2] Add to `errors.go` one unexported `faults.SafeN` constant for each row of the error table of contracts/api.md (number not positive, number used twice, URN used twice, label declared twice, label not allowed, negative heartbeat, no usable name, nil stream), each used as `reason.With(ErrInvalidSchema, …)` so that `errors.Is` matches `ErrInvalidSchema`
- [X] T022 [US2] Implement in `schema.go` the method of `declaration` for the three stream types, `Stream` with `URN`, `Number`, `Type`, `Unit` (`Item` when none is declared) and `Heartbeat`, and `Schema.Streams()` that returns a copy. The zero `Schema` is valid and empty. `Stream.Labels` follows in T025
- [X] T023 [US2] Implement `NewSchema` in `schema.go`: check stream by stream in the given order and return the first failure with an empty schema. Order: (1) present, guarding a nil interface and a nil pointer by `recover`, with a usable name; (2) number positive; (3) labels valid and unique; (4) heartbeat not negative; (5) no earlier stream has its number; (6) no earlier stream has its URN. Keep each check a small function (depends on T021, T022)
- [X] T024 [US2] Run `task test`: scenarios 2.2–2.8, 2.1 except its labels, and 1.5 pass

**Checkpoint**: stories 1 and 2 work

---

## Phase 5: User Story 3 - Keep label positions stable (Priority: P1)

**Goal**: `other` is at 0 and appending a label moves no other

**Independent Test**: `label_test.go`

- [X] T025 [US3] Implement in `label.go` the label table, a new slice of `other` followed by the declared labels in order, and `Stream.Labels()` in `schema.go` that returns a copy of it, so the position is the label index (depends on T022)
- [X] T026 [US3] Run `task test`: scenarios 3.1–3.2, 2.1 and `ExampleNewSchema` pass. The sample assertion of 3.3 waits for T028

**Checkpoint**: what a segment will store is fixed

---

## Phase 6: User Story 4 - Make samples of a stream (Priority: P2)

**Goal**: `Add`, `Observe` and `With` make samples with no other effect

**Independent Test**: `sample_test.go`

- [X] T027 [US4] Implement in `sample.go` `CounterSelection`, `GaugeSelection` and `HistogramSelection` (description, URN function, stream type and resolved label), each with its one method `Add` or `Observe`, and `Sample` with `URN` (computed on demand through T017; empty for a sample without a stream or with an unusable name), `Value` (always as given) and `Valid` (false for a negative value on a counter or a histogram, and for a sample without a stream). The zero selection and the zero `Sample` have no URN function, which is what "without a stream" means; neither panics. Making a sample computes no URN
- [X] T028 [US4] Implement in `stream.go` `With` (resolves the label with T018), `Add` on counters and `Observe` on gauges and histograms (no label, so the sample belongs to the stream itself) (depends on T027)
- [X] T029 [US4] Run `task test`: scenarios 4.1–4.6, 3.3 and `ExampleCounterStream_Add` pass

**Checkpoint**: stories 1–4 work

---

## Phase 7: User Story 5 - Name a database (Priority: P2)

**Goal**: an opaque, comparable database name from any `gold` identity

**Independent Test**: `database_test.go`

- [X] T030 [P] [US5] Implement in `database.go` `Database` as one unexported text and `DB[T]`, which adds the prefix of the kind to an identity that lacks it and gives the zero `Database` for an empty one or for a kind without a usable name. It gets the kind only through the guarded function of T017 (depends on T017)
- [X] T031 [US5] Run `task check`: every test and example passes

**Checkpoint**: all five stories work

---

## Phase 8: Not Yet Capabilities

The issue leaves these out. The contract has no function that could be asked for any of them, so no function can return a "not implemented" error, and adding one would extend the public API and fix the shape a later issue has to design (spec.md, Assumptions). Each stays absent, is named as not implemented, and is checked.

- [X] T032 Recording of samples: start the section `Not implemented yet` in `README.md` with "recording of samples"; check that the root package has no `Recorder`, `Record` or `Absorb`, and that nothing drops or counts invalid samples
- [X] T033 Aggregation of samples: add "aggregation of samples" to that section of `README.md`; check that the root package has no `Rows` type and no buckets or sums
- [X] T034 Encoding of samples: add "encoding of samples" to that section of `README.md`; check that no type has `Encode`, `MarshalBinary` or `MarshalJSON`
- [X] T035 Slog attributes: add "slog attributes" to that section of `README.md`, and state in the GoDoc of `Sample` in `sample.go` that passing it to `log/slog` is not implemented yet ([adapter.slog]); check that no file imports `log/slog` and `Sample` has no `LogValue`
- [X] T036 OpenTelemetry mapping: add "OpenTelemetry mapping" to that section of `README.md`; check that `go.mod` has no OpenTelemetry module and there is no `otel` directory

---

## Phase 9: Polish & Cross-Cutting Concerns

- [X] T037 [P] Write `doc.go`: the package comment with purpose, a minimal usage snippet of declaration, schema and sample, and what is not implemented yet
- [X] T038 Give every exported identifier in `unit.go`, `errors.go`, `stream.go`, `sample.go`, `schema.go` and `database.go` a GoDoc comment that starts with its name and states behaviour, errors, concurrency safety and ownership of arguments and results; `Unit` states that empty means `Item`
- [X] T039 Complete `README.md`: purpose, `go get github.com/fogfish/unwatch`, quick start with the declarations of [schema.streams], supported Go versions (1.26 and 1.27) and the pkg.go.dev link
- [X] T040 Validate `specs/001-schema-and-stream-identity/quickstart.md`: `task deps`, `task check`, `task cover` (every exported function covered; its step 3 is the `Example` run by `task check`), then `go mod tidy` and `git diff --exit-code go.mod go.sum`
- [X] T041 Run `task check` and fix what it reports without weakening a test

---

## Phase N: Constitution Compliance Verification

Check each item of the implementation checklist in `.specify/memory/constitution.md`; a task is ticked only when its check holds.

- [X] T042 Principles I and II: `adrs/002-stream-identity-and-declarations.md` and the amendments in `specs/001-schema-and-stream-identity/amend.md` match the code, the glossary names every exported identifier, and `tars spec lint` passes
- [X] T043 Principles III, IV and V: one flat root package, one file per concept, no inline comments, no function over 25 lines, and the exported identifiers equal `specs/001-schema-and-stream-identity/contracts/api.md`
- [X] T044 Principles VI and VIII: each of the 24 scenarios of spec.md has a black-box test that passes under `-race` and changed little since T015; `it/v2` is the only assertion library; nothing decodes bytes and no hot path is named, so no fuzz test or benchmark is due
- [X] T045 Principle VII: the only new direct dependency outside the mandated libraries is `gold`; no technology SDK, no `os` file function, no cgo or `unsafe`
- [X] T046 Principles IX, X and XI: no functional option or boolean parameter, no panic reachable through the API, no `os.Exit`, output, environment read, mutable package state, `init()` or goroutine outside tests; the fixtures of the tests are the only package variables
- [X] T047 Principles XII, XIII and XIV: every exported identifier and the package have GoDoc, errors go through `faults`, `go mod tidy` changes nothing, and `go.mod` has `go 1.26` and no `replace`
- [X] T048 Run `task check` once more; it passes (Done when 5)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (1)**: none
- **Design Preconditions (2)**: after Setup, in the order 2a → 2b → 2c → 2d → 2e; blocks all stories. No code imports `gold` before T006
- **US1 (3)** → **US2 (4)** → **US3 (5)** → **US4 (6)**: label indexes are read through a schema, and samples reuse label resolution
- **US5 (7)**: needs Phase 2 and T017
- **Not Yet (8)**, **Polish (9)**: after the stories
- **Compliance (N)**: last

### Scenarios that close in a later story

| Scenario | Story | Passes after |
| --- | --- | --- |
| 1.5 (unit, heartbeat) | US1 | T022 |
| 2.1 (labels) | US2 | T025 |
| 3.3 (sample) | US3 | T028 |

### Parallel Opportunities

- T009–T013 after T008: five test files
- T018 beside T017: `label.go` and `urn.go`
- T030 (US5) beside any of Phases 4–6, after T017
- T037 beside T039

## Parallel Example: Acceptance Tests

```text
Task: T009 identity_test.go (US1)
Task: T010 schema_test.go (US2)
Task: T011 label_test.go (US3)
Task: T012 sample_test.go (US4)
Task: T013 database_test.go (US5)
```

Stories US1–US4 share `stream.go` and `schema.go`, so their implementation runs in sequence.

## Implementation Strategy

**MVP**: Phases 1–3 give typed declarations with stable URNs. It is a checkpoint and not a release: without `NewSchema` a wrong number is not refused.

**Incremental delivery**: the schema (US2), label indexes (US3), samples (US4), the database (US5), then documentation and compliance. The issue is done only after Phase N.

## Outside this issue

- The GitHub Actions workflows that the constitution requires were outside the issue (plan.md, Gap). Round 2 of the review asked for them in this pull request (V2-01).
- [write.binding] still passes the default database as an option; the issue that builds the Recorder amends it.

---

## Phase 10: Convergence

- [X] T049 CRITICAL: record the non-functional requirements in the specification, as the new block `arch.nfr` added by this feature. Write `/Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/F0001/nfr.md` with first line `<a id="arch.nfr"></a>`, heading `## Non-functional requirements` and three items: performance budget (none is set and no hot path is named yet; research.md, R11); concurrency guarantees (every value of package `unwatch` is immutable and safe for concurrent use, and this feature starts no goroutine and keeps no mutable package state); supported Go versions (the two most recent releases, 1.26 and 1.27 today, with `go 1.26` as the minimum in `go.mod`). Then run `tars spec amend arch.nfr --issue F0001 --after arch.glossary --why "Principle I requires the non-functional requirements" --file /Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/F0001/nfr.md` and `tars spec lint`; commit `specs/001-schema-and-stream-identity/amend.md` per Constitution I (missing)

## Phase V1: Review — round 1 of pull request #3 (2026-12-28 18:03Z)

Found by tars: the reviewers' comments, one task per comment; their full text is in `/Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/F0001/review.md`. A design task goes through the bugfix flow; tick a task once its comment is addressed.

- [X] V1-01 [inline 5077066335] code `urn.go`: add for each source code file int he project. Keep adding them for future files.
- [X] V1-02 [inline 5077086076] code `stream.go`: Explain role of the number as a unique per schema. Use const + atoi in all examples

## Phase V2: Review — round 2 of pull request #3 (2026-12-28 18:10Z)

Found by tars: the reviewers' comments, one task per comment; their full text is in `/Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/F0001/review.md`. A design task goes through the bugfix flow; tick a task once its comment is addressed.

- [X] V2-01 [issue 8159618992] code: Setup a minimal GitHub Actions for this library. See either gold or dynamo
