# Feature Specification: Carrier Middleware for Isolated Functions

**Feature Branch**: `011-carrier-middleware-for-isolated-functions`

**Created**: 2026-12-30

**Status**: Draft

**Input**: Issue F0011, "carrier-middleware-for-isolated-functions": an isolated Lambda function gets metrics by embedding one type in its response and wrapping its handler, and no return path can forget them or leak them into another invocation. The normative sources are [write.carrier], [write.middleware], [write.binding] and [arch.failure].

Terms used below:

- The **isolated function** has no route to a store. Its recorder is in **carrier mode**: it was made with the carrier sink of F0010.
- The **caller** invokes the isolated function and has a recorder of its own.
- The **payload** is the bytes that `Drain` returns and `Absorb` takes.
- The **carrier** is the type `Carrier`, which a response embeds. It adds the optional field `_metrics`, which holds the payload.
- The **middleware** is `WrapCarrier`, which surrounds the handler of the isolated function.
- The **response limit** is the greatest length of a response that Lambda returns to a synchronous caller: 6 MB, which is 6,291,456 bytes.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Metrics return with the response (Priority: P1)

A developer has a function without a route to AWS. They embed the carrier in its response, wrap its handler and record samples as in any other function. Every successful response then has the metrics of its invocation. The caller absorbs them into the database of the tenant it served, and its own flush writes them.

**Why this priority**: This is the value of the feature and the exit demo of Phase 2.

**Independent Test**: Run a wrapped isolated handler and a calling handler wrapped with `Wrap` in one test, pass the response between them as JSON, and read the history of each tenant back from the in-memory store.

**Acceptance Scenarios**:

1. **Given** a wrapped isolated handler that records requests and latencies, and a calling handler wrapped with `Wrap` that decodes its JSON response and absorbs the metrics into the database of the tenant, **When** the caller serves several requests for each of two tenants and its recorder flushes, **Then** the rate and the p99 read back for each tenant are those of its own requests only.
2. **Given** a wrapped handler that records samples and succeeds, **When** it is invoked, **Then** its response has the payload of exactly those samples, and every other field is as the handler returned it.
3. **Given** a response type that does not embed the carrier, **When** its handler is wrapped with the middleware, **Then** the program does not compile.

---

### User Story 2 - Metrics never outlive their invocation (Priority: P1)

An isolated function serves many tenants, one invocation after another. Whatever way an invocation ends, its metrics are returned with its own response or discarded.

**Why this priority**: A leak puts the numbers of one tenant into the database of another, which [write.carrier] forbids.

**Independent Test**: Invoke a wrapped handler that records and then fails or panics, invoke it again, and inspect the metrics of the second response.

**Acceptance Scenarios**:

1. **Given** an invocation that recorded samples and returned an error, **When** the next invocation succeeds, **Then** its response has its own samples only.
2. **Given** an invocation that recorded samples and panicked, **When** the next invocation succeeds, **Then** its response has its own samples only.
3. **Given** samples that were recorded outside any invocation, such as while the environment started, **When** an invocation succeeds, **Then** its response does not have them.
4. **Given** a handler that returns a response which already holds metrics, such as one it kept from an earlier invocation, **When** the invocation recorded nothing, **Then** the response has no metrics, and when it recorded samples, the response has those only.

---

### User Story 3 - The outcome of the handler is untouched (Priority: P1)

A developer adds the middleware to a function in production. Nothing that the function returned before changes, except for the added metrics.

**Why this priority**: A metrics failure never fails the application's request ([write.recorder]). A middleware that changes outcomes cannot be adopted.

**Independent Test**: Compare what a handler returns with and without the middleware for a success, an error and a panic.

**Acceptance Scenarios**:

1. **Given** a handler that returns a result and an error, **When** it is wrapped and invoked, **Then** the caller gets that same error value and that same result, without metrics of the invocation.
2. **Given** a handler that panics, **When** it is wrapped and invoked, **Then** the panic goes on with the same value.
3. **Given** a handler, **When** it is wrapped and invoked, **Then** it sees the event and the context that the middleware was given.

---

### User Story 4 - The two functions are deployed in any order (Priority: P1)

The isolated function and its caller are deployed separately. Neither has to know which version of the other is running.

**Why this priority**: Without this, adding metrics would be a coordinated deployment, and a mistake in it an outage.

**Independent Test**: Encode and decode responses with and without the field by types with and without the carrier.

**Acceptance Scenarios**:

1. **Given** a wrapped handler that recorded nothing, **When** its response is encoded, **Then** the JSON has no `_metrics` field.
2. **Given** a JSON response with metrics, **When** a caller whose response type does not have the field decodes it, **Then** decoding succeeds and all other fields have their values.
3. **Given** a JSON response without the `_metrics` field, **When** a caller that knows the field decodes it and absorbs the metrics, **Then** decoding succeeds, nothing is absorbed and no drop is counted.

---

### User Story 5 - Metrics never make a response too large (Priority: P2)

A function returns responses close to the response limit. A response that Lambda would accept without metrics is still returned.

**Why this priority**: Lambda fails an invocation whose response is too long, so metrics could fail a request. It is rare: the payload limit of F0010 keeps the field below about 350 KB by default.

