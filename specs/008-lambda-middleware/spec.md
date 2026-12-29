# Feature Specification: Lambda Middleware

**Feature Branch**: `008-lambda-middleware`

**Created**: 2026-12-29

**Status**: Draft

**Input**: Issue F0008, "lambda-middleware": a Go Lambda function gets metrics by changing one line in `main`, and never manages a flush itself. The normative sources are [write.middleware], [write.binding], [write.recorder] and [arch.failure].

Terms used below: the **flush interval** is `W`, and "every invocation" is `W` = 0. The **wrapped handler** is what `Wrap` or `WrapFor` returns. The **reserve** is the time that a flush leaves to the invocation before its deadline, 100 ms.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Metrics without managing a flush (Priority: P1)

A developer of a Lambda function records samples in the handler and wraps the handler. Every flush then happens at the right moment and has ended before the response leaves, because the environment may be frozen right after it.

**Why this priority**: This is the value of the feature. Without it each application has to place the flush calls itself, and a misplaced one loses data silently.

**Independent Test**: Wrap a handler that records samples, call it with a controlled clock and a sink that reports when it is called, and compare the order of events and what arrived.

**Acceptance Scenarios**:

1. **Given** `W` above 0 and a sample older than `W`, **When** the wrapped handler is called, **Then** the flush and the handler run at the same time, each one able to observe that the other has started.
2. **Given** `W` above 0 and a due flush that takes longer than the handler, **When** the handler finishes, **Then** the wrapped handler returns only after the flush has ended.
3. **Given** `W` above 0 and no sample older than `W`, **When** the wrapped handler is called, **Then** nothing is sent, and the samples of this invocation are sent by a later one that finds them older than `W`.
4. **Given** `W` of 0, **When** the wrapped handler is called several times, **Then** the samples of each invocation have been sent before that invocation returns, and nothing is sent before its handler has finished.

---

### User Story 2 - The outcome of the handler is untouched (Priority: P1)

A developer adds metrics to a function in production and knows that callers see no difference, whatever happens to the metrics.

