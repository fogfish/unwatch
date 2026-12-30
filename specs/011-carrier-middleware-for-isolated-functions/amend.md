# Specification amendments

Append-only: `tars amend` writes each entry, `tars spec` and `tars lint` read the specification merged with them. Fold them into the specification (each rationale into its appendix), then empty this file down to this preamble.

<!-- amend F0011 arch.glossary -->
<!-- why: Principle II: the glossary names the carrier and the response limit -->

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
| middleware | What connects a recorder to the life cycle of a Lambda function, so that the application places no flush call | package `lambda`: `Wrap`, `WrapFor`, `Start`, `WrapCarrier` |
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
| carrier | The part of a response that holds the payload of one invocation in the JSON field `_metrics`, which is left out when there is none | `lambda.Carrier`, `Carrier.Metrics`, `Carrier.Attach` |
| response limit | 6,291,456 bytes, the longest response that Lambda returns to a synchronous caller | unexported, in package `lambda` |

<!-- amend F0011 write.carrier -->
<!-- why: The issue implements the carrier and its middleware -->

<a id="write.carrier"></a>
### 5.5 Carrier mode (functions without a route to AWS)

An isolated function, for example one in a VPC without endpoints, returns its metrics inside its response. The calling function merges them into its own Recorder. This needs neither a VPC endpoint nor a NAT gateway.

```go
// isolated function: the response embeds the carrier, the middleware fills it
type Response struct {
	unwatchlambda.Carrier        // adds one optional JSON field, "_metrics"
	Body string `json:"body"`
}

// the carrier sink needs no AWS access
rec, err := unwatch.NewRecorder(cfg, schema, carrier.New())

func handler(ctx context.Context, req Request) (Response, error) {
	rec.Record(ctx, requests.Add(1))
	return Response{Body: body}, nil
}

lambda.Start(unwatchlambda.WrapCarrier(rec, handler))

// calling function: merge into the database it chooses
rec.Absorb(db, response.Metrics)
```

- **The isolated function uses middleware.** `WrapCarrier` ([write.middleware]) drains its Recorder on every way out of an invocation and attaches the payload to a successful response, so that no return path can forget the metrics or leave them for the next invocation. The handler only records.
- **A response that cannot embed the type** is drained by the application itself. It calls `Drain` at the start of an invocation, deferred, and into its response, so that nothing of one invocation reaches another.
- **The calling function needs one explicit line.** Only the application knows which database a call was for. Its own `Wrap` later flushes the absorbed metrics with the rest.
- **The caller names the database.** The payload does not, so an isolated function cannot write into another database. Its bytes are in the block [example.payload].
- **Metrics never outlive their invocation.** The next one may serve another database, and its caller would absorb them into the wrong one. What cannot be returned is therefore discarded.
- **Rows keep the time of the measurement**, not of the forwarding.
- **Every caller must absorb**, including those that invoke the function for asynchronous work.
- **A payload is bounded on both sides** by `Config.PayloadLimit`, 262,144 bytes by default. `Drain` leaves out the oldest rows beyond it and counts them as `Overflow`. `Absorb` refuses a longer payload without decoding it.
- **Metrics never make a response too long.** A response that is longer than the response limit with its metrics goes out without them ([write.middleware]).
- **Bad payloads are dropped and counted.** `Absorb` never fails the request. It refuses a payload whole that is longer than the limit, damaged, of an unknown version, with a stream that the schema does not have, with another interval length than the finest archive of the reader, or with a time that has no page, and counts it in `Drops.Refused`. This allows the two functions to be deployed separately.
- **Only a Recorder in carrier mode is drained.** On a Recorder with another sink `Drain` returns nothing and changes nothing, because a payload would mix the databases.
- **A Go error carries no metrics.** Lambda then returns only the error message, so the metrics of that invocation are discarded. The caller records the failure and the elapsed time itself, as it must for a timeout or a crash. To keep detailed metrics of an expected failure, return it as a normal response with an error field.
- **The response field needs no order of deployment.** A caller that does not know it ignores it, and a response without it absorbs nothing. A new stream is deployed to the caller first.

