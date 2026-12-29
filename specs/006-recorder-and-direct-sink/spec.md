# Feature Specification: Recorder and Direct Sink

**Feature Branch**: `006-recorder-and-direct-sink`

**Created**: 2026-12-29

**Status**: Draft

**Input**: Issue F0006, "Recorder and direct sink": a function records metrics in memory and writes them about once a minute, without a metrics failure ever failing a request.

**Normative source**: [write.recorder] and [write.binding], both amended by this feature; [write.direct], [storage.chunk], [storage.page], [arch.failure] and [config.freshness]. Where this document and a block differ, the block wins.

The users of this feature are the Go developers who record metrics in a function, and the later parts of Unwatch that build on the Recorder, first the Lambda middleware.

## User Scenarios & Testing *(mandatory)*

"The default configuration" has a `W` of 60 s, a `FlushTimeout` of 1 s, a `LateLimit` of 24 h, a memory cap of 10,000 rows, and pages of 1 hour with rows of 1 minute. "The clock" is one that the test controls. "Update" means one write of one segment to the store. A "row" is one stream or label value of one database in one minute, as in [write.recorder].

### User Story 1 - Record in memory, write about once a minute (Priority: P1)

A developer records samples while handling requests. Recording only touches memory. At the start of a later request, once the oldest sample is older than `W`, everything recorded so far is written, with one update for each database and page.

**Why this priority**: This is the value of the feature. Without it nothing reaches the store, and without the buffering every sample would cost a write.

**Independent Test**: Record samples against an in-memory store, move the clock, and compare the updates that the store received with the samples.

**Acceptance Scenarios**:

1. **Given** samples recorded at one time, **When** a due flush is requested before the oldest is older than `W`, **Then** the store receives nothing.
2. **Given** samples of two databases, one of them with samples in two pages, **When** a due flush is requested after the oldest sample has become older than `W`, **Then** the store receives exactly three updates, one for each database and page, and the segments decode to the recorded values.
3. **Given** a flush that has written everything, **When** another due flush is requested and nothing was recorded since, **Then** the store receives nothing.
4. **Given** a flush interval of every invocation, **When** samples are recorded, **Then** a due flush writes nothing, and the flush at the end of the invocation writes them all before it returns.
5. **Given** a flush interval above 0, **When** the flush at the end of the invocation is requested, **Then** the store receives nothing.
6. **Given** samples younger than `W`, **When** the full flush for shutdown is requested, **Then** all of them are written before it returns.
7. **Given** a due flush that is running, **When** the caller records more samples, **Then** recording does not wait for the store, and the new samples are written by a later flush, each exactly once.
8. **Given** a flush of 40 databases, **When** the store is observed, **Then** at most 16 updates run at the same time, and all 40 are written.

---

### User Story 2 - Bind samples to a database (Priority: P1)

A developer of a shared function binds the database once per request, and everything below records without naming it. A developer of a dedicated function sets one default instead.

**Why this priority**: A sample in the wrong database is worse than a lost one, because it shows the data of one tenant to another.

**Independent Test**: Record under different bindings, flush, and check which database holds which samples, and what the self-metrics say.

**Acceptance Scenarios**:

1. **Given** a request bound to two databases, **When** a sample is recorded and flushed, **Then** each of the two holds it once.
2. **Given** a binding nested in another, **When** a sample is recorded under the inner one, **Then** only the databases of the inner one hold it, and samples recorded under the outer one still go to the outer databases.
3. **Given** a Recorder with a default database, **When** one sample is recorded without a binding and one with, **Then** the first goes to the default and the second only to the bound database.
4. **Given** a Recorder without a default, **When** a sample is recorded without a binding, **Then** it is dropped, `Unbound` grows by one, and the caller sees no failure.
5. **Given** requests of different databases that record at the same time, **When** all are flushed, **Then** each database holds exactly its own samples.

---

### User Story 3 - Survive a failing store without double counts (Priority: P1)

The store is throttled, slow or unreachable. The request is not affected, the data is kept, and it is sent again later in a way that cannot count it twice.

**Why this priority**: The metrics must never harm the application, and a failed call may still have been applied.

**Independent Test**: Use a store that fails, applies and then fails, or hangs, and compare what it holds in the end with the recorded samples.

**Acceptance Scenarios**:

