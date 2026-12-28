# Specification amendments

Append-only: `tars amend` writes each entry, `tars spec` and `tars lint` read the specification merged with them. Fold them into the specification (each rationale into its appendix), then empty this file down to this preamble.

<!-- amend F0001 schema.streams -->
<!-- why: builder steps replace options (Principle IX, answer Q1 of F0001); index of other; how a schema collects and checks its streams -->

<a id="schema.streams"></a>
## 8. Schema and cardinality

**A stream is identified by a URN**, built with `gold` as `urn:{namespace}:{stream}:{label}`. The namespace and the stream are Go types, so a mistake is a compile error.

```go
type Gateway struct{} // namespace: the application

type (
	Requests struct{}
	Errors   struct{}
	Latency  struct{}
	Storage  struct{}
)

var (
	requests = unwatch.Counter[Gateway, Requests](1)
	errors   = unwatch.Counter[Gateway, Errors](2)
	latency  = unwatch.Histogram[Gateway, Latency](3, unwatch.Millisecond).Labels("query", "mutate")
	storage  = unwatch.Gauge[Gateway, Storage](4, unwatch.Byte).Heartbeat(24 * time.Hour)
)

latency.URN("query") // gold.URN[Gateway, Latency]: urn:gateway:latency:query
latency.URN()        // the stream itself, without a label: urn:gateway:latency
```

- **The URN is the identity everywhere outside a segment**: in queries, logs, errors and the read API.
- **The number is only its encoding inside a segment**, like a field number in Protocol Buffers. A URN of about 25 bytes in every cell would multiply the size of a 50–60 byte segment and fill pages several times faster. Numbers are never reused, and the order of labels never changes; new ones are appended.
- **Settings are steps, not options.** `Labels`, `Heartbeat` and `Unit` each return a new declaration and leave the original unchanged. A second `Labels` appends to the first. `Heartbeat` exists on gauges only, because only a gauge carries its last value forward (section 6.3); without it, nothing is carried forward. A counter counts items unless `Unit` names another unit, as in `Counter[Gateway, Written](5).Unit(unwatch.Byte)`.
- **Renaming a Go type changes its URN but not the stored history**, because segments hold the number. Fix a published name with `gold.Register`.
- **All streams of a database share its pages.** Adding a stream adds bytes, not writes, until pages outgrow 1 KB. Pages then spill into more chunks, which the Reader receives in the same query (section 6.2). The cost grows slowly: 25 metrics cost 1.1–1.6 times as much as 5 (COST.md section 3.6). CloudWatch bills every metric.
- **Labels are declared, not free-form.** A stream may have a small enumerated label, such as `op`. Undeclared values fall into `other`, which protects the 1 KB budget. **Each label value is a stream of its own**: three histograms with ten operations are thirty streams. Only the combinations used in a given minute are stored.
- **`other` has label index 0**, and the declared labels have 1, 2, 3 and so on, in the order of declaration. Appending a label therefore moves neither `other` nor an earlier label. A sample made without `With` has no label at all: it belongs to the stream itself and not to `other`.
- **Never put request ids, user ids or paths in labels.** They belong in logs.

**A schema collects the streams of an application.** It is an ordinary value, passed explicitly; there is no global registry. An application builds it in one place, and its writers and readers use that same code, so they agree on every number and label:

```go
func Schema() (unwatch.Schema, error) {
	return unwatch.NewSchema(requests, errors, latency, storage)
}
```

A declaration never fails or panics by itself. `NewSchema` checks all of them and returns an error that names the stream by its URN when:

1. a number is not positive;
2. two streams have the same number;
3. two streams have the same URN;
4. a label is declared twice in one stream;
5. a label is empty, contains `:`, or is the reserved word `other`;
6. a heartbeat is negative.

A schema does not change after it is built, and goroutines may share it. It sees only the present declarations, so it cannot detect a number that an earlier release used for another stream.

**Totals are ordinary databases.** To see a fleet beside its members, the application records into both, for example `tenant:acme` and `fleet:all`, by binding a request to both (section 5.7). Unwatch reserves no name and has no built-in hierarchy. The extra cost is one write per batch in queue mode, and one per environment and flush in direct mode.

<!-- amend F0001 model.stream-types -->
<!-- why: a negative value on a counter or a histogram makes an invalid sample; which type Add and Observe belong to -->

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

<!-- amend F0001 schema.streams -->
<!-- why: gold panics on a type without a name, so a schema refuses it; a declaration does not read the name -->

<a id="schema.streams"></a>
## 8. Schema and cardinality

