# Specification amendments

Append-only: `tars amend` writes each entry, `tars spec` and `tars lint` read the specification merged with them. Fold them into the specification (each rationale into its appendix), then empty this file down to this preamble.

<!-- amend F0010 arch.glossary -->
<!-- why: Principle II: the glossary names the terms and identifiers of carrier mode -->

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
| DynamoDB store | The store that keeps each chunk as one item of a DynamoDB table | `ddb.Store`, `ddb.New`, `ddb.FromEnvironment` |
| table variable | The environment variable `CONFIG_UNWATCH_DDB`, which holds the name of the table of a function. A grant sets it, and `ddb.FromEnvironment` reads it | `ddb.TableVariable` |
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
| self-metrics | The counts of what a recorder dropped, by reason: invalid, undeclared and unbound samples, late and overflow rows, and refused payloads | `Drops`, `Recorder.Drops`, `Drops.Invalid`, `Drops.Undeclared`, `Drops.Unbound`, `Drops.Late`, `Drops.Overflow`, `Drops.Refused` |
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
| infrastructure | The resources of one deployment in a stack of the client: the table, the consolidator, what connects them, and the permissions of the functions of the client | `iac.New`, `iac.Infrastructure`, `iac.Props`, `Props.Config`, `Props.TableName`, `Props.RemovalPolicy`, `Props.Alarm`, `Infrastructure.Table`, `Infrastructure.Alarm` |
| grant | What lets a function of the client use the table: the permission to write or to read, and the table variable where the grantee can take one. A function serves one infrastructure through its grants | `Infrastructure.GrantWrite`, `Infrastructure.GrantRead` |
| target chunk | The chunk with the number of the source chunk in a page of the next archive, which receives its rows | unexported, in `consolidator` |
| failure bucket | The on-failure destination of the consolidator, which keeps the complete record of each consolidation that was given up | no identifier |
| settings of the consolidator | The table name, the archives and the schema in serialised form, which the construct puts into the environment of the consolidator | `FormatArchives`, `ParseArchives`, `FormatSchema`, `ParseSchema` |
| name of a database | The stored text of a database: a kind and an identity, separated by the first `:` | `NewDatabase`, which reads what `Database.String` gives |
| rows of a span | The cells of rows whose row starts in a span of time, as new rows of the same step | `Rows.Between` |
| payload | The bytes that carry the rows of a function in carrier mode to its caller: rows of absolute time, with a version of their own and the length of their interval. It names no database and has no identity | `Recorder.Drain`, `Recorder.Absorb` |
| carrier sink | The sink that sends nothing: a recorder that is made with it returns its rows as payloads | `carrier.Sink`, `carrier.New`, `carrier.Sink.Send` |
| carrier mode | The mode of a recorder that was made with the carrier sink. It records without a database and does not flush | a `Recorder` made with `carrier.New` |
| payload limit | The greatest length of a payload in bytes, 262,144 by default. It bounds what is drained and what is absorbed | `Config.PayloadLimit` |
| refused payload | A payload that was dropped whole, because it could not be absorbed | `Drops.Refused` |

<!-- amend F0010 write.carrier -->
<!-- why: The issue builds Drain, Absorb and the carrier sink: the payload limit, the refusals and another sink were open, and WrapCarrier is not implemented yet -->

<a id="write.carrier"></a>
### 5.5 Carrier mode (functions without a route to AWS)

An isolated function, for example one in a VPC without endpoints, returns its metrics inside its response. The calling function merges them into its own Recorder. This needs neither a VPC endpoint nor a NAT gateway.

```go
// isolated function: the carrier sink needs no AWS access
rec, err := unwatch.NewRecorder(cfg, schema, carrier.New())

func handler(ctx context.Context, req Request) (Response, error) {
	rec.Drain()       // start empty
	defer rec.Drain() // leave nothing behind
	rec.Record(ctx, requests.Add(1))
	return Response{Body: body, Metrics: rec.Drain()}, nil
}

// calling function: merge into the database it chooses
rec.Absorb(db, response.Metrics)
```

