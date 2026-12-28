# Feature Specification: Rows Aggregation

**Feature Branch**: `002-rows-aggregation`

**Created**: 2026-12-28

**Status**: Draft

**Input**: Issue F0002, "Rows aggregation": one tested aggregation serves every place that folds metrics, so counts, averages and percentiles agree everywhere.

**Normative source**: [write.aggregation] and [model.stream-types], both amended by this feature; [storage.archives], [example.consolidated], [example.segment] and [arch.decisions]. Where this document and a block differ, the block wins.

The users of this feature are the parts of Unwatch that fold metrics: the Recorder, the aggregator, the Consolidator and the Reader ([write.aggregation]), and the Go developers who build them. The names `Rows`, `NewRows`, `Add`, `Merge`, `Coarsen` and `ErrInvalidStep` come from the amended block, so they are requirements and not design.

## User Scenarios & Testing *(mandatory)*

The scenarios use the streams of [schema.streams]: `requests` (counter, 1), `errors` (counter, 2), `latency` (histogram, 3, labels `query` and `mutate`) and `storage` (gauge, 4). Times are UTC on 2026-12-28.

"The example rows" are the content of the segment in [example.segment], at a step of 1 minute:

| Row | Samples |
| --- | --- |
| 09:05 | `requests` 3 times 1; `errors` 1; `latency:query` 98, 120 and 410 |
| 09:06 | `requests` 1; `latency:query` 105 |

### User Story 1 - Fold samples into rows (Priority: P1)

A recorder adds samples with their times. It gets one cell for each row and stream, which summarises all samples of that interval.

**Why this priority**: Every other operation works on these cells.

**Independent Test**: Add the samples of the example rows, read the cells back, and compare them with [example.segment].

**Acceptance Scenarios**:

1. **Given** empty rows at a step of 1 minute, **When** the samples of the example rows are added at any second within their minutes, **Then** the rows hold exactly five cells: at 09:05 `requests` with sum 3, `errors` with sum 1 and `latency:query` with count 3, sum 628, minimum 98 and maximum 410; at 09:06 `requests` with sum 1 and `latency:query` with count 1, sum 105, minimum 105 and maximum 105.
2. **Given** a step of 1 minute, **When** samples are added at 09:05:00 and at the last nanosecond before 09:06:00, **Then** both are in the row labelled 09:05, and a sample at 09:06:00 is in the row labelled 09:06.
3. **Given** a step of 7 days, **When** a sample is added at 09:05 on Monday 2026-12-28, **Then** its row is labelled 2026-12-24 00:00, a multiple of the step since the Unix epoch.
4. **Given** a step of 1 minute, **When** a sample is added at 23:59:30 on 1969-12-31, before the epoch, **Then** its row is labelled 23:59 of that day.
5. **Given** `latency`, **When** one sample each is added with the label `query`, with `mutate`, with an undeclared label and without a label, all in one minute, **Then** there are four cells: without a label, and with the label indexes 0, 1 and 2.
6. **Given** `storage`, **When** −5 is added at 09:05:10, 20 at 09:05:30 and 7 at 09:05:20, **Then** the cell has count 3, sum 22, minimum −5, maximum 20, and last 20 with the time 09:05:30.
7. **Given** any rows, **When** an invalid sample is added, such as −1 on a counter, **Then** the rows are unchanged.

---

### User Story 2 - Place values in histogram buckets (Priority: P1)

A histogram cell keeps its samples in exponential buckets, from which any percentile can be computed later.

**Why this priority**: Buckets are written into stored segments. A value in the wrong bucket cannot be corrected afterwards.

**Independent Test**: Add single values to a histogram and compare the buckets with the expected indexes.

**Acceptance Scenarios**:

1. **Given** a histogram, **When** 98, 105, 120 and 410 are added in one row, **Then** the buckets 52, 53, 55 and 69 hold one sample each, and no other bucket exists.
2. **Given** a histogram, **When** the exact powers 1, 2, 4 and 1,024 are added, **Then** they are in the buckets 0, 7, 15 and 79; and 3 and 1,025 are in the buckets 12 and 80.
3. **Given** a histogram, **When** 0 is added twice and 5 once, **Then** the count is 3, the sum 5, the minimum 0 and the maximum 5, and the buckets hold one sample in total, so two samples are zeros.
4. **Given** a histogram, **When** the largest 64-bit value is added, **Then** it is in bucket 503.
5. **Given** any two values of 1 or more, **When** both are added, **Then** the bucket of the larger is not below that of the smaller.

