---

description: "Task list for the carrier middleware for isolated functions (F0011)"
---

# Tasks: Carrier Middleware for Isolated Functions

**Input**: Design documents from `specs/011-carrier-middleware-for-isolated-functions/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/api.md, quickstart.md

**Normative source**: read with one call, `tars spec show write.carrier write.middleware write.binding write.recorder arch.failure arch.glossary arch.nfr arch.packages`. A block can be printed several times; the last version printed is the current one. Where a document of this feature and a block differ, the block wins, except for the points that T003–T006 amend.

**Tests**: required (constitution, Principles VI and VIII). Every test is written before the code it tests, compiles, and fails on an assertion.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an open task)
- **[Story]**: the user story of spec.md (US1–US6). As the constitution asks, the tests of all stories are written in Phase 2d and carry no label; their GoDoc names the scenario
- Paths are relative to the repository root. The state directory is `/Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/F0011/`

## Rules for every task

- Build, test and check only through `task` (`task fmt`, `task build`, `task test`, `task check`, `task cover`). Run them in the foreground. Tick a task only after its check has passed. There is no task for a single test.
- Write files with the file tools, not with shell heredocs. Do not run shell commands on paths under `.tars/`.
- Every new `.go` file, those under `testdata` included, starts with the MIT license header that `errors.go` has, followed by a blank line.
- No inline or block comments; only GoDoc comments. Functions have at most 25 lines. No `TODO`, no `t.Skip`. No unused declaration (CI runs `staticcheck`, `task check` does not).
- No new module. `go.mod` and `go.sum` do not change.
- The exported surface of the library grows by exactly `specs/011-carrier-middleware-for-isolated-functions/contracts/api.md`: `lambda.Carrier` with the field `Metrics` and the method `Attach`, and `lambda.WrapCarrier`. No option, setting, counter or exported error.
- Tests use `github.com/fogfish/it/v2` only, are black-box (`package lambda_test`, `package work_test`; `package main` for the program of the caller, as `example/slog/main_test.go` is), call `t.Parallel()` on the outer test, and carry the GoDoc line `// Scenario X.Y from specs/011-carrier-middleware-for-isolated-functions/spec.md` when they prove a scenario.
- `it/v2` prints every assertion, passing ones too. Never give an assertion a response of megabytes: compare its length, or `it.True(bytes.Equal(…))`.
- Stream numbers are a `const` block with `iota`, never literals.
- A stub returns zero values, so a test never dereferences or indexes a result before an `it.Then(t).Must(…)` has checked it. Every test function has at least one assertion that the stubs get wrong: where the expected result is "nothing", the same test also asserts a case with a result.
- The specification changes only through `tars spec amend`. Nothing under the backlog directory is changed.
- Commit messages start with `F0011:`.

## Done when → test task

| Done when of the issue | Test task, written first | Implemented by |
| --- | --- | --- |
| A response type that does not embed `Carrier` does not compile | T016 (scenario 1.3) | T025 |
| The result, the error and a panic of the handler are unchanged, apart from the attached metrics | T011 (1.2), T013 (3.1–3.3) | T025, T029 |
| After an error or a panic the metrics are discarded, and the next invocation does not return them | T012 (2.1–2.4) | T027 |
| No `_metrics` field without metrics; decoded by a caller that does not know it; accepted without it | T014 (4.1–4.3) | T024, T031 |
| End to end: a wrapped isolated handler, a caller wrapped with `Wrap`, two tenants, rate and p99 read back (Phase 2 exit demo) | T015 (1.1) | T025, T027 |
| The isolated side of the example needs no AWS credentials and no network | T019 (6.1), T020 (6.2) | T035–T037 |
| The README explains when to use carrier mode and that every caller must absorb; the items leave the lists of README, `doc.go` and `lambda/doc.go` | T021 (red check) | T044–T048 |
| `task check` passes | T022 (red first) | T048, T053 |

## Not yet → task

The request for tasks asks that every "Not yet" item returns a typed "not implemented" error that names the capability. That is done where the public API lets a caller ask for the capability, as `Config.Sink: Queue` does for queue mode. Nothing in the contract lets a caller ask for any of the three items here, and an export that only refuses would break Principle V of the constitution and grow the public API beyond the issue. A response that is an error can also not be replaced: the issue asks that the error of the handler is unchanged. So no stub and no new error is written (plan.md, "Assumptions made in this step"; spec.md, Assumptions), and each item is named in the documentation instead.

