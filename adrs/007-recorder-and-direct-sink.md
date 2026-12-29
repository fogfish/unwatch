# ADR 007 - Recorder and direct sink

**Status**: Accepted
**Date**: 2026-12-29

## Context

The Recorder folds the samples of one environment into rows in memory and sends them about once a minute ([ARCHITECTURE.md](../.tars/spec/ARCHITECTURE.md), sections 5.2, 5.4 and 5.7). A metrics failure must never fail a request, a failed update may still have been applied, and memory and time must be bounded in a process that the library does not own.

The blocks leave open how the Recorder hands segments to what sends them, what its constructor takes, how rows are held so that the oldest ones can be dropped, what the memory cap counts, how a segment id is calculated and when a writer leaves a chunk. The reasons and the rejected alternatives are in [research.md](../specs/006-recorder-and-direct-sink/research.md).

## Decision

### The interface of a sink

1. **A sink implements `Sender`**, which the root package declares with one method. It takes a batch and returns what did not arrive.

```go
type Sender interface {
	Send(ctx context.Context, deliveries []Delivery) (kept []Delivery, err error)
}
```

A `Delivery` holds the database, the slot of the page and the encoded segment, and a page key and segment id that are zero until the sink fixes them. The Recorder encodes, decides when to send and holds what comes back. The sink fixes key and id before the first attempt and never changes ones that are set.

2. **`NewRecorder(config, schema, sender)` returns an error.** Required dependencies are parameters. `Config` gains `MemoryCap`, 10,000 rows by default, `DefaultDatabase`, none by default, and `Clock`, where nil stands for `time.Now` and stays nil after `Resolve`.

### The Recorder

3. **Rows are held in layers**, one for each interval of the finest step that has samples. The oldest rows are those of the oldest layer. A flush merges the layers of a database and page with `Rows.Merge`.
4. **The memory cap counts the rows that wait**: those in layers and in kept deliveries. Rows in flight do not count until they come back. Beyond the cap the oldest go: a row of the oldest layer, or a whole kept delivery if it is older.
5. **One flush runs at a time.** It takes its data out of the Recorder under the mutex, encodes and sends without it, and puts back what was kept. `FlushTimeout` covers the wait for a running flush as well.

### The direct sink

6. **The segment id is calculated**: the first 8 bytes of the SHA-256 of the environment name, a zero byte and the flush counter as 8 bytes, modulo 36^8, as 8 characters of base 36. The counter starts at the clock's Unix nanoseconds when the sink is created and grows by one for each `Send`.
7. **A segment is counted towards its chunk when it is assigned**, and an update corrects the expected size by what it reports. A page moves to the next chunk when the next segment would bring the current one above 1,024 bytes. `ErrMalformedChunk` counts as delivered, because the segment was written, and the page moves on. The sink forgets all pages when it remembers more than `MemoryCap` of them.
8. **`Send` starts at most 16 goroutines and joins them all.** Once its context is done, the rest is returned without an attempt. The Recorder sets the time limit on that context, and the sink retries nothing itself.

### Tests

9. **The time of samples comes from `Config.Clock`**, and time limits, hanging stores, parallelism and leaks are tested in a `testing/synctest` bubble, where the clock of the context is virtual.
10. **No new dependency.**

## Consequences

- A queue sink can send a whole batch behind the same method. Consumers need not implement `Sender`, because the library has an implementation.
- A Recorder holds at most `MemoryCap` waiting rows and, during a flush, at most as many again.
- A `Sender` or a `Store` that ignores the end of its context holds up the flush.
- A segment id can repeat only by chance. With 60,000 segments in one page the chance is about 0.06 % (calculated), and it loses one segment. The way the id is calculated is not a stored format and may change.
- Two sinks that run at the same time must not share an environment name.
- A page that was forgotten starts at chunk 0 again and moves on one chunk at a time, so it can cost one dearer write for each chunk that is already full.
- **The graduation criteria of [ADR 001](001-system-architecture.md) are not newly met**, which [ADR 006](006-store-port-and-dynamodb.md) asks to check. The library has one independent process of its own, the write path. It has three public packages. `NewRecorder` takes the sink that it is given, which is an ordinary constructor argument and no composition step. Consumers implement neither `Sender` nor `Store`, because the module has an implementation of each. No SDK and no other dependency is added.
