---

description: "Task list for the Reader (F0007)"
---

# Tasks: Reader

**Input**: Design documents from `specs/007-reader/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/api.md, quickstart.md

**Normative source**: read with one call, `tars spec show read.path read.percentiles storage.archives storage.consolidation model.stream-types example.late-ttl`. Where a document of this feature and a block differ, the block wins, except for the points that T003 amends.

**Tests**: required (constitution, Principles VI and VIII). Every test is written before the code it tests, compiles, and fails on an assertion.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an open task)
- **[Story]**: the user story of spec.md (US1–US5). As the constitution asks, the tests of all stories are written in Phase 2d and carry no label; their GoDoc names the scenario
- Paths are relative to the repository root. The state directory is `/Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/F0007/`

## Rules for every task

- Build, test and benchmark only through `task` (`task build`, `task test`, `task cover`, `task check`, `task bench`). Run them in the foreground. Tick a task only after its check has passed. No module is added. The `go test -run` rows of quickstart.md are covered by `task test`.
- Write files with the file tools, not with shell heredocs.
- Every new `.go` file starts with the MIT license header that `errors.go` has.
- No inline or block comments; only GoDoc comments. Functions have at most 25 lines. No `TODO`, no `t.Skip`. `Reader` has pointer receivers, as contracts/api.md writes them, so that a nil `*Reader` returns `ErrInvalidConfig` (T011); the methods of every other new type have value receivers.
- Nothing is exported beyond `specs/007-reader/contracts/api.md`.
- The root package already uses the names `reader` (the decoder in `varint.go`), `resolve` (`label.go`), `key`, `summary`, `selection`, `declaration` and `page`. Do not declare them again.
- Tests use `github.com/fogfish/it/v2` only, are in package `unwatch_test`, call `t.Parallel()` on the outer test only, and carry the GoDoc line `// Scenario X.Y from specs/007-reader/spec.md` when they prove a scenario. Every test function of the Reader has `Reader`, `Snapshot` or `Quantile` in its name.
- Package `unwatch_test` already has `seed`, `quickly()` and `clock(h, m, s)` (`rows_test.go`), `day`, `finest()`, `defaultArchives()` and `exampleTime`, 2026-12-28 09:05:20 UTC (`slot_test.go`), the streams `requests`, `errors`, `latency`, `storage` (`example_test.go`), `calls`, `unlisted`, and `testClock`, `tenant(name)` and `acme()` (`recorder_test.go`, `key_test.go`). The names `fixture`, `snapshot`, `errors`, `consolidatedRows`, `consolidatedSegment`, `holds`, `level`, `drawn` and `changed` are taken; import the standard package as `stderrors "errors"`.
- Time comes from `Config.Clock`, controlled by the test. No test sleeps or needs a network or credentials.
- A stub returns zero values, so a test never indexes a series or divides by a step before an `it.Then(t).Must(…)` has checked it. Every test has at least one assertion that the stubs get wrong: where the expected result is "nothing", the same test also asserts a case with a result.
- The specification changes only through `tars spec amend`. Nothing under `.tars/backlog` is changed.
- Commit messages start with `F0007:`.

## Done when → test task

| Done when of the issue | Test task, written first | Implemented by |
| --- | --- | --- |
| Table of [read.path], row 1: finer page only | T012 (scenario 2.1) | T026, T031 |
| Row 2: coarse segment only | T012 (scenario 2.2) | T031 |
| Row 3: both | T012 (scenario 2.3) | T031 |
| Row 4: neither, within retention | T016 (scenarios 4.1, 4.2) | T027, T037 |
| Row 5: neither, before the retention of the coarsest archive | T016 (scenario 4.6) | T037 |
| Row 6: no page in the whole range | T010 (scenario 1.5) | T027 |
| The same series from fine, consolidated and mixed chunks, as in [example.late-ttl] | T013 (scenario 2.4) | T031, T034, T037 |
| The finer archive is queried before the coarser one | T013 (scenarios 2.5, 2.6) | T026 |
| Percentiles within the error of [read.percentiles] and within the stored minimum and maximum | T015 (scenario 3.4, property) | T035 |
| A missing row is zero for a counter, unknown for a percentile, carried up to `heartbeat` for a gauge | T016 (scenarios 4.1–4.3) | T037 |
| An empty range returns an empty series and no error | T010 (scenarios 1.5, 1.6) | T027, T028 |
| `task check` passes | T021 (red first) | T029, T032, T036, T038, T040, T051 |

## Not yet → task

The command that asked for this list wants a typed "not implemented" error naming the capability for every item. Such an error fits where the public API lets a caller ask for the capability. None of the three items has a function, type or field in `contracts/api.md` through which a caller could ask, and adding one only to return an error would extend the public API beyond the issue (spec.md, Assumptions; plan.md, Assumptions made in this step). They stay absent, are named as not implemented, and are checked. The one "not implemented" error that a caller of the Reader can receive is `ErrNotImplemented` for queue mode from `NewReader` (contracts/api.md), tested in T011.