| Not yet of the issue | Task | What a caller sees |
| --- | --- | --- |
| Deployment of the example in a VPC with CDK | T040 | no construct and no setting asks for it; named as not implemented in the documentation |
| Carrying metrics in a Go error | T041 | the error of the handler, unchanged, without metrics; named as not implemented |
| Flushing after the response through an extension | T042 | no setting asks for it; stays in the lists of what is not implemented |

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: a green starting point

- [X] T001 Run `task check` before any change; it passes. Read `.specify/memory/constitution.md` and the ADRs that plan.md names as binding: `adrs/001-system-architecture.md`, `adrs/006-store-port-and-dynamodb.md`, `adrs/009-lambda-middleware.md` and `adrs/015-carrier-payload.md`

---

## Phase 2: Design Preconditions

**⚠️ CRITICAL**: no implementation starts before this phase is complete

- [X] T002 Write `adrs/016-carrier-middleware.md` with Title "ADR 016 - Carrier middleware", Status Accepted, Date 2026-12-30, Context, Decision and Consequences, in the form of `adrs/009-lambda-middleware.md`. It supersedes decision 1 of ADR 009 in part (`unwatch/lambda` also exports the type `Carrier` with `Attach`, and `WrapCarrier`) and extends its decision 5 (`github.com/aws/aws-lambda-go` also for the programs `lambda/example/isolated` and `lambda/example/caller`). Do not edit ADR 009. Decision, from research.md R1–R9 and data-model.md: `Carrier` is a plain struct without a JSON method of its own; the constraint of `WrapCarrier` makes the compiler check the response type; the middleware owns the field; the recorder is drained at the start, on return and on panic, and no panic is recovered; the response limit of 6,291,456 bytes, measured with the default encoding of the runtime, above which all metrics of the invocation are discarded and not counted; a response that is an `io.Reader` gets no metrics; one invocation at a time for each recorder; the example is two programs with a shared package, and the caller takes the invocation as a function value; no new interface and no new module; "not yet" items get no stub. Consequences: the limit is one unexported constant that was not compared with the AWS documentation; one more encoding of each response with metrics; `lambda.WithSetIndent` and `lambda.WithSetEscapeHTML` make a response longer than what is measured; why no criterion of `adrs/001-system-architecture.md#graduation` is newly met (plan.md, "Graduation")

### Phase 2a: Domain Vocabulary & Glossary (Principle II)

For T003–T006: print the block with `tars spec show ID`, start from the last version printed, keep every row and every sentence that stays true, keep its bookmark `<a id="ID"></a>` first, write the whole block to `ID.md` in the state directory, and apply it with `tars spec amend ID --issue F0011 --why "TEXT" --file <state directory>/ID.md`.

- [X] T003 Amend [arch.glossary]: add rows, each with definition and Go identifier, for the carrier (the part of a response that holds the payload of one invocation in the JSON field `_metrics`; `lambda.Carrier`) and the response limit (6,291,456 bytes, the longest response that Lambda returns to a synchronous caller; unexported in `unwatch/lambda`); in the entry of the middleware name `WrapCarrier`. Why: "Principle II: the glossary names the carrier and the response limit"

### Phase 2b: Public API Contract Design (Principle IX)

- [X] T004 Amend [write.carrier]: show both sides with the middleware (the isolated function: a `Response` that embeds `unwatchlambda.Carrier`, `rec, err := unwatch.NewRecorder(cfg, schema, carrier.New())`, `lambda.Start(unwatchlambda.WrapCarrier(rec, handler))`; the caller: `rec.Absorb(db, response.Metrics)`); say that the middleware drains on every way out and attaches to a successful response; remove every "not implemented" about `WrapCarrier` and `Carrier`; keep that `Drain` stays for a response that cannot embed the type, with its three calls; add that a response longer than the response limit with its metrics goes out without them ([write.middleware]). Why: "The issue implements the carrier and its middleware"
- [X] T005 Amend [write.middleware]: in the part on carrier mode remove "It is not implemented yet"; extend the code of `WrapCarrier` so that it shows what contracts/api.md and data-model.md fix (nil context and nil handler as `Wrap`; no metrics for a response that is an `io.Reader`; none for one that would be longer than 6,291,456 bytes, measured as the default encoding of the runtime); add the points: the middleware replaces what the handler left in the field; one invocation at a time for each recorder, and the handler joins its goroutines; discarded metrics are not counted. Keep "flushing after the response" as not in the first release. Why: "The block gave no response limit, no rule for streams and none for concurrent invocations"
- [X] T006 Amend [arch.failure] (a table row: the response with its metrics is longer than 6,291,456 bytes; effect: it is returned without them, the request goes on; bound: the metrics of one invocation) and then [arch.nfr] (the handler of `WrapCarrier` serves one invocation at a time for each recorder: overlapping ones are safe for memory, but their samples mix; it starts no goroutine and does no I/O; a response with metrics is encoded once more to measure it). Why: "A response that is too long with its metrics is a new failure with its own bound", and for [arch.nfr] "Principle I: the requirements state the concurrency of the carrier middleware". Then run `tars spec lint`; it passes
- [X] T007 Check `specs/011-carrier-middleware-for-isolated-functions/contracts/api.md` and `data-model.md` against the amended blocks, read with `tars spec show write.carrier write.middleware arch.failure arch.glossary arch.nfr`. Correct the two documents before any code where they disagree