---

### User Story 3 - Merge rows of many writers (Priority: P1)

An aggregator or a reader merges the rows of many environments. The result does not depend on the order or the grouping.

**Why this priority**: [write.aggregation] rests on this property: it makes the queue optional and lets consolidation be late.

**Independent Test**: Split generated samples over several rows, merge them in different orders and groupings, and compare the results.

**Acceptance Scenarios**:

1. **Given** two rows of the same step, **When** one is merged into the other, **Then** the result equals the rows to which all samples were added directly, and the merged-in rows are unchanged.
2. **Given** any rows A and B with counters, gauges and histograms, **When** A is merged with B, and B with A, **Then** the results are equal, `last` of every gauge and its time included.
3. **Given** any rows A, B and C, **When** (A with B) is merged with C, and A with (B with C), **Then** the results are equal, `last` of every gauge and its time included.
4. **Given** two rows with gauge samples 10 and 30 at the same time, **When** they are merged in either order, **Then** last is 30.
5. **Given** rows of 1 minute and rows of 15 minutes, **When** they are merged, **Then** it is refused with `ErrInvalidStep`, and both are unchanged.
6. **Given** sums whose total does not fit into 64 bits, **When** they are merged, **Then** the sum wraps around, nothing fails, and scenarios 2 and 3 still hold.
7. **Given** gauge samples of the largest 64-bit value, 1 and −1, **When** they are merged in any grouping, **Then** the sum is the largest 64-bit value.
8. **Given** merged rows, **When** more samples are added to one of the two, **Then** the other does not change.

---

### User Story 4 - Coarsen rows to a longer step (Priority: P1)

A consolidator or a reader folds fine rows into rows of a longer step. Only the position in time becomes coarser.

**Why this priority**: Long retention and long queries depend on it, and it must agree with the merge.

**Independent Test**: Coarsen the example rows to 15 minutes and compare them with [example.consolidated].

**Acceptance Scenarios**:

1. **Given** the example rows, **When** they are coarsened to 15 minutes, **Then** there is one row, labelled 09:00, with three cells: `requests` with sum 4, `errors` with sum 1, and `latency:query` with count 4, sum 733, minimum 98, maximum 410 and one sample in each of the buckets 52, 53, 55 and 69.
2. **Given** any rows A and B of one step and a multiple of that step, **When** they are merged and then coarsened, and coarsened and then merged, **Then** the results are equal.
3. **Given** any rows and the steps 15 minutes and 4 hours, **When** they are coarsened to the first and then to the second, and directly to the second, **Then** the results are equal.
4. **Given** gauge samples in several fine rows, **When** they are coarsened, **Then** last is the latest sample and keeps its own time.
5. **Given** rows of 15 minutes, **When** they are coarsened to 20 minutes, 1 minute, zero or a negative step, **Then** it is refused with `ErrInvalidStep`.
6. **Given** any rows, **When** they are coarsened, also to their own step, **Then** the original is unchanged, and samples added later to one do not appear in the other.

---

### User Story 5 - Create rows and read their cells (Priority: P2)

A developer creates rows at a step and reads their cells in a fixed order, without being able to change them.

**Why this priority**: The other stories are proved through it, but it adds no aggregation of its own.

**Independent Test**: Create rows, add samples in random order, and read the cells twice.

**Acceptance Scenarios**:

1. **Given** a step of zero or a negative step, **When** rows are created, **Then** it is refused with `ErrInvalidStep`.
2. **Given** a new `Rows`, **When** its cells are read, **Then** there are none.
3. **Given** samples added in any order, **When** the cells are read, **Then** they come in the order of row, stream number and label, with the cell without a label first. Each has the start of its row, its stream number, its label index if it has one, its type, and the fields that [model.stream-types] lists for that type; a gauge also has the time of its last sample.
4. **Given** a cell that was read, **When** the reader changes anything it received, buckets included, **Then** the rows are unchanged.

