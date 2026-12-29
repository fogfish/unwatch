# Specification amendments

Append-only: `tars amend` writes each entry, `tars spec` and `tars lint` read the specification merged with them. Fold them into the specification (each rationale into its appendix), then empty this file down to this preamble.

<!-- amend F0009 arch.glossary -->
<!-- why: Principle II: the glossary names the terms and identifiers of the construct and the consolidator -->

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
| source chunk | The finer chunk from which a consolidated segment was made. The id of that segment names it. The consolidator takes it from the record of its deletion | unexported, in `Reader` and `consolidator` |
| missing row | A row of the selected archive for which a stream has no samples | unexported, in `Snapshot` |
| carried value | The last value of a gauge that a missing row takes when it starts no later than one heartbeat after that sample | unexported, limited by `Heartbeat` |
| middleware | What connects a recorder to the life cycle of a Lambda function, so that the application places no flush call | package `lambda`: `Wrap`, `WrapFor`, `Start` |
| wrapped handler | The handler of an application with the flushes around it. It has the same input, output and error | result of `Wrap` and `WrapFor` |
| reserve | The time before the deadline of an invocation in which no flush of the middleware runs, 100 ms | unexported, in package `lambda` |
| rule of databases | What an application gives the middleware to name the databases of an event, none included | argument of `WrapFor` |
| shutdown flush | The flush of everything that a recorder holds when its environment is retired, best effort | `OnShutdown`, which calls `Recorder.Flush` |
| consolidator | The handler that folds each chunk that TTL deleted into the next archive of the configuration. It keeps no state | `consolidator.New`, `consolidator.Consolidator`, `Consolidator.Handle`, `consolidator.Config` |
| infrastructure | The resources of one deployment in a stack of the client: the table, the consolidator, what connects them, and the permissions of the functions of the client | `iac.New`, `iac.Infrastructure`, `iac.Props`, `Infrastructure.Table`, `Infrastructure.Alarm`, `Infrastructure.GrantWrite`, `Infrastructure.GrantRead` |
| target chunk | The chunk with the number of the source chunk in a page of the next archive, which receives its rows | unexported, in `consolidator` |
| failure bucket | The on-failure destination of the consolidator, which keeps the complete record of each consolidation that was given up | no identifier |
| settings of the consolidator | The table name, the archives and the schema in serialised form, which the construct puts into the environment of the consolidator | `FormatArchives`, `ParseArchives`, `FormatSchema`, `ParseSchema` |
| name of a database | The stored text of a database: a kind and an identity, separated by the first `:` | `NewDatabase`, which reads what `Database.String` gives |
| rows of a span | The cells of rows whose row starts in a span of time, as new rows of the same step | `Rows.Between` |

<!-- amend F0009 storage.page -->
<!-- why: The key attributes take the default names of dynamo/v4, prefix and suffix, which the construct gives the table (ADR 013) -->

<a id="storage.page"></a>
### 6.1 Page

```text
prefix  database                          S     e.g. "tenant:acme", "instance:i-7f3a"
suffix  <archive><page number><chunk>     S     e.g. "0" "0apgx" "00"
t       expiry, Unix seconds              N     DynamoDB TTL
<segment id>  segment                     B     one attribute per flush
<segment id>  segment                     B
```

**The database is an opaque key.** The application names it with any `gold` identity, and its schema prefix keeps different kinds apart in one table:

```go
unwatch.DB(gold.ToIRI[Tenant]("acme"))     // tenant:acme
unwatch.DB(gold.ToIRI[Instance]("i-7f3a")) // instance:i-7f3a
```

**The key is calculated, never looked up.** The page number is `floor(time / page span)`, in fixed-width base 36, so keys sort by time. The row is `floor((time mod page span) / step)`. Any writer or reader derives both from a timestamp.

**A page is a set of immutable segments.** A write is one unconditional update:

```text
UpdateItem  SET #segment = :bytes, #t = :expiry
```

- **Idempotent.** A segment id is fixed before the first attempt, so a retry overwrites the same attribute. An `ADD` on numeric attributes would count a retry twice.
- **Conflict-free.** Writers use different ids, so they never contend. No read, condition or transaction is needed.
- **Any function.** Min, max, last and histograms merge on read. DynamoDB's `ADD` supports sums only.
- **Dense.** A segment is a versioned binary record of varints. Typical segments measure 50–60 bytes in the cost model.