### Phase 2c: External Interface Design (Principle VII)

- [X] T008 Confirm that the middleware takes only `*unwatch.Recorder` and a function, that consumers implement nothing new, that the caller of the example gets the isolated function as `func(context.Context, []byte) ([]byte, error)` (the method `Invoke` of `lambda.Handler`), and that no module is added; check that T002 records this

### Phase 2d: Acceptance Test Design (Principle VIII)

Stubs first (T009, T010), then the tests. One test or example for each of the 18 scenarios of spec.md.

- [X] T009 Write `lambda/carrier.go` with compiling stubs and the GoDoc of contracts/api.md: `type Carrier struct { Metrics []byte \`json:"_metrics,omitempty"\` }`; `func (c *Carrier) Attach(metrics []byte)` that does nothing; and `func WrapCarrier[In, Out any](rec *unwatch.Recorder, h func(context.Context, In) (Out, error)) func(context.Context, In) (Out, error)` whose handler returns the zero `Out` and nil without calling `h`. The stub has no third type parameter on purpose, so that the compiler test of T016 is red; T025 adds the constraint, and no test changes with it
- [X] T010 Write compiling stubs of the example. `lambda/example/isolated/work/work.go` (package comment): `type Request struct { Tenant string \`json:"tenant"\`; Latency int64 \`json:"latency"\` }` (`Latency` stands for the milliseconds that the work of the request takes); `type Response struct { unwatchlambda.Carrier; Tenant string \`json:"tenant"\` }`; `func Recorder(config unwatch.Config) (*unwatch.Recorder, error)` that returns nil, nil; `func Handler(rec *unwatch.Recorder) func(context.Context, Request) (Response, error)` whose handler returns the zero `Response` and nil. `lambda/example/isolated/main.go` and `lambda/example/caller/main.go`: package comment and an empty `func main()`
- [X] T011 Write `lambda/carrier_test.go` with the shared helpers and scenario 1.2. Helpers: `type answer struct { unwatchlambda.Carrier; Body string \`json:"body"\` }`; `isolating(t, config unwatch.Config) *unwatch.Recorder` with `unwatch.NewSchema(requests, latency)` and `carrier.New()`; `requestsOf(t, payloads ...[]byte) float64`, which makes a caller with `assembling(t, everyInvocation)`, absorbs each payload into `acme()`, asserts that `Flush` returns nil and `Drops()` is zero, and returns `total(t, acme())`; `invoked(t, h any, event string) []byte` with `lambda.NewHandler(h).Invoke` of `github.com/aws/aws-lambda-go/lambda`; `adding(rec, n int64, body string, err error)`, a handler that records `requests.Add(n)` and returns `answer{Body: body}` and `err`. 1.2: with `adding(rec, 3, "done", nil)` wrapped, the response has `Body` "done" and `requestsOf` its metrics is 3; a second invocation of the same wrapper gives 3 again, not 6
- [X] T012 Add to `lambda/carrier_test.go`, story 2, each scenario with `requests.Add(1)` in what must be discarded and `requests.Add(10)` in what must arrive, so `requestsOf` the later response is 10. 2.1: an invocation returns `errRefused` (of `outcome_test.go`), its metrics are empty, then one succeeds. 2.2: an invocation panics, then one succeeds (recover in a small helper that returns the panic value). 2.3: `rec.Record` before any invocation. 2.4: a handler returns a kept `answer` whose `Metrics` are `[]byte("stale")`: when it records nothing the response has no metrics, and when it records, `requestsOf` is 10. After success, error and panic also assert that `rec.Drain()` is nil (FR-010)
- [X] T013 Add to `lambda/carrier_test.go`, story 3. 3.1: a handler records and returns `answer{Body: "partial"}, errRefused`: `err == errRefused`, `Body` is "partial", `Metrics` empty. 3.2: the recovered value is the same pointer as the `&cause{…}` that the handler panicked with. 3.3: the handler sees the event and a value of the context (key `trace{}`) that the wrapper was given. Edge cases: a nil handler gives a wrapper whose two calls, made through the helper of 2.2 that recovers, each return the zero `answer` and an error with `errors.Is(err, unwatch.ErrInvalidConfig)`, without panic; a nil context reaches the handler as a context that is not nil; a nil recorder leaves `Body` as returned and attaches nothing; a recorder of `assembling(t, everyInvocation)` (direct sink) attaches nothing and a later `Flush` still writes its sample; a handler that records with `unwatch.WithDatabase(ctx, globex())` still has its sample in the payload, so `requestsOf`, which absorbs into `acme()`, is 1; a response type that embeds `*unwatchlambda.Carrier` and leaves it nil gives no panic and keeps its body; 8 goroutines that each call one wrapper 50 times have no race, every non-empty payload is absorbed without a drop, and one later single invocation with `requests.Add(1)` gives `requestsOf` 1
- [X] T014 Add to `lambda/carrier_test.go`, story 4, with `type plain struct { Body string \`json:"body"\` }`. 4.1: `invoked` of a wrapper that recorded nothing and returns body "done" is exactly `{"body":"done"}`; the same with samples contains `"_metrics":"`. 4.2: the JSON with metrics decodes into `plain` without error, with `Body` "done". 4.3: the JSON without the field decodes into `answer` with `Body` "done" and empty `Metrics`; absorbing them writes nothing and counts no drop, while a payload of the same test is absorbed with its total. Also FR-003 and `Attach`: the metrics decoded from the JSON are those that `requestsOf` sums; `json.Marshal` of an `answer` after `Attach([]byte{1, 2, 3})` is `{"_metrics":"AQID","body":""}`; `Attach(nil)` removes them; `Attach` on a nil `*unwatchlambda.Carrier` does not panic
- [X] T015 [P] Write `lambda/carrier_history_test.go`, scenario 1.1, the exit demo of Phase 2, under `synctest.Test`. The isolated side: `isolating(t, unwatch.Config{})` and a wrapped handler that records `requests.Add(1)` and `latency.Observe(int64(in.Latency))` and returns `answer{Body: in.Tenant}`. The caller: `assembling(t, everyInvocation)` and `unwatchlambda.Wrap` around a `handler` that marshals its `request`, calls `lambda.NewHandler(isolated).Invoke`, decodes into `answer`, calls `caller.recorder.Absorb(unwatch.DB(gold.ToIRI[Tenant](in.Tenant)), out.Metrics)` and returns `response{Echo: out.Body}`. Serve `traffic()` with 300 ms between requests and sleep until 2 minutes after the start, as `served` of `history_test.go` does. Then `caller.reads(t, acme(), start, 1, 60)` and `caller.reads(t, globex(), start, 2, 319)`, and `Drops()` of both recorders is zero
- [X] T016 [P] Write `lambda/carrier_compile_test.go`, scenario 1.3 and FR-020, with `exec.Command("go", "build", "./testdata/"+name).CombinedOutput()`: `embedded` builds (the control); `missing` and `pointer` fail, and the output of each contains `Attach`. Write three library packages (not `main`, so that a build writes no file), each with a package comment, a `Response`, a `handle` function and `var Handler = unwatchlambda.WrapCarrier(nil, handle)`: `lambda/testdata/embedded/embedded.go` (`Response` embeds `unwatchlambda.Carrier`), `lambda/testdata/missing/missing.go` (`Response` has only a `Body`), `lambda/testdata/pointer/pointer.go` (`Response` embeds the carrier and `handle` returns `*Response`)
- [X] T017 [P] Write `lambda/carrier_limit_test.go`, story 5 and streams, with `const limit = 6_291_456`. Run the body of each test under `synctest.Test` with the recorder `isolating(t, unwatch.Config{})`: the clock of the bubble stands still while nothing sleeps, so payloads of equal samples are equal, and the caller of `requestsOf` reads the same clock. Do not fix `Clock` at `exampleTime` here: that caller has the wall clock, so `Absorb` would count the rows as `Late` and `requestsOf` could not return them. A handler records `requests.Add(1)` and returns `answer{Body: strings.Repeat(fill, n)}`. Find `n*`: with `fill` "a" and `n` 1000 take the length L of `invoked`, then `n* = 1000 + limit - L`. 5.2: at `n*` the length is `limit` and the bytes contain `"_metrics"`. 5.1: at `n*+1` they have no `_metrics`, their length is that of `{"body":""}` plus `n*+1`, and the body is complete. 5.3: after that, an invocation with a short body and `requests.Add(10)` gives `requestsOf` 10. Edge cases: `fill` "<" at `n*` keeps the metrics (the runtime does not escape HTML); a body of `limit+1` bytes is returned whole without metrics; a response `struct { unwatchlambda.Carrier; Value float64 }` with `math.NaN()`, called directly, has metrics and a nil error; a response `struct { unwatchlambda.Carrier; *strings.Reader }` called directly has a reader (`Must`, before any use of it) and empty `Metrics`, then `invoked` of the same wrapper returns exactly the content of the reader, and a following invocation of a wrapper of the same recorder has its own samples only
- [X] T018 [P] Add to `lambda/example_test.go` examples with `// Output:` blocks, over an isolated recorder with `Clock` fixed at `exampleTime`, the type `answer`, and a caller of `exampleAssembled`: `ExampleWrapCarrier` (US1: two invocations record `requests.Add(1)`, the caller absorbs both into `acme()`, flushes and prints `f.sum(acme())`: `2 <nil>`); `ExampleWrapCarrier_discarded` (US2: a call with `requests.Add(5)` fails, a call with `requests.Add(1)` succeeds; the caller absorbs both responses: `1 <nil>`); `ExampleWrapCarrier_outcome` (US3: prints body, error and length of the metrics of a failed call: `partial order refused 0`); `ExampleCarrier_Attach` (US4: the JSON of `answer{Body: "done"}` before and after `Attach([]byte{1, 2, 3})`: `{"body":"done"}` and `{"_metrics":"AQID","body":"done"}`); `ExampleWrapCarrier_limit` (US5: a handler records `requests.Add(1)`; for a body of 4 bytes and one of 6,291,456 bytes print `len(out.Body)` and `len(out.Metrics) > 0`: `4 true` and `6291456 false`)
- [X] T019 [P] Write `lambda/example/isolated/work/work_test.go`, story 6. 6.1: `work.Recorder(unwatch.Config{})` returns no error (`Must`, and a recorder that is not nil); `lambda.NewHandler(work.Handler(rec)).Invoke` of `{"tenant":"acme","latency":40}` decodes into `work.Response` with `Tenant` "acme" and metrics. Second test, the structural proof that no AWS is needed, with `exec.Command("go", "list", "-deps", "github.com/fogfish/unwatch/lambda/example/isolated")` as `iac/dependency_test.go` does: no dependency starts with `github.com/aws/aws-sdk-go-v2` or `github.com/fogfish/dynamo`, and `github.com/fogfish/unwatch/sink/carrier` and `github.com/aws/aws-lambda-go/lambda` are among them
- [X] T020 [P] Write `lambda/example/caller/main_test.go`, scenario 6.2: `func Example()` calls `main()` and expects the two lines `acme 1 requests/s, p99 40 ms` and `globex 2 requests/s, p99 200 ms`, with the GoDoc "The program prints the same text at each run."
- [X] T021 Red check of the documentation with `grep -n`: the lists of what is not implemented of `README.md`, `doc.go` and `lambda/doc.go` name `WrapCarrier`; `sink/carrier/doc.go` says that the middleware is not implemented; `README.md` has no `WrapCarrier(`. T044–T047 turn each of these around
- [X] T022 Run `task check` before any implementation (red state): `fmt`, `vet` and `build` pass, and `test` fails in the packages `lambda`, `lambda/example/isolated/work` and `lambda/example/caller` only, on assertions only, with no panic, deadlock or compile error. A failure of any other kind is fixed in the stubs or tests first

