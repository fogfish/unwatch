# Specification amendments

Append-only: `tars amend` writes each entry, `tars spec` and `tars lint` read the specification merged with them. Fold them into the specification (each rationale into its appendix), then empty this file down to this preamble.

<!-- amend F0002 write.aggregation -->
<!-- why: answers Q1 to Q3 of F0002: Add takes a Sample, steps are checked, cells are read by an iterator; the largest value wins between gauge samples of the same time -->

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
func (r *Rows) Add(sample Sample, at time.Time)              // sample → row
func (r *Rows) Merge(other *Rows) error                      // union, same step
func (r *Rows) Coarsen(step time.Duration) (*Rows, error)    // fine step → coarse step
```

**A row starts at a multiple of the step since the Unix epoch**, and is labelled with that start (section 6.3). A sample belongs to the row whose interval contains its time. Each label value has a cell of its own, and so has a sample without a label.

**`Add` ignores an invalid sample.** The caller checks `Valid` first and counts what it drops.

**A step that does not fit is an error, `ErrInvalidStep`.** A step must be positive, `Merge` needs two `Rows` of the same step, and `Coarsen` needs a multiple of the present step. A refused `Merge` leaves the receiver unchanged. `Coarsen` returns new `Rows` and never changes the receiver.

**The content of `Rows` is read through one read-only iterator over the cells**, in the order of row, stream number and label, where a cell without a label comes first. Each entry gives the start of the row, the stream number, the label index if there is one, and a copy of the cell.

**The merge is associative and commutative.** Folding in any order, at any place and in any grouping gives the same result. This property is what allows the queue to be optional and consolidation to be late. Two rules exist only to keep it:

- **`last` of a gauge is the sample with the latest time, and among samples of the same time the one with the largest value.** The cell therefore stores the time of its last sample. Neither the order of arrival nor the writer decides.
- **An addition that overflows wraps around** (section "Stream types").

The merge does not remove duplicates. Segment ids do that (section 6.1).

<!-- amend F0002 model.stream-types -->
<!-- why: the bucket of an exact power, of 1 and of 0; an overflowing addition wraps around, which keeps the merge associative -->

<a id="model.stream-types"></a>
### Stream types

| Type | RRDtool equivalent | Cell | Use |
| --- | --- | --- | --- |
| `Counter` | `ABSOLUTE` | sum | requests, errors, bytes |
| `Gauge` | `GAUGE` | sum, count, min, max, last | storage size, queue depth |
| `Histogram` | none | count, sum, min, max, buckets | latency with any percentile, such as p50, p99, p999 |

**Values are 64-bit integers in the declared unit**, such as milliseconds, bytes or items. Integers encode compactly and add up without rounding. A fraction needs a finer unit: microseconds, or per mille for a ratio. Counters and histograms accept values of zero or more; gauges may be negative.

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

**Bucket `i` holds the values greater than 2^(i/8) and at most 2^((i+1)/8).** A value that is an exact power therefore belongs to the lower bucket, as in OpenTelemetry: 2 is in bucket 7 and 1,024 in bucket 79. The bucket is exact for every value; 503 is the highest. Two values need a rule of their own, because a segment stores a bucket as an unsigned number:

- **The value 1 is in bucket 0**, and not in −1, where the formula puts it. No other integer falls into bucket 0, so nothing is mixed up. Bucket 0 corresponds to bucket −1 of an OpenTelemetry histogram of integers.
- **The value 0 has no logarithm and is in no bucket.** It counts in the count, sum, minimum and maximum. The number of zeros is the count minus the sum of all buckets, so a segment needs no field for it. It corresponds to the zero count of OpenTelemetry.

**An addition that overflows 64 bits wraps around**, as integers in Go do. This applies to sums, counts and buckets. A limit at the largest value would make the sum of a gauge depend on the order of its positive and negative values, and the merge would no longer be associative (section 5.1). With wrapping, a total that fits is always exact, even if a part of it did not fit. A total that does not fit is wrong, and nothing reports it when it happens; minimum, maximum and `last` stay correct. It takes, for example, more than 9,200 samples of a gauge of 1 PB in one row. A coarser unit avoids it.

<!-- amend F0002 arch.glossary -->
<!-- why: Principle II: the glossary names the terms and identifiers of the rows aggregation -->

<a id="arch.glossary"></a>
## Glossary

One concept has one name, in this document, in GoDoc and in the Go identifiers.

| Term | Definition | Go identifier |
| --- | --- | --- |
| namespace | The application that owns streams, given as a Go type. It is the first part of a URN | type parameter `N` |
| stream | One declared metric. A schema shows each declaration as an untyped stream | `CounterStream`, `GaugeStream`, `HistogramStream`; `Stream` and `Streams` in a schema |
| stream type | What the values of a stream mean, and so how they add up: counter, gauge or histogram | `StreamType`, `Stream.Type`, `Cell.Type` |
| counter | A stream of increments that are summed | `Counter`, `CounterStream`, `TypeCounter` |
| gauge | A stream of observed levels, which may be negative | `Gauge`, `GaugeStream`, `TypeGauge` |
| histogram | A stream of observed values from which any percentile is computed | `Histogram`, `HistogramStream`, `TypeHistogram` |
| number | The encoding of a stream inside a segment: positive, unique in its schema and never reused | `Stream.Number`, `Cell.Number` |
| URN | The identity of a stream or of a label value: `urn:{namespace}:{stream}` or `urn:{namespace}:{stream}:{label}` | `URN` |
| label | One of the declared values that split a stream. Each value is a stream of its own | `Labels` |
| other | The reserved label that every undeclared value resolves to | the text `other` |
| label index | The position of a label, stored in a segment. `other` has 0 and the declared labels follow from 1 | position in `Stream.Labels`, `Cell.Label` |
| unit | The unit of the values of a stream. Nothing is converted, and a stream without a unit counts items | `Unit`, `Item`, `Byte`, `Millisecond`, `Microsecond`, `PerMille` |
| heartbeat | How long the last value of a gauge is carried forward | `Heartbeat` |
| schema | The checked collection of the streams of an application, shared by its writers and readers | `Schema`, `NewSchema` |
| invalid schema | A collection of declarations that has a mistake, so no schema is built from it | `ErrInvalidSchema` |
| selection | A declaration together with one resolved label, ready to take a value | `With`; `CounterSelection`, `GaugeSelection`, `HistogramSelection` |
| sample | One value of one stream or label value, valid or invalid | `Sample`, `Value`, `Valid` |
| add | To make a sample of an increment of a counter; on rows, to fold a sample into its cell | `Add`, `Rows.Add` |
| observe | To make a sample of a level of a gauge, or of one observation of a histogram | `Observe` |
| step | The length of a row | argument of `NewRows` and `Coarsen` |
| invalid step | A step that is not positive, differs from the other rows, or is not a multiple of the present step | `ErrInvalidStep` |
| row | One interval of time, aligned to the Unix epoch and labelled with its start | `Cell.Row` |
| rows | The cells of any number of intervals at one step | `Rows`, `NewRows` |
| cell | The summary of all samples of one stream or label value in one row | `Cell`, `Rows.Cells` |
| sum, count, min, max | The total, the number, the smallest and the largest of the values in a cell | `Sum`, `Count`, `Min`, `Max` |
| last | The value of a gauge with the latest time in a cell; at equal times, the largest | `Last` |
| bucket | A numbered range of values of a histogram, with the number of samples in it | `Buckets` |
| merge | To add the cells of other rows of the same step | `Merge` |
| coarsen | To fold rows into rows of a longer step | `Coarsen` |
| database | The opaque name of the place where samples are kept, chosen by the application | `Database`, `DB` |

<!-- amend F0002 arch.nfr -->
<!-- why: Rows is the first type that changes in place; Add and Merge are the first hot paths -->

<a id="arch.nfr"></a>
## Non-functional requirements

- **Hot paths**: `Rows.Add`, which the Recorder calls for every sample, and `Rows.Merge`, which the Reader calls for every segment. Both have a benchmark that reports allocations.
- **Performance budget**: `Rows.Add` to a cell and bucket that already exist allocates no memory. No time budget is set.
- **Concurrency guarantees**: every value of package `unwatch` is immutable and safe for concurrent use, except `Rows`. `Rows` changes in place, and its user protects it with a lock, as the Recorder does (section 5.2). The package starts no goroutine and keeps no mutable package state.
- **Supported Go versions**: the two most recent releases, 1.26 and 1.27 today. The minimum in `go.mod` is `go 1.26`.