**Segment ids are calculated too, but the time slot alone is not enough.** Several environments write the same database in the same slot. If the id came only from the slot, each would overwrite the others. The id therefore identifies *who wrote what*:

| Writer | Segment id | Calculated from |
| --- | --- | --- |
| Consolidator | 7 characters: page number and chunk of the source | time slot only, because each source chunk has exactly one result |
| Recorder | 8 characters, base 36 | hash of the environment (its log stream name) and its flush counter |
| Aggregator λ | 8 characters, base 36 | hash of the SQS message ids in the batch |

**The flush counter of the Recorder starts at the clock's Unix nanoseconds** and grows by one with each flush. A process that restarts may keep the name of its environment, so a counter that started at 0 again would overwrite earlier segments of the page. Starting from the clock, the restarted process repeats no id.

A batch redelivered with the same messages overwrites its own result. SQS may regroup messages on redelivery, and then they can count twice (section 11).

<!-- amend F0009 storage.dynamodb -->
<!-- why: The store sets no key name: it uses the default names of dynamo/v4, which the construct gives the table (ADR 013) -->

<a id="storage.dynamodb"></a>
### 6.6 DynamoDB store: `dynamo/v4` and `gold`

The store is built on `github.com/fogfish/dynamo/v4`, and identities on `github.com/fogfish/gold`. A prototype with a stubbed DynamoDB client confirmed the requests that v4.0.0 generates.

| Need | How `dynamo/v4` provides it |
| --- | --- |
| One attribute per segment, with a name known only at run time | The chunk type implements the SDK's attribute-value marshaller. `Update` then emits one `SET` per attribute |
| Item size after a write | `Update` always returns the whole item, so `ReturnConsumedCapacity`, which v4 does not expose, is not needed |
| Pages from a given time onwards | `MatchKey` with the archive as key prefix and a `Cursor` placed just before the first page |
| End of the range | v4 has no upper bound. The store sets a `Limit`, pages with the cursor, and stops at the first key after `to` |
| Key names | The default names of v4, `prefix` and `suffix`, with no option. The table of the CDK construct has the same names |

- **Segment ids use only `0-9a-z`**, because v4 puts attribute names into expression placeholders.
- **Keys are plain strings in v4.** A `gold` identity becomes a key by a string conversion, with no other identity library involved. The chunk type validates the key when it decodes an item.

<!-- amend F0009 example.item -->
<!-- why: The item has the key names prefix and suffix, so it is 6 bytes larger (ADR 013) -->

<a id="example.item"></a>
### A.3 An item

```text
prefix    "tenant:acme"
suffix    "00apgx00"
t         1798624800        2026-12-30 10:00 = end of page + 2 days
4k9x02ma  <35 bytes>        environment A
b71qzz0e  <...>             environment B
```

With one segment this item is 81 bytes. Each further segment of this size adds 43 bytes: 8 for its id and 35 for its data. About 22 of them fit in 1 KB.

<!-- amend F0009 arch.packages -->
<!-- why: iac is a package of the root module, and the consolidator has a program that the construct builds (ADR 013) -->

<a id="arch.packages"></a>
## 15. Packages

```text
unwatch/             schema, Rows (aggregation), Recorder, Reader, segment codec (depends on gold)
unwatch/slog         slog handler
unwatch/lambda       middleware for Go functions: Start, Wrap, WrapFor, OnShutdown, WrapCarrier (depends on aws-lambda-go)
unwatch/sink/queue   SQS sink
unwatch/sink/direct  store sink
unwatch/sink/carrier response sink
unwatch/store/ddb    DynamoDB store (depends on dynamo/v4)
unwatch/store/mem    in-memory store, for tests, local development and study
unwatch/example/tour program that shows the library on the in-memory store
unwatch/example/slog program that records its metrics through log/slog only
unwatch/aggregator   Lambda handler around Rows
unwatch/consolidator Lambda handler around Rows (depends on aws-lambda-go and the types of the AWS SDK)
unwatch/internal/cmd/consolidator program of the consolidator, which the construct builds
unwatch/otel         separate module: OpenTelemetry exporter
unwatch/iac          CDK construct for the table and the consolidator; queue mode not yet (depends on aws-cdk-go and scud)
```

**Delivery order**

1. **First release:** codec, configuration, Recorder, DynamoDB store, direct and queue sinks, aggregator, consolidator, carrier sink, Lambda middleware, Reader, slog handler and the CDK construct. The consolidator cannot wait, because the first R0 pages expire 2 days after launch.
2. OpenTelemetry exporter.
3. Alerting.