### Phase 2e: Dependency, Compatibility & Graduation Review (Principles III, XIII, XIV)

- [X] T023 Check that `go.mod` and `go.sum` are unchanged, that no file of the root package imports `lambda`, that the changes of the API are additions only (no signature of an exported function changed), and that no criterion of `adrs/001-system-architecture.md#graduation` is newly met: `lambda/example/isolated/work` belongs to the example, as `lambda/example/telemetry` does

**Checkpoint**: ADR, glossary, amendments, contract and red tests exist

---

## Phase 3: Foundational (Blocking Prerequisites)

**Purpose**: the type that the middleware and every response use

- [X] T024 In `lambda/carrier.go`, implement `Attach`: it replaces `Metrics`, also with nil, and does nothing on a nil receiver. `Carrier` has no lock and no JSON method

---

## Phase 4: User Story 1 - Metrics return with the response (Priority: P1) 🎯 MVP

**Goal**: a successful response of a wrapped isolated handler carries the metrics of its invocation

**Independent Test**: scenarios 1.1–1.3 (`carrier_history_test.go`, `carrier_test.go`, `carrier_compile_test.go`) and `ExampleWrapCarrier`

- [X] T025 [US1] In `lambda/carrier.go`, give `WrapCarrier` its signature of contracts/api.md, with the third type parameter `P interface { *Out; Attach(metrics []byte) }`, and let the returned handler call `h` with the context and the event and, when the error is nil, call `P(&out).Attach(rec.Drain())`, also when `Drain` returns nil
- [X] T026 [US1] Run `task test`: scenarios 1.1–1.3 and `ExampleWrapCarrier` pass

