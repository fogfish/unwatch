---

description: "Task list for the Lambda middleware (F0008)"
---

# Tasks: Lambda Middleware

**Input**: Design documents from `specs/008-lambda-middleware/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/api.md, quickstart.md

**Normative source**: read with one call, `tars spec show write.middleware write.binding write.recorder arch.failure arch.glossary arch.nfr arch.packages`. Where a document of this feature and a block differ, the block wins, except for the points that T004–T006 amend. A block can be printed several times; the last version printed is the current one.

**Tests**: required (constitution, Principles VI and VIII). Every test is written before the code it tests, compiles, and fails on an assertion.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an open task)
- **[Story]**: the user story of spec.md (US1–US6). As the constitution asks, the tests of all stories are written in Phase 2d and carry no label; their GoDoc names the scenario
- Paths are relative to the repository root. The state directory is `/Users/kolesnik/.local/state/tars/github.com/fogfish/unwatch/share/factory/issues/F0008/`

## Rules for every task

- Build and test only through `task` (`task build`, `task test`, `task cover`, `task check`). Run them in the foreground. Tick a task only after its check has passed. There is no task for a single test.
- Write files with the file tools, not with shell heredocs.
- A module is added with `go get`, then `go mod tidy` once code imports it. Never set `GOPROXY` or `GOFLAGS`.
- Every new `.go` file starts with the MIT license header that `errors.go` has, followed by a blank line.
- No inline or block comments; only GoDoc comments (a `//go:build` line is not a comment). Functions have at most 25 lines. No `TODO`, no `t.Skip`.
- The exported surface of `unwatch/lambda` is exactly `specs/008-lambda-middleware/contracts/api.md`: `Start`, `Wrap`, `WrapFor`, `OnShutdown`. No `Config`, no option, no exported type, constant or error. The root package gets no new API; only its GoDoc changes.
- The package is named `lambda`. Its non-test code and its tests import `github.com/aws/aws-lambda-go/lambda` under that name only where they call it, and tests import this package as `unwatchlambda "github.com/fogfish/unwatch/lambda"`.
- Tests use `github.com/fogfish/it/v2` only, are in package `lambda_test`, call `t.Parallel()` on the outer test only, and carry the GoDoc line `// Scenario X.Y from specs/008-lambda-middleware/spec.md` when they prove a scenario.
- Stream numbers are one `const` block with `iota + 1`, never literals.
- Every test but `start_test.go` runs in `testing/synctest.Test`, with the `Recorder` made inside the bubble. Every wait on a channel in a test is a `select` with `time.After`, so that a stub makes a test fail and never deadlocks the bubble. No test needs a network beyond loopback, or credentials.
- A stub returns zero values, so a test never indexes a series or a list before an `it.Then(t).Must(…)` has checked its length. Every test has at least one assertion that the stubs get wrong: where the expected result is "nothing", the same test also asserts a case with a result.
- The specification changes only through `tars spec amend`. Nothing under `.tars/backlog` is changed.
- Commit messages start with `F0008:`.

## Done when → test task

| Done when of the issue | Test task, written first | Implemented by |
| --- | --- | --- |
| With `W` above 0 a due flush runs in parallel with the handler and is joined before the return | T011 (scenarios 1.1–1.3) | T021 |
| With `W` of 0 every invocation flushes before it returns | T011 (scenario 1.4) | T021 |
| The result, the error and a panic of the handler are unchanged, also when the flush fails | T012 (scenarios 2.1–2.5) | T021, T023 |
| A flush never runs past the deadline of the invocation | T013 (scenarios 3.1–3.5) | T025 |
| `WrapFor` binds the databases of the event, and none leaves the request unbound | T014 (scenarios 4.1–4.4) | T027 |
| Two tenants through one wrapped handler: rate and p99 of each, and of `fleet:all` | T015 (scenarios 5.1, 5.2) | T021, T027, T030 |
| `task check` passes | T019 (red first) | T024, T026, T028, T032, T042, T047 |
| Phase 1 exit demo, as an automated test | T015 (`lambda/history_test.go`) | T029, T030 |

## Not yet → task

The command that asked for this list wants a typed "not implemented" error naming the capability for every item. Such an error fits where the public API lets a caller ask for the capability. None of the three items has a function, type or field in `contracts/api.md` through which a caller could ask. A stub `WrapCarrier` or `Carrier` that only refuses would extend the public API beyond the issue, which lists both under "Not yet", and would freeze a signature before the feature that builds it (spec.md, Assumptions; plan.md, Assumptions made in this step). The items stay absent, are named as not implemented, and are checked.

