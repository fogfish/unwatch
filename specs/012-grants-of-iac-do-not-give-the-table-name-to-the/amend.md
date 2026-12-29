# Specification amendments

Append-only: `tars amend` writes each entry, `tars spec` and `tars lint` read the specification merged with them. Fold them into the specification (each rationale into its appendix), then empty this file down to this preamble.

<!-- amend B0012 config.source -->
<!-- why: The grants give the functions of a client the name of the table, which ddb.FromEnvironment reads (BUG-001 of F0009) -->

<a id="config.source"></a>
### 9.3 One source of truth

Writers, aggregator, consolidator and readers must agree on archives and on the stream schema. The functions of a client and its CDK app import the same Go values of both. The consolidator is a program of the library, so the CDK construct gives it the table name, the archives and the schema in its environment, and only that program reads them. Queue mode, with its queue and its aggregator, is not implemented.

**The grants give the functions of a client the name of the table, and only that.** CloudFormation chooses the name at deployment, so it cannot be a shared Go value. `GrantWrite` and `GrantRead` of package `unwatch/iac` set the variable `CONFIG_UNWATCH_DDB` on the function that they permit to use the table, and `ddb.FromEnvironment` makes the store of the table that it names. A grantee that takes no variable, such as a role, an alias or an imported function, gets the permission only, and the client passes the name. A function serves one deployment through the grants: a grant of a second one is an error at synthesis and changes nothing on the function. `ddb.New` takes the name as an argument and reads no environment.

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

<!-- amend B0012 arch.glossary -->
<!-- why: Principle II: the glossary names ddb.TableVariable, ddb.FromEnvironment and what the grants do (BUG-001 of F0009) -->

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
| infrastructure | The resources of one deployment in a stack of the client: the table, the consolidator, what connects them, and the permissions of the functions of the client | `iac.New`, `iac.Infrastructure`, `iac.Props`, `Props.Config`, `Props.TableName`, `Props.RemovalPolicy`, `Props.Alarm`, `Infrastructure.Table`, `Infrastructure.Alarm` |
| grant | What lets a function of the client use the table: the permission to write or to read, and the table variable where the grantee can take one. A function serves one infrastructure through its grants | `Infrastructure.GrantWrite`, `Infrastructure.GrantRead` |
| target chunk | The chunk with the number of the source chunk in a page of the next archive, which receives its rows | unexported, in `consolidator` |
| failure bucket | The on-failure destination of the consolidator, which keeps the complete record of each consolidation that was given up | no identifier |
| settings of the consolidator | The table name, the archives and the schema in serialised form, which the construct puts into the environment of the consolidator | `FormatArchives`, `ParseArchives`, `FormatSchema`, `ParseSchema` |
| name of a database | The stored text of a database: a kind and an identity, separated by the first `:` | `NewDatabase`, which reads what `Database.String` gives |
| rows of a span | The cells of rows whose row starts in a span of time, as new rows of the same step | `Rows.Between` |
