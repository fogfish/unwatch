# Feature Specification: Reader

**Feature Branch**: `007-reader`

**Created**: 2026-12-29

**Status**: Draft

**Input**: Issue F0007, "Reader": an application reads a series of any declared stream, with rates, averages and percentiles, for its own dashboards. Normative blocks: [read.path], [read.percentiles], [storage.archives], [storage.consolidation], [model.stream-types], [example.late-ttl].

## Terms

These words have one meaning in this document. All other terms are those of the glossary [arch.glossary].

- **Point**: one value of a series, for one interval of time. It carries the start of the interval, the value, the number of samples behind it, and whether the value is known.
- **Series**: the points of one stream and one function, in ascending order of time, one for each interval of the range.
- **Selected archive**: the archive whose step the Reader chooses for a query. The Reader reads it and every finer one.
- **Selected step**: the length of the interval of a point. It is the step of the selected archive, or a multiple of it (FR-006).
- **Source chunk**: the finer chunk from which a consolidated segment was made. The id of that segment names it.
- **Missing row**: a row of the selected archive for which the stream has no samples.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Read a series of one stream (Priority: P1)

A developer builds a dashboard. They ask for one stream of one database, a function, a time range and the largest number of points that the chart can show. They receive a series at a suitable step and do not need to know which archives exist or what has been deleted.

**Why this priority**: This is the value of the feature. Until now an application can only write data.

**Independent Test**: Store segments of known samples, fetch a range, and compare every point with values calculated by hand.

**Acceptance Scenarios**:

1. **Given** a counter with samples in a recent hour, **When** its sum is fetched from the start to the end of that clock hour with at most 500 points, **Then** the series has 60 points of 1 minute, each labelled with the start of its interval and holding the sum of that minute.
2. **Given** the default archives, **When** 7 days up to now are fetched with at most 1,000 points, **Then** the points are 15 minutes apart. **When** the same range is fetched with at most 500 points, **Then** they are 4 hours apart.
3. **Given** the default archives, **When** 400 days up to now are fetched with at most 500 points, **Then** the series covers the whole range with at most 500 points, whose step is the smallest sufficient multiple of 4 hours.
4. **Given** a range that starts before the retention of the coarsest archive, **When** it is fetched, **Then** the call succeeds at the step of the coarsest archive, or at a multiple of it.
5. **Given** a database without any page in the range, **When** any stream is fetched, **Then** the series is empty and there is no error.
6. **Given** a range whose end is not after its start, **When** it is fetched, **Then** the series is empty, there is no error, and the store is not read.
7. **Given** a stream with labels, **When** one label is fetched, **Then** only the samples of that label count. **When** the stream is fetched without a label, **Then** only the samples recorded without a label count.
8. **Given** a query that cannot be answered, **When** it is fetched, **Then** the caller receives an error that it can recognise, and no series. This covers a function that the stream type does not have, a stream that the schema does not have, a percentile outside 0 to 1, and a negative number of points.

---

### User Story 2 - The same series before, during and after consolidation (Priority: P1)

Old pages are deleted at an unpredictable time, and a coarser copy replaces them. The developer sees the same chart before, during and after that.

**Why this priority**: A chart that changes with the progress of the deletion, or that counts samples twice, cannot be trusted. The storage design depends on this property ([storage.consolidation]).

**Independent Test**: Build one set of samples in three forms (all chunks fine, all consolidated, mixed) and compare the series of every function.

**Acceptance Scenarios**:

1. **Given** a period with a finer page only, because it is recent or its deletion is late, **When** it is fetched at a coarser step, **Then** the finer rows are folded to that step.
2. **Given** a period with a consolidated segment only, **When** it is fetched, **Then** that segment is used.
3. **Given** a period for which both the consolidated segment and its source chunk are returned, **When** it is fetched, **Then** the consolidated segment is used, the source chunk is ignored, and each sample counts once.
4. **Given** the same samples stored all fine, all consolidated, and mixed as in [example.late-ttl], **When** each function of each stream type is fetched for the last 7 days at a step of 15 minutes, **Then** the three series are equal.
5. **Given** a selected archive that is not the finest one, **When** a range is fetched, **Then** the store is asked for the finest archive first, then for each coarser one up to the selected one, and for no other. Each request is read to its end before the next one starts.
6. **Given** a chunk that is consolidated and deleted between the request for its archive and the request for the next one, **When** the range is fetched, **Then** its samples count exactly once.
7. **Given** the same segment id in two chunks of one page, **When** the range is fetched, **Then** the segment counts once.

---

### User Story 3 - Rates, averages and percentiles (Priority: P1)

The developer chooses what a chart shows: how often an operation ran, its average, its extremes, any percentile, the last level of a gauge, or how much a running total grew.

**Why this priority**: The stored cells have no use for a dashboard until a function turns them into values.