| Not yet of the issue | Task | What a caller sees |
| --- | --- | --- |
| `WrapCarrier` and the `Carrier` type | T033 | the identifiers do not exist, so a use does not compile; named as not implemented |
| Flushing after the response through an extension | T034 | nothing can be asked for it; named as not implemented |
| Deployment with CDK | T035 | nothing can be asked for it; named as not implemented |

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: a green starting point and the runtime library

- [X] T001 Run `task check` before any change; it passes. Read `.specify/memory/constitution.md` and the ADRs that plan.md names as binding: `adrs/001-system-architecture.md` and `adrs/005-configuration-and-page-keys.md` to `adrs/008-reader.md`
- [X] T002 Run `go get github.com/aws/aws-lambda-go@v1.55.1` (no `go mod tidy` yet, nothing imports it) and check that the `go` directive of `go.mod` is still `go 1.26`. Check the facts of research.md R6 and R7 as far as allowed commands go: `go doc github.com/aws/aws-lambda-go/lambda StartWithOptions`, `go doc github.com/aws/aws-lambda-go/lambda WithEnableSIGTERM`, and the `LICENSE` of the module in the directory that `go list -m -f '{{.Dir}}' github.com/aws/aws-lambda-go` prints (expected Apache-2.0). If a call is denied, do not retry it or read the files another way: T017 verifies the runtime paths by behaviour, and ADR 009 and the final message say that the license was not checked in the module

---

## Phase 2: Design Preconditions

**⚠️ CRITICAL**: no implementation starts before this phase is complete

- [X] T003 Write `adrs/009-lambda-middleware.md` with Status Accepted, Date, Context, Decision and Consequences, in the form of `adrs/006-store-port-and-dynamodb.md`. Decision: the package `unwatch/lambda` with `Wrap`, `WrapFor`, `OnShutdown`, `Start`; the reserve of 100 ms, unexported (research.md R1, R2); no `recover` (R3); nil arguments (R4); how the exception of `adrs/006-store-port-and-dynamodb.md#decision`, which names the AWS SDK, extends to `github.com/aws/aws-lambda-go`, for `unwatch/lambda` and `lambda/example` only, which the root package never imports; a table of the dependencies `github.com/aws/aws-lambda-go` v1.55.1 and `github.com/aws/aws-sdk-go-v2/config` v1.28.5 (direct for the example only) with: why the standard library is insufficient, version, license, maintenance, transitive footprint (R6, R10); that `Start` hands the process, its environment and its signal handling included, to that library at the request of the application (Principle X); the exception to Principle IX, recorded as that principle asks: `Start` blocks and takes no `context.Context`, because [write.middleware] fixes `Start(rec, handler)` and the runtime library gives each invocation its own context; why no further criterion of `adrs/001-system-architecture.md#graduation` is met (plan.md, "Graduation")

### Phase 2a: Domain Vocabulary & Glossary (Principle II)

- [X] T004 Amend [arch.glossary]. Print it with `tars spec show arch.glossary`; base the new block on the last version printed (the one of F0007), keep every row, and write it, bookmark `<a id="arch.glossary"></a>` first, to `arch.glossary.md` in the state directory. Add rows, each with definition and Go identifier: middleware (package `lambda`: `Wrap`, `WrapFor`, `Start`); wrapped handler (result of `Wrap` and `WrapFor`); reserve (unexported, 100 ms); rule of databases (argument of `WrapFor`); shutdown flush (`OnShutdown`, which calls `Recorder.Flush`). Run `tars spec amend arch.glossary --issue F0008 --why "Principle II: the glossary names the terms and identifiers of the Lambda middleware" --file …/arch.glossary.md`

### Phase 2b: Public API Contract Design (Principle IX)