**A stream is identified by a URN**, built with `gold` as `urn:{namespace}:{stream}:{label}`. The namespace and the stream are Go types, so a mistake is a compile error.

```go
type Gateway struct{} // namespace: the application

type (
	Requests struct{}
	Errors   struct{}
	Latency  struct{}
	Storage  struct{}
)

var (
	requests = unwatch.Counter[Gateway, Requests](1)
	errors   = unwatch.Counter[Gateway, Errors](2)
	latency  = unwatch.Histogram[Gateway, Latency](3, unwatch.Millisecond).Labels("query", "mutate")
	storage  = unwatch.Gauge[Gateway, Storage](4, unwatch.Byte).Heartbeat(24 * time.Hour)
)

latency.URN("query") // gold.URN[Gateway, Latency]: urn:gateway:latency:query
latency.URN()        // the stream itself, without a label: urn:gateway:latency
```

- **The URN is the identity everywhere outside a segment**: in queries, logs, errors and the read API.
- **The number is only its encoding inside a segment**, like a field number in Protocol Buffers. A URN of about 25 bytes in every cell would multiply the size of a 50–60 byte segment and fill pages several times faster. Numbers are never reused, and the order of labels never changes; new ones are appended.
- **Settings are steps, not options.** `Labels`, `Heartbeat` and `Unit` each return a new declaration and leave the original unchanged. A second `Labels` appends to the first. `Heartbeat` exists on gauges only, because only a gauge carries its last value forward (section 6.3); without it, nothing is carried forward. A counter counts items unless `Unit` names another unit, as in `Counter[Gateway, Written](5).Unit(unwatch.Byte)`.
- **Renaming a Go type changes its URN but not the stored history**, because segments hold the number. Fix a published name with `gold.Register`. A declaration does not read the name, so registering in `init` is early enough.
- **All streams of a database share its pages.** Adding a stream adds bytes, not writes, until pages outgrow 1 KB. Pages then spill into more chunks, which the Reader receives in the same query (section 6.2). The cost grows slowly: 25 metrics cost 1.1–1.6 times as much as 5 (COST.md section 3.6). CloudWatch bills every metric.
- **Labels are declared, not free-form.** A stream may have a small enumerated label, such as `op`. Undeclared values fall into `other`, which protects the 1 KB budget. **Each label value is a stream of its own**: three histograms with ten operations are thirty streams. Only the combinations used in a given minute are stored.
- **`other` has label index 0**, and the declared labels have 1, 2, 3 and so on, in the order of declaration. Appending a label therefore moves neither `other` nor an earlier label. A sample made without `With` has no label at all: it belongs to the stream itself and not to `other`.
- **Never put request ids, user ids or paths in labels.** They belong in logs.

**A schema collects the streams of an application.** It is an ordinary value, passed explicitly; there is no global registry. An application builds it in one place, and its writers and readers use that same code, so they agree on every number and label:

```go
func Schema() (unwatch.Schema, error) {
	return unwatch.NewSchema(requests, errors, latency, storage)
}
```

A declaration never fails or panics by itself. `NewSchema` checks all of them and returns an error that names the stream by its URN when:

1. a number is not positive;
2. two streams have the same number;
3. two streams have the same URN;
4. a label is declared twice in one stream;
5. a label is empty, contains `:`, or is the reserved word `other`;
6. a heartbeat is negative;
7. the Go type of the namespace or of the stream gives no usable name: `[]string` and generic types have none, and a name set with `gold.Register` may be empty or contain `:`. Such a stream has no URN, so the error gives its position and number.

A schema does not change after it is built, and goroutines may share it. It sees only the present declarations, so it cannot detect a number that an earlier release used for another stream.

**Totals are ordinary databases.** To see a fleet beside its members, the application records into both, for example `tenant:acme` and `fleet:all`, by binding a request to both (section 5.7). Unwatch reserves no name and has no built-in hierarchy. The extra cost is one write per batch in queue mode, and one per environment and flush in direct mode.

<!-- amend F0001 arch.glossary after arch.decisions -->
<!-- why: Principle II requires a glossary -->

<a id="arch.glossary"></a>
## Glossary

One concept has one name, in this document, in GoDoc and in the Go identifiers.

