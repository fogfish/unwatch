# Specification amendments

Append-only: `tars amend` writes each entry, `tars spec` and `tars lint` read the specification merged with them. Fold them into the specification (each rationale into its appendix), then empty this file down to this preamble.

<!-- amend F0002 write.aggregation -->
<!-- why: answers Q1 and Q2 of F0002: Add takes a sample, a wrong step is an error; the tie of two gauge samples; the overflow of a sum -->

<a id="write.aggregation"></a>
### 5.1 One aggregation, four places

Aggregation is the core of the design, and it is one reusable piece of code. Direct mode has no separate aggregator *function*, but the Recorder aggregates in both modes.

| Place | Folds | Into | Triggered by |
| --- | --- | --- | --- |
| Recorder | samples of one environment | 1-minute rows | flush interval |
| Aggregator λ (queue mode) | segments of many environments | one segment per database and page | SQS batching window |
| Consolidator λ | one expired chunk | rows of the next archive | TTL deletion |
| Reader | every segment in the range | rows of the requested step | query |

```go
// Rows holds cells keyed by (row, stream) at one step.
func NewRows(step time.Duration) (*Rows, error)
func (r *Rows) Add(sample Sample, at time.Time)            // sample → row
func (r *Rows) Merge(other *Rows) error                    // union, same step
func (r *Rows) Coarsen(step time.Duration) (*Rows, error)  // fine step → coarse step
```

**A sample names its cell.** It carries the stream and the resolved label, and each label value is a stream of its own (section 8), so `latency:query`, `latency:mutate` and `latency` without a label have separate cells. An invalid sample changes nothing; the caller checks `Valid` and counts it.

**Rows are aligned to the Unix epoch.** A sample at time `t` belongs to the row that starts at `floor(t / step) × step`, also before 1970, and the row is labelled with that start (section 6.3).

**A step that does not fit is an error**, `ErrInvalidStep`, and changes nothing:

- `NewRows` needs a positive whole number of seconds;
- `Merge` needs two `Rows` of the same step;
- `Coarsen` needs a positive multiple of the present step. The same step gives a copy.

`Merge` changes only its receiver, and `Coarsen` changes neither. The results share no memory with their sources. The cells can be read, in the order of row, stream number and label, but not changed from outside.

**The merge is associative and commutative.** Folding in any order, at any place and in any grouping gives the same result. This property is what allows the queue to be optional and consolidation to be late. Three rules make it hold for every value:

- **`last` of a gauge**: the cell stores the time of its last sample, and the later one wins. Of two samples with the same time, the larger value wins.
- **Counts, and the sums of counters and histograms, stop at the largest 64-bit integer.** They are never negative, so the result is the smaller of the true total and that limit, in any order. A total at the limit means "at least this much".
- **The sum of a gauge wraps around**, as Go integers do, because its values may be negative. A sum that stopped at a limit would then depend on the order. With wrapping, the result is exact whenever the true total fits into 64 bits, even if a partial sum did not.

The merge does not remove duplicates. Segment ids do that (section 6.1).

<!-- amend F0002 model.stream-types -->
<!-- why: the bucket of the value 0; the bucket boundary of an exact power, with indexes that a plain varint of example.segment can store -->

<a id="model.stream-types"></a>
### Stream types

| Type | RRDtool equivalent | Cell | Use |
| --- | --- | --- | --- |
| `Counter` | `ABSOLUTE` | sum | requests, errors, bytes |
| `Gauge` | `GAUGE` | sum, count, min, max, last | storage size, queue depth |
| `Histogram` | none | count, sum, min, max, buckets | latency with any percentile, such as p50, p99, p999 |

**Values are 64-bit integers in the declared unit**, such as milliseconds, bytes or items. Integers encode compactly and add up without rounding. A fraction needs a finer unit: microseconds, or per mille for a ratio. Counters and histograms accept values of zero or more; gauges may be negative. Section 5.1 says what a sum does when it exceeds 64 bits.