**Independent Test**: Fetch each function over known samples and compare with exact values. For percentiles, compare with the exact percentile of random samples.

**Acceptance Scenarios**:

1. **Given** a counter, **When** its rate is fetched, **Then** each value is the sum of the interval divided by the length of the interval in seconds.
2. **Given** a histogram, **When** its rate, sum, average, minimum and maximum are fetched, **Then** the rate is the number of samples per second and the other four are exact.
3. **Given** a gauge, **When** its average, minimum, maximum and last value are fetched, **Then** all four are exact.
4. **Given** any samples of a histogram and any percentile from 0 to 1, **When** the percentile is fetched, **Then** it differs from the exact one by at most 4.5 % and is never below the stored minimum or above the stored maximum.
5. **Given** a histogram, **When** P50, P99 and P999 are fetched, **Then** the results equal those of the percentiles 0.50, 0.99 and 0.999.
6. **Given** a percentile over few samples, **When** it is fetched, **Then** the value is returned together with the number of samples, so that the dashboard can mark it as weak.
7. **Given** a gauge that holds a running total, **When** the difference between rows is fetched, **Then** each value is the last value of the interval minus the last value of the interval before it. This includes the first point if the value before it is still stored.
8. **Given** a running total that decreases between two intervals, **When** the difference is fetched, **Then** the point of the decrease is unknown and the points after it are differences again.

---

### User Story 4 - Gaps are shown honestly (Priority: P2)

The developer can tell "nothing happened" from "not known", and the meaning depends on the type of the stream.

**Why this priority**: A wrong reading of a gap misleads: a quiet service looks broken, or a broken one looks quiet. The feature already shows data without it.

**Independent Test**: Store samples with deliberate holes and check the value and the known mark of each point in a hole.

**Acceptance Scenarios**:

1. **Given** an interval without samples within retention, **When** the sum or rate of a counter or a histogram is fetched, **Then** the point is zero and known.
2. **Given** the same interval, **When** a percentile, the average, the minimum or the maximum of a histogram is fetched, **Then** the point is unknown.
3. **Given** a gauge with a heartbeat, **When** an interval without samples starts no later than one heartbeat after the last sample, **Then** the point is known, holds that last value and has a sample count of 0. An interval that starts later is unknown.
4. **Given** a gauge with a heartbeat whose last sample is before the start of the range, **When** the range is fetched, **Then** that value is carried into the range by the same rule.
5. **Given** a gauge without a heartbeat, **When** an interval has no samples, **Then** the point is unknown.
6. **Given** an interval without samples that ended before the retention of the coarsest archive began, **When** any function of any stream type is fetched, **Then** the point is unknown.
7. **Given** points that each combine several rows of the coarsest archive, **When** the share of unknown rows of a point is above the unknown limit `xff`, **Then** the point is unknown. **When** the share equals the limit or is below it, **Then** the point is known.
8. **Given** a range that ends in the future, **When** it is fetched, **Then** an interval that has not begun and has no samples is unknown for every stream type.

---

### User Story 5 - Draw a whole dashboard from one read (Priority: P2)

A dashboard shows many charts of one database for one range. The developer reads the database once and takes every series from the result.

**Why this priority**: All streams of a database share its pages, so one read already contains them all. A read per chart would multiply the cost without returning more.

**Independent Test**: Count the requests to the store while many series are taken from one read, and compare each series with the one that a single fetch returns.

**Acceptance Scenarios**:

1. **Given** a database with counters, gauges and histograms, **When** it is read once, **Then** a series of every declared stream and label, with every function of its type, can be taken from the result without another request to the store.
2. **Given** the result of one read, **When** a series is taken from it, **Then** it equals the series that a single fetch of that stream, function and range returns at the same time.
3. **Given** the result of one read, **When** the caller asks for its step, **Then** it receives the length of the interval of its points.

---

### Edge Cases

- **The range does not start or end at a boundary of the step.** The first point is the interval that holds the start of the range, and the last point is the one that holds the last moment before its end. Both cover their whole interval, so a point never depends on where the range cuts it.
- **The range has pages, but the stream has no samples in it.** The database was active, so the gap rules apply: a counter is zero in every interval. Only a range without rows of any stream is empty.
- **A gauge has no rows in the range, but a value is carried into it.** The series is not empty; it holds the carried points.
- **The current interval is not over.** A rate is still divided by the whole interval, so the last point of a chart may be low until the interval ends and all writers have flushed.
- **A segment cannot be read** (unknown version, unknown stream, damaged). The call fails with the error of the decoder. Skipping the segment would silently show too little.
- **The store fails, or the caller cancels.** The call returns that error and no partial series.
- **A label that is stored but not declared**, written by a newer release. It does not disturb the other series and cannot be requested by name.
- **A chain of consolidation.** If a consolidated segment names a chunk that was also returned, that chunk is ignored, and so is every chunk that its own segments name.
- **A chunk that is deleted but not yet consolidated** looks like an interval without samples. [read.path] states that this cannot be detected.
- **A percentile of 0 or 1** is the stored minimum or maximum.