The metrics then follow the caller's direct or queue mode. They cost no extra request, only the bytes in the response.

<!-- amend F0011 write.middleware -->
<!-- why: The block gave no response limit, no rule for streams and none for concurrent invocations -->

<a id="write.middleware"></a>
### 5.6 Lambda middleware

`unwatch/lambda` connects the Recorder to the life cycle of a Go Lambda function, so the application does not manage flushing itself.

```go
import unwatchlambda "github.com/fogfish/unwatch/lambda"

func main() {
	rec, err := unwatch.NewRecorder(cfg, schema, sink)
	if err != nil {
		panic(err)
	}
	unwatchlambda.Start(rec, handler) // Wrap, plus the shutdown flush
}
```

`Start` is a shorthand. The parts can be combined with other middleware:

```go
lambda.StartWithOptions(
	unwatchlambda.Wrap(rec, handler),
	lambda.WithEnableSIGTERM(unwatchlambda.OnShutdown(rec)),
)
```

**The only reliable moment to flush is before the handler returns.** After the response, Lambda may freeze the environment, and a goroutine left running may never finish. Every flush is therefore joined before the return.

| Moment | `W` > 0 (default 60 s) | `W` = 0 |
| --- | --- | --- |
| Invocation starts | If the oldest sample is older than `W`, start a flush in parallel with the handler | Nothing |
| Handler finishes | Wait for that flush. Samples of this invocation stay for a later one | Flush everything and wait |
| Environment shuts down | Flush what remains, best effort (section 5.2) | Normally nothing remains |

With `W` > 0 the flush usually hides behind the handler; a handler faster than the flush waits for the difference. With `W` = 0 every invocation waits for a whole write.

```go
func Wrap[In, Out any](
	rec *unwatch.Recorder,
	h func(context.Context, In) (Out, error),
) func(context.Context, In) (Out, error) {
	return func(ctx context.Context, in In) (Out, error) {
		flush, cancel := flushContext(ctx) // the deadline of ctx, 100 ms earlier
		defer cancel()
		wait := rec.FlushIfDue(flush) // W > 0: starts in parallel
		defer func() {
			wait()
			rec.FlushIfEveryCall(flush) // W = 0: flushes now
		}()
		return h(ctx, in)
	}
}
```

- **The handler's outcome is untouched.** `defer` also flushes after an error or a panic, and the panic continues. A failed flush is kept for the next invocation and never becomes the handler's error.
- **A flush cannot use up the invocation.** It has its own timeout, `FlushTimeout`, shortened when the invocation has less time left. The middleware leaves a reserve of 100 ms before the deadline of the invocation: the time for a sender to return and for the runtime to encode and send the response. A flush ends at `FlushTimeout`, or at the deadline of the invocation minus the reserve if that is earlier. When 100 ms or less are left, nothing is taken or sent, and the samples stay for a later flush. A flush that times out is treated as failed. The handler sees the deadline of the invocation, not the shortened one. The shutdown flush has no reserve, because no invocation waits for it.
- **It wraps the typed function**, not the `lambda.Handler` interface, which returns bytes and would buffer a streamed `io.Reader` response. Samples recorded while such a stream is being read belong to a later flush.
- **It only manages flushing.** The application chooses the database and records its own metrics, because the middleware cannot know which database an event belongs to. `WrapFor` lets the application supply that rule (section 5.7).

**Carrier mode has its own wrapper.** An isolated function has no route to a store, so there is nothing to flush and no use for SIGTERM. `WrapCarrier` replaces `Start` and `Wrap` there, and `Carrier` is what a response embeds for it:

```go
type Carrier struct {
	Metrics []byte `json:"_metrics,omitempty"` // the payload of one invocation
}

func WrapCarrier[In, Out any, P interface {
	*Out
	Attach(metrics []byte) // provided by the embedded Carrier
}](
	rec *unwatch.Recorder,
	h func(context.Context, In) (Out, error),
) func(context.Context, In) (Out, error) {
	if h == nil {
		h = missing[In, Out] // every call returns an error, as with Wrap
	}
	return func(ctx context.Context, in In) (Out, error) {
		if ctx == nil {
			ctx = context.Background()
		}
		rec.Drain()       // start empty
		defer rec.Drain() // leave nothing behind, also after an error or a panic
		out, err := h(ctx, in)
		if err == nil {
			metrics := rec.Drain()
			P(&out).Attach(metrics) // replaces what the handler left there
			_, stream := any(out).(io.Reader)
			if len(metrics) > 0 && (stream || tooLong(out)) {
				P(&out).Attach(nil)
			}
		}
		return out, err
	}
}

// tooLong tells whether the response is longer than 6,291,456 bytes as the
// runtime encodes it by default. One that cannot be encoded is not.
func tooLong(out any) bool {
	var length counter // a writer that only counts
	encoder := json.NewEncoder(&length)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(out)
	return err == nil && length-1 > 6_291_456 // the runtime drops the newline
}
```

- **The compiler checks the response type.** One that does not embed `Carrier` is rejected. The handler returns the response by value, not as a pointer.
- **The middleware owns the field.** It replaces what the handler left in `Metrics`, so that a response that the handler kept does not return the metrics of an earlier invocation.
- **A response is never refused because of its metrics.** Lambda returns at most 6,291,456 bytes to a synchronous caller. A response that would be longer with its metrics is returned without them. The length is that of the default encoding of the runtime: `lambda.WithSetIndent` and `lambda.WithSetEscapeHTML` make it longer, and a function that uses them leaves the room itself.
- **A stream stays a stream.** A response that is an `io.Reader` gets no metrics, because the added field would make the runtime encode it instead of streaming it.
- **One invocation at a time for each recorder.** Samples carry no invocation, so those of overlapping invocations mix. The handler joins the goroutines that it starts.
- **Discarded metrics are not counted** in `Drops`: not after an error or a panic, not for a stream and not at the response limit.
- **No nil argument panics.** A nil recorder attaches nothing. A nil handler and a nil context are treated as by `Wrap`.
- **`Drain` stays public** for responses that cannot embed the type, such as those with a fixed format. The application then follows the rules of section 5.5 itself.

**Not in the first release:** flushing after the response has been sent, through a Lambda extension. It might hide the latency of `W` = 0 from the caller, but it needs a custom extension client and has not been verified.

<!-- amend F0011 arch.failure -->
<!-- why: A response that is too long with its metrics is a new failure with its own bound -->

<a id="arch.failure"></a>
## 11. Failure behaviour

| Event | Effect | Bound |
| --- | --- | --- |
| Function times out, crashes or runs out of memory | Unflushed samples of that environment are lost | Samples since the last flush, spanning at most `W` |
| Isolated function returns an error (carrier mode) | Metrics of that invocation are discarded; the caller records the failure | One invocation |
| The response of an isolated function with its metrics is longer than 6,291,456 bytes (carrier mode) | It is returned without them; the request goes on | The metrics of one invocation |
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

<!-- amend F0011 arch.nfr -->
<!-- why: Principle I: the requirements state the concurrency of the carrier middleware -->

<a id="arch.nfr"></a>
## Non-functional requirements