1. **Given** a store that applies one update of a flush of three and then reports a failure for it, **When** the next flush runs, **Then** only that update is sent again, with the same page key, id and bytes, and the store counts its samples once.
2. **Given** a kept segment and newer samples of the same page that are due, **When** a flush runs, **Then** the kept segment is sent unchanged, and the newer samples are sent as a segment of their own with another id.
3. **Given** a kept segment and newer samples that are not older than `W`, **When** a due flush is requested, **Then** only the kept segment is sent.
4. **Given** a store that hangs until its context ends, and more updates than run in parallel, **When** a flush runs, **Then** it ends within `FlushTimeout`, and a later flush to a working store writes all its data.
5. **Given** a store that always fails, **When** samples are recorded and every kind of flush is requested, **Then** no recording or due flush reports a failure to the caller or panics.
6. **Given** a caller whose own deadline is earlier than `FlushTimeout`, **When** a flush runs against a store that hangs, **Then** it ends at that deadline and keeps its data.

---

### User Story 4 - Bounded memory and visible loss (Priority: P2)

When data cannot be delivered for long, memory stays bounded. The developer can read from the Recorder how much was dropped, and why.

**Why this priority**: It matters only while something is wrong, but then an unbounded buffer would end the function, and a silent loss would mislead the reader of a chart.

**Independent Test**: Record beyond a small memory cap, or let the clock jump, then flush and compare the self-metrics and the stored data.

**Acceptance Scenarios**:

1. **Given** a memory cap of 3 rows, **When** rows of 5 successive minutes are recorded and flushed, **Then** the store holds the 3 newest, and `Overflow` is 2.
2. **Given** a kept segment that holds the oldest rows, **When** newer rows exceed the memory cap, **Then** the segment is dropped as a whole, and `Overflow` grows by the number of its rows.
3. **Given** rows and a kept segment in an environment that was frozen, **When** a flush runs after they have become older than `LateLimit`, **Then** none of them is sent, `Late` grows by the number of their rows, and younger rows are sent.
4. **Given** a negative value for a counter, and a stream that the schema does not have, **When** both are recorded beside valid samples, **Then** `Invalid` and `Undeclared` grow by one each, and the valid samples are written.
5. **Given** a configuration that is not valid, **When** a Recorder is created, **Then** the caller receives a typed error that names the field, and no Recorder.

---

### User Story 5 - Keep each write at about one unit (Priority: P2)

The price of an update depends on the size of the whole chunk. The direct sink watches the size that each update returns and moves on before the chunk exceeds 1 KB.

**Why this priority**: It decides the running cost, but data is correct without it.

**Independent Test**: Flush the same page repeatedly into an in-memory store, and check the chunk number and the size of each update.

**Acceptance Scenarios**:

1. **Given** a chunk whose reported size leaves no room for the next segment within 1 KB, **When** the next segment of that page is written, **Then** it goes to the next chunk, and so do the later ones of that page.
2. **Given** a page that has moved to a later chunk, **When** another page or another database is written for the first time, **Then** it starts at chunk 0.
3. **Given** a failed update to a chunk, **When** the page has moved on before it is resent, **Then** the resent segment still goes to its original chunk.
4. **Given** two environments that write the same database and page with the same number of flushes, **When** the page is read, **Then** the segments of both are there under different ids.
5. **Given** an environment whose process restarted under the same name, **When** it writes to a page it wrote to before, **Then** no earlier segment is overwritten.

### Edge Cases

- **The oldest sample is exactly `W` old**: it is not yet due, because the block says "older than `W`".
- **A database named twice in one binding** receives the sample once. A zero database is ignored.
- **A binding that names no usable database** replaces the outer one and leaves the request unbound, so only the default can still apply.
- **A sample with several faults**, such as an invalid one without a database, counts once, under the first reason of the table in [write.recorder].
- **A cancelled context** does not keep a sample from being recorded. A flush with it writes nothing and keeps its data.
- **Two flushes at the same time**, such as overlapping requests or a shutdown during a due flush, never send the same data under two ids. The flush for shutdown also covers what the running one leaves behind.
- **A store that applies the update but reports a malformed chunk** ([storage.port]) counts as a successful update. The segment is not sent again, and the page moves to the next chunk.
- **A segment that is larger than 1 KB by itself** is written to an empty chunk, and the next one goes to the chunk after it.
- **The last chunk of a page** is used for all further segments of that page.
- **Newer rows fill the memory cap while older ones are being sent**: the data in flight does not count against the cap and is not touched, and the newer rows stay. The cap applies to the older ones again when they are kept, and as the oldest they are dropped first.
- **The clock goes backwards**: nothing fails, and a sample belongs to the minute that the clock showed.

## Requirements *(mandatory)*

### Functional Requirements

**Recording**