| Not yet of the issue | Task | What a caller sees |
| --- | --- | --- |
| The Consolidator | T041 | nothing can be asked for it; named as not implemented |
| A user interface | T042 | nothing can be asked for it; named as not implemented |
| Alerting | T043 | nothing can be asked for it; named as not implemented |

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: a green starting point

- [X] T001 Run `task check` before any change; it passes. Read `.specify/memory/constitution.md` and the ADRs that plan.md names as binding, `adrs/001-system-architecture.md` to `adrs/007-recorder-and-direct-sink.md`

---

## Phase 2: Design Preconditions

**⚠️ CRITICAL**: no implementation starts before this phase is complete

- [X] T002 Write `adrs/008-reader.md` with Status Accepted, Date, Context, Decision and Consequences, from research.md R1–R12: `NewReader(config, schema, store)`, `Fetch`, `FetchAll` and the immutable `Snapshot`; `Func` as an opaque comparable value and `Delta`; the choice of the step and the smallest multiple; reading all archives from the finest before decoding, and how a source chunk is named; merging per archive and coarsening once; row states, `xff` and reading before a range for gauges; the percentile as the geometric middle of its bucket; `ErrInvalidQuery`; and why no graduation criterion of ADR 001 is met (plan.md, "Graduation": the read path is the second independent process, the criterion is three, and the Consolidator feature has to check again). No new dependency

### Phase 2a: Domain Vocabulary & Glossary (Principle II)

- [X] T003 Amend [arch.glossary]. Print it with `tars spec show arch.glossary`; base the new block on the last version printed (the one of F0006), keep every row, and write it, bookmark `<a id="arch.glossary"></a>` first, to `arch.glossary.md` in the state directory. Add rows, each with definition and Go identifier: reader (`Reader`, `NewReader`); query (`Query` and its fields); fetch (`Reader.Fetch`); function (`Func`, `Rate`, `Sum`, `Average`, `Min`, `Max`, `Last`); percentile (`Quantile`, `P50`, `P99`, `P999`); point (`Point` and its fields); series (result of `Fetch` and `Snapshot.Series`); snapshot (`Snapshot`, `Reader.FetchAll`, `Snapshot.Series`, `Snapshot.Step`); delta (`Delta`); unknown limit, written `xff` (`Config.XFF`); invalid query (`ErrInvalidQuery`). Add the terms of spec.md that have no exported identifier of their own too: selected archive (unexported); selected step (`Snapshot.Step`); source chunk (unexported); missing row (unexported); carried value (unexported, limited by `Heartbeat`). Run `tars spec amend arch.glossary --issue F0007 --why "Principle II: the glossary names the terms and identifiers of the Reader" --file …/arch.glossary.md`, then `tars spec lint`

### Phase 2b: Public API Contract Design (Principle IX)

- [X] T004 Amend five blocks, after T003. Print each with `tars spec show ID` first, base the new block on the last version printed, keep every bookmark and sentence that stays true, write it to `ID.md` in the state directory, apply it with `tars spec amend ID --issue F0007 --why … --file …`, and run `tars spec lint` at the end. (a) [read.path]: its block includes section 7.1 with the bookmark `read.percentiles`, so keep both bookmarks and all of 7.1. Add `FetchAll` and `Snapshot`; the name `Delta`; 500 points when `MaxPoints` is 0; if no archive covers `From` and stays within `MaxPoints`, the coarsest one at the smallest multiple of its step that fits; a chunk that an ignored chunk names is ignored too; an interval that has not begun and has no samples is unknown. (b) [storage.archives]: `xff` is `Config.XFF`, above 0 and at most 1, 0.5 by default, and is the share of unknown rows of the selected archive in a point that combines several. (c) [model.stream-types]: a decrease of a running total gives an unknown difference; which function applies to which stream type (spec.md, FR-013). (d) [config.source]: `Config.XFF` and `Clock` serve the Reader. (e) [arch.nfr]: one `Range` for each configured archive in a read; the memory of a read grows with the chunks that the store returns and the number of points, not with the length of the range; `Reader` and `Snapshot` are immutable and safe for concurrent use, start no goroutine and never write
- [X] T005 Check `specs/007-reader/contracts/api.md` and `data-model.md` against the blocks as amended, read with `tars spec show read.path read.percentiles storage.archives model.stream-types config.source arch.glossary arch.nfr`. The contract is the agreed API; correct these two documents before any code where they disagree

### Phase 2c: External Interface Design (Principle VII)

- [X] T006 Confirm that the Reader needs only `Store.Range` of `store.go` and `Config.Clock`, and declares no new interface for consumers (`selectable` is unexported and only the six stream and selection types implement it); record this in the Decision section of `adrs/008-reader.md`

### Phase 2d: Acceptance Test Design (Principle VIII)

