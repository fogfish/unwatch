# ADR 002 - Stream identity and declarations

**Status**: Accepted
**Date**: 2026-12-28
**Amended by**: [ADR 012](012-typed-labels-and-domain.md), which replaces `Labels` and the functions that declare streams

## Context

Every stream and every label value needs one identity, `urn:{namespace}:{stream}:{label}`, where the namespace and the stream are Go types, so that a wrong name is a compile error. Decision 7 of [ARCHITECTURE.md](../.tars/spec/ARCHITECTURE.md), section 16, fixes `gold` URNs as that identity.

A declaration also has optional settings: labels, a heartbeat and a unit. Principle IX of the constitution forbids functional options and asks that optional settings are fields of a `Config` struct, with a builder allowed for complex domain values such as schemas.

The maintainer decided both on 2026-12-28 ([questions and answers](../specs/001-schema-and-stream-identity/questions.md), round 1): `gold` is a given dependency, the declarations take the builder shape, and the library itself is configured by a config struct.

## Decision

1. **Identity is built with `github.com/fogfish/gold`.** It is a direct runtime dependency of the root package, added to the mandated libraries that item 6 of [ADR 001](001-system-architecture.md) allows.
2. **Declarations are builder steps, not options.** `Counter`, `Gauge` and `Histogram` take the required values as positional parameters. `Labels`, `Heartbeat` and `Unit` are methods that each return a new declaration. `NewSchema` is the terminal step that checks the declarations and returns an error.
3. **A config struct stays the way to configure the library.** The builder shape applies to declarations of streams only.

### The dependency

| Concern | `github.com/fogfish/gold` |
| --- | --- |
| why the standard library is insufficient | it has no typed URN: no identifier that carries the Go type of what it names |
| license | MIT |
| version | v0.0.3 of 2026-11-19 |
| maintenance | maintained by the author of Unwatch |
| transitive modules | `github.com/fogfish/golem/optics` v0.14.0 and `github.com/fogfish/golem/hseq` v1.3.0 |

The `LICENSE` files of both transitive modules hold the text of the MIT license.

## Consequences

- A name is read by reflection, and `gold` panics on some types, such as `[]string` and generic types. Every call that reads a name is guarded, so no panic crosses the public API.
- `gold` stores a name at its first use, so a declaration does not read it. `gold.Register` in `init` is early enough to fix a published name.
- `gold` types are part of the exported API (`gold.URN`, `gold.IRI`), so a breaking change of `gold` is a breaking change of Unwatch.
- `gold` is at a `v0` version and may break between minor versions; an upgrade is reviewed as a change of the API.
- A stream has no identity without `gold`, so replacing it needs a new ADR.