**Checkpoint**: metrics travel. This is not a release: without US2 they can leak

---

## Phase 5: User Story 2 - Metrics never outlive their invocation (Priority: P1)

**Goal**: every invocation starts and ends with an empty recorder

**Independent Test**: scenarios 2.1–2.4 in `lambda/carrier_test.go`

- [X] T027 [US2] In the handler of `WrapCarrier` call `rec.Drain()` first and `defer rec.Drain()` right after it, so that success, error, panic and a goroutine that ends itself leave nothing behind. No `recover`
- [X] T028 [US2] Run `task test`: scenarios 1.1, 2.1–2.4 and `ExampleWrapCarrier_discarded` pass

**Checkpoint**: no sample of one invocation reaches another

---

## Phase 6: User Story 3 - The outcome of the handler is untouched (Priority: P1)

**Goal**: nothing but the metrics changes

**Independent Test**: scenarios 3.1–3.3 and the edge cases of T013

- [X] T029 [US3] In `WrapCarrier`, replace a nil `h` with `missing[In, Out]` of `lambda/wrap.go` and a nil context with `context.Background()`, as `Wrap` does. With an error the result and the error of `h` are returned as they are
- [X] T030 [US3] Run `task test`: scenarios 3.1–3.3, the edge cases of T013 (run under the race detector) and `ExampleWrapCarrier_outcome` pass

