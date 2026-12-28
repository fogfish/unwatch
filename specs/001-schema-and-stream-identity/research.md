# Research: Schema and Stream Identity

Facts about dependencies were read from the module sources at the versions given. Nothing has been compiled yet.

## R1. Versions

- **Decision**: `go 1.26` in `go.mod`; `gold` v0.0.3, `faults` v0.3.2, and `it/v2` v2.2.4 for tests.
- **Rationale**: Principle XIII asks for the two most recent Go releases. The installed toolchain is 1.27.5, so the minimum is 1.26. The module versions are the latest that the proxy lists. `gold` needs Go 1.24, the others 1.22.
- **Alternatives**: `go 1.24`, the lowest that `gold` allows, promises support for releases that Go no longer maintains.

## R2. The `gold` dependency

- **Decision**: use it, and record it in a new ADR 002 with status Accepted, before any code imports it.
- **Rationale**: The maintainer calls it given (questions.md, round 1), and Principle VII still requires the record. Facts for the ADR: MIT license; v0.0.3 published on 2026-11-19; by the author of Unwatch; it brings `golem/optics` v0.14.0 and `golem/hseq` v1.3.0 as transitive modules. The standard library has no typed URN. The licenses of the two transitive modules remain to be checked while the ADR is written.
- **Alternatives**: own URN types would contradict decision 7 of [arch.decisions].

## R3. How `gold` behaves

| Fact, from its source | Consequence |
| --- | --- |
| `ToURN[N, T]()` gives `urn:{n}:{t}`; with segments it joins them by `:` | FR-007 needs no formatting code |
| `ToURN` panics when the first segment starts with `urn:` | Only valid declared labels and `other` ever reach it |
| `Schema[T]` panics on unnamed slices, maps, functions and similar, and on generic types | One guarded function calls `gold`, see R4 |
| `Schema[T]` returns an empty name for an unnamed struct | An empty name is refused as well |
| The first use of a name stores it, and a later `Register` panics | Declarations must not read the name, see R4 |
| Two types of one name in different packages get the same name | Two streams can share a URN, so the schema must check it |
| `ToIRI("")` is empty; a cast such as `IRI[Tenant]("acme")` has no prefix | `DB` normalises the identity, so two kinds never collide |

## R4. When the name is read

- **Decision**: a declaration only stores data and never reads a type name. The constructors do not store the function that computes the URN, nor the stream type: the methods of each generic stream type supply them. `NewSchema`, `URN` and `Sample.URN` read the name. Every call to `gold` that reads a type name, for the URN of a stream or for the kind of a database, goes through an unexported generic function that turns a panic of `gold` into an error by `recover`.
- **Rationale**: A declaration is a package variable. If it read the name, a `gold.Register` in `init` would come too late and panic, and a bad type would crash the program before `main` (FR-006). Because the methods supply the function, the zero value of a declaration works like one with the number zero and never calls a nil function; `DB` is guarded like the rest (Principle IX).
- **Alternatives**: the constraint `~struct{}` would reject slices at compile time, but it also forbids using domain types with fields, and it does not stop generic types. Repeating `gold`'s checks by reflection would drift from it.

## R5. Shape of the declarations

- **Decision**: the functions `Counter`, `Gauge` and `Histogram` return the structs `CounterStream[N, S]`, `GaugeStream[N, S]` and `HistogramStream[N, S]`. Steps are methods with value receivers.
- **Rationale**: The issue fixes the function names, so the types need others. Three types make `Add` on a gauge, or `Heartbeat` on a counter, a compile error (FR-005).
- **Alternatives**: one type with a kind field moves those mistakes to run time.

## R6. How `NewSchema` accepts different types

- **Decision**: a variadic parameter of an unexported interface, `declaration`, with one unexported method that returns a `Stream`. The three stream types implement it.
- **Rationale**: Each stream has its own type parameters, so an interface is unavoidable. Principle IX exports an interface only when consumers implement it, and they do not implement this one. Principle IV asks to accept interfaces.
- **Trade-off**: an application cannot name the type, so it cannot keep streams in a slice of its own before calling `NewSchema`. No scenario needs that.
- **Alternatives**: an exported sealed interface needs an exception from Principle IX. A `.Stream()` call on every argument is noise and changes [schema.streams].

## R7. The selector `With`

- **Decision**: it returns `CounterSelection`, `GaugeSelection` or `HistogramSelection`, each with one method, `Add` or `Observe`.
- **Rationale**: Returning the declaration itself would permit `With` twice, or a selection inside a schema. Separate types make both compile errors. A later read API can accept a selection too, as [read.path] shows.
- **Alternatives**: one shared type for gauge and histogram would lose the type for functions such as percentiles.

## R8. Reading labels and indexes

- **Decision**: `Stream.Labels()` returns a slice whose position is the index: `other`, `query`, `mutate`.
- **Rationale**: One method covers FR-009 and FR-013, and `other` at 0 is visible.
- **Alternatives**: a `Label` struct with an index, or a lookup method. Both export more for the same scenarios.

## R9. Errors

- **Decision**: one exported constant, `ErrInvalidSchema`. Each reason is an unexported `faults.SafeN` that wraps it and names the stream.
- **Rationale**: A program may branch on "the schema is wrong" but not on which way it is wrong; a developer reads that. Principle XII keeps all other errors unexported. `faults` unwraps to both parts, so `errors.Is` works.
- **Alternatives**: one exported error for each reason makes seven permanent promises without a user.

## R10. Units

- **Decision**: `type Unit string` with the constants `Item`, `Byte`, `Millisecond`, `Microsecond` and `PerMille`. The zero value means `Item`.
- **Rationale**: A unit is descriptive; Unwatch converts nothing. The zero value then has its documented meaning, as Principle IX asks.

## R11. Not needed now

- **Fuzzing**: nothing here decodes bytes. A table test covers odd labels.
- **Benchmarks**: ARCHITECTURE.md names no hot path yet. The Recorder issue should name `Add` and `Observe` if they turn out to be one.
- **Graduation** (ADR 001): one package, no SDK, no nested module, so no criterion is met by this feature. Later issues will need that ADR.
