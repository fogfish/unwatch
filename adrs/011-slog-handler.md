# ADR 011 - slog handler

**Status**: Accepted
**Date**: 2026-12-29

## Context

Section 10.1 of [ARCHITECTURE.md](../.tars/spec/ARCHITECTURE.md) recommends `log/slog` as the first way to record metrics, and the maintainer calls it the primary interface of the library. The section passes samples directly as arguments of a log call. `slog` accepts this at run time, but `go vet` reports it in the code of every user: "should be a string or a slog.Attr (possible missing key or value)". `Logger.LogAttrs` does not compile with such an argument.

## Decision

1. **The package `unwatch/slog` provides `Handler`, `NewHandler`, `Metrics` and `Database`**, and exports nothing else.
2. **`Metrics(samples...)` is the documented form.** It returns one `slog.Attr`. The handler still recognises a sample that is an argument or a value of its own.
3. **The handler is enabled for every level** and asks the next handler before it passes a record on, so samples of records that are not logged are recorded.
4. **Attributes of `With` belong to every record of that logger**, as `slog` defines them. A database given to `With` holds until a record names its own, and a sample given to `With` is recorded with each record.
5. **The handler never flushes.** Its owner does, or the middleware of `unwatch/lambda`.
6. **No part is required.** Without a next handler nothing is logged, without a Recorder nothing is recorded, and neither panics.

## Consequences

- Arguments of a debug record are now built also when debug is off, because the handler must see their samples. Expensive ones should implement `slog.LogValuer`.
- A handler that wraps this one and drops records by level or by sampling drops their samples too, so this handler belongs outermost.
- It is one more public package on the standard library, and it adds no dependency. The root package does not import `log/slog`.