**Checkpoint**: the middleware can be adopted without a change of behaviour

---

## Phase 7: User Story 4 - The two functions are deployed in any order (Priority: P1)

**Goal**: the field is optional on both sides

**Independent Test**: scenarios 4.1–4.3 and `ExampleCarrier_Attach`

- [X] T031 [US4] Run `task test`: scenarios 4.1–4.3, the assertions on `Attach` and `ExampleCarrier_Attach` pass. No new code is expected: the JSON tag of `Carrier` and T024 give it. A failure is fixed in `lambda/carrier.go`

**Checkpoint**: deployment order does not matter

---

## Phase 8: User Story 5 - Metrics never make a response too large (Priority: P2)

**Goal**: a response that Lambda accepts without metrics is never refused because of them

**Independent Test**: `lambda/carrier_limit_test.go` and `ExampleWrapCarrier_limit`

- [X] T032 [US5] In `lambda/carrier.go`, add the unexported `const responseLimit = 6_291_456`, a writer that only counts bytes, and a function that tells whether a response is too long: encode it by value with `json.NewEncoder` over the writer with `SetEscapeHTML(false)`, do not count the trailing newline, report false when it cannot be encoded, and report true only above `responseLimit`. When there is a payload and the response is too long, call `Attach(nil)`. Without a payload nothing is encoded
- [X] T033 [US5] In the same place, before the length is measured: when there is a payload and `any(out)` is an `io.Reader`, call `Attach(nil)`
- [X] T034 [US5] Run `task test`: scenarios 5.1–5.3, the edge cases of T017 and `ExampleWrapCarrier_limit` pass

**Checkpoint**: metrics cannot fail a request

---

## Phase 9: User Story 6 - A developer learns when and how to use it (Priority: P2)

**Goal**: a complete example of both functions that runs without AWS (the README is in T047)

**Independent Test**: `lambda/example/isolated/work/work_test.go` and `lambda/example/caller/main_test.go`