Stubs and helpers first (T007–T009), then the tests. One test for each of the 34 scenarios of spec.md and an example for each story.

- [X] T007 Write compiling stubs of the contract, with the GoDoc of contracts/api.md: in `config.go` the field `XFF float64`; in `errors.go` `const ErrInvalidQuery = faults.Type("invalid query")`; in `function.go` `type Func struct{ kind funcKind; q float64 }`, the variables `Rate`, `Sum`, `Average`, `Min`, `Max`, `Last`, `Delta`, `P50`, `P99`, `P999` and `func Quantile(q float64) Func`, each with a distinct non-zero kind, so that the zero `Func` is none of them; in `query.go` `type selectable interface{ selected() selection }`, `selected` on `CounterStream`, `GaugeStream`, `HistogramStream` (returns `s.unlabelled()`), `CounterSelection`, `GaugeSelection`, `HistogramSelection` (returns `s.of`), and `type Query`; in `reader.go` `type Reader struct{}`, `NewReader` returning `&Reader{}, nil`, `Fetch` returning `nil, nil` and `FetchAll` returning `Snapshot{}, nil`; in `snapshot.go` `type Point`, `type Snapshot struct{}`, `Series` returning `nil, nil` and `Step` returning 0
- [X] T008 Write the helpers in `reader_test.go`: two more gauges, `queued` (`Heartbeat(5 * time.Minute)`) and `transactions` (no heartbeat), with numbers after `numUnlisted`; `readSchema()` of `requests, errors, latency, storage, calls, queued, transactions`; a `journal`, an `unwatch.Store` over `storetest.NewMemory` that records `begin N` and `end N` around every `Range` of archive N, can run a hook after the `end` of a chosen archive and can fail `Range` with a set error; a constructor that joins memory, journal, a `testClock` at `exampleTime` and `unwatch.NewReader` on one `Config`; `put(t, store, archive, chunk, id, records...)`, which folds `record` values into `Rows` of the step of the archive, encodes one segment for each page with `Schema.Encode` and appends it at `archive.At(at).Key(db, chunk)`; `rendered(series)`, which turns points into strings of time, value, count and known, to compare whole series with `it.Seq`
- [X] T009 Write the consolidation helper in `consolidation_test.go`, which plays the Consolidator: `consolidate(t, store, source, target, db, at)` reads the chunks of the source page of `at`, decodes and merges their segments with `Schema.Decode` and `Rows.Merge`, coarsens them to the step of the target archive, encodes them for the target page and appends them at chunk 0 of that page under the id `sortKey[1:]` of the source chunk (7 characters). And a builder that writes the same records in three forms into three stores: all fine; all consolidated (the coarse segments only); mixed as in [example.late-ttl] (old pages consolidated only, recent pages fine only, and some pages both)
- [X] T010 Add the scenarios of story 1 to `reader_test.go`: 1.1 counter samples between 08:00 and 09:00, `Sum` from `clock(8,0,0)` to `clock(9,0,0)`, `MaxPoints: 500`: 60 points 1 minute apart, labelled with their start, zero where nothing was recorded; 1.2 7 days up to now: with 1,000 points they are 15 minutes apart, with 500 they are 4 hours apart; 1.3 400 days up to now with 500: 20 hours apart, at most 500 points, the whole range covered; 1.4 a range from 500 days ago: no error, a step that is a multiple of 4 hours, at most 500 points; 1.5 (table row 6) a database without any page in the range: empty series, no error, while a database with a sample gives points; 1.6 `To` equal to `From` and before it: empty, no error, the journal saw no `Range`, while a range with a length reads; 1.7 `latency.With("query")` and `latency`, `calls.With("read")` and `calls`: each counts only its own samples; 1.8 a `Quantile` of a counter, the stream `unlisted`, `Quantile(1.5)`, `Quantile(-0.1)`, `Quantile(math.NaN())` and `MaxPoints: -1`: nil series, with `errors.Is` of `ErrUnknownStream` for `unlisted` and of `ErrInvalidQuery` for all others
- [X] T011 Add the errors and edge cases to `reader_test.go`: a nil `Stream`, `(*unwatch.CounterStream[Gateway, Requests])(nil)`, `unwatch.CounterSelection{}` and the zero `Func` are `ErrInvalidQuery`; a wrong function is an error also for an empty range; a time before 1970 or in 2200 is `ErrOutOfRange`, but an empty range there is not; `NewReader` with `unwatch.Schema{}`, a nil store or a wrong `Config` is `ErrInvalidConfig`, and with `Sink: unwatch.Queue` it is `ErrNotImplemented` that names queue mode; a nil and a zero `*Reader` give `ErrInvalidConfig`; a cancelled context matches `context.Canceled`, a nil context works; a failing `Range` returns its cause and no series; the zero database is `ErrInvalidKey`; a segment of an unknown version, a damaged one and one of a stream that the schema does not have give `ErrUnknownVersion`, `ErrMalformedSegment` and `ErrUnknownStream`, whose text holds the sort key and the segment id and not the database name; `MaxPoints` 0 allows 500 points; a range from 08:00:30 to 08:02:10 gives the whole intervals 08:00, 08:01, 08:02; a label that only a wider schema declares does not disturb the other series; goroutines that call `Fetch` at the same time receive equal series
- [X] T012 [P] Add to `consolidation_test.go` one test for each of the first three rows of the table of [read.path]: 2.1 a finer page only, fetched at 15 minutes and at 4 hours: the finer rows are folded; 2.2 a consolidated segment only: it is used; 2.3 the segment and its source chunk: each sample counts once
- [X] T013 Add to `consolidation_test.go`: 2.4 the three stores of the builder of T009, the last 7 days at 15 minutes (`MaxPoints: 1000`), every function of each stream type of `requests`, `latency.With("query")`, `storage` and `queued`: the three rendered series are equal, not empty and hold the values of the samples; 2.5 the journal of a 1 hour, a 7 day/1,000 point and a 7 day/500 point range is `begin 0, end 0`, then with archive 1, then with 1 and 2, and no other request; 2.6 the hook after `end 0` consolidates and appends to archive 1: the samples count once; 2.7 the same segment id in two chunks of one page counts once. Edge cases: a chunk of the finest archive named by a segment of a chunk that is itself ignored is ignored; a damaged segment in an ignored chunk does no harm; an 8-character id in a coarser archive is folded like any other
- [X] T014 [P] Write `function_test.go`: 3.1 `Rate` of a counter is the sum divided by the seconds of the interval, at 1 and at 15 minutes; 3.2 `Rate`, `Sum`, `Average`, `Min`, `Max` of a histogram; 3.3 `Average`, `Min`, `Max`, `Last` of a gauge; 3.5 `P50`, `P99`, `P999` equal `Quantile(0.50)`, `(0.99)`, `(0.999)`, as values and as series; 3.6 a percentile of three samples has its value and `Count: 3`; 3.7 `Delta` of `transactions` with 100 at 07:59, 150 at 08:00 and 170 at 08:01, fetched from 08:00: 50 and 20; 3.8 a total that decreases: that point is unknown, the next is a difference again. A table test refuses with `ErrInvalidQuery` every pair that the table of spec.md FR-013 refuses, and accepts every other. Edge cases: `Delta` of two large totals that differ by 1 is 1; `Count` is 0 for a counter
- [X] T015 [P] Write `quantile_test.go`: 3.4 a `testing/quick` property with `quickly()`: draw samples of a histogram (zeros, 1, exact powers of two and random values up to 2^40) and `q = n/1000`; store them, fetch `unwatch.Quantile(q)`, and compare with the exact percentile, the sample of rank `max(1, ceil(n·count/1000))` computed with integers: the difference is at most 4.5 % of it, the value is never below the smallest or above the largest sample, and a percentile that is zero is exactly 0. Plus: `Quantile(0)` is the minimum and `Quantile(1)` the maximum, and `Quantile(0.07)` of 100 distinct samples takes rank 7
- [X] T016 [P] Write `gap_test.go`: 4.1 (table row 4) `Sum` and `Rate` of a counter and a histogram in a minute without samples: 0 and known; 4.2 `P99`, `Average`, `Min`, `Max` of the histogram there: unknown with value 0 and count 0; 4.3 `queued` observed at 08:00:30: rows 08:01 to 08:05 are known, hold the value and have count 0, 08:06 is unknown; 4.4 a sample before the start of the range is carried into it, and the series is not empty; 4.5 `transactions`, without heartbeat: unknown; 4.6 (table row 5) a range from 410 to 390 days ago with a sample 399 days ago: the points that ended before now − 400 days are unknown for counter, gauge and histogram; 4.7 four rows of the coarsest archive for each point: `From` is 100 days ago rounded down to a multiple of 16 h since the epoch, `To` is 12 · 16 h later, `MaxPoints: 12`; with `transactions`, one row of four with samples is unknown, two are known, and with `XFF: 0.75` one is known; 4.8 a range that ends in the future: intervals that have not begun and have no samples are unknown for every type. Edge cases: a range with rows of another stream only gives zeros for a counter; a gauge sample that ended before the retention of the finest archive is not carried into a range of 1-minute steps; a row before the retention of the coarsest archive that is still stored is shown; rows that have not begun do not count in the share of `xff`
- [X] T017 [P] Write `snapshot_test.go`: 5.1 one `FetchAll` of a database with counters, gauges and histograms makes one `Range` for each archive read, and then `Series` of every stream and label with every function of its type succeeds without another; 5.2 each such series equals that of `Fetch` for the same range, `Delta` and carried values of `queued` and `storage`, whose heartbeats differ, included; 5.3 `Step` is the distance of the points. Edge cases: the zero `Snapshot` has step 0 and `Series` returns `ErrUnknownStream`; an empty range gives a `Snapshot` with the step of the finest archive and empty series; a negative `maxPoints` is `ErrInvalidQuery`; with an error the `Snapshot` is zero; changing a returned series does not change the next one; goroutines call `Series` at the same time
- [X] T018 [P] Add to `config_test.go`: `XFF: 0.5` in `defaultConfig()`; `Resolve` fills 0.5 for 0 and keeps 0.001, 0.75 and 1; `-0.1`, `1.5` and `math.NaN()` are `ErrInvalidConfig` with `XFF` in the text
- [X] T019 [P] Add examples with `// Output:` to `example_test.go`, each with a fixed clock and the in-memory store: `ExampleReader` (US1: one series of a counter), `ExampleReader_consolidated` (US2: the same series after a consolidated segment is added beside its source chunk), `ExampleQuantile` (US3: P50 and P99 of a histogram), `ExampleReader_gaps` (US4: a carried and an unknown gauge point), `ExampleReader_FetchAll` (US5: several series of one read)
- [X] T020 [P] Add to `bench_test.go` `BenchmarkReaderFetch` with `b.ReportAllocs()`: `Fetch` of P99 of `latency.With("query")` over 1 hour of 1-minute rows in the in-memory store
- [X] T021 Run `task check` before any implementation (red state): `fmt`, `vet` and `build` pass, and `test` fails on assertions only, in the tests of T010–T019, with no panic or compile error. A failure of any other kind is fixed in the stubs or tests first