- [X] T005 Amend [write.middleware], after T004. Print it with `tars spec show write.middleware`, keep every sentence that stays true, write the new block, bookmark `<a id="write.middleware"></a>` first, to `write.middleware.md` in the state directory. Changes: in the code of `Wrap`, both flush calls get a context derived from the invocation whose deadline is 100 ms earlier, while `h` gets the original one; under "A flush cannot use up the invocation": the reserve is 100 ms, it is the time for a sender to return and for the runtime to encode and send the response, a flush ends at `FlushTimeout` or at the deadline of the invocation minus the reserve if that is earlier, when 100 ms or less are left nothing is taken or sent and the samples stay for a later flush, the shutdown flush has no reserve; say that `WrapCarrier` is not implemented yet; write the constructor call of the first example as `rec, err := unwatch.NewRecorder(cfg, schema, sink)`. Apply with `tars spec amend write.middleware --issue F0008 --why "The issue asks how far the flush timeout is shortened; the block gives no amount" --file …/write.middleware.md`
- [X] T006 Amend [arch.nfr], after T005. Base it on the last version printed by `tars spec show arch.nfr`, keep every bullet, and write it, bookmark `<a id="arch.nfr"></a>` first, to `arch.nfr.md` in the state directory. Under "Time": during an invocation the middleware of section 5.6 ends a flush 100 ms before the deadline of the invocation if that is before `FlushTimeout`. Under "Concurrency guarantees": the wrapped handlers of `unwatch/lambda` and the callback of `OnShutdown` are safe for concurrent use if the handler and the rule are; the package starts no goroutine of its own, its only one is that of a due flush, joined before the return; it keeps no mutable package state; `Start` hands the process to the runtime library, which starts its own. Apply with `tars spec amend arch.nfr --issue F0008 --why … --file …/arch.nfr.md`, then run `tars spec lint`
- [X] T007 Check `specs/008-lambda-middleware/contracts/api.md` and `data-model.md` against the blocks as amended, read with `tars spec show write.middleware write.binding arch.glossary arch.nfr`. Correct the two documents before any code where they disagree

### Phase 2c: External Interface Design (Principle VII)

- [X] T008 Confirm that the package needs only `FlushIfDue`, `FlushIfEveryCall` and `Flush` of `*unwatch.Recorder` (`flush.go`) and `unwatch.WithDatabase` (`binding.go`), and declares no interface for consumers; record this in the Decision section of `adrs/009-lambda-middleware.md`

### Phase 2d: Acceptance Test Design (Principle VIII)

Stubs and fixture first (T009, T010), then the tests. One test for each of the 23 scenarios of spec.md.

