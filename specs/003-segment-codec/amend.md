# Specification amendments

Append-only: `tars amend` writes each entry, `tars spec` and `tars lint` read the specification merged with them. Fold them into the specification (each rationale into its appendix), then empty this file down to this preamble.

<!-- amend F0003 example.segment -->
<!-- why: which gauge fields are zigzag-encoded, the unit of the time of last, one canonical encoding, and what the decoder refuses or keeps -->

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

A gauge cell of `storage` with the samples −5 at 10 s, 7 at 20 s and 20 at 30 s of its row is:

```text
   08  03 2c 09 19 28 80d88ee16f        storage        count 3, sum 22, min −5, max −5+25, last 20 at 30 s
```

**Three fields of a gauge are zigzag-encoded: sum, min and last.** All other fields are unsigned:

- **`max − min`** is never negative, but may need all 64 bits, as between the smallest and the largest integer.
- **The time of last** is the number of nanoseconds since the start of the row. It is exact, because a coarser unit would make the choice of `last` depend on where rows are merged (section 5.1). It costs 5 to 6 bytes in a row of 1 minute.
- **The sum of a counter or a histogram** is negative only after it wrapped around. It is then written as the same 64 bits, read as an unsigned number, and takes 10 bytes.

**Nothing in a segment repeats what its reader knows.** The first offset is relative to the start of the page, and the first bucket distance to 0. The start of the page, the step and the schema are not stored, so encoder and decoder must be given the same ones.

**There is one encoding of the same rows.** Rows ascend; the cells of a row ascend by stream number and then label, a cell without a label first; buckets ascend; every varint has its shortest form. A segment has at least one row, and a row at least one cell.

**The decoder accepts exactly what an encoder writes, or refuses the whole segment.** It never returns a part of the rows, because the Consolidator would store the part and the rest would be lost. A refusal is one of three errors, which a caller can tell apart:

| Refused | When |
| --- | --- |
| Unknown version | The version is not one that this release reads. It is checked first |
| Unknown stream | The number is positive, but the schema has no stream with it. The number alone decides the type of the payload, and a payload has no length prefix, so neither the cell nor anything after it can be read |
| Malformed segment | Anything else: truncated, out of order, repeated, not in the shortest form, or out of range |

A segment has no length and no checksum. One that is cut exactly between two rows, or damaged into another valid one, is not detected; the store keeps a segment whole.

**A label index that the schema does not know is kept as it is.** The payload does not depend on the label, so the cell can be read, merged and written again without loss. It is not folded into `other`, because that could not be undone. Only a reader that needs the name of the label cannot show it.

**Deploy a new stream first to what decodes** (Reader, aggregator, Consolidator) and then to what records. A new label needs no order.

<!-- amend F0003 schema.streams -->
<!-- why: a stream stays declared until its last segment has expired, because the decoder refuses a segment with an unknown number -->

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
- **A stream stays declared, with its type, until the last segment that holds it has expired**, also when nothing records it any more. Only then is it removed from the schema and its constant replaced by `_`. The decoder refuses a whole segment with a number that the schema does not know, the cells of all other streams included (appendix A.4).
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

<!-- amend F0003 arch.glossary -->
<!-- why: Principle II: the glossary names the terms and identifiers of the segment codec -->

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
| step | The length of a row | argument of `NewRows`, `Coarsen` and `Decode` |
| invalid step | A step that is not positive, differs from the other rows, or is not a multiple of the present step | `ErrInvalidStep` |
| row | One interval of time, aligned to the Unix epoch and labelled with its start | `Cell.Row` |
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
| database | The opaque name of the place where samples are kept, chosen by the application | `Database`, `DB` |

<!-- amend F0003 arch.nfr -->
<!-- why: Encode and Decode are hot paths, and Decode is the first function with untrusted input -->

<a id="arch.nfr"></a>
## Non-functional requirements

- **Hot paths**: `Rows.Add`, which the Recorder calls for every sample; `Rows.Merge` and `Schema.Decode`, which the Reader calls for every segment; and `Schema.Encode`, which every flush calls. All have a benchmark that reports allocations.
- **Performance budget**: `Rows.Add` to a cell and bucket that already exist allocates no memory. No time budget is set.
- **Untrusted input**: the memory and the time that `Schema.Decode` uses are bounded by the length of the segment. The caller limits them by the length it accepts. A number in the segment never sizes an allocation.
- **Concurrency guarantees**: every value of package `unwatch` is immutable and safe for concurrent use, except `Rows`. `Rows` changes in place, and its user protects it with a lock, as the Recorder does (section 5.2). The package starts no goroutine and keeps no mutable package state.
- **Supported Go versions**: the two most recent releases, 1.26 and 1.27 today. The minimum in `go.mod` is `go 1.26`.
