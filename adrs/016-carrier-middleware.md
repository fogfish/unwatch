# ADR 016 - Carrier middleware

**Status**: Accepted
**Date**: 2026-12-30

## Context

A function that cannot reach the store returns its metrics inside its response ([ARCHITECTURE.md](../.tars/spec/ARCHITECTURE.md), section 5.5). [ADR 015](015-carrier-payload.md) decided on the bytes, on `Drain` and on `Absorb`, and left it to the handler to drain on every way out. [ARCHITECTURE.md](../.tars/spec/ARCHITECTURE.md), section 5.6, gives that to a type that the response embeds, `Carrier`, and to a middleware, `WrapCarrier`.

Two decisions of [ADR 009](009-lambda-middleware.md#decision) stand in the way. Decision 1 says that `unwatch/lambda` exports four functions and no type. Decision 5 allows `github.com/aws/aws-lambda-go` for `unwatch/lambda` and the program `lambda/example` only, and an example of carrier mode is two programs more.

The blocks also leave open what happens to a response that is too long with its metrics, to a response that is a stream and to invocations that overlap. The rejected alternatives are in [research.md](../specs/011-carrier-middleware-for-isolated-functions/research.md), and the order of the steps of one invocation is in [data-model.md](../specs/011-carrier-middleware-for-isolated-functions/data-model.md).

## Decision

1. **This supersedes decision 1 of ADR 009 in part.** `unwatch/lambda` also exports the type `Carrier` with the method `Attach`, and the function `WrapCarrier`. No option, setting, counter or exported error is added.
2. **This extends decision 5 of ADR 009.** The programs `lambda/example/isolated` and `lambda/example/caller` also use `github.com/aws/aws-lambda-go`. The root package never imports it.
3. **`Carrier` is a plain struct without a JSON method of its own.** Embedding would promote such a method to the whole response.
4. **The compiler checks the response type.** The constraint of `WrapCarrier` asks for a response that embeds `Carrier` and that the handler returns by value.
5. **The middleware owns the field.** It replaces what the handler left there, also when there is nothing to attach.
6. **The recorder is drained at the start of an invocation, on return and on panic.** No panic is recovered, as decision 3 of ADR 009 says for `Wrap`.
7. **The response limit is 6,291,456 bytes**, the longest response that Lambda returns to a synchronous caller. It is measured with the default encoding of the runtime, metrics included. A longer response goes out without them. All metrics of that invocation are discarded and not counted.
8. **A response that is an `io.Reader` gets no metrics**, because the added field would make the runtime encode the response instead of streaming it.
9. **One invocation at a time for each recorder.** Samples carry no invocation, so those of overlapping ones cannot be told apart. There is no lock and no check.
10. **The example is two programs with a shared package**, `lambda/example/isolated`, `lambda/example/caller` and `lambda/example/isolated/work`. The caller takes the invocation of the isolated function as a function value, so it runs without AWS.
11. **No new interface and no new module.** The middleware needs `*unwatch.Recorder` and a function, consumers implement nothing new, and `go.mod` does not change.
12. **What the issue leaves for later gets no stub**: the deployment of the example with CDK, metrics in a Go error and flushing through an extension. Nothing in the public API lets a caller ask for them.

## Consequences

- The response limit is one unexported constant. It was not compared with the AWS documentation.
- Each response with metrics is encoded once more, on the processor of the invocation, to measure it.
- `lambda.WithSetIndent` and `lambda.WithSetEscapeHTML` make a response longer than what is measured. A function that sets them and returns responses near the limit leaves the room itself.
- A response whose metrics were discarded looks like one of an invocation that recorded nothing. `Drops` does not tell them apart.
- A program that is started with `WrapCarrier` needs no flush, no SIGTERM and no AWS access.
- **No further graduation criterion of [ADR 001](001-system-architecture.md#graduation) is newly met.** The middleware is part of the write path and no further process. The library gets no further public package: `lambda/example/isolated/work` belongs to the example, as `lambda/example/telemetry` does. The technology SDK was met and decided in [ADR 006](006-store-port-and-dynamodb.md#decision). There is no second technology for a concern, no interface that consumers implement and no composition step.