| Term | Definition | Go identifier |
| --- | --- | --- |
| namespace | The application that owns streams, given as a Go type. It is the first part of a URN | type parameter `N` |
| stream | One declared metric. A schema shows each declaration as an untyped stream | `CounterStream`, `GaugeStream`, `HistogramStream`; `Stream` in a schema |
| stream type | What the values of a stream mean, and so how they add up: counter, gauge or histogram | `StreamType` |
| counter | A stream of increments that are summed | `Counter`, `CounterStream`, `TypeCounter` |
| gauge | A stream of observed levels, which may be negative | `Gauge`, `GaugeStream`, `TypeGauge` |
| histogram | A stream of observed values from which any percentile is computed | `Histogram`, `HistogramStream`, `TypeHistogram` |
| number | The encoding of a stream inside a segment: positive, unique in its schema and never reused | `Stream.Number` |
| URN | The identity of a stream or of a label value: `urn:{namespace}:{stream}` or `urn:{namespace}:{stream}:{label}` | `URN` |
| label | One of the declared values that split a stream. Each value is a stream of its own | `Labels` |
| other | The reserved label that every undeclared value resolves to | the text `other` |
| label index | The position of a label, stored in a segment. `other` has 0 and the declared labels follow from 1 | position in `Stream.Labels` |
| unit | The unit of the values of a stream. Nothing is converted | `Unit` |
| heartbeat | How long the last value of a gauge is carried forward | `Heartbeat` |
| schema | The checked collection of the streams of an application, shared by its writers and readers | `Schema`, `NewSchema` |
| selection | A declaration together with one resolved label, ready to take a value | `CounterSelection`, `GaugeSelection`, `HistogramSelection` |
| sample | One value of one stream or label value, valid or invalid | `Sample` |
| database | The opaque name of the place where samples are kept, chosen by the application | `Database`, `DB` |

<!-- amend F0001 arch.glossary -->
<!-- why: Principle II: the glossary names every exported identifier -->

<a id="arch.glossary"></a>
## Glossary

One concept has one name, in this document, in GoDoc and in the Go identifiers.

| Term | Definition | Go identifier |
| --- | --- | --- |
| namespace | The application that owns streams, given as a Go type. It is the first part of a URN | type parameter `N` |
| stream | One declared metric. A schema shows each declaration as an untyped stream | `CounterStream`, `GaugeStream`, `HistogramStream`; `Stream` and `Streams` in a schema |
| stream type | What the values of a stream mean, and so how they add up: counter, gauge or histogram | `StreamType`, `Stream.Type` |
| counter | A stream of increments that are summed | `Counter`, `CounterStream`, `TypeCounter` |
| gauge | A stream of observed levels, which may be negative | `Gauge`, `GaugeStream`, `TypeGauge` |
| histogram | A stream of observed values from which any percentile is computed | `Histogram`, `HistogramStream`, `TypeHistogram` |
| number | The encoding of a stream inside a segment: positive, unique in its schema and never reused | `Stream.Number` |
| URN | The identity of a stream or of a label value: `urn:{namespace}:{stream}` or `urn:{namespace}:{stream}:{label}` | `URN` |
| label | One of the declared values that split a stream. Each value is a stream of its own | `Labels` |
| other | The reserved label that every undeclared value resolves to | the text `other` |
| label index | The position of a label, stored in a segment. `other` has 0 and the declared labels follow from 1 | position in `Stream.Labels` |
| unit | The unit of the values of a stream. Nothing is converted, and a stream without a unit counts items | `Unit`, `Item`, `Byte`, `Millisecond`, `Microsecond`, `PerMille` |
| heartbeat | How long the last value of a gauge is carried forward | `Heartbeat` |
| schema | The checked collection of the streams of an application, shared by its writers and readers | `Schema`, `NewSchema` |
| invalid schema | A collection of declarations that has a mistake, so no schema is built from it | `ErrInvalidSchema` |
| selection | A declaration together with one resolved label, ready to take a value | `With`; `CounterSelection`, `GaugeSelection`, `HistogramSelection` |
| sample | One value of one stream or label value, valid or invalid | `Sample`, `Value`, `Valid` |
| add | To make a sample of an increment of a counter | `Add` |
| observe | To make a sample of a level of a gauge, or of one observation of a histogram | `Observe` |
| database | The opaque name of the place where samples are kept, chosen by the application | `Database`, `DB` |

<!-- amend F0001 arch.nfr after arch.glossary -->
<!-- why: Principle I requires the non-functional requirements -->

<a id="arch.nfr"></a>
## Non-functional requirements

- **Performance budget**: none is set, and no hot path is named yet.
- **Concurrency guarantees**: every value of package `unwatch` is immutable and safe for concurrent use. The schema and stream identity feature starts no goroutine and keeps no mutable package state.
- **Supported Go versions**: the two most recent releases, 1.26 and 1.27 today. The minimum in `go.mod` is `go 1.26`.