## Requirements *(mandatory)*

### Functional Requirements

**Query and series**

- **FR-001**: The library MUST provide a `Reader` that is created from the configuration, the schema and a store. Its `Fetch` takes a database and a `Query` (stream, function, start and end of the range, largest number of points) and returns the series as `Point` values, in the form that [read.path] and [read.percentiles] give.
- **FR-002**: A query MUST name a stream in the way in which samples are made: a declared stream, or one of its labels. Without a label, it means the samples recorded without a label, not the total of all labels.
- **FR-003**: The range MUST include its start and exclude its end. A series MUST have exactly one point for each interval of the selected step that overlaps the range, in ascending order, labelled with the start of the interval. Each point MUST cover its whole interval.
- **FR-004**: Without a given number of points, the limit MUST be 500. A series MUST never have more points than the limit.

**Choice of the step**

- **FR-005**: The Reader MUST select the finest archive whose retention covers the start of the range and whose step keeps the series within the limit. The choice MUST depend only on the query, the configuration and the clock, never on what is stored. The clock is read once per call.
- **FR-006**: If no archive satisfies both conditions, the Reader MUST select the coarsest one. If the series would then exceed the limit, the selected step MUST be the smallest multiple of that archive's step that stays within the limit. This situation is not an error.

**Reading and folding**

- **FR-007**: The Reader MUST request every archive from the finest to the selected one, in this order, for the same range, and read each completely before the next. It MUST NOT request coarser archives, and MUST NOT ask whether an archive or a page exists.
- **FR-008**: A segment id MUST count once per page across all returned chunks of the page, including chunks that are ignored under FR-009.
- **FR-009**: A chunk MUST be ignored if any returned segment names it as its source chunk, even if that segment is itself in an ignored chunk.
- **FR-010**: The remaining segments MUST be folded with the existing `Rows` aggregation, so that the Reader and the later Consolidator use the same code.
- **FR-011**: The series MUST be the same whether the chunks are fine, consolidated or mixed, for every stream type and function.
- **FR-012**: The Reader MUST read as far before the range as the carried values and the first difference need: the heartbeat of the gauge plus one interval. Of the rows before the range, it MUST NOT use those that ended before the retention of the selected archive began, because their presence depends on the progress of the deletion.

**Functions**

- **FR-013**: The functions MUST be those of this table. Any other combination MUST be refused.

  | Function | Counter | Gauge | Histogram |
  | --- | --- | --- | --- |
  | rate | sum per second | refused | samples per second |
  | sum | sum | refused | sum |
  | average, min, max | refused | yes | yes |
  | last | refused | yes | refused |
  | `Quantile` with `P50`, `P99`, `P999` | refused | refused | yes |
  | `Delta`, the difference between rows | refused | yes | refused |

- **FR-014**: The percentile `q` MUST be an estimate of the smallest sample that is not exceeded by at least the share `q` of all samples. The estimate MUST be within 4.5 % of that sample and within the stored minimum and maximum. Zeros MUST be reported exactly.
- **FR-015**: `Delta` MUST be the last value of an interval minus the last value of the interval before it, where a carried value counts as a last value. It MUST be unknown if either is unknown, and if the value decreased, because a decrease is a reset of the total.
- **FR-016**: A point MUST carry the number of samples behind it for gauges and histograms, and 0 for counters. The Reader MUST NOT hide a percentile because it has few samples.

**Gaps**

- **FR-017**: Within retention, a missing row MUST be zero for the sum and rate of counters and histograms, and unknown for the percentile, average, minimum and maximum of histograms.
- **FR-018**: A missing row of a gauge MUST take the last value before it if the row starts no later than one heartbeat after the time of that sample, and MUST otherwise be unknown. A carried row adds no sample to the count, average, minimum or maximum. If a point has carried rows only, its average, minimum, maximum and last value are the carried value.
- **FR-019**: A missing row that ended before the retention of the coarsest archive began, or that has not begun yet, MUST be unknown for every stream type. No value is carried into a row that has not begun.
- **FR-020**: If a point combines several rows of the selected archive (FR-006), it MUST be unknown when the share of its unknown rows exceeds `xff`. Rows that have not begun do not count in the share. The default of `xff` MUST be 0.5, and the configuration can set another value above 0 and up to 1.
- **FR-021**: An unknown point MUST be marked as not known, with the value 0 and the count 0, so that it can be serialised everywhere.
- **FR-022**: A series MUST be empty, without an error, if the end of the range is not after its start, or if the range has no row of any stream and no value of the requested stream is carried into it.