- **FR-001**: The root package MUST provide `Recorder` with `Record`, `FlushIfDue`, `FlushIfEveryCall` and a full flush for shutdown. `Record` takes the context of the request and any number of samples; the time of a sample is that of the clock when it is recorded.
- **FR-002**: The Recorder MUST fold samples into rows of the step of the finest archive, separately for each database, and MUST NOT access the store while recording.
- **FR-003**: `Record` MUST NOT return an error or panic, and a failed flush MUST NOT become an error of the request.
- **FR-004**: The Recorder MUST be safe for concurrent use. Recording MUST NOT wait for a running flush.

**Binding**

- **FR-005**: `WithDatabase` MUST bind a context to one or more databases. A nested binding MUST replace the outer one.
- **FR-006**: The database of a sample MUST be resolved in the order of [write.binding]: named explicitly, bound to the context, default of the Recorder. This feature provides the last two, and a nested binding serves a caller that names a database explicitly.
- **FR-007**: The default database MUST be an optional field of the configuration, `DefaultDatabase`. Without it there is no default.

**Flushing**

- **FR-008**: `FlushIfDue` MUST start a flush when the oldest sample is older than `W`, run it in parallel with the caller, and return a function that waits for it. It MUST do nothing when the interval is every invocation.
- **FR-009**: `FlushIfEveryCall` MUST flush everything and wait when the interval is every invocation, and otherwise do nothing.
- **FR-010**: The full flush MUST send everything that is held, whatever its age, and wait.
- **FR-011**: Every flush MUST end within `FlushTimeout`, or at the deadline of the caller if that is earlier. No goroutine may outlive the flush that started it.
- **FR-012**: A flush MUST send one segment for each database and page, at most 16 updates at the same time.

**Failure**

- **FR-013**: An update that failed or was not sent in time MUST be kept as encoded, with its page key and id, and resent unchanged by the next flush. Updates that succeeded MUST NOT be resent.
- **FR-014**: `FlushIfDue` MUST resend kept segments even if no sample is due yet, and MUST then leave the newer samples until they are due.
- **FR-015**: Rows and kept segments older than `LateLimit` MUST be dropped and counted, not sent. Age is measured from the start of a row, and for a kept segment from its oldest row.
- **FR-016**: The Recorder MUST hold at most as many rows waiting to be sent as the memory cap says, those of kept segments included. The rows that a running flush is sending do not count until they come back as kept segments. Beyond the cap the oldest MUST be dropped and counted. The cap MUST be a field of the configuration, `MemoryCap`, with a default of 10,000; a negative one is refused.

**Self-metrics**

- **FR-017**: `Recorder.Drops` MUST return the counts `Invalid`, `Undeclared`, `Unbound`, `Late` and `Overflow` with the meaning of [write.recorder]. Reading them MUST be possible at any time and MUST NOT reset them.
- **FR-018**: The Recorder MUST NOT write its self-metrics to a database or any other output.

**Direct sink**

- **FR-019**: The package `unwatch/sink/direct` MUST write segments to any `Store`. The store and the name of the environment MUST be supplied by the caller; the sink MUST NOT read the environment variables of the process.
- **FR-020**: The segment id MUST have 8 characters of `0-9a-z`, calculated from the name of the environment and a flush counter ([storage.page]) before the first attempt to write. A process that restarts under the same name MUST NOT repeat an earlier id.
- **FR-021**: The sink MUST start at chunk 0 of a page and use the next chunk from then on when the size reported by the last update, plus the next segment and its id, exceeds 1,024 bytes.
- **FR-022**: What the sink remembers about the chunks of pages MUST be bounded. Forgetting a page is harmless: it starts at chunk 0 again.

**Contract and evidence**

- **FR-023**: Creating a Recorder or a direct sink MUST validate its arguments and return a typed error that names the wrong one.
- **FR-024**: Error texts MUST NOT contain the bytes of a segment or the name of a database.
- **FR-025**: The clock MUST be replaceable by the caller. Tests MUST use a controlled clock, and the whole suite MUST pass under the race detector, without network access or credentials.

**Out of scope**: the queue and carrier sinks; `Drain` and `Absorb`; the explicit database of the slog handler; the Lambda middleware; reading data back through a Reader; retries within one flush, beyond those of the store's own client.

### Key Entities