### Phase 2e: Dependency, Compatibility & Graduation Review (Principles III, XIII, XIV)

- [X] T022 Check that `go.mod` and `go.sum` are unchanged, that no graduation criterion of ADR 001 is met (as `adrs/008-reader.md` says), and that `specs/007-reader/contracts/api.md` only adds to the present API, `Config.XFF` with a zero that means the default included

**Checkpoint**: glossary, amendments, ADR, contract and red tests exist

---

## Phase 3: Foundational (Blocking Prerequisites)

**Purpose**: the setting, the functions and the checks of a query. Blocks all stories

- [X] T023 In `config.go`, `withDefaults` fills `XFF` 0.5 for 0, and `checkSettings` refuses every value that is not above 0 and at most 1, NaN included, with `ErrInvalidConfig` and the reason `XFF …` added to `errors.go`; complete the GoDoc of `XFF` and of `Resolve`
- [X] T024 [P] In `function.go`: `Quantile(q)` keeps `q` without checking it; `P50`, `P99`, `P999` are `Quantile(0.50)`, `(0.99)`, `(0.999)`; an unexported method tells whether a function is valid for a stream type, by the table of spec.md FR-013, with a percentile from 0 to 1 and NaN refused. The zero `Func` is valid for none
- [X] T025 [P] In `query.go`: an unexported function takes a `selectable` and a `Schema` and returns the selection. A nil interface, a panic of `selected` (a nil pointer to a declaration, caught with `recover` as `describe` in `schema.go` does) and a selection without name are `ErrInvalidQuery`; a number and type that `Schema.declares` does not know is `ErrUnknownStream`. Another function checks the function against the type (`ErrInvalidQuery`), and one checks `MaxPoints`: negative is `ErrInvalidQuery`, 0 becomes 500. Add the unexported reasons to `errors.go`