- [X] T009 Write compiling stubs with the GoDoc of contracts/api.md: `lambda/doc.go` (package comment, one paragraph for now); `lambda/wrap.go` with `Wrap[In, Out any](rec *unwatch.Recorder, h func(context.Context, In) (Out, error)) func(context.Context, In) (Out, error)` and `WrapFor[In, Out any](rec *unwatch.Recorder, databases func(context.Context, In) []unwatch.Database, h func(context.Context, In) (Out, error)) func(context.Context, In) (Out, error)`, both returning a function that returns the zero `Out` and a nil error without calling `h`; `lambda/start.go` with `Start[In, Out any](rec *unwatch.Recorder, h func(context.Context, In) (Out, error))`, which does nothing, and `OnShutdown(rec *unwatch.Recorder) func()`, which returns `func() {}`
- [X] T010 Write `lambda/fixture_test.go`, shared by all tests: types `Gateway`, `Requests`, `Latency`, `Tenant`, `Fleet`; `const ( numRequests = iota + 1; numLatency )`; `requests = unwatch.Counter[Gateway, Requests](numRequests)`, `latency = unwatch.Histogram[Gateway, Latency](numLatency, unwatch.Millisecond)`; `acme()`, `globex()` (`unwatch.DB(gold.ToIRI[Tenant]("acme"))`) and `fleet()` (`unwatch.DB(gold.ToIRI[Fleet]("all"))`); `type request struct` with `Tenant string` and `Latency int`, `type response struct` with `Echo string`, both with JSON tags; `watched`, an `unwatch.Sender` around `direct.Sink` that records for each `Send` the time, the deadline of its context and whether it has one, the databases of the deliveries and whether it has returned, and runs an optional hook before it delegates, safe for concurrent use; `assembled(config unwatch.Config) (fixture, error)`, which needs no `*testing.T` so that examples can use it, and joins `storetest.NewMemory(config)`, `storetest.Observe` (whose `Script` fails or hangs the store), `direct.New(store, "env-1", config)`, `watched`, `unwatch.NewRecorder` and `unwatch.NewReader`; `f.total(t, db)`, the sum of the known points of `requests` with `unwatch.Sum` from one hour before now to one minute after it; and `failing`, a `storetest.Plan` that returns `false` and an error
- [X] T011 [P] Write `lambda/wrap_test.go` (story 1). 1.1: record a sample, sleep 2 minutes, call; the hook of the sender and the handler each signal their start and wait at most 100 ms for the other; both saw it. 1.2: the hook sleeps 200 ms and the handler returns at once; the call takes 200 ms and `Send` has returned when it does. 1.3: a handler records; the first call sends nothing; after 2 minutes a second call sends, and the total holds the samples of the first. 1.4: `FlushInterval: unwatch.EveryInvocation`, three calls of a handler that records, sleeps 10 ms and then sets a flag; after call `i` there were `i` sends and the total is `i`, and no send began before the flag of its call was set. Edge cases: a failed first flush makes the next call flush the kept data in parallel although no sample is older than `W`; a handler that returns a reader whose reading records a sample: that sample is not sent by the call with `W` = 0 and arrives with the next call; 20 goroutines call one wrapped handler with `W` = 0 and each finds, when its call returns, that its own sample is stored
- [X] T012 [P] Write `lambda/outcome_test.go` (story 2), tables over `W` = 0 and `W` above 0 (with a sample older than `W`, so that a flush runs). 2.1 the same result and a nil error. 2.2 a result with a sentinel error: the caller gets that same value (`==`) and the result, and `Send` has returned. 2.3 a panic with a pointer value: `recover` in the test gets that same value, after `Send` has returned. 2.4 the store fails every delivery (`failing`): result, error and panic are as before. 2.5 after a failed flush the store works again and one more call: the second attempt has the key, segment id and bytes of the first (`Observer.Updates`), and the total is exact. Edge cases: a nil recorder runs the handler and returns its outcome, its error and its panic; a nil handler returns the zero result and an error with `errors.Is(err, unwatch.ErrInvalidConfig)` on each call, from `Wrap` and from `WrapFor`; a nil context (a `var none context.Context`) reaches the handler as a non-nil one
- [X] T013 [P] Write `lambda/deadline_test.go` (story 3). Times are exact in the bubble. 3.1 an invocation context with 500 ms left: the sender sees a deadline 400 ms after the start of the call, for the parallel flush and for `W` = 0 with a handler that sleeps 100 ms. 3.2 with 10 s left, with exactly 1100 ms left and without a deadline: the deadline of the sender is its start plus 1 s (`FlushTimeout`). 3.3 with 100 ms, 50 ms and a deadline already past: no send, the call takes no time and returns the outcome of the handler, and a later call without deadline delivers the samples; in the same test a call with 500 ms left does send. 3.4 the store plan blocks until its context is done and returns its error: with 500 ms left the call returns after 400 ms with the outcome of the handler, and the next call delivers the data, with the total exact. 3.5 the handler sees the deadline and a value of the invocation context unchanged, and no deadline when there is none. Edge cases: a handler that sleeps beyond a deadline of 500 ms while the store hangs: the parallel `Send` returned at 400 ms; a context canceled before the call, without a deadline, for `W` = 0 and for `W` above 0 (with a sample older than `W`): the handler runs with it, the call returns its outcome, nothing is sent, and a later call with a live context delivers the samples
- [X] T014 [P] Write `lambda/binding_test.go` (story 4) with the rule `func(_ context.Context, in request) []unwatch.Database` that returns the tenant of the event and `fleet()`, and nil for an empty tenant; handlers record without naming a database. 4.1 requests of two tenants: each tenant holds its own count, `fleet:all` the sum, and the databases that the sender saw are exactly these three. 4.2 an empty tenant and no default: the outcome of the handler, nothing sent for it, `rec.Drops().Unbound` counts its samples. 4.3 `Config.DefaultDatabase` set: they are in the default database. 4.4 a handler that binds with `unwatch.WithDatabase` itself: only its database has the samples. Edge cases: a nil rule leaves the request unbound; a rule that panics: the panic keeps its value and a flush that was started has returned; the rule gets the event and the context of the call; 20 goroutines with alternating tenants through one wrapped handler: the totals do not mix
- [X] T015 [P] Write `lambda/history_test.go`, the exit demo of Phase 1 (story 5, research.md R9), over `storetest.NewMemory`. One handler made by `WrapFor` with the rule of 4.1 records `requests.Add(1)` and `latency.Observe(in.Latency)`. Within the first minute of the bubble (it starts on a whole minute) it serves 60 requests of `acme` with latencies 1 to 60 and 120 of `globex` with 201 to 320, interleaved one to two. 5.1 `FlushInterval: unwatch.EveryInvocation`: with `Reader.Fetch` from the start of that minute to one minute later, `Rate` of `requests` is exactly 1, 2 and 3 for `acme`, `globex` and `fleet:all`, and `P99` of `latency` is within 5 % of 60, 319 and 319. 5.2 the same requests with the default interval, followed by `unwatchlambda.OnShutdown(rec)()`, give series equal to those of 5.1. Assert the length of each series before its value
- [X] T016 [P] Write `lambda/shutdown_test.go` (story 6, the callback). 6.2 samples younger than `W`: when `OnShutdown(rec)()` returns, all are stored. 6.3 a recorder that holds nothing returns at once without a send; with a store that fails it returns without a panic; with a store that hangs it returns after exactly `FlushTimeout`; each in the same test as a case that stores data. Edge cases: a second call of the callback sends what was recorded since the first; the callback of a nil recorder returns, while the callback of a working one stores
- [X] T017 [P] Write `lambda/start_test.go` with `//go:build unix` (story 6, scenario 6.1; research.md R7). `TestMain` runs a child when `UNWATCH_LAMBDA_CHILD` is set: it makes a `Recorder` with the default interval and a sender that posts for each delivery its database, page number and segment to `http://$AWS_LAMBDA_RUNTIME_API/test/delivery`, and its whole `main` is then `unwatchlambda.Start(rec, handler)`; the handler binds `acme()` itself, records `requests.Add(1)`, panics when the latency is negative, and returns a response that echoes the tenant; otherwise `os.Exit(m.Run())`. The parent serves with `httptest.NewServer`: `GET /2018-06-01/runtime/invocation/next` (an event with `Lambda-Runtime-Aws-Request-Id` and `Lambda-Runtime-Deadline-Ms` 10 s ahead; blocks when there is none), `POST /2018-06-01/runtime/invocation/{id}/response` and `…/error` (202, body kept), `POST /2020-01-01/extension/register` (200, header `Lambda-Extension-Identifier`), `GET /2020-01-01/extension/event/next` (blocks), `/test/delivery`; any other request is recorded and fails the test with its method and path. It starts `exec.CommandContext(ctx, os.Args[0])` with `AWS_LAMBDA_RUNTIME_API`, `AWS_LAMBDA_FUNCTION_NAME` and `UNWATCH_LAMBDA_CHILD`, under a context of 30 s, and waits only on channels, the exit of the child and that context. 6.1: three events give three responses equal to those of the handler and no delivery; after `cmd.Process.Signal(syscall.SIGTERM)` deliveries arrive, and `schema.Decode(segment, page start, step of the first archive of `unwatch.Config{}.Resolve()`)` counts 3 requests in `tenant:acme`. Then kill the child, release the blocked handlers and close the server. A second test `TestStartHandlerPanic`: an event with a negative latency is reported to `…/error` and the child process ends (the assumption of plan.md; if the library keeps the process, correct this one assertion and the GoDoc of T041). With the stub the child exits at once, and both tests fail without hanging
- [X] T018 [P] Write `lambda/example_test.go`, with a fixed `Config.Clock`, the in-memory store and `// Output:` blocks: `ExampleWrap` (US1: `EveryInvocation`, the total after two calls), `ExampleWrap_outcome` (US2: a failing store, the error of the handler is printed unchanged), `ExampleWrap_deadline` (US3: a handler called with a context that has a deadline still sees it), `ExampleWrapFor` (US4: the totals of two tenants and `fleet:all`), `ExampleWrapFor_history` (US5: rate and whether p99 is within 5 %), `ExampleOnShutdown` (US6: nothing stored before the callback, all after), and `ExampleStart` without `// Output:`, so that it is compiled and not run, which shows the one line of `main`
- [X] T019 Run `task check` before any implementation (red state): `fmt`, `vet` and `build` pass, and `test` fails in package `lambda` only, on assertions only, with no panic, deadlock, timeout or compile error. A failure of any other kind is fixed in the stubs or tests first