**`Add` makes a sample of a counter, `Observe` one of a gauge or a histogram.** The value is already in the declared unit; nothing is converted.

**A negative value on a counter or a histogram makes an invalid sample.** Making it neither fails nor panics, and the value is not changed to zero, because a zero would still count as a sample of a histogram. The Recorder drops an invalid sample and counts it in a self-metric, as it does a sample without a database (section 5.7). A quantity that can go down is a gauge.

**Rates are computed on read, never recorded.** RPS is a count divided by the step, and throughput is a byte sum divided by the step. A histogram already contains the count and the sum, so it needs no counter beside it.

| To observe | Declare | Read as |
| --- | --- | --- |
| Latency and RPS of an operation | one `Histogram` in ms, label `op` | percentile, average, rate |
| Objects returned by an operation | `Histogram` in items, label `op` | percentile, average, rate of the sum |
| Bytes read or written, throughput | `Counter` in bytes | sum, rate |
| Lag of asynchronous work | `Histogram` in ms, recorded when an item is processed | percentile, max |
| Objects or bytes stored | `Gauge` in items or bytes | last, max |
| Explain plan | its numbers, such as rows scanned, as a `Histogram`, label `op` | percentile |

A lag recorded on processing goes silent when processing stops. Watch the age of the oldest queued item as well.

**The database is permanent; the environment that reports to it is not.** A stream belongs to the database and continues across every environment that ever serves it. What decides the type is where the running total lives:

| Running total | Declare | How it works |
| --- | --- | --- |
| Nowhere: each environment sees only its own calls | `Counter` | Environments record increments, and Unwatch adds them up |
| In durable state of the observed system, such as a transaction number | `Gauge` | Any environment reads the same total. The rate is the difference between rows, computed on read, as RRDtool's `COUNTER` and `DERIVE` do. A decrease is treated as a reset |
| In the memory of one environment | `Counter` | The process converts it to increments, because the total dies with the environment |

- A total over a period is the sum of its increments, for as far back as retention reaches. A lifetime total must come from durable state, recorded as a gauge.
- Histogram buckets grow by 2^(1/8), about 9 %, so a percentile is within about 5 %. This is the OpenTelemetry exponential histogram at scale 3, so the two convert directly. Histograms add up across writers and time; percentiles do not.
- Buckets are stored, not percentiles, so any percentile can be computed on read, including from data already recorded (section 7.1).

**Bucket `k` holds the values from 2^(k/8) up to, but not including, 2^((k+1)/8).** The index of a value `v` above zero is therefore `floor(8 × log2 v)`, computed exactly: 1 is in bucket 0, 2 in bucket 8, 64 in bucket 48, and the largest 64-bit integer in bucket 503. An index is never negative, so a segment stores it as a plain varint (section A.4).

**A power of two is the only integer that lies on a boundary**, and it opens its bucket. OpenTelemetry closes the bucket below with it, so there a power of two has an index one lower. A conversion keeps the indexes and ignores this difference, which is within the width of a bucket. Following OpenTelemetry here would give the value 1 the index −1, which the segment cannot store.

**The value 0 has no bucket**, because it has no logarithm. It counts in the count, the sum, the minimum and the maximum of the cell. The number of zeros is the count minus the total of all buckets, so it needs no field in a segment. It corresponds to the zero count of OpenTelemetry.

<!-- amend F0002 model.stream-types -->
<!-- why: the bucket of the value 0; the bucket boundary of an exact power, with indexes that a plain varint of example.segment can store; the conversion of index -1 -->

<a id="model.stream-types"></a>
### Stream types

| Type | RRDtool equivalent | Cell | Use |
| --- | --- | --- | --- |
| `Counter` | `ABSOLUTE` | sum | requests, errors, bytes |
| `Gauge` | `GAUGE` | sum, count, min, max, last | storage size, queue depth |
| `Histogram` | none | count, sum, min, max, buckets | latency with any percentile, such as p50, p99, p999 |