---

## Phase 4: User Story 1 - Read a series of one stream (Priority: P1) 🎯 MVP

**Goal**: one series at a suitable step, without the caller knowing the archives

**Independent Test**: `reader_test.go` and `ExampleReader`

- [X] T026 [US1] In `collect.go`: read the archives from the finest to the selected one with `Store.Range`, from the start of the first row to read to the last second of the last row of the range, each to its end before the next, and keep the chunks; the first error ends the read. Then decode every segment with `Schema.Decode(segment, time.Unix(chunk.Page()*pageSeconds, 0), archive.Step)`, merge all of one archive with `Rows.Merge`, coarsen once to the step of the selected archive with `Rows.Coarsen`, merge the results, and group them by stream number, label and type into row number (seconds since the epoch divided by the step) → summary. An error of `Decode` is annotated with the sort key and the segment id through `faults`, never with the database
- [X] T027 [US1] In `snapshot.go` and `gap.go`: the `Snapshot` holds the schema, `XFF`, the bounds, the tracks and the time of the clock. `Series` checks stream and function (T025) and returns one `Point` for each interval of the range, in ascending order, `Time` the start of the interval in UTC: merge the summaries of the rows of the point, never into the zero summary and with a clone of the buckets of the first one, because `buckets.merge` changes its receiver; `Sum` of a counter and a histogram is the merged sum, and 0 and known where there is no sample. The series is empty if the range is empty or no stream has a row in the range
- [X] T028 [US1] In `resolution.go` and `reader.go`: `NewReader` refuses what `Config.Resolve` refuses, then a schema without streams and a nil store with `ErrInvalidConfig`. `Fetch` checks in the order of data-model.md "Checks of a query": Reader made by `NewReader`, stream, schema, function, `MaxPoints`, `To` after `From` (else an empty series, the store not read), both times from 1970 and before 2200 (`ErrOutOfRange`). A nil context is `context.Background`, and the clock (nil is `time.Now`) is read once. Choose the step: with `F` the first and `L` the last second of the range, a step of `x` seconds gives `L/x − F/x + 1` points; take the first archive with `From` not before the clock minus its retention and at most `MaxPoints` points, else the coarsest with the smallest multiple `k` that fits, jumping from `k` to the next one at which `L/(k·s)` or `F/(k·s)` changes (`q = L/(k·s)`, `q > 0`: next is `L/(q·s) + 1`; the same for `F`; take the smaller). Count in `int64` rows as data-model.md "Bounds". `Fetch` is one read (T026) followed by one `Series`; with an error the series is nil
- [X] T029 [US1] Run `task test`: scenarios 1.1–1.8, the edge cases of T011 and `ExampleReader` pass; tests of later stories may fail, but none panics