### Phase 2e: Dependency, Compatibility & Graduation Review (Principles III, XIII, XIV)

- [X] T020 Check that `go.mod` has no `replace` and still says `go 1.26`, that `go get` changed no version of a module that was there, that the root package imports nothing of `aws-lambda-go`, and that no criterion of `adrs/001-system-architecture.md#graduation` is met beyond what ADR 006 and ADR 009 decide

**Checkpoint**: ADR, glossary, amendments, contract and red tests exist

There is no foundational phase: the stubs and the fixture of Phase 2d are all that the stories share.

---

## Phase 3: User Story 1 - Metrics without managing a flush (Priority: P1) 🎯 MVP

**Goal**: every flush happens at the right moment and has ended before the response leaves

**Independent Test**: `lambda/wrap_test.go` and `ExampleWrap`

- [X] T021 [US1] In `lambda/wrap.go`, implement `Wrap`: the returned function replaces a nil context by `context.Background()`, calls `wait := rec.FlushIfDue(ctx)`, defers one function that calls `wait()` and then `rec.FlushIfEveryCall(ctx)`, and returns `h(ctx, in)`. `Wrap` replaces a nil `h` by a handler that returns the zero `Out` and `errNoHandler.With(unwatch.ErrInvalidConfig)`, with the unexported `const errNoHandler = faults.Type("wrap: handler is nil")`; this is here and not in US2, because the nil-handler test of T012 would otherwise crash the test binary at T022. No `recover`, no goroutine of its own, no log, no sample of its own. A nil recorder needs no code
- [X] T022 [US1] Run `task test`: scenarios 1.1–1.4, the edge cases of T011 and `ExampleWrap` pass; tests of later stories may fail, but none panics

