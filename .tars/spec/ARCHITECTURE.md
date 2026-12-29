# Unwatch Architecture

Status: accepted direction, not implemented. Costs are assessed in [COST.md](COST.md).

Unwatch is a Go library that gives serverless applications their own metrics database without CloudWatch custom metrics. It applies the [RRDtool](https://oss.oetiker.ch/rrdtool/index.en.html) model (fixed steps, consolidation, bounded retention) to a key-value store, with DynamoDB as the reference store.

**Terms**

| Term | Meaning |
| --- | --- |
| Database | The equivalent of one RRDtool database (`.rrd` file), and one DynamoDB partition. The application decides what it stands for: a customer, an instance, a region, a whole fleet. Unwatch attaches no meaning to it |
| Binding | The association of a request with the database, or databases, that its samples belong to |
| Stream | One measured quantity in a database, RRDtool's data source. Its identity is a URN |
| Row | One step of time, holding one cell per stream |
| Archive | All rows of one resolution, RRDtool's RRA |
| Page | A fixed span of consecutive rows of one archive, stored as one or more items called chunks |
| Segment | An immutable group of rows that one writer adds to a page in one write |

[Appendix A](#appendix-a-structure-of-archives-pages-and-segments) illustrates them with real bytes.

<a id="arch.summary"></a>
## 1. Summary

1. **Lambda functions aggregate in memory.** A sample updates a local accumulator. No sample causes I/O by itself.
2. **Each environment flushes about once a minute** by default, in one of two modes chosen by configuration.
   - **Direct mode (default)** writes the aggregated rows to DynamoDB. It has no fixed cost and suits a small fleet.
   - **Queue mode** sends one SQS message for all databases. An aggregator Lambda merges messages from the whole fleet over 5 minutes and writes about one small segment per active database.
3. **Both modes run the same aggregation code and write the same data**, so a deployment switches without migration. The queue is cheaper above about 2.5 million calls a month.
4. **A page chunk is one DynamoDB item kept within about 1 KB**, so an update normally costs one write unit.
5. **The finest archive never waits for TTL.** One-minute rows are aggregated in memory and are readable as soon as they are flushed. TTL only decides when an old page is *replaced* by a coarser one.
6. **Reads do not depend on TTL timing.** The Reader combines whichever pages exist and folds the finer ones itself (section 7).
7. **Freshness and retention are configurable** (section 9).
8. **A database is chosen per sample, not per deployment.** A function may serve one database or a different one on every request (section 5.7).

Avoiding SQS saves money only while the fleet is small. At scale **DynamoDB writes dominate, and the queue removes most of them.** At 500 M calls a month, SQS costs about $1 and reduces the total from about $390–440 to about $53.

<a id="arch.requirements"></a>
## 2. Requirements

| Requirement | Consequence |
| --- | --- |
| Lowest possible cost | Minimise write units per call, no fixed-price resources |
| Many databases, mostly idle or bursty | An idle database writes nothing, and its data expires |
| Massive number of concurrent Lambda functions | Writers never coordinate, read before write, or lock |
| Environments freeze and die | No background timers, and a bounded loss window |
| Some functions have no network route to AWS APIs | Metrics can travel in the function's response (section 5.5) |
| Custom visualisation | A read API that returns series, with no UI |
| Configurable freshness and retention | Validated settings shared by writers, functions and readers |

**Non-goals:** exact accounting, billing or quota enforcement, tracing, log storage, and ad-hoc high-cardinality queries. Alerting is outside the first version (section 13).

<a id="model.rrdtool"></a>
## 3. From RRDtool to serverless

RRDtool assumes one writer, a local file and regular polling. Lambda has many short-lived writers, a store billed per request, and event-driven samples. The model carries over, and some mechanisms change.

| RRDtool | Unwatch | Reason |
| --- | --- | --- |
| RRD file per target | Database: one partition, named by the application | Isolation and a single-query read |
| Data source (DS) | Stream, identified by a `gold` URN and declared in a schema | Typed, hierarchical identity |
| `step`, primary data point (PDP) | 60 s row, `floor(time / step)` | Same idea, aligned to the Unix epoch |
| Round-robin archive (RRA) | Archive: step, page span, retention | Same idea |
| Consolidated data point (CDP) with one consolidation function | Mergeable cell: sum, count, min, max, last, histogram | One archive answers every function; averages remain exact |
| All archives updated on every update | Only the finest is written; others are derived later, on expiry or on read | Avoids multiplying writes by the number of archives |
| Preallocated file, slot overwritten | Page key holds the absolute time; TTL removes old pages | Bounded storage, with no reset protocol and no cost for idle databases |
| Older updates are rejected | Late samples are accepted for 24 h | Writers are concurrent, so order does not exist |
| `heartbeat`, `*UNKNOWN*`, `xff` | Evaluated on read (section 6.3) | For a request counter, silence means zero and not unknown |
| `rrdcached` write coalescing | Aggregation in the Recorder and in the aggregator | Same purpose: the store is the bottleneck, here in money |

**The round robin is logical.** A physical ring (`page mod N`) would need a conditional reset each time a slot is reused, and it would keep the data of abandoned databases forever. TTL gives the same bounded storage with blind writes.

<a id="model.stream-types"></a>
### Stream types

| Type | RRDtool equivalent | Cell | Use |
| --- | --- | --- | --- |
| `Counter` | `ABSOLUTE` | sum | requests, errors, bytes |
| `Gauge` | `GAUGE` | sum, count, min, max, last | storage size, queue depth |
| `Histogram` | none | count, sum, min, max, buckets | latency with any percentile, such as p50, p99, p999 |

**Values are 64-bit integers in the declared unit**, such as milliseconds, bytes or items. Integers encode compactly and add up without rounding. A fraction needs a finer unit: microseconds, cents for money, or per mille for a ratio. Counters and histograms accept values of zero or more; gauges may be negative.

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

<a id="arch.system"></a>
## 4. System view

```text
  Lambda environments (many)
  ┌──────────────────────────────┐
  │ app ── slog / OTel / API     │
  │            │                 │
  │        Recorder              │   in-memory rows per database
  └────────────┬─────────────────┘
               │ 1 message per environment per minute, all databases
               ▼
           SQS standard ──► Aggregator λ     5 min window, up to 10,000 messages
               ┊                │
  direct mode  ┊                │ 1 segment per active database per window
  (no queue)   ┊                ▼
               └┄┄┄┄┄┄┄► DynamoDB: pages ◄──────── Reader ◄── visualisation
                                │   ▲
              TTL deletes chunk │   │ 1 segment per expired chunk
                                ▼   │
                     Streams ──► Consolidator λ
```

| Component | Responsibility | Runs in |
| --- | --- | --- |
| Recorder | Aggregate samples into rows, decide when to flush | The application's functions |
| Sink | Deliver a flush: `queue`, `direct` or `carrier` | The application's functions |
| Aggregator | Merge flushes, write segments | Its own Lambda |
| Consolidator | Fold an expired chunk into the next archive | Its own Lambda |
| Reader | Select an archive, fold whatever pages exist, compute functions | The application's API |

<a id="write.path"></a>
## 5. Write path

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
func (r *Rows) Add(stream Stream, at time.Time, value int64) // sample → row
func (r *Rows) Merge(other *Rows)                            // union, same step
func (r *Rows) Coarsen(step time.Duration) *Rows             // fine step → coarse step
```

**The merge is associative and commutative.** Folding in any order, at any place and in any grouping gives the same result. This property is what allows the queue to be optional and consolidation to be late. For `last` to satisfy it, a gauge cell stores the time of its last sample, and the later one wins.

The merge does not remove duplicates. Segment ids do that (section 6.1).

<a id="write.recorder"></a>
### 5.2 Recorder

- It holds rows keyed by `(database, minute, stream)`. Recording is a map update under a mutex.
- It checks the flush deadline at the start of an invocation, because a frozen environment cannot run timers. If its oldest sample is older than `W` (60 s by default), it flushes concurrently with the handler and joins before the response. The flush then hides behind the handler's own latency. The middleware of section 5.6 does this.
- On environment shutdown it tries to flush what remains. **This is best effort, not a guarantee** (below).
- **A direct-mode flush sends one update per database and page**, at most 16 in parallel. A function shared by many databases may flush hundreds at once. Queue mode sends them together in one message, or a few.
- If an update or message fails, or is not sent before `FlushTimeout`, the Recorder keeps the encoded segment with its id and resends it unchanged on the next invocation. Merging it with newer data under a new id could count it twice, because a failed call may still have succeeded. Direct mode retries each update separately, so one failure does not resend the others. Memory is capped; beyond the cap the oldest rows are dropped and counted in a self-metric.
- A metrics failure never fails the application's request.

**Freshness.** With traffic, data is visible after about `W` in direct mode, and after at most about `W` plus the aggregation window in queue mode. The last samples of an environment that goes idle wait until its next invocation or its shutdown.

**Shutdown is not guaranteed.** By default Lambda kills an idle Go function without any signal. `lambda.WithEnableSIGTERM` registers an internal extension, after which Lambda sends SIGTERM about 500 ms before SIGKILL when it retires an environment. AWS documents this sequence but does not promise it for every environment. After a crash or an out-of-memory kill there is no process left to flush, and 500 ms may be too short if the connection to AWS must be reopened.

The design therefore treats the shutdown flush as an improvement and never relies on it. **Without it, an environment loses only the samples recorded since its last flush**, which span at most `W`. This matters most for a database with sparse traffic, where those samples may be most of its data. If that is not acceptable, set `W` to 0: every invocation flushes before it returns, for one write per database and call.

<a id="write.queue"></a>
### 5.3 Queue mode (for larger fleets)

In-memory buffering saves writes only if successive calls for a database reach the same environment. In a shared gateway they do not: Lambda spreads a session across environments, and each then holds one or two of its samples. Aggregating again after the queue restores the locality.

| Setting | Value | Why |
| --- | --- | --- |
| Queue | Standard, without message groups | FIFO and fair queues cost more; order is irrelevant |
| Message | All databases of one flush, split at 64 KB | SQS bills each 64 KB as one request |
| Batching window | 300 s by default (the maximum), configurable | Longer merging, fewer writes |
| Batch size | 10,000 (the maximum), 6 MB payload | Same |
| Maximum concurrency | 2 (the minimum) | More concurrent batches would merge less |
| Message retention | 24 h | Bounds how late a sample can be |

The aggregator decodes the batch, merges by `(database, page)`, and writes one segment for each. If some writes fail, it sends only those deltas back as a new message and completes the batch, so the successful ones are not counted twice.

<a id="write.direct"></a>
### 5.4 Direct mode (default)

The Recorder aggregates samples into rows and writes them to DynamoDB itself. There is no second aggregation across environments, so there is no queue, no aggregator function and no fixed cost. The Reader merges the segments of different environments. Keep it while either is true:

- the fleet serves fewer than about 2.5 M calls a month with `W` = 60 s, or 5 M with `W` = 300 s;
- each environment serves one database and can reach DynamoDB, so buffering alone is effective.

Switching modes is configuration. Pages are identical, so no migration is needed and both can run at once. When switching back to direct mode, keep the aggregator until the queue is empty.

<a id="write.carrier"></a>
### 5.5 Carrier mode (functions without a route to AWS)

An isolated function, for example one in a VPC without endpoints, returns its metrics inside its response. The calling function merges them into its own Recorder. This needs neither a VPC endpoint nor a NAT gateway.

```go
// isolated function: the response embeds the carrier, the middleware fills it
type Response struct {
	unwatchlambda.Carrier        // adds one optional JSON field, "_metrics"
	Body string `json:"body"`
}

func main() {
	rec := unwatch.NewRecorder(cfg, carrier.New()) // no AWS access needed
	lambda.Start(unwatchlambda.WrapCarrier(rec, handler))
}

// calling function: merge into the database it chooses
rec.Absorb(db, response.Metrics)
```

- **The isolated function uses middleware** (`WrapCarrier`, section 5.6), so no return path can forget to attach the metrics. The handler only records.
- **The calling function needs one explicit line.** Only the application knows which database a call was for. Its own `Wrap` later flushes the absorbed metrics with the rest.
- **The caller names the database.** The payload does not, so an isolated function cannot write into another database.
- **Metrics never outlive their invocation.** The next one may serve another database, and its caller would absorb them into the wrong one. What cannot be returned is therefore discarded.
- **Rows keep the time of the measurement**, not of the forwarding.
- **Every caller must absorb**, including those that invoke the function for asynchronous work.
- **Bad payloads are dropped and counted.** `Absorb` never fails the request. An unknown codec version or stream is dropped the same way, which allows the two functions to be deployed separately.
- **A Go error carries no metrics.** Lambda then returns only the error message, so the middleware discards the metrics of that invocation. The caller records the failure and the elapsed time itself, as it must for a timeout or a crash. To keep detailed metrics of an expected failure, return it as a normal response with an error field.
- **Deployment order does not matter.** A caller that does not know the `_metrics` field ignores it, and a response without it absorbs nothing.

The metrics then follow the caller's direct or queue mode. They cost no extra request, only the bytes in the response.

<a id="write.middleware"></a>
### 5.6 Lambda middleware

`unwatch/lambda` connects the Recorder to the life cycle of a Go Lambda function, so the application does not manage flushing itself.

```go
import unwatchlambda "github.com/fogfish/unwatch/lambda"

func main() {
	rec := unwatch.NewRecorder(cfg, sink)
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
		wait := rec.FlushIfDue(ctx) // W > 0: starts in parallel
		defer func() {
			wait()
			rec.FlushIfEveryCall(ctx) // W = 0: flushes now
		}()
		return h(ctx, in)
	}
}
```

- **The handler's outcome is untouched.** `defer` also flushes after an error or a panic, and the panic continues. A failed flush is kept for the next invocation and never becomes the handler's error.
- **A flush cannot use up the invocation.** It has its own timeout, `FlushTimeout`, shortened when the invocation has less time left. A flush that times out is treated as failed.
- **It wraps the typed function**, not the `lambda.Handler` interface, which returns bytes and would buffer a streamed `io.Reader` response. Samples recorded while such a stream is being read belong to a later flush.
- **It only manages flushing.** The application chooses the database and records its own metrics, because the middleware cannot know which database an event belongs to. `WrapFor` lets the application supply that rule (section 5.7).

**Carrier mode has its own wrapper.** An isolated function has no route to a store, so there is nothing to flush and no use for SIGTERM. `WrapCarrier` replaces `Start` and `Wrap` there:

```go
func WrapCarrier[In, Out any, P interface {
	*Out
	Attach(metrics []byte) // provided by the embedded Carrier
}](
	rec *unwatch.Recorder,
	h func(context.Context, In) (Out, error),
) func(context.Context, In) (Out, error) {
	return func(ctx context.Context, in In) (Out, error) {
		rec.Drain()       // start empty
		defer rec.Drain() // leave nothing behind, also after an error or a panic
		out, err := h(ctx, in)
		if err == nil {
			P(&out).Attach(rec.Drain())
		}
		return out, err
	}
}
```

- **The compiler checks the response type.** One that does not embed `Carrier` is rejected. The handler returns the response by value, not as a pointer.
- **`Drain` stays public** for responses that cannot embed the type, such as those with a fixed format. The application then follows the rules of section 5.5 itself.

**Not in the first release:** flushing after the response has been sent, through a Lambda extension. It might hide the latency of `W` = 0 from the caller, but it needs a custom extension client and has not been verified.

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
// dedicated function: one default
rec := unwatch.NewRecorder(cfg, sink, unwatch.DefaultDatabase(db))

// shared function: bind once per request
func handler(ctx context.Context, req Request) (Response, error) {
	ctx = unwatch.WithDatabase(ctx, unwatch.DB(gold.ToIRI[Tenant](req.TenantID)))

	// anywhere below, without naming the database
	rec.Record(ctx, requests.Add(1), latency.Observe(elapsed))
}
```

**The database of a sample is the first one found** in this order:

1. named explicitly, as in `unwatchslog.Database(db)` or `Absorb(db, ...)`;
2. bound to the context;
3. the Recorder's default.

If there is none, the sample is dropped and counted in a self-metric. The request does not fail.

- **A shared function sets no default.** Otherwise samples of a request that was never bound would silently go to the default database.
- **The binding is never state of the Recorder.** A "current database" would mix databases as soon as goroutines or requests overlap. The context follows each request.
- **A binding may name several databases**, as in `WithDatabase(ctx, tenant, fleet)`. Each sample is then recorded once in each of them, which is how totals are kept (section 8). A nested binding replaces the outer one.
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

<a id="storage.overview"></a>
## 6. Storage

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

A batch redelivered with the same messages overwrites its own result. SQS may regroup messages on redelivery, and then they can count twice (section 11).

<a id="storage.chunk"></a>
### 6.2 The 1 KB rule

DynamoDB bills an update by the size of the **whole item**, rounded up to 1 KB, even when it adds 50 bytes. A page that grows to 5 KB would make each later update cost 5 units. Reads differ: a query sums the sizes of its items before rounding to 4 KB, so many small items cost no more than a few large ones.

Therefore a page is split into small chunks. When a chunk fills up, writers move on without coordinating:

1. Each update returns the whole item (`ReturnValues: ALL_NEW`), which DynamoDB does not charge for. The writer adds up the size of the names and values.
2. When the size approaches 1 KB, the writer uses the next chunk of that page from then on.
3. A new environment starts at chunk `00` and moves forward the same way.

A writer pays the higher price at most about once per full chunk.

**The Reader does not need to know how many chunks exist.** The chunk is the last part of the sort key, so all chunks of a page are adjacent. One `Query` over a key range returns them with the pages, however many there are. This is a range read inside one partition, not a table scan, and nothing records or guesses a chunk count.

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
- `Gauge`: a missing row is unknown. The last value is carried forward up to the stream's `heartbeat`. A consolidated point is unknown when the unknown share exceeds `xff`.

A row is labelled with the **start** of its interval. RRDtool labels the end.

<a id="storage.consolidation"></a>
### 6.4 Consolidation on expiry

```text
chunk expires ─► TTL deletes it, hours or days later ─► stream record with the old image
              ─► Consolidator folds its segments into coarser rows
              ─► SET one segment in the page of the next archive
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

**The one real gap** is between the deletion and the Consolidator's write. During it the rows are in neither archive, and a query sees them as missing. It normally lasts seconds. If the Consolidator fails, it lasts until the record is processed again.

- **Cheap.** TTL deletes use no write throughput, and Lambda triggers read the stream without charge. An event filter admits only TTL deletions of R0 and R1, so ordinary writes invoke nothing. The cost is one write unit per expired chunk, and none for idle databases.
- **No scheduler and no scan.** Nothing needs a list of databases.
- **Idempotent.** The segment id is the source page and chunk, so a redelivered event overwrites its own result.
- **Final.** By default samples are refused after 24 h and pages live 48 h, so an expired page no longer changes.

**Risk:** once a chunk is deleted, the stream record is the only copy, and it lives 24 h. The Consolidator therefore needs an S3 on-failure destination, which receives the complete record, and an alarm on it.

<a id="storage.port"></a>
### 6.5 Store port

```go
type Store interface {
	// Append adds a segment to a chunk and reports the resulting size of the item.
	Append(ctx context.Context, key PageKey, id SegmentID, segment []byte) (size int, err error)
	// Range yields the existing chunks of one archive in key order. No chunks is not an error.
	Range(ctx context.Context, db Database, archive int, from, to time.Time) iter.Seq2[Chunk, error]
}
```

A store without TTL events needs a scheduled job that calls the Consolidator for its expired pages.

<a id="storage.dynamodb"></a>
### 6.6 DynamoDB store: `dynamo/v4` and `gold`

The store is built on `github.com/fogfish/dynamo/v4`, and identities on `github.com/fogfish/gold`. A prototype with a stubbed DynamoDB client confirmed the requests that v4.0.0 generates.

| Need | How `dynamo/v4` provides it |
| --- | --- |
| One attribute per segment, with a name known only at run time | The chunk type implements the SDK's attribute-value marshaller. `Update` then emits one `SET` per attribute |
| Item size after a write | `Update` always returns the whole item, so `ReturnConsumedCapacity`, which v4 does not expose, is not needed |
| Pages from a given time onwards | `MatchKey` with the archive as key prefix and a `Cursor` placed just before the first page |
| End of the range | v4 has no upper bound. The store sets a `Limit`, pages with the cursor, and stops at the first key after `to` |
| Key names | `WithHashKey("db")`, `WithSortKey("page")` |

- **Segment ids use only `0-9a-z`**, because v4 puts attribute names into expression placeholders.
- **Keys are plain strings in v4.** A `gold` identity becomes a key by a string conversion, with no other identity library involved. The chunk type validates the key when it decodes an item.

<a id="read.path"></a>
## 7. Read path

```go
series, err := reader.Fetch(ctx, db, unwatch.Query{
	Stream: latency.By.Query, Func: unwatch.P99, // = unwatch.Quantile(0.99)
	From: from, To: to, MaxPoints: 500,
})
```

**The Reader never asks whether an archive exists.** It calculates key ranges from the time range, asks for them, and uses what is returned. There is no catalogue to consult and no "not found" case: an absent page is simply not in the result.

1. **Select the step.** Take the finest archive whose retention covers `From` and that stays within `MaxPoints`. The choice uses only the configuration and the clock.
2. **Query that archive and every finer one**, for the same time range, from the finest to the selected. Pages that TTL has removed are not returned and add nothing to the cost, so the Reader need not know how far TTL has progressed.
3. **Drop duplicates.** A segment id counts once per page, across its chunks. A consolidated segment names its source chunk, and if that chunk was also returned, the chunk is ignored.
4. **Fold** all remaining segments to the selected step, with the code of section 5.1.
5. **Fill the gaps** by the rules of section 6.3, and apply the function: rate, sum, average, min, max, last, percentile, or the difference between rows for a gauge that holds a running total.

| What the Reader finds for a period | What it does |
| --- | --- |
| Finer page only: recent, or TTL is late | Folds it to the selected step |
| Coarse segment only: TTL has run | Uses it |
| Both: the deletion happened between the two queries | Uses the coarse segment, ignores the source chunk |
| Neither, within retention | No samples: zero for counters and for the count, sum and rate of histograms; unknown for gauges and for histogram percentiles, average, min and max |
| Neither, before the retention of the coarsest archive | Unknown |
| No page in the whole range | Returns an empty series and no error |

**The order in step 2 matters.** A chunk consolidated between the two queries was already read in the finer archive. In the opposite order it could be missed in both.

**One case cannot be detected:** a chunk that is deleted but not yet consolidated (section 6.4) looks like a period without samples. Eventually consistent reads, chosen at half price, can also miss a write of the last moments.

One pass returns **every** stream of the database, so a dashboard should fetch once and draw all its charts.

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

<a id="schema.streams"></a>
## 8. Schema and cardinality

**A stream is identified by a URN**, built with `gold` as `urn:{namespace}:{stream}:{label}`. The namespace and the stream are Go types and a label is a field of a struct, so a mistake is a compile error.

```go
type Gateway struct{} // namespace: the application

type (
	Requests struct{}
	Errors   struct{}
	Latency  struct{}
	Storage  struct{}
)

type Operations struct { // the labels of latency
	Query  unwatch.Histogram
	Mutate unwatch.Histogram
}

var gateway unwatch.Domain[Gateway]

var (
	requests = gateway.Counter[Requests](1)
	errors   = gateway.Counter[Errors](2)
	latency  = gateway.HistogramBy[Latency, Operations](3, unwatch.Millisecond)
	storage  = gateway.Gauge[Storage](4, unwatch.Byte).Heartbeat(24 * time.Hour)
)

latency.By.Query.URN() // urn:gateway:latency:query
```

- **The URN is the identity everywhere outside a segment**: in queries, logs, errors and the read API.
- **The number is only its encoding inside a segment**, like a field number in Protocol Buffers. A URN of about 25 bytes in every cell would multiply the size of a 50–60 byte segment and fill pages several times faster. Numbers are never reused, and the order of labels never changes; new ones are appended.
- **Renaming a Go type changes its URN but not the stored history**, because segments hold the number. Fix a published name with `gold.Register`.
- **All streams of a database share its pages.** Adding a stream adds bytes, not writes, until pages outgrow 1 KB. Pages then spill into more chunks, which the Reader receives in the same query (section 6.2). The cost grows slowly: 25 metrics cost 1.1–1.6 times as much as 5 (COST.md section 3.6). CloudWatch bills every metric.
- **Labels are declared, not free-form.** A stream may have a small enumerated label, such as `op`. A value known only at run time is matched by name, and undeclared values fall into `other`, which protects the 1 KB budget. **Each label value is a stream of its own**: three histograms with ten operations are thirty streams. Only the combinations used in a given minute are stored.
- **Never put request ids, user ids or paths in labels.** They belong in logs.

**Totals are ordinary databases.** To see a fleet beside its members, the application records into both, for example `tenant:acme` and `fleet:all`, by binding a request to both (section 5.7). Unwatch reserves no name and has no built-in hierarchy. The extra cost is one write per batch in queue mode, and one per environment and flush in direct mode.

<a id="config.overview"></a>
## 9. Configuration

```go
cfg := unwatch.Config{
	Sink:          unwatch.Direct, // or unwatch.Queue
	FlushInterval: time.Minute,
	FlushTimeout:  time.Second,
	Window:        5 * time.Minute, // queue mode only
	LateLimit:     24 * time.Hour,
	Archives: []unwatch.Archive{
		{ID: 0, Step: time.Minute, Page: time.Hour, Retention: 2 * day},
		{ID: 1, Step: 15 * time.Minute, Page: 4 * time.Hour, Retention: 32 * day},
		{ID: 2, Step: 4 * time.Hour, Page: day, Retention: 400 * day},
	},
}
```

<a id="config.freshness"></a>
### 9.1 Freshness

| Setting | Range | Default | A smaller value means |
| --- | --- | --- | --- |
| `FlushInterval` (`W`) | 0 or more; 0 flushes on every invocation | 60 s | fresher data, less loss on a crash, more writes in direct mode |
| `Window` | 0–300 s, the limits of Lambda | 300 s | fresher data, more writes in queue mode |

In queue mode, shorten `Window` first to get fresher data, because it accounts for most of the delay. [COST.md](COST.md) section 3.5 prices the choices.

<a id="config.retention"></a>
### 9.2 Retention

**Changing `Retention` is safe at any time.** It applies to pages written afterwards; existing pages keep the expiry they were given.

**Changing `Step` or `Page` needs a new archive id.** Stored page numbers and row offsets depend on both. The old archive stays configured as read-only until its last page has expired or been consolidated.

The configuration is validated at start-up, and in the CDK construct at deployment:

1. Each `Step` divides the archive's own `Page`.
2. Each `Step` divides the `Page` of the next finer archive, so a page consolidates without its neighbours.
3. `Retention` grows from one archive to the next, and each is longer than the page span of the archive after it.
4. `LateLimit` plus one hour is shorter than the retention of the finest archive. Otherwise a late sample could change a page already consolidated.
5. The SQS message retention does not exceed `LateLimit`.

<a id="config.source"></a>
### 9.3 One source of truth

Writers, aggregator, consolidator and readers must agree on archives and on the stream schema. The CDK construct serialises the configuration once and passes it to every function as an environment variable. It creates the queue and the aggregator only in queue mode.

Configuration applies to the whole deployment, however many databases a function serves. Retention per database is possible later because expiry is stored on each page, but it is not in the first version.

<a id="adapter.overview"></a>
## 10. slog and OpenTelemetry

Both are adapters over the Recorder.

<a id="adapter.slog"></a>
### 10.1 slog: recommended first

```go
log := slog.New(unwatchslog.NewHandler(jsonHandler, recorder))

log.InfoContext(ctx, "request",
	unwatchslog.Metrics(requests.Add(1), latency.Observe(elapsed)),
	slog.String("op", "query"),
)
```

- `Metrics` makes one attribute of any number of samples. The handler also accepts a sample that is passed directly, but `go vet` reports such a call, because the argument is neither a key nor a `slog.Attr`.
- Attributes given to `With` belong to every record of that logger: a database names the databases of each record that names none, and a sample is recorded with each record.
- The handler records the metric attributes, removes them, and passes the rest to the next handler.
- The database comes from `ctx` (section 5.7). The attribute `unwatchslog.Database(db)` overrides it for one record. Calls without a context, such as `log.Info`, use that attribute or the Recorder's default.
- Metrics are recorded **even when the level is disabled**. Production can log only errors and still measure every request.
- This is also a saving: a 1 KB log line per request costs $0.57 per million requests in ingestion, more than Unwatch itself in queue mode.
- It adds no dependency to the core, so cold starts are unaffected.

<a id="adapter.otel"></a>
### 10.2 OpenTelemetry: a separate module

For applications already instrumented with OpenTelemetry, `unwatch/otel` provides a metric exporter:

- a `ManualReader` collected by the Recorder's flush, because a periodic reader relies on timers that freeze with the environment;
- delta temporality, since cumulative values make no sense across short-lived writers;
- exponential histograms with maximum scale 3, which convert without loss;
- a designated attribute, chosen by the application, that names the database, because the exporter runs after the request and cannot see its context; metric names map to declared stream URNs, and other attributes must match declared labels.

It is a separate Go module so that the core does not carry the SDK's dependencies. Traces and logs are out of scope.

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
| Consolidator fails | Affected rows are missing from reads. Stream retries, then the S3 destination | Until reprocessed; the stream keeps records 24 h |
| Clock skew between environments | A sample lands in a neighbouring row | Negligible at 1 min |

**Accuracy:** counts are suitable for observability and not for invoices. For billing, use a transactional record.

**Hot partitions:** DynamoDB serves 1,000 write units per second for each partition key. A database receives a few segments per 5 min window in queue mode. A total for a large fleet should use queue mode.

<a id="arch.security"></a>
## 12. Security and isolation

- The database is the partition key, so an IAM policy can restrict a reader with `dynamodb:LeadingKeys`.
- Producers need only `sqs:SendMessage`. In queue mode the application's functions have no access to the table.
- **A shared function can write to every database**, directly or through the queue. Its role does not separate them, so isolation of writes depends on a correct binding (section 5.7). A dedicated function in direct mode can be restricted with `dynamodb:LeadingKeys`.
- Segments contain only numbers, never request content.
- To erase a database, delete its partition. User deletions do not match the TTL filter, so nothing is consolidated back.

<a id="arch.alerting"></a>
## 13. Alerting (later version)

Nothing is built for alerting now. The design leaves room for it in two places:

| Option | Works in | Trade-off |
| --- | --- | --- |
| The aggregator evaluates rules on the data it has just merged | Queue mode | No extra reads, but it sees only databases that sent data |
| A scheduled function evaluates rules through the Reader | Both modes | Also detects missing data, but reads pages and needs a list of databases |

The scheduled function is the likely first step, because it does not depend on the mode. Until then, alarms on the platform itself remain in CloudWatch.

<a id="arch.alternatives"></a>
## 14. Alternatives rejected

| Alternative | Why not |
| --- | --- |
| CloudWatch custom metrics | $0.30 per metric-month, multiplied by databases |
| One DynamoDB write per request | At least $0.705 per million calls, about seven times queue mode |
| `ADD` on numeric attributes | Double counts on retry, sums only, several times larger |
| DynamoDB as the journal instead of SQS | $0.705 per KB against $0.40 per 64 KB |
| Invoking the aggregator directly | No batching, so no merging across environments |
| Log subscription to Lambda | Batches come from single log streams, so merging is poor |
| Log lines with a scheduled query | Close in cost, but hourly and delayed (COST.md section 4) |
| S3 objects per flush | One PUT costs about 12 times one SQS request |
| Updating all archives on write | Multiplies the dominant cost by the number of archives |
| A nightly consolidation job | Needs a list of databases and reads every page |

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
unwatch/consolidator Lambda handler around Rows
unwatch/otel         separate module: OpenTelemetry exporter
unwatch/iac          separate module: CDK construct for table, queue and functions
```

**Delivery order**

1. **First release:** codec, configuration, Recorder, DynamoDB store, direct and queue sinks, aggregator, consolidator, carrier sink, Lambda middleware, Reader, slog handler and the CDK construct. The consolidator cannot wait, because the first R0 pages expire 2 days after launch.
2. OpenTelemetry exporter.
3. Alerting.

<a id="arch.decisions"></a>
## 16. Decisions

| # | Decision |
| --- | --- |
| 1 | Metrics serve observability only, never billing or quotas. Rare loss and double counts are acceptable |
| 2 | Freshness is configurable. The default delay is about 1 min in direct mode and 6 min in queue mode |
| 3 | Retention is configurable. The default is 1 min / 15 min / 4 h, kept 2 / 32 / 400 days |
| 4 | Alerting is outside the first version |
| 5 | The first fleet is small, so direct mode is the default. Queue mode ships in the first release as an option |
| 6 | A partition is a generic database, equal to an RRDtool database. The application gives it meaning |
| 7 | Streams are identified by `gold` URNs. Numbers are only their encoding in segments |
| 8 | Storage uses `dynamo/v4` |
| 9 | A Lambda middleware manages flushing for Go functions, and attaches metrics to responses in carrier mode. It is part of the first release |
| 10 | The Reader computes any percentile and returns the sample count with each point |
| 11 | One aggregation implementation serves the Recorder, aggregator, Consolidator and Reader |
| 12 | The database is resolved per sample: named explicitly, bound to the context, or the Recorder's default. Without any, the sample is dropped and counted |

<a id="example.overview"></a>
## Appendix A. Structure of archives, pages and segments

One example runs through this appendix: the database `tenant:acme` on 2026-12-28, with the streams of section 8. All times are UTC. The bytes and keys were produced by a prototype encoder.

<a id="example.tree"></a>
### A.1 From database to cell

```text
database  tenant:acme                                     one DynamoDB partition
│
├─ archive 0   step 1 min    page 1 h    keep 2 days
│  ├─ page 0apgw   08:00–09:00
│  └─ page 0apgx   09:00–10:00                            60 possible rows
│     ├─ chunk 00                                         one item, about 1 KB
│     │  ├─ segment 4k9x02ma      environment A, one flush
│     │  │  ├─ row 5   09:05      requests · errors · latency:query
│     │  │  └─ row 6   09:06      requests · latency:query
│     │  └─ segment b71qzz0e      environment B, one flush
│     │     └─ row 5   09:05      same row, other samples; merged on read
│     └─ chunk 01                 used once chunk 00 is full
│
├─ archive 1   step 15 min   page 4 h    keep 32 days
│  └─ page 02od8   08:00–12:00                            16 possible rows
│     └─ chunk 00
│        ├─ segment 0apgw00       made from archive 0, page 0apgw, chunk 00
│        └─ segment 0apgx00       made from archive 0, page 0apgx, chunk 00
│
└─ archive 2   step 4 h      page 1 day  keep 400 days
   └─ page 00g27   2026-12-28                             6 possible rows
      └─ chunk 00
         └─ segment 02od800       made from archive 1, page 02od8, chunk 00
```

The tree shows every level at once for illustration. In reality a source chunk disappears before its coarser segment is written.

<a id="example.key"></a>
### A.2 Calculating a key

For a sample at 09:05:20, Unix time 1798448720:

| Archive | Page number | Base 36 | Row | Sort key, chunk 00 |
| --- | --- | --- | --- | --- |
| 0 | floor(time / 3,600) = 499,569 | `0apgx` | 5 | `00apgx00` |
| 1 | floor(time / 14,400) = 124,892 | `02od8` | 4 | `102od800` |
| 2 | floor(time / 86,400) = 20,815 | `00g27` | 2 | `200g2700` |

```text
0 0apgx 00
│ │     └── chunk, 2 characters
│ └──────── page number, 5 characters
└────────── archive, 1 character
```

<a id="example.item"></a>
### A.3 An item

```text
db        "tenant:acme"
page      "00apgx00"
t         1798624800        2026-12-30 10:00 = end of page + 2 days
4k9x02ma  <35 bytes>        environment A
b71qzz0e  <...>             environment B
```

With one segment this item is 75 bytes. Each further segment of this size adds 43 bytes: 8 for its id and 35 for its data. About 23 of them fit in 1 KB.

<a id="example.segment"></a>
### A.4 A segment

```text
segment = version  row+
row     = offset   cells  cell+         offset is relative to the previous row
cell    = key      [label]  payload     key = stream number × 2, plus 1 if a label follows
```

| Type | Payload |
| --- | --- |
| Counter | sum |
| Gauge | count, sum, min, max − min, last, time of last within the row |
| Histogram | count, sum, min, max − min, number of buckets, then (bucket distance, count) for each |

Every field is a varint; gauge values that may be negative are zigzag-encoded. Segment `4k9x02ma` contains, in hexadecimal:

```text
01                                      version 1
05 03                                   row 5 (09:05), 3 cells
   02  03                               requests       sum 3
   04  01                               errors         sum 1
   07 01  03 f404 62 b802               latency:query  count 3, sum 628, min 98, max 98+312
          03  34 01  03 01  0e 01                      3 buckets: 52, 55, 69, one sample each
01 02                                   row 5+1 = 6 (09:06), 2 cells
   02  01                               requests       sum 1
   07 01  01 69 69 00  01  35 01        latency:query  one sample of 105 ms, bucket 53
```

<a id="example.consolidated"></a>
### A.5 The same data after consolidation

The Consolidator folds the chunk into archive 1. If `4k9x02ma` were its only segment, the result would be 24 bytes, stored as segment `0apgx00` in item `102od800`:

```text
01                                      version 1
04 03                                   row 4 (09:00–09:15), 3 cells
   02  04                               requests       3 + 1
   04  01                               errors         1
   07 01  04 dd05 62 b802               latency:query  count 4, sum 733, min 98, max 410
          04  34 01  01 01  02 01  0e 01               4 buckets: 52, 53, 55, 69
```

Nothing is approximated by this step: the average is still exact, and percentiles keep the precision of the buckets. Only the position in time becomes coarser.

<a id="example.late-ttl"></a>
### A.6 Reading while TTL is behind

A query for the last 7 days at a 15 min step, when TTL is a day late and has removed only some chunks:

```text
              7 days ago                          3 days   2 days          now
archive 1     ████████████████████████████████████▒▒▒▒                          stored segments
archive 0                                         ▒▒▒▒██████████████████████    remaining pages
                                                  │
                                                  └ mixed: some chunks consolidated, others not yet
result        ██████████████████████████████████████████████████████████████    each chunk counted once
```

The Reader asks both archives for all 7 days. It receives each chunk either in its original form or as a consolidated segment, and folds everything to 15 min.

<a id="arch.references"></a>
## References

- RRDtool: [tutorial](https://oss.oetiker.ch/rrdtool/tut/rrdtutorial.en.html), [rrdcreate](https://oss.oetiker.ch/rrdtool/doc/rrdcreate.en.html), [rrdfetch](https://oss.oetiker.ch/rrdtool/doc/rrdfetch.en.html), [rrdupdate](https://oss.oetiker.ch/rrdtool/doc/rrdupdate.en.html), [rrdcached](https://oss.oetiker.ch/rrdtool/doc/rrdcached.en.html)
- DynamoDB: [read and write units](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html), [TTL](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html), [TTL and Streams](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/time-to-live-ttl-streams.html)
- Lambda: [execution environment](https://docs.aws.amazon.com/lambda/latest/dg/lambda-runtime-environment.html), [SQS configuration](https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-configure.html), [extensions and shutdown](https://docs.aws.amazon.com/lambda/latest/dg/runtimes-extensions-api.html), [WithEnableSIGTERM](https://pkg.go.dev/github.com/aws/aws-lambda-go/lambda#WithEnableSIGTERM)
- Go: [dynamo v4](https://github.com/fogfish/dynamo), [gold](https://github.com/fogfish/gold)