**Checkpoint**: an application reads counters at any range

---

## Phase 5: User Story 2 - The same series before, during and after consolidation (Priority: P1)

**Goal**: each sample counts once, whatever TTL has done

**Independent Test**: `consolidation_test.go` and `ExampleReader_consolidated`

- [X] T030 [US2] In `collect.go`, name the source chunks after all archives are read and before any is decoded: for every archive but the finest, each segment id of 7 characters in every returned chunk names the sort key "id character of the next finer archive + segment id"
- [X] T031 [US2] In `collect.go`: a named chunk is ignored and its segment ids count as seen for its page (archive and page number); in the other chunks a segment id that was seen for the page is skipped, otherwise it is decoded and folded. Ignored chunks are never decoded
- [X] T032 [US2] Run `task test`: scenarios 2.1–2.3 and 2.5–2.7, the edge cases of T013 and `ExampleReader_consolidated` pass; 2.4 closes with T037

**Checkpoint**: a chart does not change while pages are consolidated

---

## Phase 6: User Story 3 - Rates, averages and percentiles (Priority: P1)

**Goal**: every function of spec.md FR-013

**Independent Test**: `function_test.go`, `quantile_test.go` and `ExampleQuantile`

- [X] T033 [US3] In `function.go` and `snapshot.go`, apply the function to the merged point, `t` being the seconds of the interval: `Rate` is sum / t for a counter and count / t for a histogram; `Sum` the sum; `Average` sum / count; `Min`, `Max`, `Last` of the merged summary; a histogram point without samples has rate and sum 0 and is unknown for the other functions; `Count` is the merged count, and 0 for a counter. An unknown point has value 0, count 0 and `Known` false
- [X] T034 [US3] In `resolution.go`, `reader.go` and `snapshot.go`: for a gauge, read from the row that holds the start of the range minus one interval minus the heartbeat of the schema, but at least the row that holds the clock minus the retention of the selected archive, and at most the first row of the range; `Delta` is the last value of an interval minus that of the interval before it, also for the first point, unknown if either is unknown or the later value is smaller, and subtracted as `uint64(later) − uint64(earlier)` before it is converted. Rows before the first row to read are not used
- [X] T035 [US3] In `quantile.go`: `rank = q · count · (1 − 1e-12)` rounded up, from 1 to `count`; rank 1 is the minimum and rank `count` the maximum; a rank up to the number of zeros (count minus the sum of the buckets) is 0; otherwise add the buckets in ascending order up to the rank, and bucket `i` gives `2^((2i+1)/16)`, limited to the minimum and maximum
- [X] T036 [US3] Run `task test`: scenarios 3.1–3.8 and `ExampleQuantile` pass

**Checkpoint**: every chart of a dashboard has its values

---

## Phase 7: User Story 4 - Gaps are shown honestly (Priority: P2)

**Goal**: zero, carried and unknown are told apart

**Independent Test**: `gap_test.go` and `ExampleReader_gaps`

- [X] T037 [US4] In `gap.go`, give each row of the selected archive the first state that applies: it has samples (a gauge remembers its last value and time); it has not begun (starts after the clock, not counted); it ended before the retention of the coarsest archive began, or ends exactly then (unknown); for a gauge, it starts no later than the last sample before it plus the heartbeat of the schema (carried) and otherwise it is unknown; for a counter or histogram it is zero. A point with `n` counted and `u` unknown rows is known only if `u < n` and `u ≤ XFF · n`. A gauge point without samples but with a carried row has count 0 and the last carried value for average, minimum, maximum, last and `Delta`. A series of a gauge with a carried row in the range is not empty. Do not visit the rows before both the retention and the first stored row, or after both the clock and the last stored row: count them, so that the work does not grow with the length of the range
- [X] T038 [US4] Run `task test`: scenarios 4.1–4.8, the edge cases of T016, scenario 2.4 and `ExampleReader_gaps` pass

