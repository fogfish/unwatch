# Specification amendments

Append-only: `tars amend` writes each entry, `tars spec` and `tars lint` read the specification merged with them. Fold them into the specification (each rationale into its appendix), then empty this file down to this preamble.

<!-- amend F0007 arch.glossary -->
<!-- why: Principle II: the glossary names the terms and identifiers of the Reader -->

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
| step | The length of a row | argument of `NewRows`, `Coarsen` and `Decode`; `Archive.Step` |
| invalid step | A step that is not positive, differs from the other rows, or is not a multiple of the present step | `ErrInvalidStep` |
| row | One interval of time, aligned to the Unix epoch and labelled with its start. A slot counts it from 0 within its page | `Cell.Row`, `Slot.Row` |
| rows | The cells of any number of intervals at one step | `Rows`, `NewRows` |
| cell | The summary of all samples of one stream or label value in one row | `Cell`, `Rows.Cells` |
| sum, count, min, max | The total, the number, the smallest and the largest of the values in a cell | `Sum`, `Count`, `Min`, `Max` |
| last | The value of a gauge with the latest time in a cell; at equal times, the largest | `Last` |
| bucket | A numbered range of values of a histogram, with the number of samples in it | `Buckets` |
| merge | To add the cells of other rows of the same step | `Merge` |
| coarsen | To fold rows into rows of a longer step | `Coarsen` |
| segment | The cells of one page as a versioned binary record, written once and never changed | result of `Encode` |
| page start | The time that the first row of a segment is relative to. The segment does not store it | argument of `Encode` and `Decode` |
| invalid page | Rows and a page start that do not fit together: no rows, a row before the page, or a start that is not a multiple of the step | `ErrInvalidPage` |
| encode | To write rows as a segment | `Schema.Encode` |
| decode | To read a segment into new rows, completely or not at all | `Schema.Decode` |
| version | The first field of a segment, which names its format | `ErrUnknownVersion` for one that this release does not read |
| unknown stream | A stream of a cell that the schema does not have | `ErrUnknownStream` |
| malformed segment | Bytes that no encoder writes | `ErrMalformedSegment` |
| database | The opaque name of the place where samples are kept, chosen by the application | `Database`, `DB`, `Database.String` |
| configuration | The settings of a whole deployment: how fresh the data is, how late a sample may be, where a flush goes, and the archives. A field that is zero takes its default | `Config` |
| sink | Where a flush goes: to the store itself, or to a queue, which is not implemented yet | `Sink`, `Direct`, `Queue` |
| flush interval | How old the oldest sample may grow before a flush. "Every invocation", written `W` = 0, flushes each time | `Config.FlushInterval`, `EveryInvocation` |
| flush timeout | How long a flush may take to send its data before it keeps it for the next invocation | `Config.FlushTimeout` |
| window | How long a queue collects messages before they are aggregated, in queue mode | `Config.Window` |
| late limit | How late a sample may be | `Config.LateLimit` |
| effective settings | A configuration that is checked, with every default filled in | `Config.Resolve` |
| invalid config | A configuration or an archive with a mistake, so nothing is derived from it | `ErrInvalidConfig` |
| not implemented | A setting that this release does not provide | `ErrNotImplemented` |
| archive | One resolution of the history, with an id, a step, a page span and a retention | `Archive`, `Config.Archives`, `Archive.ID`, `Chunk.Archive` |
| page | One page span of time in one archive, aligned to the Unix epoch | `Archive.Page` for its span |
| page number | The number of page spans from the Unix epoch to the start of a page | `Slot.Page`, `Chunk.Page` |
| retention | How long a page is kept after its end | `Archive.Retention` |
| slot | The place of a time in an archive: its page number, row and expiry | `Slot`, `Archive.At` |
| chunk | A numbered part of a page, from 0 to 1295. It is stored as one item, which holds its segments and its expiry | argument of `Slot.SortKey`; `Slot.Key`, `Chunk`, `NewChunk`, `Chunk.Number`, `Chunk.Segments` |
| sort key | The text under which a chunk of a page is stored: archive id, page number and chunk | `Slot.SortKey`, `PageKey.SortKey`, `Chunk.SortKey` |
| expiry | The time after which a page may be deleted: its end plus the retention | `Slot.Expiry`, `PageKey.Expiry`, `Chunk.Expiry` |
| out of range | A time or a chunk that does not fit into a sort key | `ErrOutOfRange` |
| store | What keeps segments and returns them by database, archive and time | `Store` |
| DynamoDB store | The store that keeps each chunk as one item of a DynamoDB table | `ddb.Store`, `ddb.New` |
| append | To add a segment to a chunk under its segment id and to set the expiry of the chunk | `Store.Append` |
| range | To read the chunks of one archive of a database, from the page of one time to the page of another | `Store.Range` |
| size | The bytes of the names and values of a stored chunk | result of `Store.Append` |
| page key | Where a segment is written: a database, a page of an archive, a chunk number and the expiry of the page | `PageKey`, `Slot.Key`, `PageKey.Database` |
| segment id | The name of a segment inside its chunk, 7 or 8 characters of `0-9a-z`, fixed before the first attempt to write it | `SegmentID`, `NewSegmentID`, `SegmentID.String` |
| invalid key | A page key or a segment id that cannot address a segment | `ErrInvalidKey` |
| malformed chunk | A stored item that the store does not write, such as one with a damaged sort key or without an expiry | `ErrMalformedChunk` |
| recorder | What holds the samples of one environment in memory and sends them to a sink | `Recorder`, `NewRecorder` |
| record | To fold samples into the rows of the databases of a request, without access to the store | `Recorder.Record` |
| flush | To send what a recorder holds to its sink: what is due, everything on every invocation, or everything | `Recorder.FlushIfDue`, `Recorder.FlushIfEveryCall`, `Recorder.Flush` |
| binding | The databases that a request records into, carried by its context | `WithDatabase` |
| default database | The database of the samples of a request that is not bound to one | `Config.DefaultDatabase` |
| sender | What a sink implements: it delivers segments and returns those that did not arrive | `Sender`, `Sender.Send` |
| delivery | A segment on its way to a page, with its database, slot, page key and segment id | `Delivery`, `Delivery.Database`, `Delivery.Slot`, `Delivery.Segment`, `Delivery.Key`, `Delivery.ID` |
| kept segment | A delivery that did not arrive, which is sent again unchanged | result of `Sender.Send` |
| self-metrics | The counts of what a recorder dropped, by reason: invalid, undeclared and unbound samples, late and overflow rows | `Drops`, `Recorder.Drops`, `Drops.Invalid`, `Drops.Undeclared`, `Drops.Unbound`, `Drops.Late`, `Drops.Overflow` |
| memory cap | The most rows that wait in a recorder to be sent | `Config.MemoryCap` |
| clock | What tells a recorder, a sink and a reader the time | `Config.Clock` |
| direct sink | The sink that writes each segment to a store with one append | `direct.Sink`, `direct.New`, `direct.Sink.Send` |
| environment name | The text that tells the writers of one page apart, such as the log stream name | argument of `direct.New` |
| flush counter | The number that a direct sink raises for each flush. A segment id is calculated from it and the environment name | unexported, in `direct.Sink` |
| reader | What reads the series of a database from a store. It never writes | `Reader`, `NewReader` |
| query | What one series is asked with: a stream or a label, a function, a range of time and the largest number of points | `Query`, `Query.Stream`, `Query.Func`, `Query.From`, `Query.To`, `Query.MaxPoints` |
| fetch | To read one series of a database | `Reader.Fetch` |
| function | What a point shows of the samples of its interval. It applies to some stream types only | `Func`, `Rate`, `Sum`, `Average`, `Min`, `Max`, `Last` |
| percentile | The value that the share `q`, from 0 to 1, of the samples of a histogram does not exceed, estimated from its buckets | `Quantile`, `P50`, `P99`, `P999` |
| point | The value of one interval of time, with its start, the number of samples behind it and whether it is known | `Point`, `Point.Time`, `Point.Value`, `Point.Count`, `Point.Known` |
| series | The points of one stream and one function, one for each interval of the range, in ascending order of time | result of `Reader.Fetch` and `Snapshot.Series` |
| snapshot | What one read of a database returned for a range. Every series of the range is taken from it without access to the store | `Snapshot`, `Reader.FetchAll`, `Snapshot.Series`, `Snapshot.Step` |
| delta | The last value of an interval of a gauge minus that of the interval before it | `Delta` |
| unknown limit, `xff` | The largest share of unknown rows with which a point that combines several rows is still known | `Config.XFF` |
| invalid query | A query without a stream or a function, with a function that the stream type does not have, a percentile outside 0 to 1 or a negative number of points | `ErrInvalidQuery` |
| selected archive | The archive whose step a reader chooses for a query. It reads that archive and every finer one | unexported, in `Reader` |
| selected step | The length of the interval of a point: the step of the selected archive, or a multiple of it | `Snapshot.Step` |
| source chunk | The finer chunk from which a consolidated segment was made. The id of that segment names it | unexported, in `Reader` |
| missing row | A row of the selected archive for which a stream has no samples | unexported, in `Snapshot` |
| carried value | The last value of a gauge that a missing row takes when it starts no later than one heartbeat after that sample | unexported, limited by `Heartbeat` |

