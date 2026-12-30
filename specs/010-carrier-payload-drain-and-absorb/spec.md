# Feature Specification: Carrier Payload, Drain and Absorb

**Feature Branch**: `010-carrier-payload-drain-and-absorb`

**Created**: 2026-12-30

**Status**: Draft

**Input**: Issue F0010, "carrier-payload-drain-and-absorb": a function that cannot reach DynamoDB, for example one in a VPC without endpoints, returns its metrics inside its response, and its caller records them. The normative sources are [write.carrier], [write.recorder], [write.binding], [example.segment], [arch.failure] and [arch.packages].

Terms used below:

- The **isolated function** has no route to a store. Its recorder is in **carrier mode**: it was made with the carrier sink.
- The **caller** invokes the isolated function and has a recorder of its own.
- The **payload** is the bytes that carry metrics from one to the other.
- A **row** is one stream or label value of one database in one interval of the finest archive, as [write.recorder] counts rows for the memory cap. In carrier mode there is no database, and a row is one stream or label value in one interval.
- The **payload limit** is the greatest length of a payload in bytes.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Metrics of an isolated function reach the history (Priority: P1)

A developer has a function without a route to AWS. It records samples as any other function does, takes everything recorded as one payload and returns it. The caller merges the payload into the database it chooses, and its next flush writes it with its own metrics.

**Why this priority**: This is the value of the feature. Without it, an isolated function has no metrics at all, or needs a paid network route for them.

**Independent Test**: Record known samples in a recorder in carrier mode, drain it, absorb the payload in a recorder in direct mode over the in-memory store, flush, and compare what the `Reader` returns with what the same samples give when they are recorded directly.

**Acceptance Scenarios**:

1. **Given** counters, gauges and histograms, with and without labels, recorded in carrier mode, **When** they are drained, absorbed by a recorder in direct mode and flushed, **Then** the `Reader` returns the same counts, sums, gauge values and percentiles as for the same samples recorded directly in that database.
2. **Given** a caller that has samples of its own in the same rows, **When** it absorbs a payload and flushes, **Then** each row read back combines both, and the caller made no more writes than one for each database and page.
3. **Given** samples recorded in one interval and absorbed in a later one, **When** they are read back, **Then** they are in the interval in which they were measured.
4. **Given** payloads of two calls for two tenants, **When** the caller absorbs each into the database of its tenant, **Then** each database holds the metrics of its own call only.

---

### User Story 2 - The isolated function needs no AWS and no database (Priority: P1)

A developer makes a recorder in carrier mode with no store, no credentials and no network, and records without naming a database. Only the caller knows which database a call was for.

**Why this priority**: An isolated function has none of these. If the recorder dropped samples for want of a database, the payload would be empty.

**Independent Test**: Make a recorder in carrier mode in a test without a store, record with and without a bound context, and inspect the counts of drops and the payload.

**Acceptance Scenarios**:

1. **Given** a recorder in carrier mode without a default database, **When** a sample is recorded with a context that is bound to no database, **Then** it is recorded and nothing is counted as dropped.
2. **Given** a recorder in carrier mode, **When** a sample is recorded with a context bound to one database or to several, **Then** it is recorded once, as if the context were unbound.
3. **Given** a bound context or a default database, **When** the recorder is drained, **Then** the payload does not contain the name of any database and is byte for byte the one of the same samples without a binding.
4. **Given** a recorder in carrier mode, **When** any of its flush operations is called, **Then** nothing is sent, no error is reported and the recorded data stays for the next drain.

---

### User Story 3 - Metrics never leak into another call (Priority: P1)

An isolated function serves many tenants, one call after another. What one call recorded is returned to that caller or to nobody.

**Why this priority**: A leak puts the numbers of one tenant into the database of another, which [write.carrier] forbids.

**Independent Test**: Drain twice with and without recording in between, and compare the payloads.

**Acceptance Scenarios**:

1. **Given** recorded samples, **When** the recorder is drained twice, **Then** the first payload has all of them and the second is empty.
2. **Given** a drained recorder, **When** new samples are recorded and it is drained again, **Then** the payload has the new samples only.
3. **Given** a recorder that holds nothing, **When** it is drained, **Then** the payload is empty.
4. **Given** an empty payload, **When** it is absorbed, **Then** the recorder is unchanged and no drop is counted.

---

### User Story 4 - A bad payload never harms the caller (Priority: P1)

The two functions are deployed separately, and the payload arrives from outside the process. Whatever arrives, the request of the caller goes on, and an operator can see that metrics were refused.

**Why this priority**: The payload is untrusted input to a production request path. A metrics failure never fails the application's request ([write.recorder]).

**Independent Test**: Absorb altered, cut, oversized and random bytes, and compare the recorder before and after.