**Checkpoint**: a function gets its flushes by wrapping its handler

---

## Phase 4: User Story 2 - The outcome of the handler is untouched (Priority: P1)

**Goal**: callers see no difference, whatever happens to the metrics

**Independent Test**: `lambda/outcome_test.go` and `ExampleWrap_outcome`

- [X] T023 [US2] Check `lambda/wrap.go` as T021 left it against research.md R3 and R4: the result, the error and the panic of `h` leave `Wrap` as they are, without `recover`, and a nil `h` gives the error at each call. No new code is expected; a scenario or edge case of T012 that fails is fixed there
- [X] T024 [US2] Run `task test`: scenarios 2.1–2.5, the edge cases of T012 and `ExampleWrap_outcome` pass

**Checkpoint**: metrics cannot fail a request

---

## Phase 5: User Story 3 - A flush cannot use up the invocation (Priority: P1)

**Goal**: no flush runs into the last 100 ms of an invocation

**Independent Test**: `lambda/deadline_test.go` and `ExampleWrap_deadline`

- [X] T025 [US3] In `lambda/wrap.go`, add the unexported `const reserve = 100 * time.Millisecond` and an unexported function that returns the flush context and its cancel function: the context itself if it has no deadline, else `context.WithDeadline(ctx, deadline.Add(-reserve))`. In `Wrap`, defer the cancel before the deferred flush so that it runs last, pass the flush context to `FlushIfDue` and `FlushIfEveryCall`, and the original context to `h`
- [X] T026 [US3] Run `task test`: scenarios 3.1–3.5, the edge cases of T013 and `ExampleWrap_deadline` pass, and stories 1 and 2 still do

**Checkpoint**: a slow store cannot turn an answered request into a timeout

---

## Phase 6: User Story 4 - The event names the databases (Priority: P2)

**Goal**: one rule names the databases of an event

**Independent Test**: `lambda/binding_test.go` and `ExampleWrapFor`

- [X] T027 [US4] In `lambda/wrap.go`, implement `WrapFor` as `Wrap(rec, bound)`, where `bound` calls the rule, binds with `unwatch.WithDatabase(ctx, databases...)` and calls `h` (research.md R5). A nil rule names no database, so an outer binding is replaced by none; a nil `h` stays nil for `Wrap`, which reports it
- [X] T028 [US4] Run `task test`: scenarios 4.1–4.4, the edge cases of T014 and `ExampleWrapFor` pass

**Checkpoint**: a shared function records per tenant

---

## Phase 7: User Story 5 - The history of a function can be read back (Priority: P2)

**Goal**: the exit demo of Phase 1

**Independent Test**: `lambda/history_test.go` and `ExampleWrapFor_history`

- [X] T029 [US5] Run `task test`: scenario 5.1 and `ExampleWrapFor_history` pass over the parts of US1 and US4, with no new code. 5.2 closes with T030. If 5.1 fails, fix the cause in `lambda/`; a defect in the root package or in `sink/direct` gets a failing test there first, and the final message names it

**Checkpoint**: the series of two tenants and the total are read back

---

## Phase 8: User Story 6 - One line in `main`, and a last flush at shutdown (Priority: P3)

**Goal**: `Start` replaces the line that starts the function, and the rest is flushed when the environment is retired