- **The isolated function drains its Recorder.** It calls `Drain` at the start of an invocation, deferred, and into its response, so that nothing of one invocation reaches another. The middleware `WrapCarrier` (section 5.6), which is to do this on every return path, and the `Carrier` type, which is to add one optional JSON field `_metrics` to a response, are not implemented yet.
- **The calling function needs one explicit line.** Only the application knows which database a call was for. Its own `Wrap` later flushes the absorbed metrics with the rest.
- **The caller names the database.** The payload does not, so an isolated function cannot write into another database. Its bytes are in the block [example.payload].
- **Metrics never outlive their invocation.** The next one may serve another database, and its caller would absorb them into the wrong one. What cannot be returned is therefore discarded.
- **Rows keep the time of the measurement**, not of the forwarding.
- **Every caller must absorb**, including those that invoke the function for asynchronous work.
- **A payload is bounded on both sides** by `Config.PayloadLimit`, 262,144 bytes by default. `Drain` leaves out the oldest rows beyond it and counts them as `Overflow`. `Absorb` refuses a longer payload without decoding it.
- **Bad payloads are dropped and counted.** `Absorb` never fails the request. It refuses a payload whole that is longer than the limit, damaged, of an unknown version, with a stream that the schema does not have, with another interval length than the finest archive of the reader, or with a time that has no page, and counts it in `Drops.Refused`. This allows the two functions to be deployed separately.
- **Only a Recorder in carrier mode is drained.** On a Recorder with another sink `Drain` returns nothing and changes nothing, because a payload would mix the databases.
- **A Go error carries no metrics.** Lambda then returns only the error message, so the metrics of that invocation are discarded. The caller records the failure and the elapsed time itself, as it must for a timeout or a crash. To keep detailed metrics of an expected failure, return it as a normal response with an error field.
- **The response field needs no order of deployment.** A caller that does not know it ignores it, and a response without it absorbs nothing. A new stream is deployed to the caller first.

The metrics then follow the caller's direct or queue mode. They cost no extra request, only the bytes in the response.

<!-- amend F0010 write.recorder -->
<!-- why: Drain and Absorb add the self-metric Refused, count in Late, Overflow and Unbound, and make any held minute due; carrier mode does not flush -->

<a id="write.recorder"></a>
### 5.2 Recorder

- It holds rows keyed by `(database, minute, stream)`. Recording is a map update under a mutex.
- It checks the flush deadline at the start of an invocation, because a frozen environment cannot run timers. If the first sample of any minute that it holds is older than `W` (60 s by default), it flushes concurrently with the handler and joins before the response. Rows that `Absorb` merged (section 5.5) count from their absorption, so they never postpone the flush of data that waits. The flush then hides behind the handler's own latency. The middleware of section 5.6 does this.
- On environment shutdown it tries to flush what remains. **This is best effort, not a guarantee** (below).
- **A direct-mode flush sends one update per database and page**, at most 16 in parallel. A function shared by many databases may flush hundreds at once. Queue mode sends them together in one message, or a few.
- If an update or message fails, or is not sent before `FlushTimeout`, the Recorder keeps the encoded segment with its id and resends it unchanged on the next invocation. Merging it with newer data under a new id could count it twice, because a failed call may still have succeeded. Direct mode retries each update separately, so one failure does not resend the others. Memory is capped; beyond the cap the oldest rows are dropped and counted in a self-metric.
- **In carrier mode (section 5.5) it sends nothing.** Its rows have no database, its flushes do nothing, and `Drain` returns what it holds.
- A metrics failure never fails the application's request.

**The memory cap is 10,000 rows by default**, and `Config.MemoryCap` changes it. A row is one entry of the key above: one stream or label value of one database in one minute. The rows inside a kept segment count as well. A kept segment cannot be changed, so it is dropped as a whole when its turn comes. Counting rows also bounds the bytes, because a histogram row has at most 504 buckets.

**The rows that a running flush is sending do not count against the cap** until they come back as kept segments. They are the oldest ones and cannot be given up while they are sent, so counting them would drop the newest rows instead. A Recorder therefore holds at most the cap of waiting rows, and at most as many again while a flush sends.

**A row that is older than `LateLimit` is dropped and not sent**, and so is a kept segment whose oldest row is. This happens after an environment was frozen for long. Its page may already be consolidated, and a write would then change it (section 9.2). `Drain` and `Absorb` drop such rows as well.

**Self-metrics count what the Recorder drops.** `Recorder.Drops()` returns them as a value of type `Drops`. They count from the creation of the Recorder and never go down:

| Self-metric | Counts | Dropped because |
| --- | --- | --- |
| `Invalid` | samples | the value does not fit the stream type, the sample has no stream, the clock shows a time that has no page, or, in carrier mode, a time from the year 2262 on |
| `Undeclared` | samples | the schema of the Recorder does not have the stream |
| `Unbound` | samples; rows in `Absorb` | no database was found (section 5.7) |
| `Late` | rows | they were older than `LateLimit` when they were to be sent, drained or absorbed |
| `Overflow` | rows | they were the oldest beyond the memory cap, or beyond the payload limit in `Drain` |
| `Refused` | payloads | `Absorb` could not use them (section 5.5) |

A dropped sample counts once, for the first reason that applies in this order. A refused payload counts in `Refused` only. Unwatch does not write these counts to any database: an unbound sample has none, and the library does not choose where its own numbers go. An application that wants their history records them as streams of its own. A dropped segment may already have been stored, if its update failed after it was applied, so `Late` and `Overflow` are upper bounds of the loss.

**Freshness.** With traffic, data is visible after about `W` in direct mode, and after at most about `W` plus the aggregation window in queue mode. The last samples of an environment that goes idle wait until its next invocation or its shutdown.

**Shutdown is not guaranteed.** By default Lambda kills an idle Go function without any signal. `lambda.WithEnableSIGTERM` registers an internal extension, after which Lambda sends SIGTERM about 500 ms before SIGKILL when it retires an environment. AWS documents this sequence but does not promise it for every environment. After a crash or an out-of-memory kill there is no process left to flush, and 500 ms may be too short if the connection to AWS must be reopened.

The design therefore treats the shutdown flush as an improvement and never relies on it. **Without it, an environment loses only the samples recorded since its last flush**, which span at most `W`. This matters most for a database with sparse traffic, where those samples may be most of its data. If that is not acceptable, set `W` to 0: every invocation flushes before it returns, for one write per database and call.

<!-- amend F0010 write.binding -->
<!-- why: Absorb takes a database argument: the block says what the zero database means there -->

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

If there is none, the sample is dropped and counted in the self-metric `Unbound` (section 5.2). The request does not fail. `Absorb` with the zero database names none, so the default applies, and without one the rows of the payload are unbound.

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

<!-- amend F0010 config.source -->
<!-- why: The payload limit is a setting of the configuration, so that the bound on untrusted input can be configured -->

<a id="config.source"></a>
### 9.3 One source of truth

Writers, aggregator, consolidator and readers must agree on archives and on the stream schema. The functions of a client and its CDK app import the same Go values of both. The consolidator is a program of the library, so the CDK construct gives it the table name, the archives and the schema in its environment, and only that program reads them. Queue mode, with its queue and its aggregator, is not implemented.

**The grants give the functions of a client the name of the table, and only that.** CloudFormation chooses the name at deployment, so it cannot be a shared Go value. `GrantWrite` and `GrantRead` of package `unwatch/iac` set the variable `CONFIG_UNWATCH_DDB` on the function that they permit to use the table, and `ddb.FromEnvironment` makes the store of the table that it names. A grantee that takes no variable, such as a role, an alias or an imported function, gets the permission only, and the client passes the name. A function serves one deployment through the grants: a grant of a second one is an error at synthesis and changes nothing on the function. `ddb.New` takes the name as an argument and reads no environment.

Configuration applies to the whole deployment, however many databases a function serves. Retention per database is possible later because expiry is stored on each page, but it is not in the first version.

**Four fields of `Config` serve a Recorder in its own process.** `MemoryCap` is how many rows may wait in it to be sent, 10,000 by default (section 5.2). `PayloadLimit` is the greatest length in bytes of a carrier payload, of the one that `Drain` returns and of the one that `Absorb` accepts (section 5.5), 262,144 by default, and a negative value is refused. `Clock` tells the time, and nil, the default, stands for `time.Now`. `DefaultDatabase` receives the samples of requests that are not bound (section 5.7). It belongs to one function and is not shared with the others, and `Clock` is code and is not serialised.

**A Reader takes `XFF` and `Clock`.** `XFF` is the unknown limit `xff` of section 6.3, above 0 and at most 1, and 0.5 by default. It is a setting of the deployment, so that every dashboard shows the same gaps. `Clock` tells a Reader the time by which it selects a step and judges which intervals have not begun.

