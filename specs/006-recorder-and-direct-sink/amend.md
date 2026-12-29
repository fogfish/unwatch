# Specification amendments

Append-only: `tars amend` writes each entry, `tars spec` and `tars lint` read the specification merged with them. Fold them into the specification (each rationale into its appendix), then empty this file down to this preamble.

<!-- amend F0006 write.recorder -->
<!-- why: the memory cap is 10,000 rows by default; the self-metrics have names and Recorder.Drops returns their counts -->

<a id="write.recorder"></a>
### 5.2 Recorder

- It holds rows keyed by `(database, minute, stream)`. Recording is a map update under a mutex.
- It checks the flush deadline at the start of an invocation, because a frozen environment cannot run timers. If its oldest sample is older than `W` (60 s by default), it flushes concurrently with the handler and joins before the response. The flush then hides behind the handler's own latency. The middleware of section 5.6 does this.
- On environment shutdown it tries to flush what remains. **This is best effort, not a guarantee** (below).
- **A direct-mode flush sends one update per database and page**, at most 16 in parallel. A function shared by many databases may flush hundreds at once. Queue mode sends them together in one message, or a few.
- If an update or message fails, or is not sent before `FlushTimeout`, the Recorder keeps the encoded segment with its id and resends it unchanged on the next invocation. Merging it with newer data under a new id could count it twice, because a failed call may still have succeeded. Direct mode retries each update separately, so one failure does not resend the others. Memory is capped; beyond the cap the oldest rows are dropped and counted in a self-metric.
- A metrics failure never fails the application's request.

**The memory cap is 10,000 rows by default**, and `Config.MemoryCap` changes it. A row is one entry of the key above: one stream or label value of one database in one minute. The rows inside a kept segment count as well. A kept segment cannot be changed, so it is dropped as a whole when its turn comes. Counting rows also bounds the bytes, because a histogram row has at most 504 buckets.

**A row that is older than `LateLimit` is dropped and not sent**, and so is a kept segment whose oldest row is. This happens after an environment was frozen for long. Its page may already be consolidated, and a write would then change it (section 9.2).

**Self-metrics count what the Recorder drops.** `Recorder.Drops()` returns them as a value of type `Drops`. They count from the creation of the Recorder and never go down:

| Self-metric | Counts | Dropped because |
| --- | --- | --- |
| `Invalid` | samples | the value does not fit the stream type, or the sample has no stream |
| `Undeclared` | samples | the schema of the Recorder does not have the stream |
| `Unbound` | samples | no database was found (section 5.7) |
| `Late` | rows | they were older than `LateLimit` when they were to be sent |
| `Overflow` | rows | they were the oldest beyond the memory cap |

A dropped sample counts once, for the first reason that applies in this order. Unwatch does not write these counts to any database: an unbound sample has none, and the library does not choose where its own numbers go. An application that wants their history records them as streams of its own. A dropped segment may already have been stored, if its update failed after it was applied, so `Late` and `Overflow` are upper bounds of the loss.

**Freshness.** With traffic, data is visible after about `W` in direct mode, and after at most about `W` plus the aggregation window in queue mode. The last samples of an environment that goes idle wait until its next invocation or its shutdown.

**Shutdown is not guaranteed.** By default Lambda kills an idle Go function without any signal. `lambda.WithEnableSIGTERM` registers an internal extension, after which Lambda sends SIGTERM about 500 ms before SIGKILL when it retires an environment. AWS documents this sequence but does not promise it for every environment. After a crash or an out-of-memory kill there is no process left to flush, and 500 ms may be too short if the connection to AWS must be reopened.

The design therefore treats the shutdown flush as an improvement and never relies on it. **Without it, an environment loses only the samples recorded since its last flush**, which span at most `W`. This matters most for a database with sparse traffic, where those samples may be most of its data. If that is not acceptable, set `W` to 0: every invocation flushes before it returns, for one write per database and call.

<!-- amend F0006 write.binding -->
<!-- why: the default database is a config field, as the maintainer decided in round 1 of F0001; unbound samples are counted in Unbound -->

<a id="write.binding"></a>
### 5.7 Binding a request to a database

Configuration belongs to the deployment, but the database belongs to the sample. Two kinds of function differ in when they know it:

| | Dedicated function | Shared function |
| --- | --- | --- |
| Example | One Lambda per tenant | One API for all tenants |
| Database known | When the environment starts | On each request |
| Binding | Default of the Recorder | `context.Context` of the request |
| Buffering in memory | Merges well | Merges little, because successive calls for a database reach different environments |
| Suitable mode | Direct | Direct for a small fleet, queue above about 2.5 M calls a month |
| Last samples of a quiet database | Wait for its own next call, or shutdown | Flushed by the next due call to that environment, for any database |

```go
// dedicated function: one default, set on its own copy of the configuration
cfg.DefaultDatabase = db
rec, err := unwatch.NewRecorder(cfg, schema, sink)

// shared function: bind once per request
func handler(ctx context.Context, req Request) (Response, error) {
	ctx = unwatch.WithDatabase(ctx, unwatch.DB(gold.ToIRI[Tenant](req.TenantID)))

	// anywhere below, without naming the database
	rec.Record(ctx, requests.Add(1), latency.Observe(elapsed))
}
```

**The Recorder is given the schema**, because it encodes the segments, and its constructor returns an error for a configuration that is not valid. The examples of sections 5.5 and 5.6 leave out both.

**`DefaultDatabase` is the one field of `Config` that belongs to a function** and not to the deployment. It is not part of the settings that all functions share (section 9.3).

**The database of a sample is the first one found** in this order:

1. named explicitly, as in `unwatchslog.Database(db)` or `Absorb(db, ...)`;
2. bound to the context;
3. the Recorder's default.

If there is none, the sample is dropped and counted in the self-metric `Unbound` (section 5.2). The request does not fail.

- **A shared function sets no default.** Otherwise samples of a request that was never bound would silently go to the default database.
- **The binding is never state of the Recorder.** A "current database" would mix databases as soon as goroutines or requests overlap. The context follows each request.
- **A binding may name several databases**, as in `WithDatabase(ctx, tenant, fleet)`. Each sample is then recorded once in each of them, which is how totals are kept (section 8). A nested binding replaces the outer one. A database named twice counts once, and a zero one is ignored. A binding that names none leaves the request unbound, also inside another binding.
- **Bind each record of a batch, not the invocation.** One SQS or stream event may contain records of many databases.
- **Bind to a verified identity**, such as an authorizer claim, and not to a value the client can choose (section 12).
- **An isolated function in carrier mode needs no binding, and ignores one.** Its caller names the database (section 5.5).

If the event itself identifies the database, the middleware can bind it before the handler runs:

```go
lambda.Start(unwatchlambda.WrapFor(rec, databases, handler))

// databases of an event; none leaves the request unbound
func databases(ctx context.Context, req Request) []unwatch.Database
```

`WrapFor` is `Wrap` plus `WithDatabase`. A handler that learns the database later uses `Wrap` and binds the context itself.

<!-- amend F0006 arch.glossary -->
<!-- why: Principle II: the glossary names the terms and identifiers of the Recorder and the direct sink -->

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
| clock | What tells a recorder and a sink the time | `Config.Clock` |
| direct sink | The sink that writes each segment to a store with one append | `direct.Sink`, `direct.New`, `direct.Sink.Send` |
| environment name | The text that tells the writers of one page apart, such as the log stream name | argument of `direct.New` |
| flush counter | The number that a direct sink raises for each flush. A segment id is calculated from it and the environment name | unexported, in `direct.Sink` |

<!-- amend F0006 arch.nfr -->
<!-- why: the Recorder adds a hot path, resource bounds and goroutines -->

<a id="arch.nfr"></a>
## Non-functional requirements