<!-- amend F0009 config.source -->
<!-- why: Only the consolidator gets settings from the environment; the functions of a client share the Go values, and the text forms are defined (ADR 013) -->

<a id="config.source"></a>
### 9.3 One source of truth

Writers, aggregator, consolidator and readers must agree on archives and on the stream schema. The functions of a client and its CDK app import the same Go values of both. The consolidator is a program of the library, so the CDK construct gives it the table name, the archives and the schema in its environment, and only that program reads them. The functions of the client get no settings from the construct. Queue mode, with its queue and its aggregator, is not implemented.

Configuration applies to the whole deployment, however many databases a function serves. Retention per database is possible later because expiry is stored on each page, but it is not in the first version.

**Three fields of `Config` serve a Recorder in its own process.** `MemoryCap` is how many rows may wait in it to be sent, 10,000 by default (section 5.2). `Clock` tells the time, and nil, the default, stands for `time.Now`. `DefaultDatabase` receives the samples of requests that are not bound (section 5.7). It belongs to one function and is not shared with the others, and `Clock` is code and is not serialised.

**A Reader takes `XFF` and `Clock`.** `XFF` is the unknown limit `xff` of section 6.3, above 0 and at most 1, and 0.5 by default. It is a setting of the deployment, so that every dashboard shows the same gaps. `Clock` tells a Reader the time by which it selects a step and judges which intervals have not begun.

**The settings of the consolidator have a text form**, which `FormatArchives` and `FormatSchema` write and `ParseArchives` and `ParseSchema` read. It is no stored format: the consolidator of the same release reads it, and nothing else does.

```text
archives = archive *( "," archive )
archive  = id ":" step ":" page ":" retention      ; decimal, the last three in seconds
schema   = stream *( "," stream )
stream   = number ( "c" / "g" / "h" )              ; counter, gauge, histogram
```

The default archives are `0:60:3600:172800,1:900:14400:2764800,2:14400:86400:34560000`. A text is exactly what the writer gives for its value, so it has no signs, spaces or leading zeros. Archives satisfy the rules of section 9.2 that concern archives; the late limit is not part of them. A schema has at least one stream, with positive and unique numbers. A schema that is read from the text has no URNs, units, labels or heartbeats, so it serves to decode and to encode segments.

<!-- amend F0009 storage.consolidation -->
<!-- why: The consolidator fixes the target chunk, several target pages, the records that fail, the retry limits and the optional alarm -->

<a id="storage.consolidation"></a>
### 6.4 Consolidation on expiry

```text
chunk expires ─► TTL deletes it, hours or days later ─► stream record with the old image
              ─► Consolidator folds its segments into coarser rows
              ─► SET one segment in each page of the next archive that holds a row
```

**What TTL does and does not do.** TTL is not a clock for aggregation. One-minute rows are aggregated in the Recorder, seconds after the samples. TTL is a free garbage collector: it eventually removes an old page, and its deletion event is a free opportunity to keep a coarser copy.

AWS deletes expired items typically within a few days, and gives no upper limit. The design needs only the guarantee in the other direction: **TTL may be late, but it is never early.** Within its retention, an archive is complete.

**What an unconsolidated page costs.** It is still an ordinary, readable page, so results do not change:

| Effect of a late deletion | Size |
| --- | --- |
| Correctness | None. The Reader folds the finer page with the same code the Consolidator would use |
| Read cost | About 2 read units per late day of R0, in a query that spans it |
| Storage | About $0.06 a month per late day of R0, for 10,000 regular databases |
| Writes | None. The consolidation write is postponed, not repeated |

Chunks of one page may be deleted days apart. Each is consolidated separately into its own segment, so a half-consolidated page is also read correctly.

**The next archive** of an archive is the one after it in the list of the configuration, whatever its id is. **The target chunk has the number of the source chunk.** A source page that spans several pages of the next archive gets one segment in each page that holds a row, all under the same segment id. Both are calculated, so no step reads the table, and a repeated event writes the same bytes to the same places. A target chunk may exceed 1 KB when several source pages share a target page.

**The one real gap** is between the deletion and the Consolidator's write. During it the rows are in neither archive, and a query sees them as missing. It normally lasts seconds. If the Consolidator fails, it lasts until the record is processed again.