**Independent Test**: Invoke a wrapped handler with a response just below the response limit that also records samples, and measure the encoded response.

**Acceptance Scenarios**:

1. **Given** a response that is within the response limit without metrics and above it with them, **When** the invocation succeeds, **Then** the response is returned without metrics and is otherwise unchanged, and the metrics are discarded.
2. **Given** a response that is exactly at the response limit with its metrics, **When** the invocation succeeds, **Then** it is returned with them.
3. **Given** an invocation whose metrics were discarded for the length of the response, **When** the next invocation returns a short response, **Then** that has its own samples only.

---

### User Story 6 - A developer learns when and how to use it (Priority: P2)

A developer with a function in a private network finds out from the README whether carrier mode suits them, and starts from a complete example of both functions.

**Why this priority**: The caller has to do its part. One that does not absorb loses the metrics silently.

**Independent Test**: Run the isolated side of the example, and the example of both sides, in a test without credentials and network, and check the documentation for the required statements.

**Acceptance Scenarios**:

1. **Given** no AWS credentials and no network, **When** the isolated side of the example is assembled and invoked, **Then** its response has metrics.
2. **Given** the example of the caller, **When** it serves a request through the isolated side, **Then** the metrics are in the database that the caller chose.

---

### Edge Cases

- The recorder is nil or is not in carrier mode: a drain returns nothing ([write.carrier]), so the response has no metrics, and data of another sink stays for its own flush. The handler runs as usual.
- The handler is nil: every invocation returns the error that `Wrap` returns for a nil handler, and nothing panics.
- The context is nil: the handler gets a background context, as with `Wrap`.
- The handler binds a database to its context: the binding is ignored ([write.binding]).
- The handler returns a pointer to its response: this does not compile, as [write.middleware] says.
- The response embeds a pointer to the carrier and leaves it nil: nothing panics, and the response has no metrics.
- The response cannot be encoded: the middleware does not report this. The runtime does, as it does without the middleware.
- The response is itself a stream of bytes (an `io.Reader`), which the runtime may send instead of encoding it: it is returned unchanged and has no metrics.
- The response is above the response limit even without metrics: it is returned without metrics, and Lambda refuses it, as it does without the middleware.
- The response type defines its own JSON encoding: that decides whether the field is written. The carrier itself does not change how the response around it is encoded.
- The metrics exceed the payload limit of the recorder: `Drain` leaves out the oldest rows and counts them, and the rest is attached ([write.carrier]).
- A goroutine that outlives its invocation records after the response: its samples are discarded at the start of the next invocation. If it records during the next invocation, they are returned with that one. A handler has to join what it starts.
- Several invocations run in one process at once: their samples cannot be told apart. This is safe for memory but not supported, and the documentation says so.
- The caller does not absorb, or the isolated function was invoked for asynchronous work and nobody reads its response: the metrics of that invocation are lost.
- The invocation times out or crashes: there is no response, and its metrics are lost ([arch.failure]). The next invocation in the same environment, if any, starts empty.

## Requirements *(mandatory)*

### Functional Requirements

**The carrier**

- **FR-001**: The package `unwatch/lambda` MUST provide the type `Carrier`. A response that embeds it MUST have one additional optional JSON field, `_metrics`, and no other change of its JSON.
- **FR-002**: A response without metrics MUST have no `_metrics` field in its JSON.
- **FR-003**: A response that is encoded as JSON and decoded into a type with the carrier MUST give the payload unchanged, in the form that `Absorb` takes.
- **FR-004**: Decoding a response without the field into a type with the carrier, and a response with the field into a type without it, MUST succeed.

**The middleware**

- **FR-005**: The package `unwatch/lambda` MUST provide the middleware `WrapCarrier`, which takes a recorder and a typed handler and returns a handler of the same type for the Lambda runtime.
- **FR-006**: A handler whose response type does not embed the carrier MUST be rejected by the compiler.
- **FR-007**: Each invocation MUST start with an empty recorder. What was recorded before it MUST be discarded.
- **FR-008**: When the handler returns no error, and FR-013 and FR-014 do not apply, the middleware MUST put the payload of this invocation into the response, and MUST replace whatever metrics the handler left there, also when there is no payload.
- **FR-009**: When the handler returns an error, the middleware MUST attach nothing and discard the metrics.
- **FR-010**: When an invocation ends, by success, error or panic, the recorder MUST be empty.
- **FR-011**: The result apart from the metrics, the error value and the panic value MUST be those of the handler. The middleware MUST NOT turn any failure of its own into an error or a panic.
- **FR-012**: The handler MUST get the event and the context that the middleware was given.
- **FR-013**: If the response is above the response limit with its metrics, the middleware MUST return it without them and discard them. The length is that of the JSON as the Lambda runtime encodes it by default, with the metrics in it.
- **FR-014**: The middleware MUST attach no metrics to a response that is itself a stream of bytes (an `io.Reader`), and discard them, because the added field would make the runtime encode the response instead of streaming it.
- **FR-015**: A nil recorder, a nil handler and a nil context MUST be handled as `Wrap` handles them.
- **FR-016**: The middleware MUST do no I/O, start no goroutine, read no environment and need no credentials.