**Acceptance Scenarios**:

1. **Given** a valid payload that was cut at any position or had any one byte changed, **When** it is absorbed, **Then** none of its rows is recorded and one refused payload is counted.
2. **Given** a payload of an unknown version, **When** it is absorbed, **Then** it is dropped whole and counted in the same way.
3. **Given** a payload with a stream that the schema of the caller does not have, beside streams that it has, **When** it is absorbed, **Then** it is dropped whole and counted in the same way.
4. **Given** a payload that is longer than the payload limit of the caller, **When** it is absorbed, **Then** it is dropped whole without being decoded, and counted in the same way.
5. **Given** a payload whose rows have another length of interval than the finest archive of the caller, **When** it is absorbed, **Then** it is dropped whole and counted in the same way.
6. **Given** arbitrary bytes, **When** they are absorbed, **Then** nothing panics, no error is returned, and the caller can still record, absorb and flush.

---

### User Story 5 - Absorbed rows obey the limits of the caller (Priority: P2)

An operator has set a late limit and a memory cap for the caller. Absorbed metrics respect both, and so does the isolated function on its side.

**Why this priority**: Late rows could change a page that is already consolidated, and unlimited rows could exhaust the memory. Both are rare, so the feature is useful before this is complete.

**Independent Test**: Absorb payloads with old rows and with many rows under a controlled clock and a small cap, and read the counts of drops.

**Acceptance Scenarios**:

1. **Given** a payload with rows older and rows younger than the late limit, **When** it is absorbed, **Then** the older ones are dropped and counted as late, and the younger ones are recorded.
2. **Given** a payload that would bring the waiting rows above the memory cap, **When** it is absorbed, **Then** the oldest rows beyond the cap are dropped and counted as overflow, whether they were absorbed or recorded.
3. **Given** absorbed rows and no other data, **When** the flush interval has passed since they were absorbed, **Then** a flush is due.
4. **Given** a sample of the caller that waits for a flush, **When** a payload with older rows is absorbed, **Then** the flush is due no later than without the payload.
5. **Given** more recorded data in carrier mode than fits into the payload limit, **When** the recorder is drained, **Then** the payload is within the limit and has the newest rows, the oldest rows that did not fit are counted as overflow, and the recorder is empty.

---

### User Story 6 - Safe under concurrent use (Priority: P2)

A caller invokes several isolated functions in parallel and absorbs each response as it arrives, while requests record and a flush runs.

**Why this priority**: Concurrent calls are common in a caller, and a race corrupts data silently.

**Independent Test**: Run all operations at once under the race detector and compare the totals.

**Acceptance Scenarios**:

1. **Given** goroutines that record and absorb while flushes run, **When** all have ended and a last flush has succeeded, **Then** the totals read back are exactly those recorded and absorbed, and the race detector reports nothing.
2. **Given** goroutines that record in carrier mode while others drain, **When** all have ended and a last drain was made, **Then** each sample is in exactly one payload.

---

### User Story 7 - A drain never mixes databases (Priority: P3)

A developer drains a recorder that has another sink, by mistake or because one piece of code serves both kinds of function. Nothing is lost or mixed.

**Why this priority**: It is a misuse, but a payload names no database, so a drain of such a recorder would merge the rows of all tenants into one.

**Independent Test**: Record for two databases in a recorder in direct mode, drain it, then flush and read back.

**Acceptance Scenarios**:

1. **Given** a recorder in direct mode with recorded data, **When** it is drained, **Then** the payload is empty, no drop is counted, and the next flush writes all of the data.

---

### Edge Cases

- The recorder is nil: a drain returns an empty payload and an absorb does nothing.
- The recorder is the zero one, not made by its constructor: a drain returns an empty payload, and an absorb counts a payload that is not empty as refused.
- The payload is valid, but the caller names the zero database: it names none, so the default database of the recorder applies. Without a default the rows are dropped and counted as unbound.
- The payload is bad and there is no database either: it counts once, as refused.
- The payload has rows of a time that has no page: it is malformed and refused.
- The payload has rows later than the clock of the caller, because the clocks differ: they are recorded at their own time, as [arch.failure] accepts for clock skew.
- The payload has a label that the caller does not know: the row is kept with that label, as [example.segment] says of a segment.
- The payload has a header and no rows: no drain writes that, so it is refused. A drain that holds nothing returns no bytes.
- The isolated environment was frozen for longer than the late limit with data in it: a drain drops those rows and counts them as late, as a flush does.
- One row alone exceeds a very small payload limit: the payload is empty and the row is counted as overflow.
- The payload limits of the two functions differ, and a payload is within the first and above the second: the caller refuses it.
- The same payload is absorbed twice: it counts twice. A payload has no identity.
- The caller is itself in carrier mode: the rows become part of its own next payload, and the named database is ignored, as in any other operation of carrier mode.
- The caller absorbs while a flush sends: the absorbed rows wait for the next flush.