**Independent Test**: `lambda/shutdown_test.go`, `lambda/start_test.go`, `ExampleOnShutdown`

- [X] T030 [US6] In `lambda/start.go`, implement `OnShutdown`: it returns a function that calls `rec.Flush(context.Background())` and ignores the error; `Flush` bounds it by `FlushTimeout`, and a nil recorder does nothing
- [X] T031 [US6] In `lambda/start.go`, implement `Start` as `lambda.StartWithOptions(Wrap(rec, h), lambda.WithEnableSIGTERM(OnShutdown(rec)))` of `github.com/aws/aws-lambda-go/lambda`, then run `go mod tidy`, which makes the module a direct requirement
- [X] T032 [US6] Run `task check`: every test passes with the race detector, 5.2, 6.1–6.3 and `ExampleOnShutdown` included. A path that the stand-in of T017 reports as unknown, or a shutdown that delivers nothing, is corrected in the stand-in according to what the library does, never by weakening scenario 6.1

**Checkpoint**: all six stories work

---

## Phase 9: Not Yet Capabilities

These tasks share `lambda/doc.go`, `doc.go` and `README.md`, so they run in sequence.

- [X] T033 `WrapCarrier` and `Carrier`: name both as not implemented in `lambda/doc.go`, in the list of what is not implemented in `doc.go` and in `README.md`, keeping "the carrier sink", "`Drain` and `Absorb`" there; check that no identifier `WrapCarrier`, `Carrier` or `Drain` is declared in any `.go` file
- [X] T034 Flushing after the response through an extension: name it as not implemented in `lambda/doc.go`, `doc.go` and `README.md`, saying that every flush is joined before the return; check that `lambda/` registers no extension of its own (only `lambda.WithEnableSIGTERM` of the runtime library)
- [X] T035 Deployment with CDK: name it as not implemented in `lambda/doc.go`, `doc.go` and `README.md`, saying that the example function is compiled and not deployed; check that no `iac` package, CDK dependency or deployment file exists

---

## Phase 10: Polish & Cross-Cutting Concerns

- [X] T036 Write `lambda/example/main.go` (FR-015, research.md R10), a `package main` with a GoDoc package comment: the types and `const ( numRequests = iota + 1; numLatency )` with a GoDoc that says the number is unique in the schema; `run() error` loads the AWS configuration with `config.LoadDefaultConfig`, makes `ddb.New(dynamodb.NewFromConfig(awsConfig), "unwatch", settings)`, `direct.New(store, lambdacontext.LogStreamName, settings)` and `unwatch.NewRecorder(settings, schema, sink)`, and calls `lambda.StartWithOptions(unwatchlambda.WrapFor(rec, databases, handle), lambda.WithEnableSIGTERM(unwatchlambda.OnShutdown(rec)))`; `databases` names the tenant of the event and `fleet:all`, none for an empty tenant; `main` panics on the error of `run`, with no `os.Exit` or `log.Fatal`
- [X] T037 Run `go mod tidy`, then `task check`. Check that `go.mod` requires `github.com/aws/aws-lambda-go` v1.55.1 and `github.com/aws/aws-sdk-go-v2/config` v1.28.5 directly, says `go 1.26`, has no `replace` and changed no other version, and that only files under `lambda/` import `aws-lambda-go` and only `lambda/example/main.go` imports `aws-sdk-go-v2/config` (FR-018)
- [X] T038 [P] Complete `lambda/doc.go`: purpose, the one line with `Start`, the parts with `lambda.StartWithOptions`, `WrapFor`, when a flush happens for `W` above 0 and `W` = 0, the reserve of 100 ms, the shutdown flush as best effort, and what T033–T035 name, with snippets that match contracts/api.md
- [X] T039 [P] Update `doc.go` (describe the middleware beside the flush calls of the `Recorder`; remove "the Lambda middleware" from what is not implemented) and the GoDoc of `ErrInvalidConfig` in `errors.go` (a handler wrapped by `unwatch/lambda` returns it when the handler is nil)
- [X] T040 [P] Update `README.md`: the introduction names the middleware, a section "Lambda" shows `unwatchlambda.Start` and `WrapFor` with compilable snippets and points to `lambda/example`, the statement "The application starts every flush" says that the middleware does it for a Lambda function, and `Not implemented yet` no longer names the Lambda middleware
- [X] T041 Give `Start`, `Wrap`, `WrapFor` and `OnShutdown` in `lambda/wrap.go` and `lambda/start.go` their full GoDoc from the "Guarantees" of contracts/api.md: outcome, join, time, context, concurrency, nil arguments, errors, what `Start` hands to `aws-lambda-go`, and the behaviour after a panic of the handler exactly as `TestStartHandlerPanic` shows it
- [X] T042 Validate `specs/008-lambda-middleware/quickstart.md`: run `task check`, then `task cover` (all four exported functions are covered; `Start` runs in the child process, so say in the final message if the profile does not show it), and check that the table of files matches the tests