<!-- amend F0007 read.path -->
<!-- why: the Reader reads once with FetchAll; Delta, the default of MaxPoints, the step when no archive fits, a chain of source chunks and future intervals are fixed -->

<a id="read.path"></a>
## 7. Read path

```go
series, err := reader.Fetch(ctx, db, unwatch.Query{
	Stream: latency.With("query"), Func: unwatch.P99, // = unwatch.Quantile(0.99)
	From: from, To: to, MaxPoints: 500,
})
```

**The Reader never asks whether an archive exists.** It calculates key ranges from the time range, asks for them, and uses what is returned. There is no catalogue to consult and no "not found" case: an absent page is simply not in the result.

1. **Select the step.** Take the finest archive whose retention covers `From` and that stays within `MaxPoints`. A `MaxPoints` of 0 stands for 500. If no archive satisfies both conditions, take the coarsest one at the smallest multiple of its step that fits. The choice uses only the query, the configuration and the clock.
2. **Query that archive and every finer one**, for the same time range, from the finest to the selected. Pages that TTL has removed are not returned and add nothing to the cost, so the Reader need not know how far TTL has progressed. For a gauge the range starts one interval and one heartbeat before `From`, for the carried value and the first difference, but no earlier than the retention of the selected archive.
3. **Drop duplicates.** A segment id counts once per page, across its chunks. A consolidated segment names its source chunk, and if that chunk was also returned, the chunk is ignored. A chunk that an ignored chunk names is ignored too.
4. **Fold** all remaining segments to the selected step, with the code of section 5.1.
5. **Fill the gaps** by the rules of section 6.3, and apply the function: rate, sum, average, min, max, last, percentile, or the difference between rows (`Delta`) for a gauge that holds a running total.