- [X] T035 [US6] Implement `lambda/example/isolated/work/work.go`: `Recorder` returns `unwatch.NewRecorder(config, schema of telemetry.Schema(), carrier.New())`; `Handler` returns `unwatchlambda.WrapCarrier(rec, …)` of a handler that records `telemetry.Served.Add(1)` and `telemetry.Elapsed.Observe(in.Latency)` with its context and returns `Response{Tenant: in.Tenant}`. GoDoc of every exported identifier
- [X] T036 [US6] Implement `lambda/example/isolated/main.go`, in the form of `lambda/example/main.go`: `work.Recorder(telemetry.Config())`, panic on its error, `lambda.Start(work.Handler(rec))`. The package comment says that it needs no AWS access, gives an example event, and that its caller has to absorb
- [X] T037 [US6] Implement `lambda/example/caller/main.go`, short functions: a `config` of `telemetry.Config()` whose `Clock` starts at `2026-12-30T09:00:30Z`; the isolated function as `lambda.NewHandler(work.Handler(rec)).Invoke` with `rec` of `work.Recorder(config)`, with a sentence of GoDoc that a deployed caller calls the Lambda API at this place; the recorder of the caller with `mem.New(config)`, `direct.New(store, "caller", config)` and `telemetry.Schema()`, and `unwatch.NewReader`; a handler wrapped with `unwatchlambda.Wrap` that marshals a `work.Request`, invokes, decodes `work.Response` and calls `rec.Absorb(unwatch.DB(gold.ToIRI[telemetry.Tenant](in.Tenant)), response.Metrics)`. Serve 60 requests of `acme` with `Latency` 40 and 120 of `globex` with `Latency` 200, move the clock 2 minutes on, and for each tenant fetch `unwatch.Rate` of `telemetry.Served` and `unwatch.P99` of `telemetry.Elapsed` of the minute of the start and print `fmt.Printf("%s %g requests/s, p99 %g ms\n", …)`. `main` panics on an error
- [X] T038 [US6] Change only the package comment of `lambda/example/telemetry/telemetry.go`: it declares what the programs under `lambda/example` record, and what `iac/example` deploys for the direct one
- [X] T039 [US6] Run `task test`: scenarios 6.1 and 6.2 and the dependency test of T019 pass, and the tests of `iac/example` still pass

**Checkpoint**: all six stories work

---

## Phase 10: Not Yet Capabilities

- [X] T040 Deployment of the example in a VPC with CDK: check that no file of `iac/` and `iac/example/` changed and that no identifier asks for it, so there is nothing to return an error from. The capability is named "a CDK app that deploys the example of carrier mode in a VPC" in the lists of what is not implemented (T044, T045, T047) and in the package comment of `lambda/example/isolated/main.go`
- [X] T041 Metrics in a Go error: check that `WrapCarrier` returns the error of the handler unwrapped (scenarios 2.1 and 3.1 pass with `err == errRefused`) and that no error type holds metrics. The capability is named "metrics in a Go error: a response with an error carries none" in the lists of T044, T045 and T047
- [X] T042 Flushing after the response through an extension: check that no code registers an extension (`grep -rn "extension" --include='*.go' lambda` finds only documentation and the fixtures of the runtime in tests) and that the entry stays in the lists of `lambda/doc.go`, `doc.go` and `README.md` (FR-022)

---

## Phase 11: Polish & Cross-Cutting Concerns

- [X] T043 [P] Complete the GoDoc in `lambda/carrier.go`: `Carrier` (embed by value; the field is `_metrics`; a response with its own `MarshalJSON`, also a promoted one, decides whether it is written; plain value without a lock; the bytes belong to whoever holds the response), `Attach`, and `WrapCarrier` with the guarantees of contracts/api.md: outcome, isolation, ownership of the field, response limit with the caveat of `lambda.WithSetIndent` and `lambda.WithSetEscapeHTML`, streams, effects, one invocation at a time for each recorder and the handler joins its goroutines (FR-023), nil arguments, discarded metrics are not in `Drops`, ownership of `rec` and `h`
- [X] T044 [P] Update `lambda/doc.go`: a paragraph on carrier mode with `WrapCarrier` and `Carrier`, that every caller must absorb, and the programs `lambda/example/isolated` and `lambda/example/caller`; remove `WrapCarrier` from "Not implemented yet"; keep the extension and add the two capabilities of T040 and T041
- [X] T045 [P] Update `doc.go`: the carrier snippet shows the embedded `unwatchlambda.Carrier` and `WrapCarrier` on the isolated side and `rec.Absorb` of the caller, with `Drain` for responses that cannot embed the type; remove "WrapCarrier and the Carrier type" from what is not implemented; keep the extension and add the two capabilities of T040 and T041
- [X] T046 [P] Update `sink/carrier/doc.go`: the isolated function uses `unwatchlambda.WrapCarrier` with a response that embeds `Carrier`; keep the manual `Drain` calls for other responses; remove the sentence that the middleware and the carrier are not implemented
- [X] T047 [P] Update `README.md`, section "Functions without a route to AWS": when to use carrier mode (a function with no route to AWS or a database, such as one in a VPC without endpoints); both sides with `unwatchlambda.Carrier`, `WrapCarrier` and `rec.Absorb`, in place of the manual `Answer`, `Work` and drain calls; every caller must absorb, also one that invokes for asynchronous work; a response with an error carries no metrics; a response that would be longer than 6,291,456 bytes with them goes out without them; `Drain` for a response that cannot embed the type; the two programs of the example and `go run ./lambda/example/caller`; keep the payload limit, `Drops().Refused` and the order of deployment of a new stream. In "Not implemented yet" remove the entry of `WrapCarrier` and `Carrier`, keep the extension and add the two capabilities of T040 and T041
- [X] T048 Repeat the `grep -n` of T021 with the reverse result. Validate `specs/011-carrier-middleware-for-isolated-functions/quickstart.md`: run `task check` and `task cover` (`Attach` and every function of `lambda/carrier.go` are covered); the check of the dependencies of the isolated side is the test of T019, and `go run ./lambda/example/caller` is proved by the `Example` of T020