**Values are 64-bit integers in the declared unit**, such as milliseconds, bytes or items. Integers encode compactly and add up without rounding. A fraction needs a finer unit: microseconds, or per mille for a ratio. Counters and histograms accept values of zero or more; gauges may be negative. Section 5.1 says what a sum does when it exceeds 64 bits.

**`Add` makes a sample of a counter, `Observe` one of a gauge or a histogram.** The value is already in the declared unit; nothing is converted.

**A negative value on a counter or a histogram makes an invalid sample.** Making it neither fails nor panics, and the value is not changed to zero, because a zero would still count as a sample of a histogram. The Recorder drops an invalid sample and counts it in a self-metric, as it does a sample without a database (section 5.7). A quantity that can go down is a gauge.

**Rates are computed on read, never recorded.** RPS is a count divided by the step, and throughput is a byte sum divided by the step. A histogram already contains the count and the sum, so it needs no counter beside it.

| To observe | Declare | Read as |
| --- | --- | --- |
| Latency and RPS of an operation | one `Histogram` in ms, label `op` | percentile, average, rate |
| Objects returned by an operation | `Histogram` in items, label `op` | percentile, average, rate of the sum |
| Bytes read or written, throughput | `Counter` in bytes | sum, rate |
| Lag of asynchronous work | `Histogram` in ms, recorded when an item is processed | percentile, max |
| Objects or bytes stored | `Gauge` in items or bytes | last, max |
| Explain plan | its numbers, such as rows scanned, as a `Histogram`, label `op` | percentile |

A lag recorded on processing goes silent when processing stops. Watch the age of the oldest queued item as well.

**The database is permanent; the environment that reports to it is not.** A stream belongs to the database and continues across every environment that ever serves it. What decides the type is where the running total lives:

| Running total | Declare | How it works |
| --- | --- | --- |
| Nowhere: each environment sees only its own calls | `Counter` | Environments record increments, and Unwatch adds them up |
| In durable state of the observed system, such as a transaction number | `Gauge` | Any environment reads the same total. The rate is the difference between rows, computed on read, as RRDtool's `COUNTER` and `DERIVE` do. A decrease is treated as a reset |
| In the memory of one environment | `Counter` | The process converts it to increments, because the total dies with the environment |

- A total over a period is the sum of its increments, for as far back as retention reaches. A lifetime total must come from durable state, recorded as a gauge.
- Histogram buckets grow by 2^(1/8), about 9 %, so a percentile is within about 5 %. This is the OpenTelemetry exponential histogram at scale 3, so the two convert directly. Histograms add up across writers and time; percentiles do not.
- Buckets are stored, not percentiles, so any percentile can be computed on read, including from data already recorded (section 7.1).

**Bucket `k` holds the values from 2^(k/8) up to, but not including, 2^((k+1)/8).** The index of a value `v` above zero is therefore `floor(8 × log2 v)`, computed exactly: 1 is in bucket 0, 2 in bucket 8, 64 in bucket 48, and the largest 64-bit integer in bucket 503. An index is never negative, so a segment stores it as a plain varint (section A.4).

**A power of two is the only integer that lies on a boundary**, and it opens its bucket. OpenTelemetry closes the bucket below with it, so there a power of two has an index one lower. A conversion keeps the indexes, except that −1 becomes 0, and accepts this difference of one bucket. Following OpenTelemetry here would give the value 1 the index −1, which the segment cannot store.

**The value 0 has no bucket**, because it has no logarithm. It counts in the count, the sum, the minimum and the maximum of the cell. The number of zeros is the count minus the total of all buckets, so it needs no field in a segment. This holds until a count reaches the limit of section 5.1, which real samples never do. It corresponds to the zero count of OpenTelemetry.