| What the Reader finds for a period | What it does |
| --- | --- |
| Finer page only: recent, or TTL is late | Folds it to the selected step |
| Coarse segment only: TTL has run | Uses it |
| Both: the deletion happened between the two queries | Uses the coarse segment, ignores the source chunk |
| Neither, within retention | No samples: zero for counters and for the count, sum and rate of histograms; unknown for histogram percentiles, average, min and max, and for gauges unless the last value is carried (section 6.3) |
| Neither, before the retention of the coarsest archive | Unknown |
| Neither, in an interval that has not begun | Unknown |
| No page in the whole range | Returns an empty series and no error, unless a gauge carries a value into the range |

**The order in step 2 matters.** A chunk consolidated between the two queries was already read in the finer archive. In the opposite order it could be missed in both.

**One case cannot be detected:** a chunk that is deleted but not yet consolidated (section 6.4) looks like a period without samples. Eventually consistent reads, chosen at half price, can also miss a write of the last moments.

One pass returns **every** stream of the database, so a dashboard should fetch once and draw all its charts. `Reader.FetchAll` makes that pass and returns a `Snapshot`, which gives the series of any stream and function without another query, each equal to what `Fetch` returns, and the step of its points:

```go
snapshot, err := reader.FetchAll(ctx, db, from, to, 500)
slowest, err := snapshot.Series(latency.With("query"), unwatch.P99)
step := snapshot.Step()
```

<a id="read.percentiles"></a>
### 7.1 Percentiles and sample count

`unwatch.Quantile(q)` computes any percentile of a histogram, for `q` between 0 and 1. `P50`, `P99` and `P999` are shorthands. A higher percentile costs no extra storage or writes.

```go
type Point struct {
	Time  time.Time // start of the interval
	Value float64
	Count uint64    // samples behind Value; histograms and gauges
	Known bool      // false when the value is unknown (section 6.3)
}
```

**The value is within about 5 % for every percentile**, because the error comes from the bucket width. The result is limited to the stored minimum and maximum, which are exact.

**The number of samples limits which percentile is meaningful.** p999 describes the slowest 1 in 1,000. With fewer than 1,000 samples it is effectively the maximum, and about 10,000 give a more stable value. Rates are per stream and database:

| Step | Rate for 1,000 samples | Rate for 10,000 samples |
| --- | ---: | ---: |
| 1 min | 17 calls/s | 167 calls/s |
| 15 min | 1.1 calls/s | 11 calls/s |
| 4 h | 0.07 calls/s | 0.7 calls/s |

- **`Count` lets a dashboard mark weak points.** The Reader returns the value in any case and does not hide it. As a rule, a percentile `q` needs at least `1 / (1 - q)` samples, and ten times as many to be stable.
- **For a quiet database, use a coarser step or a total** such as `fleet:all`. Merging histograms loses no precision.
- **A histogram interval without samples has no percentile.** Its count and rate are zero, but its percentile, average, minimum and maximum are unknown.
- **Timeouts hide the tail.** An invocation that times out or crashes does not record its own latency, and it is often among the slowest. The caller should record it with the elapsed time. Otherwise read high percentiles beside the number of timeouts.

<!-- amend F0007 storage.archives -->
<!-- why: xff is Config.XFF, 0.5 by default, and is the share of unknown rows of the selected archive in a combined point -->

<a id="storage.archives"></a>
### 6.3 Archives

| Archive | Step | Page span | Retention | Typical use |
| --- | --- | --- | --- | --- |
| R0 | 1 min | 1 h | 2 days | incident analysis |
| R1 | 15 min | 4 h | 32 days | last week, last month |
| R2 | 4 h | 1 day | 400 days | year over year |

These are defaults, and section 9 gives the rules for changing them.

Gaps are interpreted on read:

- `Counter`, `Histogram`: a missing row means zero samples. Counts, sums and rates are zero; a percentile, average, min or max is unknown.
- `Gauge`: a missing row is unknown. The last value is carried forward up to the stream's `heartbeat`.
- A missing row that ended before the retention of the coarsest archive began, or that has not begun yet, is unknown for every stream type.

**`xff` is the largest share of unknown rows with which a point that combines several rows is still known.** It is `Config.XFF`, above 0 and at most 1, and 0.5 by default. It is the share of unknown rows of the selected archive (section 7) in a point that combines several of them, and rows that have not begun do not count in it. A point whose share exceeds `xff` is unknown. A consolidated row does not say how many finer rows had samples, so finer rows do not count: a share of them would change with consolidation.

A row is labelled with the **start** of its interval. RRDtool labels the end.

<!-- amend F0007 model.stream-types -->
<!-- why: a reset gives an unknown difference, and each function applies to certain stream types only -->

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

**The Reader applies these functions and refuses every other combination:**

| Function | Counter | Gauge | Histogram |
| --- | --- | --- | --- |
| rate | sum per second | refused | samples per second |
| sum | sum | refused | sum |
| average, min, max | refused | yes | yes |
| last | refused | yes | refused |
| `Quantile` with `P50`, `P99`, `P999` | refused | refused | yes |
| `Delta`, the difference between rows | refused | yes | refused |

The rate of the sum of a histogram is its sum divided by the step, which the caller calculates.

**The database is permanent; the environment that reports to it is not.** A stream belongs to the database and continues across every environment that ever serves it. What decides the type is where the running total lives:

| Running total | Declare | How it works |
| --- | --- | --- |
| Nowhere: each environment sees only its own calls | `Counter` | Environments record increments, and Unwatch adds them up |
| In durable state of the observed system, such as a transaction number | `Gauge` | Any environment reads the same total. The rate is the difference between rows, computed on read, as RRDtool's `COUNTER` and `DERIVE` do. A decrease is treated as a reset, and the difference at that point is unknown |
| In the memory of one environment | `Counter` | The process converts it to increments, because the total dies with the environment |

- A total over a period is the sum of its increments, for as far back as retention reaches. A lifetime total must come from durable state, recorded as a gauge.
- Histogram buckets grow by 2^(1/8), about 9 %, so a percentile is within about 5 %. This is the OpenTelemetry exponential histogram at scale 3, so the two convert directly. Histograms add up across writers and time; percentiles do not.
- Buckets are stored, not percentiles, so any percentile can be computed on read, including from data already recorded (section 7.1).

**Bucket `i` holds the values greater than 2^(i/8) and at most 2^((i+1)/8).** A value that is an exact power therefore belongs to the lower bucket, as in OpenTelemetry: 2 is in bucket 7 and 1,024 in bucket 79. The bucket is exact for every value; 503 is the highest. Two values need a rule of their own, because a segment stores a bucket as an unsigned number:

- **The value 1 is in bucket 0**, and not in −1, where the formula puts it. No other integer falls into bucket 0, so nothing is mixed up. Bucket 0 corresponds to bucket −1 of an OpenTelemetry histogram of integers.
- **The value 0 has no logarithm and is in no bucket.** It counts in the count, sum, minimum and maximum. The number of zeros is the count minus the sum of all buckets, so a segment needs no field for it. It corresponds to the zero count of OpenTelemetry.

**An addition that overflows 64 bits wraps around**, as integers in Go do. This applies to sums, counts and buckets. A limit at the largest value would make the sum of a gauge depend on the order of its positive and negative values, and the merge would no longer be associative (section 5.1). With wrapping, a total that fits is always exact, even if a part of it did not fit. A total that does not fit is wrong, and nothing reports it when it happens; minimum, maximum and `last` stay correct. It takes, for example, more than 9,200 samples of a gauge of 1 PB in one row. A coarser unit avoids it.

<!-- amend F0007 config.source -->
<!-- why: Config.XFF and Clock serve the Reader -->

<a id="config.source"></a>
### 9.3 One source of truth

Writers, aggregator, consolidator and readers must agree on archives and on the stream schema. The CDK construct serialises the configuration once and passes it to every function as an environment variable. It creates the queue and the aggregator only in queue mode.

Configuration applies to the whole deployment, however many databases a function serves. Retention per database is possible later because expiry is stored on each page, but it is not in the first version.

**Three fields of `Config` serve a Recorder in its own process.** `MemoryCap` is how many rows may wait in it to be sent, 10,000 by default (section 5.2). `Clock` tells the time, and nil, the default, stands for `time.Now`. `DefaultDatabase` receives the samples of requests that are not bound (section 5.7). It belongs to one function and is not shared with the others, and `Clock` is code and is not serialised.

**A Reader takes `XFF` and `Clock`.** `XFF` is the unknown limit `xff` of section 6.3, above 0 and at most 1, and 0.5 by default. It is a setting of the deployment, so that every dashboard shows the same gaps. `Clock` tells a Reader the time by which it selects a step and judges which intervals have not begun.