---

## Phase N: Constitution Compliance Verification

Check each item of the implementation checklist in `.specify/memory/constitution.md`; a task is ticked only when its check holds.

- [X] T043 Principles I and II: `adrs/009-lambda-middleware.md` and the amendments of T004–T006 match the code, the glossary names every new exported identifier, [arch.nfr], `lambda/doc.go` and the GoDoc state the same guarantees, `specs/008-lambda-middleware/amend.md` is committed, and `tars spec lint` passes
- [X] T044 Principles III, IV and V: the files equal the structure of plan.md, `unwatch/lambda` is the only new public package beside the program `lambda/example`, no inline comments, no function over 25 lines, and the exported identifiers equal `specs/008-lambda-middleware/contracts/api.md`
- [X] T045 Principles VI and VIII: each of the 23 scenarios of spec.md has a black-box test that passes under `-race` and changed little since T019; `it/v2` is the only assertion library; the package decodes nothing and adds no hot path, so no new fuzz test or benchmark
- [X] T046 Principles VII, IX, X and XI: only the two dependencies of ADR 009; the deviations from Principles VII, IX and X are those of plan.md, "Complexity Tracking", and ADR 009 records each; every exported function that blocks takes a context first, except `Start`; no functional option or boolean parameter; no `os` file function, environment read, output, mutable package state, `init()`, cgo or `unsafe` in `lambda/*.go` outside tests; no input of `Wrap`, `WrapFor` or `OnShutdown` panics; no goroutine outlives a call, which the `synctest` bubbles check
- [X] T047 Principles XII, XIII and XIV: every exported identifier and both packages have GoDoc, the entry points have examples, the one error goes through `faults`, `go mod tidy` changes nothing, the API only grows, and a last `task check` passes

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (1)**: none
- **Design Preconditions (2)**: T003 first, then 2a → 2b → 2c → 2d → 2e. T009 and T010 before the tests; blocks everything after
- **US1 (3)** → **US2 (4)** → **US3 (5)** → **US4 (6)**: they share `lambda/wrap.go`
- **US5 (7)**: after US1 and US4; its scenario 5.2 needs T030
- **US6 (8)**: after US1
- **Not Yet (9)**, **Polish (10)**: after the stories; T037 after T036
- **Compliance (N)**: last

### Scenarios that close in a later story

| Scenario | Belongs to | Proved by | Passes after |
| --- | --- | --- | --- |
| 5.2 (both values of `W` read back the same) | US5 | T015 | T030 |
| edge case: a nil handler given to `WrapFor` (`TestWrapForNilHandler`) | US2 | T012 | T027 |

### Parallel Opportunities

- T011–T018: different test files, after T010
- T038, T039, T040: different files
- The stories run in sequence: they change one file

## Parallel Examples

```text
Tests: T009 → T010, then T011, T012, T013, T014, T015, T016, T017, T018 together, then T019
US1: T021 → T022
US2: T023 → T024
US3: T025 → T026
US4: T027 → T028
US6: T030 → T031 → T032
Polish: T036 → T037, then T038, T039, T040 together, then T041 → T042
```

## Implementation Strategy

**MVP**: Phases 1–3 flush a function at the right moments. It is a checkpoint and not a release: without US3 a slow store can use up the invocation.

**Incremental delivery**: the outcome (US2), the reserve (US3), the binding (US4), the end-to-end demo (US5), the one line with the shutdown flush (US6), then the Not yet items, the example function, documentation and compliance. The issue is done only after Phase N.

## Phase 11: Convergence

- [X] T048 CRITICAL: State in the GoDoc of `Wrap` and `WrapFor` (`lambda/wrap.go`) and of `Start` and `OnShutdown` (`lambda/start.go`) what they keep of their arguments: `rec`, `h` and `databases` are kept by the returned handler or callback or, for `Start`, by the running function, and the slice that `databases` returns is not retained; change no code, then run `task check` per Constitution IX and XII (partial)
