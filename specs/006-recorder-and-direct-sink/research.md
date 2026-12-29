# Research: Recorder and Direct Sink

No question of the technical context is open. Nothing here needs a new dependency. The figures marked "calculated" follow from the code and the blocks and were not measured.

## R1. The interface between the Recorder and a sink

- **Decision**: the root package declares `Sender`, with one method: `Send(ctx, deliveries []Delivery) (kept []Delivery, err error)`. A `Delivery` holds the database, the slot of the page and the encoded segment, and a page key and segment id that are zero until the sink fixes them. The Recorder encodes, decides when to send, and holds what comes back. The sink fixes key and id before the first attempt, sends, and returns what was not delivered.
- **Rationale**: [write.recorder] lets the Recorder keep the encoded segment with its id, and the issue lets the direct sink calculate that id. Returning the delivery satisfies both, and the memory cap covers kept segments without asking the sink. Queue mode can send one message for a whole batch behind the same method.
- **Alternatives**: a method for one segment would move the limit of 16 into the Recorder, where queue mode has no use for it. A sink that holds its own failures would need a second memory cap and a second rule for lateness. The name `Sink` is taken by the choice between direct and queue mode in `Config`.

## R2. The constructor and the settings

- **Decision**: `NewRecorder(config Config, schema Schema, sender Sender) (*Recorder, error)`. `Config` gains `MemoryCap int`, `DefaultDatabase Database` and `Clock func() time.Time`.
- **Rationale**: the amended [write.binding] fixes the signature. Principle IX asks for required dependencies as parameters and for optional settings as fields; the maintainer decided the same for the default database. ADR 001 names a clock field as the way to inject time. `Resolve` leaves a nil `Clock` nil, which stands for `time.Now`: functions cannot be compared, so filling it in would break the promise that resolving twice gives an equal result.
- **Alternatives**: a separate `RecorderConfig` would keep `Config` free of settings that belong to one function, but every constructor of the blocks takes `cfg` alone, and callers would fill in two structs.

## R3. Layers: how rows are held

- **Decision**: the Recorder holds *layers*, one for each interval of the finest step that has samples. A layer has its start, its slot, the time of its first sample, and `Rows` for each database. A flush merges the layers of a page with `Rows.Merge` and encodes the result.
- **Rationale**: the oldest rows are those of the oldest layer, so dropping them does not search all rows. There are few layers at a time, so finding the oldest one is cheap. The slot is calculated once per layer, and a time without a page is noticed while recording and not during a flush.
- **Alternatives**: one `Rows` for each database and page needs a scan of up to 10,000 cells for each row that is dropped, under the mutex. A heap of cells costs memory and code on the hot path.

## R4. Counting towards the memory cap

- **Decision**: the total is the waiting rows: those in layers and in kept deliveries. Rows in deliveries being sent are not counted and not touched; they count again when they come back as kept. When a new row or a returned delivery brings the total above the cap, the oldest goes: one row of the oldest layer, or a whole kept delivery if its oldest row is older. Rows of one layer are equally old and go in no particular order.
- **Rationale**: [write.recorder] drops the oldest rows beyond the cap. A running flush holds the oldest rows and cannot give them up, so counting them would drop the newest ones instead. Memory holds at most the cap of waiting rows and at most as many again during a flush. A cell has at most 504 buckets of 16 bytes, so a row is bounded at about 8 KB (calculated). Latencies of one operation in one minute usually fall into far fewer buckets.
- **Alternatives**: a cap in bytes needs the size of a cell after every sample, which `Rows` does not tell. A total that includes the rows in flight never exceeds the cap, but drops the newest rows while a flush sends a full buffer.

## R5. When a flush takes what

| Call | Interval above 0 | `EveryInvocation` |
| --- | --- | --- |
| `FlushIfDue` | kept deliveries, always; the layers only if the oldest sample is older than `W` | nothing |
| `FlushIfEveryCall` | nothing | everything |
| `Flush` | everything | everything |