- **Cheap.** TTL deletes use no write throughput, and Lambda triggers read the stream without charge. An event filter admits only TTL deletions of the archives that have a next one, R0 and R1 by default, so ordinary writes invoke nothing. The cost is one write unit for each expired chunk and target page, and none for idle databases.
- **No scheduler and no scan.** Nothing needs a list of databases.
- **Idempotent.** The segment id is the source page and chunk, so a redelivered event overwrites its own result.
- **Final.** By default samples are refused after 24 h and pages live 48 h, so an expired page no longer changes.

**Risk:** once a chunk is deleted, the stream record is the only copy, and the stream keeps it 24 h. The Consolidator therefore always has an S3 on-failure destination, the failure bucket, which receives the complete record.

**A record that cannot be consolidated is never skipped silently**: a damaged item, a stream that the schema does not have, an archive that is not configured, or a write that fails. The Consolidator tries every record of a batch and reports each failed one by its sequence number. Lambda gets batches of up to 100 records, splits a failed batch, retries 10 times at most and gives up a record of 12 h. A record that is given up goes to the failure bucket. An alarm on the records that reached the bucket or were dropped is optional.

<!-- amend F0009 arch.failure -->
<!-- why: A failed consolidation has bounded retries, a failure bucket and an optional alarm -->

<a id="arch.failure"></a>
## 11. Failure behaviour

| Event | Effect | Bound |
| --- | --- | --- |
| Function times out, crashes or runs out of memory | Unflushed samples of that environment are lost | Samples since the last flush, spanning at most `W` |
| Isolated function returns an error (carrier mode) | Metrics of that invocation are discarded; the caller records the failure | One invocation |
| Request is not bound to a database, and there is no default | Its samples are dropped and counted in a self-metric | Until the application binds it |
| Environment is retired without SIGTERM, or 500 ms is too short | Same | Same |
| SQS or DynamoDB throttles | Data is kept and retried | Memory cap, then counted drops |
| Aggregator crashes in mid-batch | SQS redelivers, and segments already written may count twice | One batch |
| SQS delivers a message twice | Double count | Rare |
| TTL is late | None on results; slightly larger reads and storage (section 6.4) | No limit needed |
| Consolidator fails | Affected rows are missing from reads. The failed records are reported one by one and retried, then go to the failure bucket in S3 | 10 retries and a record age of 12 h; the stream keeps records 24 h |
| A record cannot be consolidated | The same: it is kept in the failure bucket, and the other records of its batch are written | The bucket keeps it; an optional alarm tells about it |
| Clock skew between environments | A sample lands in a neighbouring row | Negligible at 1 min |

**Accuracy:** counts are suitable for observability and not for invoices. For billing, use a transactional record.

**Hot partitions:** DynamoDB serves 1,000 write units per second for each partition key. A database receives a few segments per 5 min window in queue mode. A total for a large fleet should use queue mode.

<!-- amend F0009 arch.nfr -->
<!-- why: Principle I: the requirements name the guarantees of the consolidator and of the construct -->

<a id="arch.nfr"></a>
## Non-functional requirements