<!-- amend F0007 arch.nfr -->
<!-- why: the bounds of a read and the concurrency of Reader and Snapshot are guarantees -->

<a id="arch.nfr"></a>
## Non-functional requirements

- **Hot paths**: `Recorder.Record` and the `Rows.Add` that it calls for every sample; `Rows.Merge` and `Schema.Decode`, which the Reader calls for every segment; and `Schema.Encode`, which every flush calls. All have a benchmark that reports allocations.
- **Performance budget**: `Rows.Add` to a cell and bucket that already exist allocates no memory, and `Recorder.Record` of a sample whose row and bucket exist allocates none either. No time budget is set.
- **Untrusted input**: the memory and the time that `Schema.Decode` uses are bounded by the length of the segment. The caller limits them by the length it accepts. A number in the segment never sizes an allocation. A stored item is untrusted as well: a store validates it as a whole before it yields its chunk, and no stored item causes a panic.
- **Resource bounds**: the DynamoDB store reads at most 100 chunks in one result page. At most `Config.MemoryCap` rows wait in a `Recorder` to be sent, and a running flush holds at most as many again. Between two calls of `Send` the direct sink remembers the chunks of at most `MemoryCap` pages. A read of a `Reader` calls `Store.Range` once for each archive from the finest to the selected one, so at most once for each configured archive, and an empty range calls none. Its memory grows with the chunks that the store returns and with the number of points, not with the length of the range.
- **Time**: a flush ends within `FlushTimeout`, or at an earlier deadline of the caller, when the sender returns once its context is done, as the direct sink does over a store that respects its context.
- **Concurrency guarantees**: every value of package `unwatch` is immutable and safe for concurrent use, `PageKey` and `SegmentID` included, except `Rows`, `Config`, `Chunk`, `Recorder`, `Delivery` and `Drops`. A `Drops` is a plain value that its holder can change, and goroutines may share it while nobody does. `Rows` changes in place, and its user protects it with a lock, as the Recorder does (section 5.2). The owner of a `Config` can change its fields, and its copies share the list of archives; `Resolve` only reads them, and goroutines may share a `Config` while nobody changes it. A `Chunk` and a `Delivery` hold the bytes of segments, which their owner can change, and goroutines may share them while nobody does. A `Recorder` and a `direct.Sink` change in place and are safe for concurrent use. A `Store` is safe for concurrent use. A `Reader` and a `Snapshot` are immutable and safe for concurrent use, start no goroutine and never write. Only a due flush of a `Recorder` and `Send` of the direct sink start goroutines, `Send` at most 16, and none outlives its flush; a store starts none. Neither the package, a sink nor a store keeps mutable package state.
- **Supported Go versions**: the two most recent releases, 1.26 and 1.27 today. The minimum in `go.mod` is `go 1.26`.

<!-- amend F0007 read.path -->
<!-- why: the read of a gauge starts before the first interval of the series, not before From -->

<a id="read.path"></a>
## 7. Read path

```go
series, err := reader.Fetch(ctx, db, unwatch.Query{
	Stream: latency.With("query"), Func: unwatch.P99, // = unwatch.Quantile(0.99)
	From: from, To: to, MaxPoints: 500,
})
```

**The Reader never asks whether an archive exists.** It calculates key ranges from the time range, asks for them, and uses what is returned. There is no catalogue to consult and no "not found" case: an absent page is simply not in the result.

1. **Select the step.** Take the finest archive whose retention covers `From` and that stays within `MaxPoints`. A `MaxPoints` of 0 stands for 500. If no archive satisfies both conditions, take the coarsest one at the smallest multiple of its step that fits. The choice uses only the query, the configuration and the clock.
2. **Query that archive and every finer one**, for the same time range, from the finest to the selected. Pages that TTL has removed are not returned and add nothing to the cost, so the Reader need not know how far TTL has progressed. For a gauge the range starts one interval and one heartbeat before the first interval of the series, for the carried value and the first difference; one pass for all streams takes the longest heartbeat of the gauges. Of what lies before the series, nothing that ended before the retention of the selected archive began is used.
3. **Drop duplicates.** A segment id counts once per page, across its chunks. A consolidated segment names its source chunk, and if that chunk was also returned, the chunk is ignored. A chunk that an ignored chunk names is ignored too.
4. **Fold** all remaining segments to the selected step, with the code of section 5.1.
5. **Fill the gaps** by the rules of section 6.3, and apply the function: rate, sum, average, min, max, last, percentile, or the difference between rows (`Delta`) for a gauge that holds a running total.

| What the Reader finds for a period | What it does |
| --- | --- |
| Finer page only: recent, or TTL is late | Folds it to the selected step |
| Coarse segment only: TTL has run | Uses it |
| Both: the deletion happened between the two queries | Uses the coarse segment, ignores the source chunk |
| Neither, within retention | No samples: zero for counters and for the count, sum and rate of histograms; unknown for histogram percentiles, average, min and max, and for gauges unless the last value is carried (section 6.3) |
| Neither, before the retention of the coarsest archive | Unknown |
| Neither, in an interval that has not begun | Unknown |
| No page in the whole range | Returns an empty series and no error, unless a gauge carries a value into the range |