### Edge Cases

- **A missing row** stays missing: neither merge nor coarsening creates cells without samples, because [storage.archives] gives gaps a meaning on read.
- **A gauge that was never observed as zero** does not report zero as its minimum, maximum or last. The first sample sets all three.
- **A counter to which only zeros were added** has a cell with sum 0, which differs from no cell.
- **Times in different time zones** that name the same instant are equal, both for rows and for `last`.
- **Two gauge samples with equal time and value** change count and sum, and `last` stays the same.
- **Merging rows into themselves** doubles every sum and count, and is safe.
- **Rows without cells** are the neutral element of a merge.
- **A nil or zero-value `Rows`** has no step. `Merge` and `Coarsen` refuse it with `ErrInvalidStep`, as receiver or as argument; `Add` changes nothing; reading gives no cells. Nothing panics.
- **One number used for streams of two types** is a mistake that a schema refuses, but `Rows` sees no schema. The cells stay apart by type, so no value is misread and the merge stays commutative.
- **A row of duplicate segments** counts twice. The merge does not remove duplicates.
- **Concurrent use**: writers that share one `Rows` under a lock get the same cells as one writer. A cell that was read may be used by any number of goroutines without the lock, also while its `Rows` changes.

## Requirements *(mandatory)*

### Functional Requirements

**Rows**

- **FR-001**: The root package MUST provide `Rows`, which holds cells keyed by row and stream at one step. Each label value, and a stream without a label, MUST have its own cell ([schema.streams]).
- **FR-002**: `NewRows` MUST create empty rows at any positive step, and MUST return `ErrInvalidStep` for any other.
- **FR-003**: A row MUST start at a multiple of the step since the Unix epoch, before the epoch as well as after it, and MUST be labelled with that start ([storage.archives]).
- **FR-004**: `Add(sample, at)` MUST fold a valid sample into the cell of its stream and label in the row that contains `at`. An invalid sample MUST change nothing.

**Cells**

- **FR-005**: The cells MUST keep the fields that [model.stream-types] lists: a counter its sum; a gauge its sum, count, minimum, maximum and last; a histogram its count, sum, minimum, maximum and buckets.
- **FR-006**: A gauge cell MUST keep the time of its last sample. The latest time MUST win; at the same time the largest value MUST win.
- **FR-007**: A positive histogram value MUST be counted in the bucket that [model.stream-types] defines, exactly for every 64-bit value: an exact power in the lower bucket, and 1 in bucket 0.
- **FR-008**: The value 0 MUST be in no bucket, and MUST count in the count, sum, minimum and maximum. The number of zeros MUST be the count minus the sum of all buckets.
- **FR-009**: Every addition that overflows 64 bits MUST wrap around, without an error or a panic.

**Merge and coarsening**

- **FR-010**: `Merge` MUST add the cells of other rows of the same step to the receiver, and MUST leave the other rows unchanged. It MUST return `ErrInvalidStep` when the steps differ, and then leave the receiver unchanged.
- **FR-011**: `Merge` MUST be associative and commutative for all three cell types, also when sums overflow and when gauge samples have equal times.
- **FR-012**: `Coarsen` MUST return new rows at a positive multiple of the present step, its own step included, and MUST leave the receiver unchanged. It MUST return `ErrInvalidStep` for any other step.
- **FR-013**: Coarsening MUST commute with merging, and coarsening in two steps MUST equal coarsening in one.
- **FR-014**: After `Merge` and `Coarsen`, no two `Rows` may share data that a later call can change.

**Reading and use**

- **FR-015**: `Rows` MUST offer one read-only iterator over its cells, in the order of row, stream number and label. Each entry MUST give the start of the row, the stream number, the label index if there is one, and a copy of the cell with its type and fields.
- **FR-016**: `ErrInvalidStep` MUST be the only exported error of this feature, and callers MUST be able to match it. No input that a caller can construct may cause a panic.
- **FR-017**: The documentation MUST say that `Rows` changes in place and is not safe for concurrent use without a lock, as [write.recorder] holds one, and that a cell that was read is safe for concurrent use.
- **FR-018**: Benchmarks MUST cover `Add` and `Merge` and report allocations.