**Why this priority**: Metrics that can fail a request are not acceptable in production ([write.recorder]: a metrics failure never fails the application's request).

**Independent Test**: Call the same handler plain and wrapped, over a sink that works and one that fails, and compare result, error and panic.

**Acceptance Scenarios**:

1. **Given** a handler that returns a result, **When** it is called through the wrapper, with `W` above 0 and with `W` of 0, **Then** the caller receives the same result and no error.
2. **Given** a handler that returns an error, together with a result, **When** it is called through the wrapper, **Then** the caller receives that same error value and that result, and the flush has ended before.
3. **Given** a handler that panics, **When** it is called through the wrapper, **Then** the panic continues with the same value, after the flush has ended.
4. **Given** a sink that fails every delivery, **When** handlers that return a result, return an error and panic are called through the wrapper, **Then** each outcome is still the one of the handler, and the failure is not part of it.
5. **Given** a flush that failed, **When** the sink works again and the wrapped handler is called once more, **Then** the data that was kept arrives, unchanged and once.

---

### User Story 3 - A flush cannot use up the invocation (Priority: P1)

An operator sets a timeout for the function. A slow store must not turn a request that is already answered into a timeout.

**Why this priority**: A flush that runs into the deadline loses the response of the application and the samples together.

**Independent Test**: Call the wrapped handler with an invocation deadline and a sink that answers only when its context is done, and observe the deadline that the sink is given and when the wrapper returns.

**Acceptance Scenarios**:

1. **Given** an invocation with less time left than the flush timeout plus the reserve, **When** a flush runs, in parallel with the handler or after it, **Then** the flush has to end 100 ms before the deadline of the invocation.
2. **Given** an invocation with more time left than that, or without a deadline, **When** a flush runs, **Then** it has the whole flush timeout and no more.
3. **Given** an invocation with 100 ms or less left, **When** a flush would start, **Then** nothing is sent, the wrapped handler returns the outcome of the handler at once, and the samples are kept for the next invocation.
4. **Given** a sink that does not answer until its time is over, **When** the wrapped handler is called with a near deadline, **Then** it returns the outcome of the handler before that deadline, and the data is kept and arrives with the next invocation.
5. **Given** any invocation, **When** the handler looks at its own deadline, **Then** it sees the one of the invocation, not shortened.

---

### User Story 4 - The event names the databases (Priority: P2)

A developer of a function that serves many tenants gives one rule that names the databases of an event. The handler then records without naming a database.

**Why this priority**: A shared function is the common case, and the rule in one place prevents requests that are never bound. A handler can still bind the context itself, so the feature works without it.

**Independent Test**: Wrap a handler with a rule, call it with events of different tenants, and see in which databases the samples are.

**Acceptance Scenarios**:

1. **Given** a rule that names the tenant of the event and `fleet:all`, **When** requests of two tenants are served, **Then** each sample is recorded once in the database of its own tenant and once in `fleet:all`, and in no other.
2. **Given** a rule that names no database for an event and a recorder without a default, **When** the request is served, **Then** the outcome is the one of the handler, no database receives its samples, and they are counted as unbound.
3. **Given** a rule that names no database for an event and a recorder with a default, **When** the request is served, **Then** its samples are recorded in the default database.
4. **Given** a rule and a handler that binds the context itself, **When** the request is served, **Then** the binding of the handler replaces the one of the rule, as [write.binding] says of a nested binding.

---

### User Story 5 - The history of a function can be read back (Priority: P2)

A maintainer sees Phase 1 work as a whole: a function records in direct mode, and the series, percentiles included, are read back. This is the exit demo of Phase 1.

**Why this priority**: It proves that the parts built so far fit together. It depends on the stories above.

**Independent Test**: One automated test runs the path from the wrapped handler to the `Reader`, over the in-memory store.

**Acceptance Scenarios**:

1. **Given** one wrapped handler in direct mode with a rule that names the tenant and `fleet:all`, **When** in one minute it serves 60 requests of one tenant and 120 of another, with different known latencies, **Then** the series of each tenant and of `fleet:all` give a rate of 1, 2 and 3 requests per second for that minute, and a p99 within 5 % of the exact p99 of the latencies recorded in that database.
2. **Given** the same requests with `W` of 0 and with `W` above 0, **When** the last samples have been flushed, by the invocation itself or by the shutdown flush, **Then** both ways read back the same series.

---

### User Story 6 - One line in `main`, and a last flush at shutdown (Priority: P3)

A developer replaces the line that starts the function with one that also takes the recorder. When the environment is retired, what remains is flushed, best effort. A developer who combines other middleware uses the parts instead.

**Why this priority**: The shorthand and the shutdown flush are improvements. The design never relies on the shutdown flush ([write.recorder]).

**Independent Test**: Run a small program that has the one line against a local stand-in of the Lambda runtime, send it requests, then the shutdown signal, and observe responses and stored samples.

**Acceptance Scenarios**:

1. **Given** a program whose `main` starts the handler with the one line, **When** the environment serves requests and is then shut down with a signal, **Then** each response is the one of the handler, and the samples that no invocation has flushed are stored.
2. **Given** a recorder that holds samples younger than `W`, **When** the shutdown callback runs, **Then** all of them are sent before it returns.
3. **Given** a recorder that holds nothing, or a sink that fails, **When** the shutdown callback runs, **Then** it returns within the flush timeout, without a panic.

---

### Edge Cases

- The flush of an earlier invocation failed and no sample is older than `W`: the kept data makes a flush due, and it runs in parallel with the handler.
- The time of the invocation ends while the handler still runs: a parallel flush has ended by then. Lambda stops the function, and the samples since the last flush are lost, as [arch.failure] says.
- The rule of `WrapFor` panics: the panic continues as one of the handler does, and a flush that was started is waited for.
- The rule of `WrapFor` is nil: it names no database, so the request is unbound.
- The recorder is nil: the handler runs as if it were not wrapped.
- The handler is nil: each invocation returns an error and does not panic.
- The context is nil: it stands for the background context, as elsewhere in the library.
- The context is already canceled: the handler runs with it and its outcome is returned, no flush takes or sends anything, and the samples are kept for a later invocation.
- The handler returns a stream as its response: samples recorded while the stream is read belong to a later flush, or to the shutdown flush.
- The wrapped handler is called concurrently: each call waits for the flush it started, and the bindings of the calls do not mix.
- A sink that ignores the end of its time can hold the invocation. The sinks of the library do not.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The package `unwatch/lambda` MUST provide `Wrap`, which takes a recorder and a typed handler and returns a handler of the same type, as [write.middleware] fixes it.
- **FR-002**: With `W` above 0, the wrapped handler MUST start a due flush in parallel with the handler and MUST wait for it before it returns. When no flush is due it MUST send nothing.
- **FR-003**: With `W` of 0, the wrapped handler MUST flush everything after the handler has finished and before it returns, on every invocation.
- **FR-004**: The wrapped handler MUST wait for its flush also when the handler returns an error or panics.
- **FR-005**: The wrapped handler MUST return the result and the error of the handler unchanged, and MUST let a panic continue with its value. A failed flush MUST NOT appear in any of them.
- **FR-006**: Data of a flush that failed or ran out of time MUST be kept for a later flush, as [write.recorder] says.
- **FR-007**: A flush during an invocation MUST end at the flush timeout, or at the deadline of the invocation minus a reserve of 100 ms if that is earlier. If that moment has passed, the flush MUST NOT take or send anything.
- **FR-008**: The handler MUST receive the context of the invocation with its original deadline. Only the bindings of `WrapFor` are added to it.
- **FR-009**: The package MUST provide `WrapFor`, which behaves as `Wrap` and binds the databases that a rule of the application names for the context and the event, before the handler runs. A rule that names none MUST leave the request unbound, so that only the default of the recorder applies.
- **FR-010**: The package MUST provide `OnShutdown`, which returns a callback that flushes everything that the recorder holds, waits for it and reports no error, and that fits the shutdown option of the Lambda runtime library.
- **FR-011**: The package MUST provide `Start`, which starts the function with the handler wrapped by `Wrap` and with the callback of `OnShutdown` registered.
- **FR-012**: `Wrap`, `WrapFor` and the wrapped handler MUST NOT panic by themselves on a nil recorder, rule, handler or context. They MUST behave as listed under Edge Cases.
- **FR-013**: The wrapped handler MUST be safe for concurrent use and MUST leave no goroutine behind when it returns.
- **FR-014**: The middleware MUST only manage flushing and the binding of FR-009. It MUST NOT record samples of its own and MUST NOT write logs.
- **FR-015**: The repository MUST contain an example of a complete function in direct mode that `task check` compiles.
- **FR-016**: An automated end-to-end test MUST cover the path from a wrapped handler to the `Reader` over the in-memory store, for two tenants and `fleet:all` (User Story 5).
- **FR-017**: [write.middleware] MUST be amended with the reserve of FR-007: its length, what it is for, and what happens when less time than that is left.
- **FR-018**: The dependency on `github.com/aws/aws-lambda-go` MUST be recorded in an ADR, and only `unwatch/lambda` and the example may import it.

### Out of Scope

- `WrapCarrier` and the `Carrier` type.
- Flushing after the response through a Lambda extension.
- Deployment of the example with CDK.

### Key Entities

- **Wrapped handler**: the handler of the application with the flush around it. It has the same input, output and error.
- **Rule of databases**: a function of the application that names the databases of an event, none included.
- **Shutdown callback**: what the runtime calls when the environment is retired. It makes a last flush, best effort.
- **Reserve**: the 100 ms before the deadline of the invocation in which no flush runs.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: An existing function gets its flushes by changing one line of its `main`, plus the construction of the recorder. Its handler contains no flush call.
- **SC-002**: In every combination of handler outcome (result, error, panic), flush interval (0, above 0) and sink (working, failing), the caller observes exactly the outcome of the plain handler.
- **SC-003**: With a store that never answers, an invocation whose handler has finished in time returns before its deadline in 100 % of the runs.
- **SC-004**: After requests of two tenants through one function, the rate that is read back for each tenant and for the total is exact, and each p99 is within 5 % of the exact value.
- **SC-005**: No sample recorded by an invocation is lost by a flush that failed once, or that had no time left, while the environment lives and its memory and lateness limits are not reached.
- **SC-006**: `task check` passes.

## Assumptions

- **The reserve is 100 ms and is not configurable.** The issue asks for the amount and gives none. After its time is over a flush must still return, and the runtime must encode and send the response. 100 ms is ample for both and small beside the default function timeout of 3 s. A setting can be added later without breaking anyone.
- **The reserve applies to every flush of an invocation**, to the parallel one and to the one of `W` = 0. It does not apply to the shutdown flush, which has no invocation. That one has the flush timeout, and Lambda may kill the environment earlier.
- **"Never runs past the deadline" assumes a sink that returns when its context is done**, which the contract of the recorder already asks for. The middleware does not abandon a flush, because [write.middleware] requires every flush to be joined.
- **`W` = 0 is written as `EveryInvocation` in the configuration**, as earlier features settled, since a zero field stands for the default.
- **`Start` has no variant for `WrapFor`.** A shared function combines the parts, as the example of [write.binding] shows. The issue lists no other function.
- **A nil handler gives an error at each invocation**, because `Wrap` returns no error and the constitution forbids a panic across the public API.
- **The dependency on `github.com/aws/aws-lambda-go` is decided by the issue** and by [arch.packages], which places `unwatch/lambda` in the root module with it. Principle VII still asks for an ADR. It has to state how the exception of `adrs/006-store-port-and-dynamodb.md#decision`, which names the AWS SDK, extends to this library, and that `Start` hands the process, its signal handling included, to that library at the request of the application (Principle X).
- **The example function is compiled but not deployed.** It uses the DynamoDB store, while the end-to-end test uses the in-memory store.
- **The flush operations of the recorder, the binding, the direct sink, the in-memory store and the `Reader` exist** from earlier features and are used as they are. No change of the root package is expected.
- **What is "Not yet" is absent, not stubbed.** The request for tasks asks that each such item returns a typed "not implemented" error. No public function lets a caller ask for any of the three, and an exported `WrapCarrier` or `Carrier` that only refuses would widen the public API beyond the issue. They are named as not implemented in the documentation.