- **Recorder**: holds the rows of one environment and the segments that are still to be delivered, and decides when to flush.
- **Binding**: the databases that a request records into, carried by its context.
- **Kept segment**: an encoded segment with its page key and id whose update failed or was not sent in time.
- **Self-metrics (drops)**: the counts of what the Recorder dropped, by reason.
- **Memory cap**: the number of rows that the Recorder holds at most while they wait to be sent.
- **Direct sink**: writes segments to the store, and chooses their ids and chunks.
- **Environment name**: the text that tells the writers of one page apart, such as the log stream name.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: With steady traffic, an environment sends one update per database and minute, however many samples it records. Only a minute that crosses the start of a page needs two.
- **SC-002**: In all tests with failing, slow or hanging stores, no request fails, and none waits for metrics longer than the flush timeout.
- **SC-003**: For any sequence of failed updates, applied or not, the stored data counts every sample at most once, and exactly once after the store has recovered, as long as nothing was dropped.
- **SC-004**: Every sample that is not stored after a successful full flush is accounted for in the self-metrics.
- **SC-005**: The number of rows in memory never exceeds the cap while no flush is running.
- **SC-006**: When one environment writes a page, no chunk exceeds 1 KB, except one that holds a single larger segment.
- **SC-007**: Every acceptance scenario above has a passing test, the suite passes under the race detector, and `task check` passes.

## Assumptions

**Decided by the maintainer** (round 1 in the [questions of F0001](../001-schema-and-stream-identity/questions.md))

- **The default database is a field of the configuration, not an option.** The issue and the original [write.binding] name `unwatch.DefaultDatabase(db)`, an option that Principle IX of the constitution forbids. The maintainer answered that Unwatch is configured by a config struct, and the specification of F0001 left the amendment of [write.binding] to this feature.

**Decided by the amendments of this feature**

- **The memory cap counts rows, and is 10,000 by default.** Rows can be counted exactly and explained easily; bytes would have to be estimated on every sample. A database with 10 active streams adds 10 rows a minute, so the default holds 100 databases for 10 minutes without a working store. It is configurable, because Principle XI asks that for every resource bound.
- **There are five self-metrics**, read with `Recorder.Drops`. The issue asks for the unbound samples and the dropped rows. Invalid samples are counted because [model.stream-types] says so, and late rows because the issue refuses them. Undeclared streams are refused when they are recorded, because one of them would make the encoding of its whole page fail.
- **They are not written to a database.** An unbound sample has none, and the library may not send telemetry by itself (Principle X).
- **The constructor receives the schema and returns an error.** The blocks write `NewRecorder(cfg, sink)`, which has no source for the schema that encoding needs, and Principle IX requires a constructor to validate and to take required dependencies as parameters. Issue F0008 builds on this signature. Its block [write.middleware] is not amended here; the amended [write.binding] says that its examples are shortened.

**Chosen as conservative defaults**

- **Lateness is judged when data is sent.** `Record` takes no time, so a sample is never late when it is recorded. It becomes late when an environment is frozen for long, and only the write is dangerous.
- **An environment name may survive a restart of the process**, for example after a timeout. A flush counter that starts again at the same number would then overwrite earlier segments of the page. FR-020 excludes that. The plan chooses the means, for example a counter that starts from the clock; [storage.page] does not fix its first value.
- **"Approaches 1 KB"** is read as: the next segment would not fit. This uses each chunk well and never exceeds 1 KB by the writer's own doing. Other environments may have added to the chunk in the meantime, which the writer learns from its next update.
- **Rows in flight do not count against the memory cap.** [write.recorder] asks that the oldest rows are dropped beyond the cap. A running flush holds the oldest rows and cannot give them up, so counting them would drop the newest ones instead. A Recorder therefore holds at most the cap of waiting rows, and at most as many again while a flush sends.
- **A store respects its context.** A store that ignores the end of its context cannot be interrupted, and the port requires an error in that case ([storage.port]).
- **`WithDatabase` of a nil context binds `context.Background`.** Principle IX forbids a panic on an input that a consumer can construct, and `context.WithValue` panics on a nil parent.
- **`Send` of the direct sink takes a nil context as `context.Background`** for the same reason, as the Recorder does.
- The existing type `Sink` names the choice between direct and queue mode. The plan chooses another name for the interface between the Recorder and a sink, and exports only what a scenario needs.
- The plan chooses the names of the full flush, the clock and the constructors, records the decisions in an ADR, and adds the new terms to [arch.glossary] and the new guarantees to [arch.nfr].
- The "Not yet" items stay absent and are named as not implemented in GoDoc and README, as earlier features did. Queue mode keeps its present `not implemented` error.
- `CLAUDE.md` is not among the tracked files of this repository, so only the constitution was applied.