- **Hot paths**: `Recorder.Record` and the `Rows.Add` that it calls for every sample; `Rows.Merge` and `Schema.Decode`, which the Reader calls for every segment; and `Schema.Encode`, which every flush calls. All have a benchmark that reports allocations.
- **Performance budget**: `Rows.Add` to a cell and bucket that already exist allocates no memory, and `Recorder.Record` of a sample whose row and bucket exist allocates none either. No time budget is set.
- **Untrusted input**: the memory and the time that `Schema.Decode` uses are bounded by the length of the segment. The caller limits them by the length it accepts. A number in the segment never sizes an allocation. A stored item is untrusted as well: a store validates it as a whole before it yields its chunk, and no stored item causes a panic. A record of the stream of a table is untrusted input too: the consolidator checks it under the rules of the store before it uses it, its conversion is fuzzed, no record causes a panic, and no log or error of the consolidator holds a database name or the content of an item. A carrier payload is untrusted input too: the memory and the time of `Absorb` are bounded by the length of the payload, which is judged first, against `Config.PayloadLimit`, no number in it sizes an allocation, and `Absorb` is fuzzed.
- **Resource bounds**: the DynamoDB store reads at most 100 chunks in one result page. At most `Config.MemoryCap` rows wait in a `Recorder` to be sent, and a running flush holds at most as many again. Between two calls of `Send` the direct sink remembers the chunks of at most `MemoryCap` pages. A read of a `Reader` calls `Store.Range` once for each archive from the finest to the selected one, so at most once for each configured archive, and an empty range calls none. Its memory grows with the chunks that the store returns and with the number of points, not with the length of the range. The consolidator handles the records of a batch in order, at most 100 of them as the construct connects it, each with an item that DynamoDB limits in size.
- **Time**: a flush ends within `FlushTimeout`, or at an earlier deadline of the caller, when the sender returns once its context is done, as the direct sink does over a store that respects its context. During an invocation the middleware of section 5.6 ends a flush 100 ms before the deadline of the invocation if that is before `FlushTimeout`. The consolidator ends 1 s before the deadline of its invocation, and reports the records that are left as failed.
- **Concurrency guarantees**: every value of package `unwatch` is immutable and safe for concurrent use, `PageKey` and `SegmentID` included, except `Rows`, `Config`, `Chunk`, `Recorder`, `Delivery`, `Drops`, `Query` and `Point`. A `Drops`, a `Query` and a `Point` are plain values that their holder can change, and goroutines may share them while nobody does. `Rows` changes in place, and its user protects it with a lock, as the Recorder does (section 5.2). The owner of a `Config` can change its fields, and its copies share the list of archives; `Resolve` only reads them, and goroutines may share a `Config` while nobody changes it. A `Chunk` and a `Delivery` hold the bytes of segments, which their owner can change, and goroutines may share them while nobody does. A `Recorder` and a `direct.Sink` change in place and are safe for concurrent use. `Drain` and `Absorb` are safe for concurrent use with every method of `Recorder`, start no goroutine and wait for no flush. The bytes of a payload belong to whoever got them from `Drain`, and `Absorb` neither changes nor keeps them. A `carrier.Sink` has no state and is safe for concurrent use. A `Store` is safe for concurrent use. A `Reader` and a `Snapshot` are immutable and safe for concurrent use, start no goroutine and never write. Only a due flush of a `Recorder` and `Send` of the direct sink start goroutines, `Send` at most 16, and none outlives its flush; a store starts none. Neither the package, a sink nor a store keeps mutable package state. The wrapped handlers of `Wrap` and `WrapFor` and the callback of `OnShutdown` are safe for concurrent use if the handler and the rule are. The handler of `WrapCarrier` serves one invocation at a time for each recorder: overlapping ones are safe for memory, but their samples mix. It starts no goroutine and does no I/O, and it encodes a response with metrics once more to measure it. A `lambda.Carrier` is a plain value without a lock. The package `unwatch/lambda` starts no goroutine of its own, so its only one is that of a due flush, joined before the return, and it keeps no mutable package state. `Start` hands the process to the runtime library, which starts its own goroutines. A `consolidator.Consolidator` keeps no state between calls, starts no goroutine and is safe for concurrent use if the store is. The constructs of `unwatch/iac` are not safe for concurrent use, like every construct of the CDK.
- **Supported Go versions**: Go 1.27 or later, the minimum in `go.mod`, because the declaration of streams uses generic methods. Until Go 1.28 is released this is one release instead of two (ADR 012).
