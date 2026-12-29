# ADR 009 - Lambda middleware

**Status**: Accepted
**Date**: 2026-12-29

## Context

A Lambda function gets its flushes from the package `unwatch/lambda` of [ARCHITECTURE.md](../.tars/spec/ARCHITECTURE.md), sections 5.6 and 15. A function is started, and told that its environment is retired, only through the runtime library `github.com/aws/aws-lambda-go`. That library is a technology SDK, which Principle VII of the constitution forbids and which is a graduation criterion of [ADR 001](001-system-architecture.md#graduation). `Start` of section 5.6 blocks and takes no context, which Principle IX asks for, and it leads to signal handling in a process that the library does not own, which Principle X forbids. The example of a complete function also needs the AWS configuration, which `github.com/aws/aws-sdk-go-v2/config` loads.

## Decision

1. **The package `unwatch/lambda` provides `Wrap`, `WrapFor`, `OnShutdown` and `Start`** and exports nothing else: no configuration, option, type, constant or error.
2. **A flush during an invocation ends 100 ms before the invocation does.** This reserve is an unexported constant. The middleware applies it with a context derived from that of the invocation, so the `Recorder` does not change and the handler keeps the original deadline ([research](../specs/008-lambda-middleware/research.md), R1 and R2).
3. **The middleware does not recover a panic.** A deferred function waits for the flush and flushes, and the panic continues with its value and its stack (R3).
4. **No nil argument panics.** A nil recorder flushes nothing, a nil rule of `WrapFor` names no database, a nil context is the background, and a nil handler returns at each call an error that matches `unwatch.ErrInvalidConfig`, because `Wrap` has no error result (R4).
5. **The exception of [ADR 006](006-store-port-and-dynamodb.md#decision), which names the AWS SDK, extends to `github.com/aws/aws-lambda-go`**, for `unwatch/lambda` and the program `lambda/example` only. The root package never imports it.
6. **`Start` hands the process to `github.com/aws/aws-lambda-go`**, its environment and its signal handling included. The application asks for this by calling `Start`, which is the exception to Principle X. `Wrap`, `WrapFor` and `OnShutdown` have no such effect.
7. **`Start` blocks and takes no `context.Context`.** This is an exception to Principle IX, recorded here as that principle asks. [write.middleware] fixes the signature `Start(rec, handler)`, and the runtime library gives each invocation its own context.

8. **The package declares no interface for consumers.** What it needs exists: `FlushIfDue`, `FlushIfEveryCall` and `Flush` of `*unwatch.Recorder`, and `unwatch.WithDatabase`.

### The dependencies

| Concern | `github.com/aws/aws-lambda-go` | `github.com/aws/aws-sdk-go-v2/config` |
| --- | --- | --- |
| used by | `unwatch/lambda` and `lambda/example` | `lambda/example` only |
| why the standard library is insufficient | it has no client of the runtime and extension APIs of Lambda, and an own one copies what AWS maintains | it does not load the region and the credentials of a function as AWS defines them |
| version | v1.55.1 of 2026-09-18 | v1.28.5 of 2024-11-18, the version that `go.mod` already had |
| license | Apache-2.0; only the sample Lambda functions of its repository are MIT-0 | Apache-2.0 |
| maintenance | maintained by AWS | maintained by AWS |
| transitive footprint | none in `go.mod`: it requires `testify` and three further modules for its own tests only | none: it was an indirect requirement, and the modules of the AWS SDK that it requires are in `go.mod` already |

## Consequences

- `go.mod` gains one module, `github.com/aws/aws-lambda-go`, and `aws-sdk-go-v2/config` becomes a direct requirement. A program that does not import `unwatch/lambda` compiles none of the runtime library.
- A function that is started with `Start` behaves as that library does ([research](../specs/008-lambda-middleware/research.md), R6 and R7): it reads the environment of the function, handles SIGTERM, logs the error of each failed invocation with the standard logger, and ends the process after a panic of the handler. The flush of the invocation has ended by then. Samples that were not due are lost, as for a crash.
- An application that does not want this starts the function itself, with `Wrap` and `OnShutdown`.
- The reserve is an estimate and no setting. A setting can be added later without breaking anyone.
- **No further graduation criterion of [ADR 001](001-system-architecture.md#graduation) is newly met.** The technology SDK was met and decided in ADR 006. The middleware is part of the write path and no further process. It is the fourth public package. It brings no second technology for a concern and no interface that consumers implement, and `Wrap` takes the `Recorder` that it is given, which is an ordinary argument and no composition step.