- **Hot paths**: `Recorder.Record` and the `Rows.Add` that it calls for every sample; `Rows.Merge` and `Schema.Decode`, which the Reader calls for every segment; and `Schema.Encode`, which every flush calls. All have a benchmark that reports allocations.
- **Performance budget**: `Rows.Add` to a cell and bucket that already exist allocates no memory, and `Recorder.Record` of a sample whose row and bucket exist allocates none either. No time budget is set.
- **Untrusted input**: the memory and the time that `Schema.Decode` uses are bounded by the length of the segment. The caller limits them by the length it accepts. A number in the segment never sizes an allocation. A stored item is untrusted as well: a store validates it as a whole before it yields its chunk, and no stored item causes a panic.
- **Resource bounds**: the DynamoDB store reads at most 100 chunks in one result page. At most `Config.MemoryCap` rows wait in a `Recorder` to be sent, and a running flush holds at most as many again. Between two calls of `Send` the direct sink remembers the chunks of at most `MemoryCap` pages.
- **Time**: a flush ends within `FlushTimeout`, or at an earlier deadline of the caller, when the store respects its context.
- **Concurrency guarantees**: every value of package `unwatch` is immutable and safe for concurrent use, `PageKey` and `SegmentID` included, except `Rows`, `Config`, `Chunk`, `Recorder` and `Delivery`. `Rows` changes in place, and its user protects it with a lock, as the Recorder does (section 5.2). The owner of a `Config` can change its fields, and its copies share the list of archives; `Resolve` only reads them, and goroutines may share a `Config` while nobody changes it. A `Chunk` and a `Delivery` hold the bytes of segments, which their owner can change, and goroutines may share them while nobody does. A `Recorder` and a `direct.Sink` change in place and are safe for concurrent use. A `Store` is safe for concurrent use. Only a due flush of a `Recorder` and `Send` of the direct sink start goroutines, `Send` at most 16, and none outlives its flush; a store starts none. Neither the package, a sink nor a store keeps mutable package state.
- **Supported Go versions**: the two most recent releases, 1.26 and 1.27 today. The minimum in `go.mod` is `go 1.26`.

<!-- amend F0006 config.source -->
<!-- why: Config gains MemoryCap, Clock and the field of the default database -->

<a id="config.source"></a>
### 9.3 One source of truth

Writers, aggregator, consolidator and readers must agree on archives and on the stream schema. The CDK construct serialises the configuration once and passes it to every function as an environment variable. It creates the queue and the aggregator only in queue mode.

Configuration applies to the whole deployment, however many databases a function serves. Retention per database is possible later because expiry is stored on each page, but it is not in the first version.

**Three fields of `Config` serve a Recorder in its own process.** `MemoryCap` is how many rows may wait in it to be sent, 10,000 by default (section 5.2). `Clock` tells the time, and nil, the default, stands for `time.Now`. `DefaultDatabase` receives the samples of requests that are not bound (section 5.7). It belongs to one function and is not shared with the others, and `Clock` is code and is not serialised.

<!-- amend F0006 storage.page -->
<!-- why: a restarted process must repeat no segment id -->

<a id="storage.page"></a>
### 6.1 Page

