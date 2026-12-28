# Feature Specification: Rows Aggregation

**Feature Branch**: `002-rows-aggregation`

**Created**: 2026-12-28

**Status**: Draft

**Input**: Issue F0002, "Rows aggregation": one tested aggregation serves every place that folds metrics, so counts, averages and percentiles agree everywhere.

**Normative source**: [write.aggregation] and [model.stream-types], both amended by this feature; [storage.archives], [example.consolidated], [example.segment], [schema.streams] and [arch.decisions]. Where this document and a block differ, the block wins.

The user of this feature is a Go developer who builds a part of Unwatch that folds metrics: the Recorder, the aggregator, the Consolidator or the Reader. The names of the public API below come from the issue, the cited blocks and the maintainer's answers, so they are requirements and not design.

## User Scenarios & Testing *(mandatory)*

The scenarios use the streams of [schema.streams]: `requests` (counter, 1), `errors` (counter, 2), `latency` (histogram, 3, labels `query` and `mutate`) and `storage` (gauge, 4). Unless stated otherwise, the step is 1 minute. "Equal" rows have the same step and the same cells with the same content.

### User Story 1 - Fold samples into rows (Priority: P1)

A developer adds samples with their times to `Rows` and reads back one cell for each row and stream, with everything that later computes a sum, an average, a last value or a percentile.

**Why this priority**: Every other operation works on these cells. Alone it already aggregates the samples of one process.

**Independent Test**: Add samples of the three types and compare the cells with expected values.

**Acceptance Scenarios**:

1. **Given** empty rows, **When** `requests` gets the values 1, 1 and 1 within one minute, **Then** there is one cell for `requests`, with the sum 3.
2. **Given** empty rows, **When** `storage` gets 500 at 09:05:10, −20 at 09:05:40 and 300 at 09:05:20, in this order, **Then** its cell has the count 3, the sum 780, the minimum −20, the maximum 500, and the last value −20 with the time 09:05:40.
3. **Given** empty rows, **When** `latency:query` gets 98, 105, 120 and 410 within one minute, **Then** its cell has the count 4, the sum 733, the minimum 98, the maximum 410, and one sample in each of the buckets 52, 53, 55 and 69.
4. **Given** empty rows, **When** samples are added at 09:05:00 and at 09:05:59.999, **Then** both are in the row 09:05; **and When** one is added at 09:06:00, **Then** it is in the row 09:06.
5. **Given** empty rows, **When** a sample is added at one second before the Unix epoch, **Then** its row starts one minute before the epoch.
6. **Given** empty rows, **When** `latency` gets a sample with the label `query`, one with `mutate`, one with an undeclared label and one without a label, **Then** there are four cells: with the label indexes 1, 2 and 0, and without a label index.
7. **Given** rows with some cells, **When** an invalid sample is added, **Then** the rows do not change.
8. **Given** a histogram, **When** the values 0, 1, 2, 64 and the largest 64-bit integer are added, **Then** the buckets 0, 8, 48 and 503 have one sample each, no bucket counts the value 0, and the count is 5.
9. **Given** rows with cells of several rows, streams and labels, **When** the cells are read, **Then** they come in the order of row, stream number and label, the cell without a label first, and changing what was read does not change the rows.

---

### User Story 2 - Merge rows from many writers (Priority: P1)

A developer merges the rows of many environments. The result does not depend on the order or the grouping, so a queue may stand between the writers and the store or not.

**Why this priority**: The whole design rests on this property ([write.aggregation]).

**Independent Test**: Generate random rows, merge them in different orders and groupings, and compare.

**Acceptance Scenarios**:

1. **Given** any two rows A and B of one step, **When** A is merged with B, and B with A, **Then** the results are equal, for counters, gauges and histograms, `last` included.
2. **Given** any three rows A, B and C of one step, **When** they are merged as (A + B) + C and as A + (B + C), **Then** the results are equal, for the three types, `last` included.
3. **Given** any set of samples, **When** they are added to one `Rows`, or split over several that are then merged, **Then** the results are equal.
4. **Given** two gauge cells whose last samples have the same time and the values 7 and 9, **When** they are merged in either order, **Then** the last value is 9.
5. **Given** two counter cells whose sums together exceed the largest 64-bit integer, **When** they are merged, **Then** the sum is the largest 64-bit integer. The same holds for the sum of a histogram.
6. **Given** the largest 64-bit integer, 1 and −1 as samples of a gauge, **When** they are folded in any order and grouping, **Then** the sum is the largest 64-bit integer.
7. **Given** rows of 1 minute and rows of 15 minutes, **When** one is merged into the other, **Then** the merge is refused with `ErrInvalidStep`, and neither changes.
8. **Given** B merged into A, **When** more samples are added to A or to B, **Then** the other does not change.

---