- **Decision**: a flush takes its data out of the Recorder under the mutex, then encodes and sends without it, then puts back what was kept. One flush runs at a time, guarded by a channel of capacity 1, so that waiting for it can end with the context. `FlushTimeout` covers the waiting as well.
- **Rationale**: recording never waits for the store. Data that is taken belongs to one flush only, so no two flushes can send it under two ids. A second flush, such as the one at shutdown, waits for the first and then takes what it left behind.
- `Flush` returns an error, because the caller of a shutdown hook may log it. The other two return none ([write.middleware]).

## R6. The segment id

- **Decision**: the first 8 bytes of the SHA-256 of the environment name, a zero byte and the flush counter as 8 bytes, modulo 36^8, as 8 characters of base 36. The counter starts at the clock's Unix nanoseconds when the sink is created and grows by one for each `Send`.
- **Rationale**: [storage.page] asks for a hash of the environment and its flush counter. Starting from the clock keeps a restarted process from repeating the ids of the earlier one, whose log stream name it may share (FR-020). One id for all new segments of a flush is enough, because each goes to another database or page. With 60,000 segments in one page, which is 1,000 environments for one hour, the chance of any collision is about 0.06 % (calculated), and it would lose one segment.
- **Alternatives**: a counter from 0 overwrites segments after a restart. A random id is as good, but diverges from the block and needs injected randomness in tests. FNV is faster but mixes the last bytes poorly, and one hash per flush costs nothing that matters.

## R7. Choosing the chunk

- **Decision**: for each page the sink remembers its chunk number and an expected size. A new chunk starts at the size of an item without segments. Fixing a delivery adds the length of its id and segment at once; an update raises the expected size to the reported one, if that is larger and the chunk is still current. If the next segment would bring it above 1,024 bytes and the chunk already has one, the page moves to the next chunk. Chunk 1295 is never left.
- **Rationale**: counting a segment when it is assigned covers a failed update that was applied, and a kept segment sent together with a new one. A single writer therefore never fills a chunk beyond 1 KB. What other environments added shows in the reported size.
- `ErrMalformedChunk` means that the segment was written ([storage.port] and GoDoc of `Store.Append`). The delivery counts as done, and the page moves on.
- **Bound**: the sink forgets all pages when it remembers more than `MemoryCap` of them. A forgotten page starts at chunk 0 again and moves on one chunk at a time, so this can cost one dearer write for each chunk of an active page that is already full. A Recorder with the same configuration never sends more deliveries than that at once.

## R8. Parallel updates and time limits

- **Decision**: `Send` starts at most 16 goroutines, which take deliveries in order, and returns when all have ended. Kept deliveries come first. Once the context is done, the rest is returned without an attempt. The Recorder sets the time limit with `context.WithTimeout`, which also respects an earlier deadline of the caller.
- **Rationale**: goroutines have one owner, `Send`. A store that ignores its context would hold up the flush; the port requires it to return.
- **Alternatives**: returning while calls still run would leak goroutines, which Principle XI forbids. `errgroup` is a dependency for a few lines.

## R9. Tests with controlled time

- **Decision**: `Config.Clock` for everything that depends on the time of samples, and `testing/synctest` for time limits, hanging stores, parallelism and leaks. A store wrapper in `internal/storetest` records the updates and can fail before or after applying, or hang.
- **Rationale**: `context.WithTimeout` uses the real clock, which `Config.Clock` cannot move. Inside a `synctest` bubble that clock is virtual, so a hang of 1 s takes no time and the result does not depend on the load of the machine. The package is stable since Go 1.25, and the minimum here is 1.26. A bubble that ends while a goroutine is blocked fails the test.
- `t.Parallel` is called on the outer test only, because a bubble does not allow it.

## R10. Exports that were considered and left out

- The queue and carrier sinks, `Drain` and `Absorb`: "Not yet" in the issue.
- A parameter for an explicit database: a nested `WithDatabase` does the same (FR-006).
- A callback or log for failed flushes: `Flush` returns the cause, and `Drops` shows the loss. It can be added later without breaking anyone.