```text
db    database                          S     e.g. "tenant:acme", "instance:i-7f3a"
page  <archive><page number><chunk>     S     e.g. "0" "0apgx" "00"
t     expiry, Unix seconds              N     DynamoDB TTL
<segment id>  segment                   B     one attribute per flush
<segment id>  segment                   B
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

<!-- amend F0006 write.recorder -->
<!-- why: a clock without a page makes a sample invalid; rows in flight are outside the memory cap -->

<a id="write.recorder"></a>
### 5.2 Recorder

- It holds rows keyed by `(database, minute, stream)`. Recording is a map update under a mutex.
- It checks the flush deadline at the start of an invocation, because a frozen environment cannot run timers. If its oldest sample is older than `W` (60 s by default), it flushes concurrently with the handler and joins before the response. The flush then hides behind the handler's own latency. The middleware of section 5.6 does this.
- On environment shutdown it tries to flush what remains. **This is best effort, not a guarantee** (below).
- **A direct-mode flush sends one update per database and page**, at most 16 in parallel. A function shared by many databases may flush hundreds at once. Queue mode sends them together in one message, or a few.
- If an update or message fails, or is not sent before `FlushTimeout`, the Recorder keeps the encoded segment with its id and resends it unchanged on the next invocation. Merging it with newer data under a new id could count it twice, because a failed call may still have succeeded. Direct mode retries each update separately, so one failure does not resend the others. Memory is capped; beyond the cap the oldest rows are dropped and counted in a self-metric.
- A metrics failure never fails the application's request.

**The memory cap is 10,000 rows by default**, and `Config.MemoryCap` changes it. A row is one entry of the key above: one stream or label value of one database in one minute. The rows inside a kept segment count as well. A kept segment cannot be changed, so it is dropped as a whole when its turn comes. Counting rows also bounds the bytes, because a histogram row has at most 504 buckets.

**The rows that a running flush is sending do not count against the cap** until they come back as kept segments. They are the oldest ones and cannot be given up while they are sent, so counting them would drop the newest rows instead. A Recorder therefore holds at most the cap of waiting rows, and at most as many again while a flush sends.

**A row that is older than `LateLimit` is dropped and not sent**, and so is a kept segment whose oldest row is. This happens after an environment was frozen for long. Its page may already be consolidated, and a write would then change it (section 9.2).

**Self-metrics count what the Recorder drops.** `Recorder.Drops()` returns them as a value of type `Drops`. They count from the creation of the Recorder and never go down:

| Self-metric | Counts | Dropped because |
| --- | --- | --- |
| `Invalid` | samples | the value does not fit the stream type, the sample has no stream, or the clock shows a time that has no page |
| `Undeclared` | samples | the schema of the Recorder does not have the stream |
| `Unbound` | samples | no database was found (section 5.7) |
| `Late` | rows | they were older than `LateLimit` when they were to be sent |
| `Overflow` | rows | they were the oldest beyond the memory cap |

A dropped sample counts once, for the first reason that applies in this order. Unwatch does not write these counts to any database: an unbound sample has none, and the library does not choose where its own numbers go. An application that wants their history records them as streams of its own. A dropped segment may already have been stored, if its update failed after it was applied, so `Late` and `Overflow` are upper bounds of the loss.

**Freshness.** With traffic, data is visible after about `W` in direct mode, and after at most about `W` plus the aggregation window in queue mode. The last samples of an environment that goes idle wait until its next invocation or its shutdown.

**Shutdown is not guaranteed.** By default Lambda kills an idle Go function without any signal. `lambda.WithEnableSIGTERM` registers an internal extension, after which Lambda sends SIGTERM about 500 ms before SIGKILL when it retires an environment. AWS documents this sequence but does not promise it for every environment. After a crash or an out-of-memory kill there is no process left to flush, and 500 ms may be too short if the connection to AWS must be reopened.

The design therefore treats the shutdown flush as an improvement and never relies on it. **Without it, an environment loses only the samples recorded since its last flush**, which span at most `W`. This matters most for a database with sparse traffic, where those samples may be most of its data. If that is not acceptable, set `W` to 0: every invocation flushes before it returns, for one write per database and call.

<!-- amend F0006 arch.nfr -->
<!-- why: Drops is a plain value that its holder can change, and the time limit depends on the sender -->

<a id="arch.nfr"></a>
## Non-functional requirements

- **Hot paths**: `Recorder.Record` and the `Rows.Add` that it calls for every sample; `Rows.Merge` and `Schema.Decode`, which the Reader calls for every segment; and `Schema.Encode`, which every flush calls. All have a benchmark that reports allocations.
- **Performance budget**: `Rows.Add` to a cell and bucket that already exist allocates no memory, and `Recorder.Record` of a sample whose row and bucket exist allocates none either. No time budget is set.
- **Untrusted input**: the memory and the time that `Schema.Decode` uses are bounded by the length of the segment. The caller limits them by the length it accepts. A number in the segment never sizes an allocation. A stored item is untrusted as well: a store validates it as a whole before it yields its chunk, and no stored item causes a panic.
- **Resource bounds**: the DynamoDB store reads at most 100 chunks in one result page. At most `Config.MemoryCap` rows wait in a `Recorder` to be sent, and a running flush holds at most as many again. Between two calls of `Send` the direct sink remembers the chunks of at most `MemoryCap` pages.
- **Time**: a flush ends within `FlushTimeout`, or at an earlier deadline of the caller, when the sender returns once its context is done, as the direct sink does over a store that respects its context.
- **Concurrency guarantees**: every value of package `unwatch` is immutable and safe for concurrent use, `PageKey` and `SegmentID` included, except `Rows`, `Config`, `Chunk`, `Recorder`, `Delivery` and `Drops`. A `Drops` is a plain value that its holder can change, and goroutines may share it while nobody does. `Rows` changes in place, and its user protects it with a lock, as the Recorder does (section 5.2). The owner of a `Config` can change its fields, and its copies share the list of archives; `Resolve` only reads them, and goroutines may share a `Config` while nobody changes it. A `Chunk` and a `Delivery` hold the bytes of segments, which their owner can change, and goroutines may share them while nobody does. A `Recorder` and a `direct.Sink` change in place and are safe for concurrent use. A `Store` is safe for concurrent use. Only a due flush of a `Recorder` and `Send` of the direct sink start goroutines, `Send` at most 16, and none outlives its flush; a store starts none. Neither the package, a sink nor a store keeps mutable package state.
- **Supported Go versions**: the two most recent releases, 1.26 and 1.27 today. The minimum in `go.mod` is `go 1.26`.