- **Hot paths**: `Recorder.Record` and the `Rows.Add` that it calls for every sample; `Rows.Merge` and `Schema.Decode`, which the Reader calls for every segment; and `Schema.Encode`, which every flush calls. All have a benchmark that reports allocations.
- **Performance budget**: `Rows.Add` to a cell and bucket that already exist allocates no memory, and `Recorder.Record` of a sample whose row and bucket exist allocates none either. No time budget is set.
- **Untrusted input**: the memory and the time that `Schema.Decode` uses are bounded by the length of the segment. The caller limits them by the length it accepts. A number in the segment never sizes an allocation. A stored item is untrusted as well: a store validates it as a whole before it yields its chunk, and no stored item causes a panic. A record of the stream of a table is untrusted input too: the consolidator checks it under the rules of the store before it uses it, its conversion is fuzzed, no record causes a panic, and no log or error of the consolidator holds a database name or the content of an item.
- **Resource bounds**: the DynamoDB store reads at most 100 chunks in one result page. At most `Config.MemoryCap` rows wait in a `Recorder` to be sent, and a running flush holds at most as many again. Between two calls of `Send` the direct sink remembers the chunks of at most `MemoryCap` pages. A read of a `Reader` calls `Store.Range` once for each archive from the finest to the selected one, so at most once for each configured archive, and an empty range calls none. Its memory grows with the chunks that the store returns and with the number of points, not with the length of the range. The consolidator handles the records of a batch in order, at most 100 of them as the construct connects it, each with an item that DynamoDB limits in size.
- **Time**: a flush ends within `FlushTimeout`, or at an earlier deadline of the caller, when the sender returns once its context is done, as the direct sink does over a store that respects its context. During an invocation the middleware of section 5.6 ends a flush 100 ms before the deadline of the invocation if that is before `FlushTimeout`. The consolidator ends 1 s before the deadline of its invocation, and reports the records that are left as failed.
- **Concurrency guarantees**: every value of package `unwatch` is immutable and safe for concurrent use, `PageKey` and `SegmentID` included, except `Rows`, `Config`, `Chunk`, `Recorder`, `Delivery`, `Drops`, `Query` and `Point`. A `Drops`, a `Query` and a `Point` are plain values that their holder can change, and goroutines may share them while nobody does. `Rows` changes in place, and its user protects it with a lock, as the Recorder does (section 5.2). The owner of a `Config` can change its fields, and its copies share the list of archives; `Resolve` only reads them, and goroutines may share a `Config` while nobody changes it. A `Chunk` and a `Delivery` hold the bytes of segments, which their owner can change, and goroutines may share them while nobody does. A `Recorder` and a `direct.Sink` change in place and are safe for concurrent use. A `Store` is safe for concurrent use. A `Reader` and a `Snapshot` are immutable and safe for concurrent use, start no goroutine and never write. Only a due flush of a `Recorder` and `Send` of the direct sink start goroutines, `Send` at most 16, and none outlives its flush; a store starts none. Neither the package, a sink nor a store keeps mutable package state. The wrapped handlers of `unwatch/lambda` and the callback of `OnShutdown` are safe for concurrent use if the handler and the rule are. That package starts no goroutine of its own, so its only one is that of a due flush, joined before the return, and it keeps no mutable package state. `Start` hands the process to the runtime library, which starts its own goroutines. A `consolidator.Consolidator` keeps no state between calls, starts no goroutine and is safe for concurrent use if the store is. The constructs of `unwatch/iac` are not safe for concurrent use, like every construct of the CDK.
- **Supported Go versions**: the two most recent releases, 1.26 and 1.27 today. The minimum in `go.mod` is `go 1.26`.

<!-- amend F0009 arch.glossary -->
<!-- why: Principle II: the glossary names every new exported identifier, the fields of consolidator.Config and iac.Props included -->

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
| source chunk | The finer chunk from which a consolidated segment was made. The id of that segment names it. The consolidator takes it from the record of its deletion | unexported, in `Reader` and `consolidator` |
| missing row | A row of the selected archive for which a stream has no samples | unexported, in `Snapshot` |
| carried value | The last value of a gauge that a missing row takes when it starts no later than one heartbeat after that sample | unexported, limited by `Heartbeat` |
| middleware | What connects a recorder to the life cycle of a Lambda function, so that the application places no flush call | package `lambda`: `Wrap`, `WrapFor`, `Start` |
| wrapped handler | The handler of an application with the flushes around it. It has the same input, output and error | result of `Wrap` and `WrapFor` |
| reserve | The time before the deadline of an invocation in which no flush of the middleware runs, 100 ms | unexported, in package `lambda` |
| rule of databases | What an application gives the middleware to name the databases of an event, none included | argument of `WrapFor` |
| shutdown flush | The flush of everything that a recorder holds when its environment is retired, best effort | `OnShutdown`, which calls `Recorder.Flush` |
| consolidator | The handler that folds each chunk that TTL deleted into the next archive of the configuration. It keeps no state | `consolidator.New`, `consolidator.Consolidator`, `Consolidator.Handle`, `consolidator.Config`, `consolidator.Config.Archives`, `consolidator.Config.Logger` |
| infrastructure | The resources of one deployment in a stack of the client: the table, the consolidator, what connects them, and the permissions of the functions of the client | `iac.New`, `iac.Infrastructure`, `iac.Props`, `Props.Config`, `Props.TableName`, `Props.RemovalPolicy`, `Props.Alarm`, `Infrastructure.Table`, `Infrastructure.Alarm`, `Infrastructure.GrantWrite`, `Infrastructure.GrantRead` |
| target chunk | The chunk with the number of the source chunk in a page of the next archive, which receives its rows | unexported, in `consolidator` |
| failure bucket | The on-failure destination of the consolidator, which keeps the complete record of each consolidation that was given up | no identifier |
| settings of the consolidator | The table name, the archives and the schema in serialised form, which the construct puts into the environment of the consolidator | `FormatArchives`, `ParseArchives`, `FormatSchema`, `ParseSchema` |
| name of a database | The stored text of a database: a kind and an identity, separated by the first `:` | `NewDatabase`, which reads what `Database.String` gives |
| rows of a span | The cells of rows whose row starts in a span of time, as new rows of the same step | `Rows.Between` |