### User Story 3 - Coarsen rows to a longer step (Priority: P1)

A developer turns fine rows into coarse ones, for the next archive or for a chart, without losing anything but the position in time.

**Why this priority**: The Consolidator and the Reader must get the same result, whichever of them coarsens and whenever it does.

**Independent Test**: Coarsen the rows of [example.segment] and compare with [example.consolidated]; compare random rows coarsened before and after a merge.

**Acceptance Scenarios**:

1. **Given** the rows of [example.segment], with 98, 120 and 410 for `latency:query`, 3 requests and 1 error at 09:05, and 105 for `latency:query` and 1 request at 09:06, **When** they are coarsened to 15 minutes, **Then** there is one row, 09:00, with the cells of [example.consolidated]: 4 requests, 1 error, and `latency:query` with the count 4, the sum 733, the minimum 98, the maximum 410 and the buckets 52, 53, 55 and 69.
2. **Given** any two rows A and B of one step, **When** they are merged and then coarsened, or coarsened and then merged, **Then** the results are equal.
3. **Given** any rows, **When** they are coarsened from 1 minute to 15 minutes and then to 4 hours, or directly to 4 hours, **Then** the results are equal.
4. **Given** any rows, **When** they are coarsened, **Then** the original does not change, also when samples are added to the result.
5. **Given** any rows, **When** they are coarsened to their own step, **Then** the result is an equal copy.
6. **Given** rows of 1 minute, **When** they are coarsened to zero, to a negative step, to 30 seconds or to 90 seconds, **Then** each is refused with `ErrInvalidStep`.

---

### User Story 4 - Create rows with a valid step (Priority: P2)

A developer creates `Rows` for a step. A mistake is refused at once and not found later in stored data.

**Why this priority**: It protects the other stories, but has no value alone.

**Independent Test**: Create rows with valid and invalid steps.

**Acceptance Scenarios**:

1. **Given** the steps 1 second, 1 minute, 15 minutes and 4 hours, **When** rows are created with each, **Then** each succeeds and holds no cells.
2. **Given** the steps zero, −1 minute, 60 nanoseconds and 1.5 seconds, **When** rows are created with each, **Then** each is refused with `ErrInvalidStep`.

### Edge Cases

- **Merging rows into themselves** counts every cell twice. It neither fails nor hangs.
- **Merging empty rows** of the same step changes nothing.
- **`Rows` created without `NewRows`** (the zero value or nil) have no step: `Add` changes nothing, reading gives no cells, and `Merge` and `Coarsen` are refused with `ErrInvalidStep`, also when they are the argument of `Merge`. Nothing panics.
- **Two times in different time zones** that mean the same instant are the same time, for the row and for `last`.
- **A time far from the present**, such as the zero `time.Time` in year 1, has a row like any other. No time panics.
- **A gauge with a single negative value** has that value as its minimum, maximum and last; the maximum is not 0.
- **A gauge sum outside the 64-bit range** wraps around.
- **Two streams with one number and different types** cannot come from one schema. If they do meet in one `Rows`, they have separate cells, in the order counter, gauge, histogram, so the merge stays commutative and nothing is lost.
- **Duplicates**: the same rows merged twice count twice. Segment ids prevent that on read.

## Requirements *(mandatory)*

### Functional Requirements

**Rows and cells**

- **FR-001**: The root package MUST provide `Rows`, created by `NewRows` with a step. A step that is not a positive whole number of seconds MUST be refused.
- **FR-002**: `Rows` MUST hold one cell for each combination of row, stream and label. A sample without a label MUST have a cell apart from those of the labels, `other` included.
- **FR-003**: Rows MUST be aligned to the Unix epoch, for times before it as well, and MUST be labelled with the start of their interval ([storage.archives]).
- **FR-004**: The cell of a counter MUST hold the sum; that of a gauge the count, sum, minimum, maximum, last value and the time of the last sample; that of a histogram the count, sum, minimum, maximum and buckets ([model.stream-types]).

**Buckets**

- **FR-005**: The bucket of a value above zero MUST be exactly `floor(8 × log2 value)` for every 64-bit value, so a power of two opens its bucket and no rounding error moves a value to a neighbour.
- **FR-006**: The value 0 MUST have no bucket and MUST count in the count, sum, minimum and maximum.

**Add, Merge, Coarsen**