## Requirements *(mandatory)*

### Functional Requirements

**The payload**

- **FR-001**: The payload MUST carry a version, the length of the interval of its rows, and the rows with their absolute time. Rows MUST keep the time of the measurement, and every field that a segment keeps of a row ([example.segment]) MUST survive without loss, label included.
- **FR-002**: The payload MUST NOT contain a database name or anything from which one can be told.
- **FR-003**: The payload MUST make it possible to detect that it was cut at any position or that any one byte was changed.
- **FR-004**: The same rows MUST always give the same bytes, and a payload that no drain would write MUST be refused.
- **FR-005**: The version MUST be judged before the rest of the content, so that a later version may change everything after it.

**The isolated side**

- **FR-006**: The package `unwatch/sink/carrier` MUST provide the sink of carrier mode. Making it and making a recorder with it MUST need no store, no credentials, no network and no environment name, and the package MUST NOT depend on an AWS library.
- **FR-007**: In carrier mode a sample MUST be recorded once, whether the context is bound to no database, one or several, and whether the configuration has a default database or not. It MUST NOT be counted as unbound. All other reasons to drop a sample apply as before.
- **FR-008**: In carrier mode the flush operations MUST send nothing, report no error and leave the recorded data in place.
- **FR-009**: `Drain` MUST return one payload with everything that the recorder holds and leave it empty. With nothing to return, it MUST return no bytes. It MUST NOT return an error, panic or do I/O.
- **FR-010**: `Drain` MUST drop rows that are older than the late limit and count them as late.
- **FR-011**: `Drain` MUST NOT return a payload that is longer than the payload limit. If the data does not fit, it MUST leave out the oldest rows until it does, and count them as overflow. What it leaves out MUST NOT stay in the recorder.
- **FR-012**: On a recorder with any other sink, `Drain` MUST return no bytes, change nothing and count nothing.

**The calling side**

- **FR-013**: `Absorb` MUST merge the rows of a payload into the database that the caller names, so that they combine with rows that the recorder already holds and the next flush sends them together.
- **FR-014**: `Absorb` MUST accept a payload completely or not at all. It MUST refuse one that is longer than the payload limit, damaged, of an unknown version, with a stream that the schema does not have, with another interval length than the finest archive of the caller, or with a time that has no page. A refused payload MUST leave the held rows unchanged.
- **FR-015**: Each refused payload MUST be counted once in a new self-metric, `Refused`, which counts payloads. It MUST NOT be counted in any other self-metric.
- **FR-016**: `Absorb` MUST NOT return an error, panic or do I/O, whatever the payload is. The memory and the time that it uses MUST be bounded by the length of the payload, and it MUST judge the length before it reads the content. A number inside the payload MUST NOT size an allocation.
- **FR-017**: `Absorb` of an empty payload MUST change nothing and count nothing.
- **FR-018**: `Absorb` MUST drop the rows of an accepted payload that are older than the late limit and count them as late. It MUST then keep the memory cap by dropping the oldest rows, absorbed or not, and count them as overflow.
- **FR-019**: If the caller names no database and the recorder has no default, the rows of an accepted payload MUST be dropped and counted as unbound.
- **FR-020**: For the flush deadline, absorbed rows MUST count as recorded at the moment they are absorbed. They MUST NOT postpone the flush of data that the recorder already holds.

**Both sides**

- **FR-021**: The payload limit MUST be a documented setting of the configuration, with a default of 256 KiB (262,144 bytes). It is the length of the payload itself, before any text encoding of the response. `Drain` and `Absorb` MUST apply the same setting, each that of its own recorder. A negative value MUST be refused as an invalid configuration.
- **FR-022**: `Drain` and `Absorb` MUST be safe for concurrent use with each other, with recording, with reading the self-metrics and with a running flush. Each sample MUST end up in exactly one payload or flush.
- **FR-023**: Neither operation may keep or change the bytes of the other side: a payload belongs to whoever received it from `Drain`, and `Absorb` MUST NOT retain it.

**Specification, documentation and tests**

- **FR-024**: The specification MUST be amended with: the bytes of the payload, with an example in hexadecimal; the payload limit on both sides and what happens beyond it; the self-metric `Refused` and the wider meaning of `Overflow`, `Late` and `Unbound`; what `Drain` does on a recorder with another sink. The glossary, the non-functional requirements and the block on failure behaviour MUST follow.
- **FR-025**: The format of the payload and the shape of the new operations MUST be recorded in an ADR.
- **FR-026**: A fuzz test MUST cover `Absorb` with arbitrary bytes, with a seed corpus that has a valid payload and one of each kind that is refused.
- **FR-027**: The README MUST show both sides, the isolated function and its caller, and say that every caller must absorb. The carrier sink, `Drain`, `Absorb` and the carrier payload MUST leave the list "Not implemented yet" of the README and that of the package documentation. `WrapCarrier`, the `Carrier` type and queue mode MUST stay in them.