**Checkpoint**: a quiet service and an unknown one look different

---

## Phase 8: User Story 5 - Draw a whole dashboard from one read (Priority: P2)

**Goal**: one read serves every chart of a database and range

**Independent Test**: `snapshot_test.go` and `ExampleReader_FetchAll`

- [X] T039 [US5] In `reader.go` and `snapshot.go`: `FetchAll` makes the checks 1 and 5–7 of data-model.md, shares the read path of `Fetch`, and reaches back by the longest heartbeat of the schema if it has a gauge; `Series` takes the first row to read from the heartbeat of the stream that is asked for, so that it equals `Fetch`; `Step` is `k` times the step of the selected archive, that of the finest archive for an empty range, and 0 for the zero `Snapshot`. `Series` does no I/O and changes nothing of the `Snapshot`
- [X] T040 [US5] Run `task check`: every test passes, with the race detector

**Checkpoint**: all five stories work

---

## Phase 9: Not Yet Capabilities

These tasks share `doc.go` and `README.md`, so they run in sequence.

- [X] T041 Consolidator: keep "consolidation of pages" in the lists of what is not implemented in `doc.go` and `README.md`, say there that nothing consolidates yet and that the Reader reads consolidated segments already; check that no package `consolidator` or `aggregator` exists and that nothing outside test files calls `Schema.Encode` for a coarser archive
- [X] T042 User interface: add "a user interface" to the lists in `doc.go` and `README.md`; check that no exported identifier or package renders or serves a series
- [X] T043 Alerting: add "alerting" to the lists in `doc.go` and `README.md`; check that no exported identifier evaluates a rule or sends a notification

---

## Phase 10: Polish & Cross-Cutting Concerns

- [X] T044 [P] Describe the Reader in `doc.go`: `NewReader`, `Fetch`, `FetchAll`, the choice of the step, the functions, the gap rules and `Config.XFF`, with a snippet that matches contracts/api.md and the guarantees of [arch.nfr] as T004 amends it; advise at least 2 for `MaxPoints`; remove "removal of duplicates" and "percentiles and other read functions" from the list of what is not implemented
- [X] T045 [P] Update `README.md`: the introduction names the Reader, a quick start shows `unwatch.NewReader`, `Fetch` and `FetchAll` as quickstart.md does, and `Not implemented yet` no longer names what the Reader does
- [X] T046 [P] Update the GoDoc that the Reader changes: `Rows.Merge` in `rows.go` (the Reader removes duplicates by segment id and source chunk); `ErrInvalidConfig`, `ErrUnknownStream`, `ErrUnknownVersion`, `ErrMalformedSegment` and `ErrOutOfRange` in `errors.go` (their use by the Reader); `Config.Clock` in `config.go` (it also serves the Reader); `Heartbeat` in `stream.go` (a gauge with a heartbeat makes `Fetch` read that far before the range, about 25 pages for 1 hour at 24 h)
- [X] T047 Give every exported identifier of `reader.go`, `query.go`, `function.go` and `snapshot.go` a GoDoc comment that starts with its name and states behaviour, errors, ownership and concurrency safety as contracts/api.md says
- [X] T048 Validate `specs/007-reader/quickstart.md`: run `task bench DIR=. TARGET=BenchmarkReaderFetch TIME=1s` (keep the figures for the pull request) and `task cover` (every exported function of the contract is covered), and check that the snippets of "Use" match the signatures

---

## Phase N: Constitution Compliance Verification

Check each item of the implementation checklist in `.specify/memory/constitution.md`; a task is ticked only when its check holds.

- [X] T049 Principles I and II: `adrs/008-reader.md` and the amendments of T003 and T004 match the code, the glossary names every new exported identifier, [arch.nfr], `doc.go` and the GoDoc state the same guarantees, and `tars spec lint` passes
- [X] T050 Principles III, IV and V: the files equal the structure of plan.md, one concept each in the root package, no inline comments, no function over 25 lines, arguments unchanged, and the exported identifiers equal `specs/007-reader/contracts/api.md`
- [X] T051 Principles VI and VIII: each of the 34 scenarios of spec.md has a black-box test that passes under `-race` and changed little since T021; `it/v2` is the only assertion library; the Reader has `BenchmarkReaderFetch`; the Reader decodes no bytes itself, so it needs no new fuzz test; `task check` passes
- [X] T052 Principles VII, IX and X: no new dependency, `os` file function, cgo or `unsafe`; the wall clock is only the default of `Config.Clock`; required dependencies are parameters of `NewReader` and `XFF` is a `Config` field with a documented zero; no functional option or boolean parameter; no output, environment read, mutable state beyond the function values that research.md R2 names, or `init()`; no error text holds segment bytes or a database name; no input panics
- [X] T053 Principle XI: the Reader starts no goroutine, never writes, holds no resource that needs `Close`, and the memory of a read is bounded by the chunks and by `MaxPoints`, in `reader.go`, `collect.go`, `snapshot.go` and `gap.go`
- [X] T054 Principles XII, XIII and XIV: every exported identifier has GoDoc, the entry points have examples, errors go through `faults`, `go.mod` and `go.sum` are unchanged and have no `replace`, the API only grows, and a last `task check` passes

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (1)**: none
- **Design Preconditions (2)**: T002 first, then 2a → 2b → 2c → 2d → 2e. T007–T009 before the tests; blocks everything after
- **Foundational (3)**: after Phase 2; blocks all stories
- **US1 (4)** → **US2 (5)** → **US3 (6)** → **US4 (7)** → **US5 (8)**: they share `collect.go`, `reader.go`, `snapshot.go` and `gap.go`, and each builds on the series of the one before
- **Not Yet (9)**, **Polish (10)**: after the stories
- **Compliance (N)**: last