- **FR-007**: `Add` MUST fold a sample into the cell of its time, stream and label. An invalid sample MUST change nothing.
- **FR-008**: `Merge` MUST add all cells of another `Rows` of the same step to the receiver, and MUST be associative and commutative for every content. It MUST NOT change the other `Rows`.
- **FR-009**: `Coarsen` MUST return new `Rows` of a step that is a positive multiple of the present one, and MUST NOT change the receiver. Coarsening and merging MUST give the same result in either order, and coarsening in steps the same as coarsening at once.
- **FR-010**: Of two gauge samples, the later one MUST be the last, and of two at the same time the one with the larger value.
- **FR-011**: Counts, and the sums of counters and histograms, MUST stop at the largest 64-bit integer. The sum of a gauge MUST wrap around ([write.aggregation]).
- **FR-012**: A step that does not fit MUST be reported as `ErrInvalidStep`, which callers can match, and a refused operation MUST change nothing.
- **FR-013**: `Rows` MUST NOT share memory with another `Rows` after `Merge` or `Coarsen`.

**Reading**

- **FR-014**: The cells MUST be readable through one read-only iterator, in the order of row, stream number and label, the cell without a label first. Each entry MUST give the start of the row, the stream number, the label index if there is one, and a copy of the cell, with its type and the fields of FR-004.

**Quality**

- **FR-015**: No input that a consumer can construct may cause a panic.
- **FR-016**: The documentation MUST say that `Rows` are not safe for concurrent use while they change. The Recorder guards them with its own mutex ([write.recorder]).
- **FR-017**: A benchmark MUST cover `Add` and `Merge` and report allocations.

**Out of scope**: encoding of segments; removal of duplicates; percentiles, averages, rates and the other read functions; filling of gaps; counting of invalid samples, which the Recorder does.

### Key Entities

- **Rows**: cells of any number of streams at one step.
- **Row**: one interval of the length of the step, named by its start.
- **Cell**: what is known about one stream or label value in one row. Its content depends on the stream type.
- **Bucket**: the number of histogram samples in one range of values, identified by an index from 0 to 503.
- **Step**: the length of a row.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: For randomly generated content, no order and no grouping of folding, merging and coarsening changes any count, sum, minimum, maximum, last value or bucket.
- **SC-002**: The data of [example.segment], coarsened to 15 minutes, matches [example.consolidated] in every number.
- **SC-003**: Every 64-bit value above zero is in the bucket whose bounds contain it, including every power of two and the values next to it.
- **SC-004**: No input that a developer can pass makes the application crash.
- **SC-005**: The time and the allocations of adding a sample and of merging rows are measured and can be compared between versions.
- **SC-006**: Every acceptance scenario above has a passing test, and `task check` passes.

## Assumptions

**Decided by the maintainer** (questions.md, round 1)

- `Add` receives a `Sample`, not a `Stream` and a value (Q1). [write.aggregation] is amended.
- `NewRows`, `Merge` and `Coarsen` return errors, with the one exported error `ErrInvalidStep` (Q2). [write.aggregation] is amended.
- The cells are read through one read-only iterator, and the plan fixes its names (Q3).

**Decided by the amendments of this feature**

- **The value 0 has no bucket.** The number of zeros is the count minus the total of the buckets, so the segment format of [example.segment] does not change. Putting 0 into bucket 0 would mix it with the value 1.
- **A power of two opens its bucket.** The numbers of [example.segment] and [example.consolidated] allow both boundary rules, because none of their values is a power of two. The format decides: bucket indexes are plain varints, and the rule of OpenTelemetry would give the value 1 the index −1. The cost is that an exact power of two has an index one higher than in OpenTelemetry, which [model.stream-types] now states.
- **The larger value wins a tie of time.** It needs no further field in the cell, and for a gauge it agrees with the maximum.
- **Sums that cannot be negative stop at the limit; the sum of a gauge wraps.** Stopping is easy to recognise and keeps the sum encodable as a plain varint. For values of both signs it would make the result depend on the order, which wrapping does not.

**Chosen as conservative defaults**

- A step is a whole number of seconds. Every archive uses minutes or hours, and the rule catches `NewRows(60)`, which means 60 nanoseconds. It can be relaxed later without breaking callers.
- Coarsening to the same step is allowed and gives a copy, since 1 is a positive multiple.
- `Rows` without a step, nil included, are refused as a wrong step, because only one error is exported.
- `Rows` do not know the schema, so they do not check the number of a stream. A declaration that a schema would refuse keeps the number it was given.
- The type is part of the identity of a cell, so that two streams with one number cannot make the merge depend on the order.
- The terms and hot paths of this feature go into [arch.glossary] and [arch.nfr] by amendments of the plan, which fixes the remaining names. [arch.nfr] now says that every value of the package is immutable, which `Rows` are not.

**Found, but not changed here**

- The time of `last` is kept as precisely as it was given. [example.segment] does not state the unit in which a segment stores it. If the unit is coarser, two samples can tie after encoding that did not tie before. The issue that builds the segment codec must settle the precision so that the result stays independent of where the folding happens.
- [adapter.otel] says that histograms convert without loss. This holds for the counts; the index of an exact power of two differs by one. The issue that builds the adapter should repeat this in its documentation.
