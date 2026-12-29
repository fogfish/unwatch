# Research: Lambda Middleware

Each entry gives the decision, the reason and what was rejected.

## R1. The reserve is applied by the middleware, with a derived context

**Decision**: the middleware derives one context for its flushes. Its deadline is that of the invocation minus 100 ms. A context without a deadline is used as it is. The handler receives the original context.

**Rationale**: a flush of the `Recorder` already ends at the earlier of `FlushTimeout` and the deadline of its context, and takes nothing when the context is done before its turn (`flush.go`). An earlier deadline therefore gives all of FR-007 without a change of the root package. `context.WithDeadline` returns a context that is already done when the moment has passed.

**Alternatives considered**:

- A field of `Config`, or a reserve inside `Recorder`: the reserve belongs to an invocation, and the `Recorder` has uses without one. It would also add public API that nobody has asked for.
- To shorten the context of the handler too: this changes what the application sees (FR-008).

## R2. The reserve is 100 ms

**Decision**: an unexported constant of 100 ms.

**Rationale**: in that time a sender returns after its context is done, and the runtime library encodes the response and posts it to the local runtime endpoint. Both take milliseconds. 100 ms leaves room for a slow small function, and is 3 % of the default function timeout of 3 s. The value is an estimate, not a measurement.

**Alternatives considered**: 10–20 ms, which one garbage collection or a throttled CPU can use up; 500 ms, which stops every flush of a function with a timeout of 1 s for half of its time; a share of the time left, which is harder to explain and to test.

## R3. The flush after the handler runs in the same deferred function as the wait

**Decision**: one deferred function waits for the parallel flush and then calls `FlushIfEveryCall`. The cancel function of the derived context is deferred before it, so it runs last.

**Rationale**: this is the form of [write.middleware]. A deferred function runs after a return, an error and a panic, and without `recover` the panic keeps its value and its stack.

**Alternatives considered**: `recover` and a new `panic`, which loses the original stack.

## R4. Nil arguments

**Decision**: a nil handler is replaced by one that returns the zero result and an error that matches `unwatch.ErrInvalidConfig`. A nil rule names no database. A nil context becomes `context.Background()` before anything uses it. A nil recorder needs no code, because its methods do nothing.

**Rationale**: the constitution forbids a panic across the public API, and `Wrap` has no error result ([write.middleware] fixes its form). `ErrInvalidConfig` is what the other constructors return for a missing dependency. The runtime library itself reports a nil handler as an error of the invocation (`reflectHandler` in its `lambda/handler.go`), but it cannot see a nil inside a wrapper.

**Alternatives considered**: an error result of `Wrap`, which breaks the one-line use.

## R5. `WrapFor` is `Wrap` around a binding handler

**Decision**: `WrapFor(rec, databases, h)` is `Wrap(rec, bound)`, where `bound` calls the rule, binds with `unwatch.WithDatabase` and calls `h`.

**Rationale**: [write.binding] defines it so. The rule runs inside the wrapped function, so a due flush runs beside the rule as well, and a panic of the rule is treated as one of the handler. `WithDatabase` without a database already leaves a request unbound, also inside another binding.

## R6. The dependency on aws-lambda-go

**Decision**: `github.com/aws/aws-lambda-go` v1.55.1, the latest release, of 2026-09-18. Non-test code uses `lambda.StartWithOptions` and `lambda.WithEnableSIGTERM(callbacks ...func())` of its package `lambda`. ADR 009 records it.

**Rationale**: the issue and [arch.packages] name it. Its `go.mod` asks for Go 1.26, the minimum of this module, so the `go` directive does not change. Its only requirement is `testify` with three indirect modules, for its own tests. The license is Apache-2.0, checked in the `LICENSE` of the module (T002).

**Alternatives considered**: an own client of the runtime API, which copies what AWS maintains; a separate module, which [arch.packages] does not foresee and which is a graduation signal.

## R7. `Start` is tested in a child process against a local stand-in of the runtime

**Decision**: the test program starts itself again as a child, with an environment variable that makes `TestMain` run a function whose `main` is the one line. The parent serves the runtime and extension endpoints with `httptest`, gives events, records responses, sends SIGTERM and then ends the child. The sender of the child reports each delivery to the same server.