**The settings of the consolidator have a text form**, which `FormatArchives` and `FormatSchema` write and `ParseArchives` and `ParseSchema` read. It is no stored format: the consolidator of the same release reads it, and nothing else does.

```text
archives = archive *( "," archive )
archive  = id ":" step ":" page ":" retention      ; decimal, the last three in seconds
schema   = stream *( "," stream )
stream   = number ( "c" / "g" / "h" )              ; counter, gauge, histogram
```

The default archives are `0:60:3600:172800,1:900:14400:2764800,2:14400:86400:34560000`. A text is exactly what the writer gives for its value, so it has no signs, spaces or leading zeros. Archives satisfy the rules of section 9.2 that concern archives; the late limit is not part of them. A schema has at least one stream, with positive and unique numbers. A schema that is read from the text has no URNs, units, labels or heartbeats, so it serves to decode and to encode segments.

<!-- amend F0010 arch.failure -->
<!-- why: A payload that Absorb cannot use is a new failure with its own effect and bound -->

<a id="arch.failure"></a>
## 11. Failure behaviour

| Event | Effect | Bound |
| --- | --- | --- |
| Function times out, crashes or runs out of memory | Unflushed samples of that environment are lost | Samples since the last flush, spanning at most `W` |
| Isolated function returns an error (carrier mode) | Metrics of that invocation are discarded; the caller records the failure | One invocation |
| `Absorb` cannot use a payload: too long, damaged, of an unknown version or stream, of another interval length, or with a time without a page | The payload is dropped whole and counted in `Drops.Refused`; the request goes on | The metrics of one invocation of the isolated function |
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

<!-- amend F0010 arch.nfr -->
<!-- why: Principle I: the requirements state the bounds on untrusted payloads and the concurrency of Drain and Absorb -->

<a id="arch.nfr"></a>
## Non-functional requirements

- **Hot paths**: `Recorder.Record` and the `Rows.Add` that it calls for every sample; `Rows.Merge` and `Schema.Decode`, which the Reader calls for every segment; and `Schema.Encode`, which every flush calls. All have a benchmark that reports allocations.
- **Performance budget**: `Rows.Add` to a cell and bucket that already exist allocates no memory, and `Recorder.Record` of a sample whose row and bucket exist allocates none either. No time budget is set.
- **Untrusted input**: the memory and the time that `Schema.Decode` uses are bounded by the length of the segment. The caller limits them by the length it accepts. A number in the segment never sizes an allocation. A stored item is untrusted as well: a store validates it as a whole before it yields its chunk, and no stored item causes a panic. A record of the stream of a table is untrusted input too: the consolidator checks it under the rules of the store before it uses it, its conversion is fuzzed, no record causes a panic, and no log or error of the consolidator holds a database name or the content of an item. A carrier payload is untrusted input too: the memory and the time of `Absorb` are bounded by the length of the payload, which is judged first, against `Config.PayloadLimit`, no number in it sizes an allocation, and `Absorb` is fuzzed.
- **Resource bounds**: the DynamoDB store reads at most 100 chunks in one result page. At most `Config.MemoryCap` rows wait in a `Recorder` to be sent, and a running flush holds at most as many again. Between two calls of `Send` the direct sink remembers the chunks of at most `MemoryCap` pages. A read of a `Reader` calls `Store.Range` once for each archive from the finest to the selected one, so at most once for each configured archive, and an empty range calls none. Its memory grows with the chunks that the store returns and with the number of points, not with the length of the range. The consolidator handles the records of a batch in order, at most 100 of them as the construct connects it, each with an item that DynamoDB limits in size.
- **Time**: a flush ends within `FlushTimeout`, or at an earlier deadline of the caller, when the sender returns once its context is done, as the direct sink does over a store that respects its context. During an invocation the middleware of section 5.6 ends a flush 100 ms before the deadline of the invocation if that is before `FlushTimeout`. The consolidator ends 1 s before the deadline of its invocation, and reports the records that are left as failed.
- **Concurrency guarantees**: every value of package `unwatch` is immutable and safe for concurrent use, `PageKey` and `SegmentID` included, except `Rows`, `Config`, `Chunk`, `Recorder`, `Delivery`, `Drops`, `Query` and `Point`. A `Drops`, a `Query` and a `Point` are plain values that their holder can change, and goroutines may share them while nobody does. `Rows` changes in place, and its user protects it with a lock, as the Recorder does (section 5.2). The owner of a `Config` can change its fields, and its copies share the list of archives; `Resolve` only reads them, and goroutines may share a `Config` while nobody changes it. A `Chunk` and a `Delivery` hold the bytes of segments, which their owner can change, and goroutines may share them while nobody does. A `Recorder` and a `direct.Sink` change in place and are safe for concurrent use. `Drain` and `Absorb` are safe for concurrent use with every method of `Recorder`, start no goroutine and wait for no flush. The bytes of a payload belong to whoever got them from `Drain`, and `Absorb` neither changes nor keeps them. A `carrier.Sink` has no state and is safe for concurrent use. A `Store` is safe for concurrent use. A `Reader` and a `Snapshot` are immutable and safe for concurrent use, start no goroutine and never write. Only a due flush of a `Recorder` and `Send` of the direct sink start goroutines, `Send` at most 16, and none outlives its flush; a store starts none. Neither the package, a sink nor a store keeps mutable package state. The wrapped handlers of `unwatch/lambda` and the callback of `OnShutdown` are safe for concurrent use if the handler and the rule are. That package starts no goroutine of its own, so its only one is that of a due flush, joined before the return, and it keeps no mutable package state. `Start` hands the process to the runtime library, which starts its own goroutines. A `consolidator.Consolidator` keeps no state between calls, starts no goroutine and is safe for concurrent use if the store is. The constructs of `unwatch/iac` are not safe for concurrent use, like every construct of the CDK.
- **Supported Go versions**: Go 1.27 or later, the minimum in `go.mod`, because the declaration of streams uses generic methods. Until Go 1.28 is released this is one release instead of two (ADR 012).

