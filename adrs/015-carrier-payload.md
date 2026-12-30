# ADR 015 - Carrier payload

**Status**: Accepted
**Date**: 2026-12-30

## Context

A function that cannot reach the store, such as one in a VPC without endpoints, returns its metrics inside its response, and its caller records them ([ARCHITECTURE.md](../.tars/spec/ARCHITECTURE.md), section 5.5). The two are deployed separately, so the bytes between them are read by releases that are newer and older than the one that wrote them, and they reach the caller from outside its process.

The blocks leave open what those bytes are, how a Recorder knows that it sends nothing, what `Drain` and `Absorb` do at their limits, and how a refusal is told. A segment cannot serve as the payload: it holds neither its step nor the start of its page, and one that is cut between two rows is itself valid ([ADR 004](004-segment-format.md)). The rejected alternatives are in [research.md](../specs/010-carrier-payload-drain-and-absorb/research.md).

## Decision

### The bytes of a payload

1. **The payload is version 1 of this layout.** The block [example.payload] gives an example.

```text
payload = version  step  rows  row+  check
step    = length of the interval in whole seconds
rows    = number of intervals that follow, at least 1
row     = offset  cells  cell+        as in a segment (ADR 004)
check   = CRC-32 (IEEE) of all bytes before it, 4 bytes, big-endian
```

Every field but the check is a varint in its shortest form. The version counts apart from the version of a segment. The step is that of the finest archive of the writer. The first offset is the start of the row in steps from the Unix epoch, so the times are absolute, and every other one is relative to the previous row. The payload names no database and has no identity.

2. **A count of rows and a CRC-32 together detect damage.** The CRC detects every change of one byte. A decoder reads all announced rows before it reaches the check, so a payload that is cut anywhere runs out of bytes, while a CRC alone would accept a cut by a chance of 1 in 2^32. The version is judged first, so that a later version may change everything after it.

### The Recorder

3. **The sink selects carrier mode.** `carrier.Sink` embeds the marker of `internal/carry`, which has an unexported method, and `NewRecorder` asks for it once. The public API does not show the marker, and no type outside this module has it by accident.
4. **In carrier mode rows are held under the zero `Database`.** A sample is recorded once, whatever its context and `DefaultDatabase` name, and the flushes do nothing. Layers, memory cap and late limit do not change.
5. **`Drain` takes everything under the mutex and encodes outside it.** It returns nil when there is nothing to return, and on a Recorder with any other sink before it looks at the data, because a payload would mix the databases. Rows that do not fit into the payload limit are left out, the oldest first in the order of time, stream number and label. Their smallest number is found by binary search. They count as `Overflow` and are not kept.
6. **`Absorb` decodes outside the mutex and merges under it.** It judges the length first and then accepts a payload completely or not at all. The rows go into the database that the caller names, else into the default one, into the layers where late limit, memory cap and the next flush treat them as any other rows.
7. **A flush is due when the first sample of any layer is older than `W`**, not only that of the oldest one. A layer that `Absorb` makes takes the time of absorption as that of its first sample, and its older rows must not hide a sample that waits longer.

### Settings, counts and API

8. **`Config.PayloadLimit` bounds a payload on both sides.** It is 262,144 bytes by default, each side applies its own, and a negative value is refused with `ErrInvalidConfig`.
9. **`Drops.Refused` counts refused payloads**, once each, and no other count moves for one. The reason is not reported.
10. **A payload holds times up to the year 2262**, where the arithmetic of a segment ends. A later sample that is recorded in carrier mode counts as `Invalid`.
11. **The public API grows as follows.** No exported error is added.

```go
func (*Recorder) Drain() []byte
func (*Recorder) Absorb(db Database, payload []byte)

// fields
Config.PayloadLimit int
Drops.Refused       uint64

// package unwatch/sink/carrier
type Sink struct{ /* unexported */ }
func New() Sink
func (Sink) Send(ctx context.Context, deliveries []unwatch.Delivery) (kept []unwatch.Delivery, err error)
```

12. **No new interface and no new module.** `carrier.Sink` needs only the existing `Sender` of [ADR 007](007-recorder-and-direct-sink.md), in `sender.go`. Consumers implement nothing new, and `go.mod` does not change.

## Consequences

- The bytes of version 1 do not change. Another layout gets another version, and the callers that read it are deployed first.
- `Drain` and `Absorb` need the same stream numbers and types in both functions and the same `Step` of the finest archive. A new stream is deployed first to the caller, which refuses its payloads until then. A label index that the caller does not know is kept.
- A payload that is absorbed twice counts twice. The check detects damage and not intent.
- A crafted payload of 256 KiB can hold about 100,000 cells, some tens of MB in memory (estimated), until the memory cap is applied. The payload limit is the bound.
- A `Sender` of an application that wraps `carrier.Sink` in a field is another sink.
- **No further graduation criterion of [ADR 001](001-system-architecture.md#graduation) is met.** Carrier mode is part of the write path and no process of its own. The public packages become nine, and [ADR 013](013-cdk-construct-and-consolidator.md) already decided on a number above a handful: a function still imports three or four. No SDK and no module is added, `hash/crc32` is of the standard library, consumers implement no new interface, and `carrier.New()` is an ordinary argument of `NewRecorder`.