**The order in step 2 matters.** A chunk consolidated between the two queries was already read in the finer archive. In the opposite order it could be missed in both.

**One case cannot be detected:** a chunk that is deleted but not yet consolidated (section 6.4) looks like a period without samples. Eventually consistent reads, chosen at half price, can also miss a write of the last moments.

One pass returns **every** stream of the database, so a dashboard should fetch once and draw all its charts. `Reader.FetchAll` makes that pass and returns a `Snapshot`, which gives the series of any stream and function without another query, each equal to what `Fetch` returns, and the step of its points:

```go
snapshot, err := reader.FetchAll(ctx, db, from, to, 500)
slowest, err := snapshot.Series(latency.With("query"), unwatch.P99)
step := snapshot.Step()
```

<a id="read.percentiles"></a>
### 7.1 Percentiles and sample count

`unwatch.Quantile(q)` computes any percentile of a histogram, for `q` between 0 and 1. `P50`, `P99` and `P999` are shorthands. A higher percentile costs no extra storage or writes.

```go
type Point struct {
	Time  time.Time // start of the interval
	Value float64
	Count uint64    // samples behind Value; histograms and gauges
	Known bool      // false when the value is unknown (section 6.3)
}
```

**The value is within about 5 % for every percentile**, because the error comes from the bucket width. The result is limited to the stored minimum and maximum, which are exact.

**The number of samples limits which percentile is meaningful.** p999 describes the slowest 1 in 1,000. With fewer than 1,000 samples it is effectively the maximum, and about 10,000 give a more stable value. Rates are per stream and database:

| Step | Rate for 1,000 samples | Rate for 10,000 samples |
| --- | ---: | ---: |
| 1 min | 17 calls/s | 167 calls/s |
| 15 min | 1.1 calls/s | 11 calls/s |
| 4 h | 0.07 calls/s | 0.7 calls/s |

- **`Count` lets a dashboard mark weak points.** The Reader returns the value in any case and does not hide it. As a rule, a percentile `q` needs at least `1 / (1 - q)` samples, and ten times as many to be stable.
- **For a quiet database, use a coarser step or a total** such as `fleet:all`. Merging histograms loses no precision.
- **A histogram interval without samples has no percentile.** Its count and rate are zero, but its percentile, average, minimum and maximum are unknown.
- **Timeouts hide the tail.** An invocation that times out or crashes does not record its own latency, and it is often among the slowest. The caller should record it with the elapsed time. Otherwise read high percentiles beside the number of timeouts.

<!-- amend F0007 arch.nfr -->
<!-- why: the bounds of a read and the concurrency of Reader, Snapshot, Query and Point are guarantees -->

<a id="arch.nfr"></a>
## Non-functional requirements

- **Hot paths**: `Recorder.Record` and the `Rows.Add` that it calls for every sample; `Rows.Merge` and `Schema.Decode`, which the Reader calls for every segment; and `Schema.Encode`, which every flush calls. All have a benchmark that reports allocations.
- **Performance budget**: `Rows.Add` to a cell and bucket that already exist allocates no memory, and `Recorder.Record` of a sample whose row and bucket exist allocates none either. No time budget is set.
- **Untrusted input**: the memory and the time that `Schema.Decode` uses are bounded by the length of the segment. The caller limits them by the length it accepts. A number in the segment never sizes an allocation. A stored item is untrusted as well: a store validates it as a whole before it yields its chunk, and no stored item causes a panic.
- **Resource bounds**: the DynamoDB store reads at most 100 chunks in one result page. At most `Config.MemoryCap` rows wait in a `Recorder` to be sent, and a running flush holds at most as many again. Between two calls of `Send` the direct sink remembers the chunks of at most `MemoryCap` pages. A read of a `Reader` calls `Store.Range` once for each archive from the finest to the selected one, so at most once for each configured archive, and an empty range calls none. Its memory grows with the chunks that the store returns and with the number of points, not with the length of the range.
- **Time**: a flush ends within `FlushTimeout`, or at an earlier deadline of the caller, when the sender returns once its context is done, as the direct sink does over a store that respects its context.
- **Concurrency guarantees**: every value of package `unwatch` is immutable and safe for concurrent use, `PageKey` and `SegmentID` included, except `Rows`, `Config`, `Chunk`, `Recorder`, `Delivery`, `Drops`, `Query` and `Point`. A `Drops`, a `Query` and a `Point` are plain values that their holder can change, and goroutines may share them while nobody does. `Rows` changes in place, and its user protects it with a lock, as the Recorder does (section 5.2). The owner of a `Config` can change its fields, and its copies share the list of archives; `Resolve` only reads them, and goroutines may share a `Config` while nobody changes it. A `Chunk` and a `Delivery` hold the bytes of segments, which their owner can change, and goroutines may share them while nobody does. A `Recorder` and a `direct.Sink` change in place and are safe for concurrent use. A `Store` is safe for concurrent use. A `Reader` and a `Snapshot` are immutable and safe for concurrent use, start no goroutine and never write. Only a due flush of a `Recorder` and `Send` of the direct sink start goroutines, `Send` at most 16, and none outlives its flush; a store starts none. Neither the package, a sink nor a store keeps mutable package state.
- **Supported Go versions**: the two most recent releases, 1.26 and 1.27 today. The minimum in `go.mod` is `go 1.26`.