**Rationale**: `Start` does not return, takes over signals and ends the process on a failure, so it cannot run in the test process. The stand-in uses the loopback interface only, which Principle VIII allows by naming `httptest.Server`. The parent waits for events and not for times, with an overall limit so that a failure cannot hang.

**What the stand-in serves** (from the public Lambda runtime API and extensions API):

| Request | Answer |
| --- | --- |
| `GET /2018-06-01/runtime/invocation/next` | an event, with the headers `Lambda-Runtime-Aws-Request-Id` and `Lambda-Runtime-Deadline-Ms`; it blocks when there is none |
| `POST /2018-06-01/runtime/invocation/{id}/response` | 202, and the body is recorded |
| `POST /2018-06-01/runtime/invocation/{id}/error` | 202, and the body is recorded |
| `POST /2020-01-01/extension/register` | 200, with the header `Lambda-Extension-Identifier` |
| `GET /2020-01-01/extension/event/next` | blocks |

**Verified (T002)** against the source of v1.55.1, files of its package `lambda`:

- `runtime_api_client.go` and `extensions_api_client.go` use the paths of the table; a POST of a response or an error must get 202, and `register` must get 200.
- `sigterm.go` installs the SIGTERM handler before it registers the extension `GoLangEnableSIGTERM`. On the signal the callbacks run in their own goroutine and the process does not exit, so the parent ends the child.
- `invoke_loop.go` and `errors.go`: a panic of the handler is recovered, reported to `…/error`, and then ends the process with `log.Fatalf`. Deferred functions of the handler run before that.
- `invoke_loop.go` also logs the payload of each error of a handler with the standard logger.

**Alternatives considered**: an injected start function, which proves only that a fake was called.

**Limit**: SIGTERM does not exist on Windows, so that test file has a build constraint for unix. Lambda itself runs on Linux.

## R8. Time in the other tests

**Decision**: `testing/synctest`, as in the existing tests. A sender of the test records the deadline of the context it is given, and can block until it is done.

**Rationale**: the clock of the bubble makes "100 ms before the deadline" an exact comparison without sleeping. A bubble also fails if a goroutine outlives the test, which checks FR-013.

## R9. The numbers of the end-to-end test

**Decision**: within one aligned minute, 60 requests of tenant `acme` with latencies 1 to 60 ms and 120 of `globex` with 201 to 320 ms, interleaved, through one handler that `WrapFor` made. The database of the total is `fleet:all`, from a type `Fleet` with the id `all`.

**Expected**, at a step of 1 minute:

| Database | Rate | Exact p99 (rank `q · count`, rounded up) |
| --- | ---: | ---: |
| `tenant:acme` | 1/s | rank 60 of 60: 60 ms |
| `tenant:globex` | 2/s | rank 119 of 120: 319 ms |
| `fleet:all` | 3/s | rank 179 of 180: 319 ms |

The test runs once with `EveryInvocation` and once with the default interval, where the callback of `OnShutdown` sends the rest. Both must give equal series.

## R10. The example function is a program in `lambda/example`

**Decision**: `lambda/example/main.go`, a `package main` that `task check` builds and vets. It loads the AWS configuration, makes the DynamoDB store, the direct sink and the `Recorder`, and starts a handler wrapped by `WrapFor`, with `OnShutdown`. The name of the environment is `lambdacontext.LogStreamName`. `ExampleStart`, `ExampleWrap`, `ExampleWrapFor` and `ExampleOnShutdown` show the parts on pkg.go.dev.

**Rationale**: the issue asks for an example *function*, so it has to build into a binary that a later feature can deploy. A test file cannot. It uses the parts and not `Start`, because it serves several tenants; `ExampleStart` shows the one line.

**Consequence**: `github.com/aws/aws-sdk-go-v2/config`, today an indirect requirement at v1.28.5, becomes a direct one. ADR 006 allows the AWS SDK where it is needed and asks for an ADR for each direct dependency, so ADR 009 lists it too. Only the example imports it.

**Alternatives considered**: a whole-file example in a test, which cannot be deployed; a client built from `dynamodb.Options` by hand, which is not how a function gets its credentials.