### Out of Scope

- `WrapCarrier`, the `Carrier` type and the response field `_metrics` (F0011).
- Queue mode.
- Conversion of a payload between different interval lengths.
- Detection of a payload that is absorbed twice.
- Protection against a payload that was forged on purpose.

### Key Entities

- **Payload**: the rows of one or more calls of an isolated function, with absolute times, a version and the length of their interval. It names no database and has no identity.
- **Carrier sink**: what puts a recorder into carrier mode. It sends nothing.
- **Payload limit**: the setting that bounds the length of a payload on both sides.
- **Refused payload**: one that was dropped whole. The self-metric `Refused` counts them.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: For the same samples, every count, sum, gauge value and percentile that is read back through a payload equals the one that is read back after direct recording, for every stream type, with and without labels.
- **SC-002**: An isolated function produces its metrics with no credentials, no network access and no additional request. The only cost is the bytes in its response.
- **SC-003**: Over any sequence of calls, 100 % of the samples of a call are in the payload of that call or counted as dropped, and none is in the payload of another.
- **SC-004**: Of all truncations and all changes of one byte of a valid payload, 100 % are refused, and each is counted exactly once.
- **SC-005**: No input makes the request of the caller fail: the fuzz test finds no panic and no change of held rows by a refused payload.
- **SC-006**: Concurrent recording, absorbing, draining and flushing lose and duplicate nothing, and the race detector reports nothing.
- **SC-007**: `task check` passes.

## Assumptions

- **The payload limit is 256 KiB by default and configurable.** The issue asks for a limit and gives none, and Principle XI of the constitution asks that bounds on untrusted input can be configured, so it becomes a field of `Config` beside `MemoryCap`. In JSON the default grows to about 350 KB, which leaves most of the 6 MB of a synchronous Lambda response to the application. The payload of a single call is far smaller. How a response that is near the limit of Lambda is handled is left to F0011.
- **Beyond the limit, `Drain` leaves out the oldest rows**, as the memory cap does, instead of returning nothing or an oversized payload that the caller would refuse whole. They cannot be kept for a later drain, because metrics never outlive their invocation ([write.carrier]).
- **A refused payload has a counter of its own.** The existing counters count samples or rows, and neither is known of a payload that cannot be read. One counter is enough for all reasons: [write.carrier] treats an unknown version or stream "the same way" as a bad payload.
- **`Drain` on a recorder with another sink does nothing.** A payload names no database, so draining the rows of several databases would mix them. The data is not lost, because the next flush sends it. An error is not possible, since `Drain` returns only the payload, as [write.carrier] and [write.middleware] use it.
- **"Damaged" includes a cut between two rows and a changed value**, which a segment does not detect ([example.segment]). The issue asks that a damaged payload is dropped whole, so the payload has a check of its content. It detects damage and not intent.
- **The block of the payload bytes is number A.7** of the appendix, because A.5 and A.6 are taken. It stands after [example.segment], whose rows it uses.
- **The payload states the length of its interval**, because the two functions are deployed separately and may have different archives. A segment does not need this. A payload with another interval is refused and not converted; a conversion can be added later without a change of the format.
- **The zero database follows [write.binding]**: it names none, so the default of the recorder applies, and without one the data is unbound. A shared function sets no default and so cannot write to a wrong database this way. `Unbound` counts rows here, because a payload does not hold the number of samples of a counter.
- **"As `Record` does" means the limits of the recorder.** A recorded sample has the present time and becomes late only while it waits, so the late limit is applied when a flush takes the data. A payload may be late on arrival, so `Absorb` applies the limit at once, and the flush applies it again.
- **Absorbed rows count from their absorption for the flush deadline**, because a payload has the time of an interval and not that of its first sample. The data is then visible after at most about `W` from the moment the caller has it, and a payload with old rows does not cause an additional write.
- **A stream must have the same number and type in both functions.** As for a segment, a number that means another stream cannot be detected. A new stream is deployed first to the caller, or its payloads are refused until it is.
- **The self-metrics of the isolated function stay there.** The payload does not carry them. An application that wants them records them as streams of its own, as [write.recorder] says.
- **What is "Not yet" is absent, not stubbed.** `WrapCarrier` and `Carrier` are only named as not implemented in the documentation.
- **The recorder, its self-metrics, the direct sink, the in-memory store and the `Reader` exist** from earlier features. The new setting and the new counter are additions to the public API and break no caller.