<!-- amend F0001 schema.streams -->
<!-- why: review comment V1-02 of pull request 3: the number is unique within a schema; the example declares the numbers as an iota constant block, whose order is append-only -->

<a id="schema.streams"></a>
## 8. Schema and cardinality

**A stream is identified by a URN**, built with `gold` as `urn:{namespace}:{stream}:{label}`. The namespace and the stream are Go types, so a mistake is a compile error.

```go
type Gateway struct{} // namespace: the application

type (
	Requests struct{}
	Errors   struct{}
	Latency  struct{}
	Storage  struct{}
)

// The number of each stream, unique in the schema. Add new ones at the end only.
const (
	numRequests = iota + 1
	numErrors
	numLatency
	numStorage
)

var (
	requests = unwatch.Counter[Gateway, Requests](numRequests)
	errors   = unwatch.Counter[Gateway, Errors](numErrors)
	latency  = unwatch.Histogram[Gateway, Latency](numLatency, unwatch.Millisecond).Labels("query", "mutate")
	storage  = unwatch.Gauge[Gateway, Storage](numStorage, unwatch.Byte).Heartbeat(24 * time.Hour)
)

latency.URN("query") // gold.URN[Gateway, Latency]: urn:gateway:latency:query
latency.URN()        // the stream itself, without a label: urn:gateway:latency
```

- **The URN is the identity everywhere outside a segment**: in queries, logs, errors and the read API.
- **The number is only its encoding inside a segment**, like a field number in Protocol Buffers. It is positive and unique within a schema: it tells the streams of that schema apart, and `NewSchema` refuses a second use. Declare the numbers as one `iota` constant block that starts at 1. `iota` numbers by position, so a new constant goes at the end, and a retired one keeps its place as `_`. A URN of about 25 bytes in every cell would multiply the size of a 50–60 byte segment and fill pages several times faster. Numbers are never reused, and the order of labels never changes; new ones are appended.
- **Settings are steps, not options.** `Labels`, `Heartbeat` and `Unit` each return a new declaration and leave the original unchanged. A second `Labels` appends to the first. `Heartbeat` exists on gauges only, because only a gauge carries its last value forward (section 6.3); without it, nothing is carried forward. A counter counts items unless `Unit` names another unit, as in `Counter[Gateway, Written](5).Unit(unwatch.Byte)`.
- **Renaming a Go type changes its URN but not the stored history**, because segments hold the number. Fix a published name with `gold.Register`. A declaration does not read the name, so registering in `init` is early enough.
- **All streams of a database share its pages.** Adding a stream adds bytes, not writes, until pages outgrow 1 KB. Pages then spill into more chunks, which the Reader receives in the same query (section 6.2). The cost grows slowly: 25 metrics cost 1.1–1.6 times as much as 5 (COST.md section 3.6). CloudWatch bills every metric.
- **Labels are declared, not free-form.** A stream may have a small enumerated label, such as `op`. Undeclared values fall into `other`, which protects the 1 KB budget. **Each label value is a stream of its own**: three histograms with ten operations are thirty streams. Only the combinations used in a given minute are stored.
- **`other` has label index 0**, and the declared labels have 1, 2, 3 and so on, in the order of declaration. Appending a label therefore moves neither `other` nor an earlier label. A sample made without `With` has no label at all: it belongs to the stream itself and not to `other`.
- **Never put request ids, user ids or paths in labels.** They belong in logs.

**A schema collects the streams of an application.** It is an ordinary value, passed explicitly; there is no global registry. An application builds it in one place, and its writers and readers use that same code, so they agree on every number and label:

```go
func Schema() (unwatch.Schema, error) {
	return unwatch.NewSchema(requests, errors, latency, storage)
}
```

A declaration never fails or panics by itself. `NewSchema` checks all of them and returns an error that names the stream by its URN when:

1. a number is not positive;
2. two streams have the same number;
3. two streams have the same URN;
4. a label is declared twice in one stream;
5. a label is empty, contains `:`, or is the reserved word `other`;
6. a heartbeat is negative;
7. the Go type of the namespace or of the stream gives no usable name: `[]string` and generic types have none, and a name set with `gold.Register` may be empty or contain `:`. Such a stream has no URN, so the error gives its position and number.

A schema does not change after it is built, and goroutines may share it. It sees only the present declarations, so it cannot detect a number that an earlier release used for another stream.

**Totals are ordinary databases.** To see a fleet beside its members, the application records into both, for example `tenant:acme` and `fleet:all`, by binding a request to both (section 5.7). Unwatch reserves no name and has no built-in hierarchy. The extra cost is one write per batch in queue mode, and one per environment and flush in direct mode.