**One pass**

- **FR-023**: The Reader MUST offer a call that reads a database once for a range and returns a result from which the series of any declared stream, label and function can be taken without further access to the store. Each such series MUST equal the one that `Fetch` returns.
- **FR-024**: That result MUST tell the selected step.

**Behaviour as a library**

- **FR-025**: The caller MUST be able to tell an invalid query, an unknown stream, an unreadable segment, a time that no page can hold, a store failure and a cancellation from each other. On any error, no series is returned. No input causes a panic.
- **FR-026**: The Reader MUST only read. It MUST be safe for concurrent use and MUST start no background work.

**Specification**

- **FR-027**: The specification MUST be amended with the decisions of this feature: in [read.path], the call for one pass, the name `Delta`, and the rule of FR-006; in [storage.archives], the default and the exact meaning of `xff`; in [model.stream-types], what a reset gives. [arch.glossary] and [arch.nfr] MUST name the new terms and guarantees.

### Key Entities

- **Reader**: reads the series of a database. It knows the configuration, the schema and the store.
- **Query**: a stream or label, a function, a range and the largest number of points.
- **Function**: what a point shows of the samples of its interval. It applies to certain stream types only.
- **Point**: start of the interval, value, number of samples, and whether the value is known.
- **Result of one pass**: everything that one read of a database returned for a range, at one step. All series of the range can be taken from it.
- **Unknown limit (`xff`)**: the largest share of unknown rows that a combined point may have and still be known.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Each of the six rows of the table in [read.path] has at least one test of its own, and all pass.
- **SC-002**: For the same samples, the series from fine, consolidated and mixed storage have no differing point, for every stream type and function.
- **SC-003**: Over randomly generated samples and percentiles, every percentile is within 4.5 % of the exact one, and none is outside the exact minimum and maximum.
- **SC-004**: No series has more points than the caller asked for, for any range and any valid configuration.
- **SC-005**: A dashboard of any number of charts of one database and range needs one read, which makes at most one request to the store per configured archive.
- **SC-006**: In 100 % of the gap scenarios of User Story 4, a reader of the series can tell zero from unknown.
- **SC-007**: The complete check of the repository, `task check`, passes.

## Assumptions

**Decisions that the issue asks for**

- **One pass**: the call returns a result object, not a list of finished series, because the charts of a dashboard need different functions and often several functions of one stream. The plan fixes its name and signature.
- **`Delta`** is the name of the difference between rows. It is short, common in monitoring tools, and does not suggest a division by time. For a rate, the caller divides by the step.
- **No archive satisfies both conditions** (FR-006): folding the coarsest archive further keeps both the range and the limit of points. An error would make the caller guess a range, and extra points would break the limit.
- **`xff` is 0.5 by default**, the usual value in RRDtool. It applies only to points that combine several rows of the selected archive. A consolidated gauge row does not store how many of its finer rows had samples, so a share of finer rows would change with consolidation and break FR-011.

**Choices where the blocks are silent**

- **A decrease of a running total gives an unknown point.** The size of the growth across a reset is not known. Counting the new total as growth would show a large false peak, for example after a restore from a backup.
- **Sum and rate of a gauge are refused.** The sum of observed levels has no meaning. Allowing it later is compatible, and removing it would not be.
- **The rate of a histogram is the rate of its samples.** The "rate of the sum" in [model.stream-types] is the sum divided by the step, which the caller calculates. No further function is added.
- **Rows found before the retention of the coarsest archive are shown**, as the table of [read.path] calls only missing ones unknown. Because of late deletion, such points may change until the data is gone.
- **Carried values at the edge of retention**: because of FR-012, a gauge may be unknown at the start of a range that begins close to the retention of the selected archive.
- **The limit of 500 points without a given one** is the number in the example of [read.path]. Having no limit would leave memory unbounded.
- **Recent intervals may be incomplete**, because writers flush after a delay ([config.freshness]). The Reader does not mark them.
- **Repeated segments across chunks**: if one of two chunks with the same segment id is consolidated and deleted, its id is lost and the repetition cannot be recognised. This is a limit of the storage design, not of the Reader.

**Scope and dependencies**

- Out of scope: the Consolidator (tests build its segments with `Rows` and the codec), a user interface, alerting, totals across labels or databases, and read-only archives of an earlier configuration.
- **No "not implemented" error for the items that are not yet built**: the Consolidator, a user interface and alerting have nothing in the public API through which a caller could ask for them. Adding a function only to return an error would extend the API beyond the issue, so they stay absent and the documentation names them as not implemented.
- The feature builds on the existing schema, `Rows`, segment codec, configuration and store, and needs no new dependency.
- The issue writes the command to read the blocks as `tars spec ID…`. The blocks were read with `tars spec show ID…`, the documented form.
