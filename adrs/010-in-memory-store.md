# ADR 010 - Public in-memory store

**Status**: Accepted
**Date**: 2026-12-29

## Context

The store in memory was internal, in `internal/storetest`, because no scenario had a user outside the module ([research of F0005](../specs/005-dynamodb-store/research.md), R8). The maintainer has now asked for a store that users of the direct sink can run without DynamoDB, and for a comprehensive example to study the library with. A consumer cannot import an internal package, so without this an application needs DynamoDB, or a store of its own, to test its metrics.

Two interchangeable technologies for one concern are a graduation criterion of [ADR 001](001-system-architecture.md#graduation).

## Decision

1. **The package `unwatch/store/mem` provides the in-memory store**: `mem.Store`, made by `mem.New(config)`. It exports nothing else. It is the store that was internal, moved and not copied.
2. **It keeps the promises of the port `unwatch.Store` and does not emulate DynamoDB.** It passes the conformance suite and reports the sizes that `store/ddb` reports. It has no throttling, no eventually consistent reads, no limit of the item size and no TTL events.
3. **It never deletes a chunk.** Nothing consolidates expired pages yet, so deleting them would only lose data.
4. **It is not for production**, and its GoDoc says so.
5. **The conformance suite and the `Observer` stay in `internal/storetest`.** They import `testing`, and no consumer has asked for them.
6. **The program `example/tour` shows the library on this store.** It uses a simulated clock, and a test compares its whole output, so it cannot become outdated unnoticed.
7. **The library does not graduate.** [ADR 006](006-store-port-and-dynamodb.md) decided this for the same two stores. The package adds no dependency, no layer and no composition step.

This replaces R8 of the research of F0005 as far as it places the in-memory store.

## Consequences

- An application tests its recording and reading with `mem.New` in place of `ddb.New`, without a network.
- `mem.Store` and `mem.New` are public API, and a breaking change of them is one of Unwatch.
- The zero `mem.Store` is reachable by consumers, so `Append` refuses it with `unwatch.ErrInvalidConfig`, as `ddb.Store` does.
- The memory of a long-running process grows with what is written.
- A simulation of TTL events can be added when a Consolidator exists to receive them.