### Scenarios that close in a later story

| Scenario | Belongs to | Proved by | Passes after |
| --- | --- | --- | --- |
| 2.4 (three forms, every function) | US2 | T013 | T037 |

### Parallel Opportunities

- T012, T014–T020: different test files, after the helpers T008 and T009 (T013 shares a file with T012, T011 with T010)
- T024 beside T025: `function.go` and `query.go`
- T035 beside T033 and T034: `quantile.go` alone
- T044, T045, T046: different files
- The stories run in sequence: one package and shared state

## Parallel Examples

```text
Tests: T008 → T009, then T010 → T011; beside them T012 → T013, T014, T015, T016, T017, T018, T019, T020
Foundational: T023, then T024 and T025 together
US1: T026 → T027 → T028 → T029
US2: T030 → T031 → T032
US3: T033 → T034, with T035 beside them, then T036
US4: T037 → T038
US5: T039 → T040
```

## Implementation Strategy

**MVP**: Phases 1–4 read the sum of a counter at any range. It is a checkpoint and not a release: without US2 a consolidated page counts twice.

**Incremental delivery**: removal of duplicates (US2), then the functions (US3), then the gap rules (US4), then one read for a dashboard (US5), then the Not yet items, documentation and compliance. The issue is done only after Phase N.

---

## Phase 11: Convergence

- [X] T055 CRITICAL: keep `Fetch`, `FetchAll` and `Snapshot.Series` from panicking on a series that the platform cannot allocate: `snapshot.go` and `gap.go` allocate one element for each point, so on a 32-bit platform a huge `MaxPoints` over a range far into the future panics. Refuse such a series with `ErrInvalidQuery` before the store is read, with a bound taken from what the platform can address, so that no series that it can hold is refused and nothing new is exported. `task check` runs on the host only: put the test of the refusal in a file built for 32-bit targets and say that it was not run. Update the GoDoc of `ErrInvalidQuery` and `Query.MaxPoints`, `contracts/api.md`, `data-model.md` "Checks of a query" and the note in `plan.md` that accepts the panic per FR-025, Constitution IX (contradicts)
- [X] T056 Make a point known when the share of its unknown rows equals `Config.XFF`: `interval.known` in `gap.go` compares `unknown <= xff*counted`, and `0.29*100` rounds below 29. Compare `unknown/counted <= xff`. Test first in `gap_test.go`: `XFF: 0.29` and one point of 100 rows of the coarsest archive, of which 29 are unknown, is known, and with 30 it is unknown per FR-020, US4/AC7 (contradicts)
- [X] T057 Return the maximum for `Quantile(1)` whatever the number of samples: `rankOf` in `quantile.go` lowers `q·count` by the relative `roundingSlack`, which is a whole sample or more from about 10^12 samples, so the value is a bucket middle. Keep the slack below one sample and correct the GoDoc of `roundingSlack` and `data-model.md` "Percentile of a merged summary". Test first in `quantile_test.go`, with rows that are merged with a copy of themselves until they hold more than 10^12 samples per spec.md edge case "A percentile of 0 or 1" (contradicts)
- [X] T058 Give `interval.add` and `interval.miss` in `gap.go` value receivers that return the new `interval`, as only `Reader` has pointer receivers per plan: Constitution Check IV, tasks.md "Rules for every task" (contradicts)

---

## Phase 12: Convergence

- [X] T059 Add "a series of more points than the platform can address" to the cases of the "invalid query" row of [arch.glossary], so that it says what `ErrInvalidQuery` covers since T055: print the block with `tars spec show arch.glossary`, base the new one on the last version printed, change that row only, write it to `arch.glossary.md` in the state directory, apply it with `tars spec amend arch.glossary --issue F0007 --why … --file …`, then run `tars spec lint` per FR-027, Constitution II (partial)