**Specification, documentation, example and tests**

- **FR-017**: The specification MUST be amended with what the middleware does at the response limit, in [write.middleware] and [arch.failure]. [write.carrier] and [write.middleware] MUST no longer say that the middleware and the carrier are not implemented, and [write.carrier] MUST show them. The glossary and the non-functional requirements MUST follow.
- **FR-018**: An example MUST show an isolated function and its caller. The isolated side MUST need no AWS credentials and no network. The caller MUST choose the database of each request and absorb the metrics into it.
- **FR-019**: An automated end-to-end test MUST cover scenario 1 of user story 1. It is the exit demo of Phase 2.
- **FR-020**: A test MUST verify that a response type without the carrier is rejected by the compiler.
- **FR-021**: The README MUST say when to use carrier mode, show both sides with the carrier and the middleware, and say that every caller must absorb, that a response with an error carries no metrics, and what happens at the response limit.
- **FR-022**: `WrapCarrier` and the `Carrier` type MUST leave the lists "Not implemented yet" of the README, of `doc.go` and of `lambda/doc.go`. Flushing after the response through an extension MUST stay in them.
- **FR-023**: The documentation of the middleware MUST say that it serves one invocation at a time for each recorder, and that the handler has to join its goroutines.

### Out of Scope

- The deployment of the example in a private network with CDK.
- Metrics in a Go error.
- Flushing after the response through an extension.
- A middleware for the caller that absorbs by itself: only the application knows the database ([write.carrier]).
- Changes to the payload, to `Drain` and to `Absorb`.

### Key Entities

- **Carrier**: the part of a response that holds the payload of one invocation, or nothing. It names no database.
- **Middleware**: what surrounds the handler of the isolated function. It keeps nothing between invocations.
- **Response limit**: the length of a response that Lambda still returns. It is fixed by Lambda and not a setting.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: To return its metrics, an isolated function changes two places: its response type and the line that starts it. Its caller adds one line for each response.
- **SC-002**: For two tenants served through the same isolated function, the rate and the p99 read back for each are those of its own requests, with no sample of the other.
- **SC-003**: Over any sequence of invocations that succeed, fail or panic, 100 % of the samples that are returned are in the response of the invocation that recorded them.
- **SC-004**: No response that Lambda accepts without metrics is refused because of them.
- **SC-005**: Each of the four combinations of an isolated function and a caller, with and without the feature, works without an error.
- **SC-006**: The isolated side of the example runs with no credentials and no network access.
- **SC-007**: `task check` passes.

## Assumptions

- **The limit of F0010 does not settle the response limit.** It bounds the payload to 262,144 bytes, about 350 KB in JSON, and so leaves every response below about 5.9 MB unaffected. A longer one could still be refused because of its metrics, against [write.recorder]. The middleware therefore checks the length and leaves the metrics out. Its cost is one more encoding of each response that has metrics. The alternative, to only document the case, would let metrics fail a request.
- **All metrics are left out, not the oldest rows.** The case is rare, and a partial payload would need a second limit for `Drain`. The loss is one invocation, as after an error.
- **Metrics discarded by the middleware are not counted in `Drops`**, neither after an error nor at the response limit. [write.middleware] discards them through `Drain`, which counts nothing for them, and a counter would change the public API of the recorder beyond the issue. The missing field tells the caller.
- **The response limit is 6,291,456 bytes**, 6 MB as Lambda documents it for synchronous invocations. The number was not checked against the current AWS documentation in this session, because web access was denied; a reviewer should confirm it.
- **The length is measured with the default encoding of the runtime.** The runtime has options that make the JSON longer, by indentation or by escaping HTML. The middleware cannot see them. A function that sets them and returns responses near the limit has to leave the room itself, and the documentation says so.
- **The middleware owns the `_metrics` field.** A handler that sets it is overwritten, because a kept response would otherwise return metrics of an earlier invocation. An isolated function that calls another one absorbs its metrics into its own recorder ([write.carrier]).
- **A `_metrics` value that is not valid for the field makes the decoding of the response fail in the caller.** The middleware never writes one. A damaged payload in a valid field is refused by `Absorb` and does not fail the request.
- **The caller of the example gets the invocation of the isolated function as a function value.** The example then runs in one process and in a test, and no new dependency on the AWS client for Lambda is needed, which would require an ADR. The documentation names the place where a real caller invokes Lambda.
- **The end-to-end test uses the in-memory store** and passes JSON bytes between the two handlers. It needs no AWS, as Principle VIII of the constitution asks.
- **[write.recorder] is cited in addition to the list of the issue**, for its rule that a metrics failure never fails a request.
- **F0010 is done**: the carrier sink, `Drain`, `Absorb` and `Config.PayloadLimit` exist and do not change.
- **What is out of scope returns no "not implemented" error.** The request for tasks asks for one for each such item, but nothing in the public API lets a caller ask for the deployment, for metrics in an error or for flushing through an extension, and the error of the handler has to stay unchanged. The items are named in the documentation as not implemented.
