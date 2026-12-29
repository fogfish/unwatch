# ADR 012 - Typed labels and Domain

**Status**: Accepted
**Date**: 2026-12-29

## Context

Identity is built with `gold` so that a wrong name is a compile error ([ADR 002](002-stream-identity-and-declarations.md)). Labels did not keep that promise: `stock.With("shrit")` compiled and was recorded as `other`. A label type based on `string` does not help, because Go converts a string literal to it. Every declaration also repeated the namespace as a type parameter.

## Decision

1. **The labels of a stream are the fields of a struct.** `CounterBy`, `GaugeBy` and `HistogramBy` take the struct as a type parameter and fill it, so `stock.By.Shirt.Observe(250)` compiles only for a declared label. Each field has the type of the stream: `unwatch.Counter`, `unwatch.Gauge` or `unwatch.Histogram`.
2. **The name of a label is the name of its field in lower case**, or the tag `unwatch:"name"`. Its index is the position of the field, starting at 1. A field `_` keeps the index of a removed label.
3. **`Match(name)` selects a label by a name known only at run time**, and gives `other` for any other name. It is the only way to a label by text.
4. **`Domain[N]` is the namespace and declares the streams** with generic methods, such as `shop.Counter[Orders](numOrders)`. It is the only way to declare one.
5. **The minimum Go version is 1.27**, the first with generic methods. This deviates from Principle XIII of the constitution, which asks for the two most recent Go releases, until Go 1.28 is released. The maintainer accepted this on 2026-12-29.

This replaces the builder step `Labels` of decision 2 of ADR 002. `Unit` and `Heartbeat` stay builder steps.

6. **The change is released as a new minor version**, `v0.1.0`. Principle XIV allows a `v0` version to break the API between minor versions when the break is announced. The title of the pull request announces it with `[minor]`, which the release job reads from the merge commit. The `apidiff` step of `check-code` accepts a break of a `v0` release only with that marker.

## Alternatives

- **A typed label value**, `stock.With(Shirt)`: a label can exist without being declared on the stream, and it still falls into `other`.
- **A handle for each label with a number and a name**: the application maintains a second set of numbers.
- **Functions that take the domain as an argument**, `unwatch.Counter[Orders](shop, numOrders)`: works with Go 1.26, but reads worse.

## Consequences

- The functions `Counter`, `Gauge` and `Histogram`, the methods `Labels` and `With`, and the argument of `URN` are removed, which breaks the API. The three names now belong to the types of one label, which were `CounterSelection`, `GaugeSelection` and `HistogramSelection`. Users of `v0.0.8` and earlier must change their declarations.
- The segment format and the URNs do not change. The fields must have the order in which the labels were declared before.
- The struct is read by reflection once for each declaration step, and never when a sample is made. The compiler does not check the types of its fields, so `NewSchema` does.
- `By` is an exported field, so an application can assign to it. The documentation forbids it.
- One struct serves many streams of the same type, but not a counter and a histogram.