---

## Phase N: Constitution Compliance Verification

Check each item of the implementation checklist in `.specify/memory/constitution.md`; a task is ticked only when its check holds.

- [X] T049 Principles I and II: `adrs/016-carrier-middleware.md` and the amendments of T003–T006 match the code, the glossary names both new exported identifiers, [arch.nfr], `lambda/doc.go` and the GoDoc state the same guarantees, `specs/011-carrier-middleware-for-isolated-functions/amend.md` is in the work tree, and `tars spec lint` passes
- [X] T050 Principles III, IV and V: the files equal the structure of plan.md, no new public package of the library, no inline comments, no function over 25 lines, no unused declaration, and the exported identifiers of `unwatch/lambda` grew by exactly contracts/api.md
- [X] T051 Principles VI and VIII: each of the 18 scenarios of spec.md has a black-box test that passes under `-race` and changed little since T022; `it/v2` is the only assertion library; nothing new parses bytes, so no fuzz test is due (`Absorb` has one); no hot path is touched, so no benchmark is due
- [X] T052 Principles VII, IX, X and XI: no new module and no SDK outside what ADR 016 allows; no functional option or boolean parameter; no `os` file function, environment read, output, mutable package state, `init()`, cgo or `unsafe` in `lambda/carrier.go`; the middleware starts no goroutine and does no I/O
- [X] T053 Principles XII, XIII and XIV: every exported identifier and each new package has GoDoc, the entry points have examples, no new error, `go.mod` and `go.sum` are unchanged, the API only grows, and a last `task check` passes. Say in the final message that the response limit was not compared with the AWS documentation

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (1)**: none
- **Design Preconditions (2)**: T002 first, then 2a → 2b → 2c → 2d → 2e. T009 and T010 before the tests; T011 before T012–T017; T022 after all tests. Blocks everything after
- **Foundational (3)**: after Phase 2
- **Stories**, in this order, which follows the priorities of spec.md: **US1 (4)** → **US2 (5)** → **US3 (6)** → **US4 (7)** → **US5 (8)** → **US6 (9)**. US1 needs `Attach`; US2, US3 and US5 extend the function of US1; US4 needs `Attach` and, for its read-back, US1; US6 needs US1–US3 and only its own files
- **Not Yet (10)**, **Polish (11)**: after the stories; T040–T042 name the entries that T044–T047 write, and are ticked after them
- **Compliance (N)**: last

### Parallel Opportunities

- T015–T020: different test files, after T009–T011
- T011 → T012 → T013 → T014 share `lambda/carrier_test.go`: in sequence
- T043–T047: different files
- US1, US2, US3 and US5 share `lambda/carrier.go`: in sequence. US6 (T035–T038) can run beside US5

## Parallel Examples

```text
Tests:  T009, T010, T011→T012→T013→T014; then together T015, T016, T017, T018, T019, T020; then T021, T022, T023
US1:    T024 → T025 → T026
US2:    T027 → T028
US3:    T029 → T030
US5:    T032 → T033 → T034
US6:    T035 → T036, T037, T038 → T039
Polish: T043, T044, T045, T046, T047 together, then T040–T042, then T048
```

## Implementation Strategy

**MVP**: Phases 1–5: a wrapped isolated handler returns its metrics, its caller reads them back, and nothing leaks between tenants. US1 alone is a checkpoint and not a release.

**Incremental delivery**: the carrier type, attaching (US1), isolation (US2), outcome (US3), the optional field (US4), the response limit (US5), the example (US6), then the Not yet items, documentation and compliance. The issue is done only after Phase N.
