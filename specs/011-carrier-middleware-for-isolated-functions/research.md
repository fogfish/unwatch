# Research: Carrier Middleware for Isolated Functions

The runtime library is `github.com/aws/aws-lambda-go` v1.55.1; its file `lambda/handler.go` was read for R3 to R5.

## R1. Shape of the carrier

**Decision**: `type Carrier struct { Metrics []byte }` with the JSON name `_metrics` and `omitempty`, and the method `(*Carrier) Attach(metrics []byte)`. `Attach` replaces the metrics, and does nothing on a nil receiver.

**Rationale**: [write.middleware] fixes `Attach` in the constraint, and [write.carrier] reads `response.Metrics`. Embedding promotes the field to the top level of the JSON. `encoding/json` writes `[]byte` as base64 text and leaves an empty one out. The nil receiver covers a response that embeds `*Carrier` and leaves it nil, which the compiler accepts.

**Alternatives considered**:

- `MarshalJSON` on `Carrier`: embedding would promote it, and it would then replace the encoding of the whole response.
- An own type of bytes whose decoding ignores a bad `_metrics` value: one more export for a value that the middleware never writes.
- An unexported field: `encoding/json` would not write it, and the caller could not read it.

## R2. The compiler check

**Decision**: the constraint of [write.middleware], written in the signature: `P interface { *Out; Attach(metrics []byte) }`. Go infers `P` from `Out`, so the application writes `WrapCarrier(rec, handler)`. A test runs `go build` on small packages in `lambda/testdata`: one that embeds the carrier builds, and one without it and one with a pointer response do not.

**Rationale**: a test cannot contain code that does not compile. Running the `go` command in a test has a precedent in `iac/dependency_test.go`. The package that builds is the control: without it, any broken setup would look like a success. `./...` skips `testdata`, so `task build` and `task lint` do not see these packages.

**Alternatives considered**: `go/types` with an importer of sources needs more code and checks a model of the compiler instead of the compiler.

## R3. The response limit

**Decision**: after attaching metrics, the middleware encodes the response once into a writer that only counts. If the length is above 6,291,456 bytes, it attaches nil instead. Without metrics nothing is encoded. The encoder is that of `encoding/json` with HTML escaping off, as the runtime sets it by default, and the trailing newline does not count because the runtime removes it. The response is encoded by value, as the runtime does, because a `MarshalJSON` with a pointer receiver would otherwise apply here and not there.

**Rationale**: the payload limit of F0010 bounds the metrics and not the response. [write.recorder] says that a metrics failure never fails the request, and only the encoded length tells whether it would. A response that cannot be encoded has no length: the metrics stay, and the runtime reports the error as it does without the middleware.

**Cost**: one more encoding of each response with metrics, on the CPU of the invocation. It is proportional to the length of the response.

**Alternatives considered**:

- Documentation only: a request could fail because of its metrics.
- An estimate from the length of the metrics: it does not know the rest of the response.
- Returning the encoded bytes to avoid the second encoding: this changes the type of the handler, which [write.middleware] fixes, and hides the response from other middleware.
- A setting for the limit: Lambda fixes it.

**Open for the reviewer**: the number is from memory. This run had no web access to compare it with the AWS documentation.

## R4. Responses that are streams

**Decision**: a response whose value implements `io.Reader` gets no metrics.

**Rationale**: the runtime streams such a response only if its JSON starts with `{}`. An attached `_metrics` field would make it an ordinary JSON response and lose the content.

**Alternatives considered**: to attach metrics when the JSON of the reader is not `{}`. It copies a compatibility rule of the runtime for a response type that is hardly used. FR-014 of the specification states the simpler rule.

## R5. Tests through the real runtime

**Decision**: tests that need JSON call `lambda.NewHandler(wrapped).Invoke(ctx, event)` of the runtime library. It decodes the event and encodes the response as Lambda does, without a network.

**Rationale**: the claims about the length, the absent field and streams are claims about that encoding. The end-to-end test then passes the very bytes that a caller receives.

## R6. Emptying the recorder

**Decision**: the body of [write.middleware] as it stands: drain at the start, deferred drain, and drain into the response if the error is nil. The middleware does not recover a panic, as ADR 009 decided for `Wrap`.

**Rationale**: `Drain` is safe on a nil recorder and does nothing with another sink. The deferred drain also runs when the handler ends its goroutine.

**Consequence**: a discarded drain is encoded and thrown away. This happens only after a failure or for samples from outside an invocation. Rows beyond the limits still count in `Drops`, as in any drain.

## R7. Concurrent invocations

**Decision**: document that one recorder serves one invocation at a time. No lock and no check.

**Rationale**: samples have no invocation, so those of overlapping invocations cannot be separated. A lock would serialise the application. An environment of Lambda serves one invocation at a time by default.

## R8. The example

**Decision**: two programs and one shared package below `lambda/example`:

- `isolated/work`: the request, the response with the carrier, the recorder in carrier mode and the wrapped handler.
- `isolated`: the Lambda function, which only starts that handler.
- `caller`: a program that serves requests of two tenants with a handler wrapped with `Wrap`. It invokes the isolated function through a function value, absorbs, and prints the rate and the p99 of each tenant from the in-memory store.

The streams are those of the existing package `lambda/example/telemetry`.

**Rationale**: a program cannot import another program, so the handler is in a package of its own, as `telemetry` is. In `caller`, the function value runs the isolated handler in the same process through `lambda.NewHandler`. Its comment says that a deployed caller calls the Lambda API there. The program needs no AWS, prints the same text at each run and is its own test, as `example/slog` is.

**Alternatives considered**: the Lambda client of the AWS SDK in `caller`. It is a new direct dependency and needs an ADR of its own, and the example could not run without a deployment, which the issue excludes.

## R9. ADR

**Decision**: a new ADR 016, "Carrier middleware", which supersedes decision 1 of ADR 009 in part and extends its decision 5.

**Rationale**: decision 1 of ADR 009 says that the package exports four functions and no type. Decision 5 allows the runtime library for `unwatch/lambda` and the program `lambda/example` only. The issue and [write.middleware] ask for a type and a function more, and the example adds two programs. The constitution asks for a new ADR in such a case, not for an edit of the accepted one.