<!-- amend F0010 example.payload after example.segment -->
<!-- why: The issue asks for the bytes of the carrier payload -->

<a id="example.payload"></a>
### A.7 A carrier payload

`Drain` of a recorder in carrier mode returns one payload, and `Absorb` takes it in the caller:

```text
payload = version  step  rows  row+  check
row     = offset   cells  cell+         as in a segment
```

| Field | Encoding | Value |
| --- | --- | --- |
| version | varint | 1 |
| step | varint | length of the interval in seconds, that of the finest archive of the writer |
| rows | varint | number of rows, at least 1 |
| row | as in [example.segment] | the first offset is the start of the row divided by the step, counted from the Unix epoch; every other one is relative to the previous row and at least 1 |
| check | 4 bytes, big-endian | CRC-32 (IEEE) of all bytes before it |

The rows of the segment of A.4, 09:05 and 09:06 on 2026-12-28, are this payload of 44 bytes, in hexadecimal:

```text
01                                      version 1
3c                                      step 60 s
02                                      2 rows
81bda50e 03                             row 29974145 (09:05), 3 cells
   02  03
   04  01
   07 01  03 f404 62 b802  03  34 01  03 01  0e 01
01 02                                   the next row (09:06), 2 cells
   02  01
   07 01  01 69 69 00  01  35 01
98 94 2b d3                             CRC-32 of the 40 bytes above
```

**A payload names no database.** Its rows go to the database that the caller gives to `Absorb`.

**A payload stands on its own, unlike a segment.** It says the length of its intervals and counts its rows from the Unix epoch, because its reader does not know the page. It has a check of its content, so that a payload that was cut or changed on the way is detected. The check detects damage and not intent.

**`Absorb` accepts a payload as a whole, or drops it whole and counts it in `Drops().Refused`.** It checks in this order:

| Check | Refused when |
| --- | --- |
| length | above `Config.PayloadLimit`; nothing is read |
| version | not 1 |
| check | fewer than 4 bytes left, or not the CRC of the rest |
| step | not that of the finest archive of the reader |
| rows | 0, or more than follow |
| each row and cell | the rules of a segment, unknown stream included; an unknown label index is kept |
| end | bytes are left between the last row and the check |
| time | the latest row has no page in the finest archive |

An announced number only ends a loop and sizes no allocation. An empty payload is no payload: nothing is checked or counted.

**Version 1 never changes.** A different layout takes a new version, and the caller reads it before any function writes it. A new stream is deployed to the caller first.