**Out of scope**: the encoding of segments; the removal of duplicates, which segment ids do on read; percentiles and the other read functions; counting invalid samples, which the caller does; memory limits, which belong to the Recorder.

### Key Entities

- **Rows**: the cells of one or more intervals at one step.
- **Row**: one interval of time, aligned to the Unix epoch and labelled with its start.
- **Cell**: the summary of all samples of one stream, or one of its label values, in one row. Its fields depend on the type of the stream.
- **Bucket**: a numbered range of values of a histogram with the number of samples in it. Each range is about 9 % wider than the one before.
- **Step**: the length of a row.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: The same samples give the same cells whatever the number of writers and the order and grouping in which they are folded, for all generated cases of all three types.
- **SC-002**: Folding to a long step gives the same cells whether it is done before or after merging, and in one stage or two, for all generated cases.
- **SC-003**: The published example is reproduced exactly: four samples, sum 733, minimum 98, maximum 410, and the buckets 52, 53, 55 and 69.
- **SC-004**: Count, sum, minimum and maximum lose no precision in any fold, as long as the total fits into 64 bits.
- **SC-005**: No input makes the application crash, and every step that does not fit is reported and changes nothing.
- **SC-006**: The cost of adding a sample and of merging rows is measured by repeatable benchmarks, so that a later change can be compared.
- **SC-007**: Every acceptance scenario above has a passing test, and `task check` passes.

## Assumptions

**Decided by the maintainer** (questions of 2026-12-28)

- `Add` takes a `Sample`, which already carries the resolved label. [write.aggregation] is amended.
- `NewRows`, `Merge` and `Coarsen` return errors, with the one exported error `ErrInvalidStep`.
- The content is read through one exported read-only iterator. The plan fixes its name and those of the cell's fields.

**Decided by the amendments of this feature**

- **Exact powers go to the lower bucket.** This is the OpenTelemetry rule, and [model.stream-types] promises a direct conversion. The samples of [example.segment] lie on no boundary, so either side agrees with them.
- **The value 1 is in bucket 0.** The OpenTelemetry rule gives −1, but [example.segment] writes the first bucket as an unsigned number (`34` for 52), which leaves no room for a negative one. No other integer falls into bucket 0, so the conversion stays exact.
- **The value 0 is in no bucket.** Its number follows from the count and the buckets, so the payload of [example.segment] stays as it is.
- **The larger value wins between gauge samples of the same time.** It needs no further data in the cell and does not depend on the order. There is no better reason to prefer it over the smaller one.
- **Overflow wraps around.** A limit at the largest value is not associative when values may be negative, and an error would make `Add` and `Merge` fail in the middle of a fold. One rule serves all three types.

**Chosen as conservative defaults**

- `NewRows` accepts every positive step. That steps divide pages is a rule of the configuration ([config.retention]).
- Coarsening to the present step is allowed and gives a copy, because one is a multiple. A caller then needs no special case.
- The time of the last gauge sample is kept as given, without rounding.
- The iterator breaks a tie between cells of one row, number and label by type, so that its order is fixed even for the mistake described under Edge Cases.
- `Add` does not check the number of a stream, because `NewSchema` does.
- What is out of scope gets no function that returns a "not implemented" error, although the instruction of the task step asked for one: it would extend the API that the maintainer's answers fix. The documentation names it as not implemented, as in F0001.
- [write.aggregation] and [model.stream-types] are amended in this step. The plan adds the new terms to [arch.glossary], and amends [arch.nfr], which still says that every value of the package is immutable.

**Found, but not changed here**

- [example.segment] does not say in which unit the time of `last` is stored. If F0003 chose a unit coarser than the cell keeps, rows would differ after decoding, and two samples could gain equal times only in some orders of folding. F0003 must store the time exactly, or round it where the sample is added.
- A sum that wrapped around can be negative for a counter or a histogram, and the distance between a gauge's minimum and maximum may not fit into a signed 64-bit integer. The codec of F0003 must carry both.