<!-- amend F0009 arch.nfr -->
<!-- why: Principle I: the minimum Go version is 1.27, as go.mod and ADR 012 say -->

<a id="arch.nfr"></a>
## Non-functional requirements

- **Hot paths**: `Recorder.Record` and the `Rows.Add` that it calls for every sample; `Rows.Merge` and `Schema.Decode`, which the Reader calls for every segment; and `Schema.Encode`, which every flush calls. All have a benchmark that reports allocations.
- **Performance budget**: `Rows.Add` to a cell and bucket that already exist allocates no memory, and `Recorder.Record` of a sample whose row and bucket exist allocates none either. No time budget is set.
- **Untrusted input**: the memory and the time that `Schema.Decode` uses are bounded by the length of the segment. The caller limits them by the length it accepts. A number in the segment never sizes an allocation. A stored item is untrusted as well: a store validates it as a whole before it yields its chunk, and no stored item causes a panic. A record of the stream of a table is untrusted input too: the consolidator checks it under the rules of the store before it uses it, its conversion is fuzzed, no record causes a panic, and no log or error of the consolidator holds a database name or the content of an item.
- **Resource bounds**: the DynamoDB store reads at most 100 chunks in one result page. At most `Config.MemoryCap` rows wait in a `Recorder` to be sent, and a running flush holds at most as many again. Between two calls of `Send` the direct sink remembers the chunks of at most `MemoryCap` pages. A read of a `Reader` calls `Store.Range` once for each archive from the finest to the selected one, so at most once for each configured archive, and an empty range calls none. Its memory grows with the chunks that the store returns and with the number of points, not with the length of the range. The consolidator handles the records of a batch in order, at most 100 of them as the construct connects it, each with an item that DynamoDB limits in size.
- **Time**: a flush ends within `FlushTimeout`, or at an earlier deadline of the caller, when the sender returns once its context is done, as the direct sink does over a store that respects its context. During an invocation the middleware of section 5.6 ends a flush 100 ms before the deadline of the invocation if that is before `FlushTimeout`. The consolidator ends 1 s before the deadline of its invocation, and reports the records that are left as failed.
- **Concurrency guarantees**: every value of package `unwatch` is immutable and safe for concurrent use, `PageKey` and `SegmentID` included, except `Rows`, `Config`, `Chunk`, `Recorder`, `Delivery`, `Drops`, `Query` and `Point`. A `Drops`, a `Query` and a `Point` are plain values that their holder can change, and goroutines may share them while nobody does. `Rows` changes in place, and its user protects it with a lock, as the Recorder does (section 5.2). The owner of a `Config` can change its fields, and its copies share the list of archives; `Resolve` only reads them, and goroutines may share a `Config` while nobody changes it. A `Chunk` and a `Delivery` hold the bytes of segments, which their owner can change, and goroutines may share them while nobody does. A `Recorder` and a `direct.Sink` change in place and are safe for concurrent use. A `Store` is safe for concurrent use. A `Reader` and a `Snapshot` are immutable and safe for concurrent use, start no goroutine and never write. Only a due flush of a `Recorder` and `Send` of the direct sink start goroutines, `Send` at most 16, and none outlives its flush; a store starts none. Neither the package, a sink nor a store keeps mutable package state. The wrapped handlers of `unwatch/lambda` and the callback of `OnShutdown` are safe for concurrent use if the handler and the rule are. That package starts no goroutine of its own, so its only one is that of a due flush, joined before the return, and it keeps no mutable package state. `Start` hands the process to the runtime library, which starts its own goroutines. A `consolidator.Consolidator` keeps no state between calls, starts no goroutine and is safe for concurrent use if the store is. The constructs of `unwatch/iac` are not safe for concurrent use, like every construct of the CDK.
- **Supported Go versions**: Go 1.27 or later, the minimum in `go.mod`, because the declaration of streams uses generic methods. Until Go 1.28 is released this is one release instead of two (ADR 012).