<!-- amend F0007 arch.glossary -->
<!-- why: Principle II: the invalid query row names every case that ErrInvalidQuery covers, the unaddressable series included -->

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
| step | The length of a row | argument of `NewRows`, `Coarsen` and `Decode`; `Archive.Step` |
| invalid step | A step that is not positive, differs from the other rows, or is not a multiple of the present step | `ErrInvalidStep` |
| row | One interval of time, aligned to the Unix epoch and labelled with its start. A slot counts it from 0 within its page | `Cell.Row`, `Slot.Row` |
| rows | The cells of any number of intervals at one step | `Rows`, `NewRows` |
| cell | The summary of all samples of one stream or label value in one row | `Cell`, `Rows.Cells` |
| sum, count, min, max | The total, the number, the smallest and the largest of the values in a cell | `Sum`, `Count`, `Min`, `Max` |
| last | The value of a gauge with the latest time in a cell; at equal times, the largest | `Last` |
| bucket | A numbered range of values of a histogram, with the number of samples in it | `Buckets` |
| merge | To add the cells of other rows of the same step | `Merge` |
| coarsen | To fold rows into rows of a longer step | `Coarsen` |
| segment | The cells of one page as a versioned binary record, written once and never changed | result of `Encode` |
| page start | The time that the first row of a segment is relative to. The segment does not store it | argument of `Encode` and `Decode` |
| invalid page | Rows and a page start that do not fit together: no rows, a row before the page, or a start that is not a multiple of the step | `ErrInvalidPage` |
| encode | To write rows as a segment | `Schema.Encode` |
| decode | To read a segment into new rows, completely or not at all | `Schema.Decode` |
| version | The first field of a segment, which names its format | `ErrUnknownVersion` for one that this release does not read |
| unknown stream | A stream of a cell that the schema does not have | `ErrUnknownStream` |
| malformed segment | Bytes that no encoder writes | `ErrMalformedSegment` |
| database | The opaque name of the place where samples are kept, chosen by the application | `Database`, `DB`, `Database.String` |
| configuration | The settings of a whole deployment: how fresh the data is, how late a sample may be, where a flush goes, and the archives. A field that is zero takes its default | `Config` |
| sink | Where a flush goes: to the store itself, or to a queue, which is not implemented yet | `Sink`, `Direct`, `Queue` |
| flush interval | How old the oldest sample may grow before a flush. "Every invocation", written `W` = 0, flushes each time | `Config.FlushInterval`, `EveryInvocation` |
| flush timeout | How long a flush may take to send its data before it keeps it for the next invocation | `Config.FlushTimeout` |
| window | How long a queue collects messages before they are aggregated, in queue mode | `Config.Window` |
| late limit | How late a sample may be | `Config.LateLimit` |
| effective settings | A configuration that is checked, with every default filled in | `Config.Resolve` |
| invalid config | A configuration or an archive with a mistake, so nothing is derived from it | `ErrInvalidConfig` |
| not implemented | A setting that this release does not provide | `ErrNotImplemented` |
| archive | One resolution of the history, with an id, a step, a page span and a retention | `Archive`, `Config.Archives`, `Archive.ID`, `Chunk.Archive` |
| page | One page span of time in one archive, aligned to the Unix epoch | `Archive.Page` for its span |
| page number | The number of page spans from the Unix epoch to the start of a page | `Slot.Page`, `Chunk.Page` |
| retention | How long a page is kept after its end | `Archive.Retention` |
| slot | The place of a time in an archive: its page number, row and expiry | `Slot`, `Archive.At` |
| chunk | A numbered part of a page, from 0 to 1295. It is stored as one item, which holds its segments and its expiry | argument of `Slot.SortKey`; `Slot.Key`, `Chunk`, `NewChunk`, `Chunk.Number`, `Chunk.Segments` |
| sort key | The text under which a chunk of a page is stored: archive id, page number and chunk | `Slot.SortKey`, `PageKey.SortKey`, `Chunk.SortKey` |
| expiry | The time after which a page may be deleted: its end plus the retention | `Slot.Expiry`, `PageKey.Expiry`, `Chunk.Expiry` |
| out of range | A time or a chunk that does not fit into a sort key | `ErrOutOfRange` |
| store | What keeps segments and returns them by database, archive and time | `Store` |
| DynamoDB store | The store that keeps each chunk as one item of a DynamoDB table | `ddb.Store`, `ddb.New` |
| append | To add a segment to a chunk under its segment id and to set the expiry of the chunk | `Store.Append` |
| range | To read the chunks of one archive of a database, from the page of one time to the page of another | `Store.Range` |
| size | The bytes of the names and values of a stored chunk | result of `Store.Append` |
| page key | Where a segment is written: a database, a page of an archive, a chunk number and the expiry of the page | `PageKey`, `Slot.Key`, `PageKey.Database` |
| segment id | The name of a segment inside its chunk, 7 or 8 characters of `0-9a-z`, fixed before the first attempt to write it | `SegmentID`, `NewSegmentID`, `SegmentID.String` |
| invalid key | A page key or a segment id that cannot address a segment | `ErrInvalidKey` |
| malformed chunk | A stored item that the store does not write, such as one with a damaged sort key or without an expiry | `ErrMalformedChunk` |
| recorder | What holds the samples of one environment in memory and sends them to a sink | `Recorder`, `NewRecorder` |
| record | To fold samples into the rows of the databases of a request, without access to the store | `Recorder.Record` |
| flush | To send what a recorder holds to its sink: what is due, everything on every invocation, or everything | `Recorder.FlushIfDue`, `Recorder.FlushIfEveryCall`, `Recorder.Flush` |
| binding | The databases that a request records into, carried by its context | `WithDatabase` |
| default database | The database of the samples of a request that is not bound to one | `Config.DefaultDatabase` |
| sender | What a sink implements: it delivers segments and returns those that did not arrive | `Sender`, `Sender.Send` |
| delivery | A segment on its way to a page, with its database, slot, page key and segment id | `Delivery`, `Delivery.Database`, `Delivery.Slot`, `Delivery.Segment`, `Delivery.Key`, `Delivery.ID` |
| kept segment | A delivery that did not arrive, which is sent again unchanged | result of `Sender.Send` |
| self-metrics | The counts of what a recorder dropped, by reason: invalid, undeclared and unbound samples, late and overflow rows | `Drops`, `Recorder.Drops`, `Drops.Invalid`, `Drops.Undeclared`, `Drops.Unbound`, `Drops.Late`, `Drops.Overflow` |
| memory cap | The most rows that wait in a recorder to be sent | `Config.MemoryCap` |
| clock | What tells a recorder, a sink and a reader the time | `Config.Clock` |
| direct sink | The sink that writes each segment to a store with one append | `direct.Sink`, `direct.New`, `direct.Sink.Send` |
| environment name | The text that tells the writers of one page apart, such as the log stream name | argument of `direct.New` |
| flush counter | The number that a direct sink raises for each flush. A segment id is calculated from it and the environment name | unexported, in `direct.Sink` |
| reader | What reads the series of a database from a store. It never writes | `Reader`, `NewReader` |
| query | What one series is asked with: a stream or a label, a function, a range of time and the largest number of points | `Query`, `Query.Stream`, `Query.Func`, `Query.From`, `Query.To`, `Query.MaxPoints` |
| fetch | To read one series of a database | `Reader.Fetch` |
| function | What a point shows of the samples of its interval. It applies to some stream types only | `Func`, `Rate`, `Sum`, `Average`, `Min`, `Max`, `Last` |
| percentile | The value that the share `q`, from 0 to 1, of the samples of a histogram does not exceed, estimated from its buckets | `Quantile`, `P50`, `P99`, `P999` |
| point | The value of one interval of time, with its start, the number of samples behind it and whether it is known | `Point`, `Point.Time`, `Point.Value`, `Point.Count`, `Point.Known` |
| series | The points of one stream and one function, one for each interval of the range, in ascending order of time | result of `Reader.Fetch` and `Snapshot.Series` |
| snapshot | What one read of a database returned for a range. Every series of the range is taken from it without access to the store | `Snapshot`, `Reader.FetchAll`, `Snapshot.Series`, `Snapshot.Step` |
| delta | The last value of an interval of a gauge minus that of the interval before it | `Delta` |
| unknown limit, `xff` | The largest share of unknown rows with which a point that combines several rows is still known | `Config.XFF` |
| invalid query | A query without a stream or a function, with a function that the stream type does not have, a percentile outside 0 to 1, a negative number of points or a series of more points than the platform can address | `ErrInvalidQuery` |
| selected archive | The archive whose step a reader chooses for a query. It reads that archive and every finer one | unexported, in `Reader` |
| selected step | The length of the interval of a point: the step of the selected archive, or a multiple of it | `Snapshot.Step` |
| source chunk | The finer chunk from which a consolidated segment was made. The id of that segment names it | unexported, in `Reader` |
| missing row | A row of the selected archive for which a stream has no samples | unexported, in `Snapshot` |
| carried value | The last value of a gauge that a missing row takes when it starts no later than one heartbeat after that sample | unexported, limited by `Heartbeat` |
