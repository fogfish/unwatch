# Specification amendments

Append-only: `tars amend` writes each entry, `tars spec` and `tars lint` read the specification merged with them. Fold them into the specification (each rationale into its appendix), then empty this file down to this preamble.

<!-- amend F0004 config.freshness -->
<!-- why: a zero FlushInterval means not set; EveryInvocation asks for a flush on every invocation -->

<a id="config.freshness"></a>
### 9.1 Freshness

| Setting | Range | Default | A smaller value means |
| --- | --- | --- | --- |
| `FlushInterval` (`W`) | more than 0, or `EveryInvocation` | 60 s | fresher data, less loss on a crash, more writes in direct mode |
| `Window` | more than 0, up to 300 s, the limit of Lambda | 300 s | fresher data, more writes in queue mode |

In queue mode, shorten `Window` first to get fresher data, because it accounts for most of the delay. [COST.md](COST.md) section 3.5 prices the choices.

**A field that is zero is not set, and takes its default.** This holds for every field of `Config`, so `Config{}` is the default configuration.

**To flush on every invocation, set `FlushInterval` to `unwatch.EveryInvocation`**, a constant with a negative value. This document calls that setting `W` = 0. A literal zero cannot mean it, because Go does not tell it apart from a field left out, and a forgotten field would then cost one write per database and call. Any other negative value is refused.

A `Window` of 0, which Lambda allows, cannot be set yet. Queue mode will add a constant for it if it is needed.

<!-- amend F0004 config.retention -->
<!-- why: what a single archive needs so that its key can be calculated and its rows can be folded into the next one -->

<a id="config.retention"></a>
### 9.2 Retention

**Changing `Retention` is safe at any time.** It applies to pages written afterwards; existing pages keep the expiry they were given.

**Changing `Step` or `Page` needs a new archive id.** Stored page numbers and row offsets depend on both. The old archive stays configured as read-only until its last page has expired or been consolidated.

**Archives are listed from the finest to the coarsest**, and each one must be usable by itself:

- `ID` is between 0 and 35, because it takes one base 36 character of the sort key, and no two archives share one.
- `Step`, `Page` and `Retention` are positive whole seconds. They have no default of their own; only an empty list of archives is replaced by the default one.
- `Page` is at least 1 minute. The five characters of a page number would otherwise run out too soon: they last until 2084 for a page of 1 minute, and for thousands of years for one of 1 hour.
- `Step` is a multiple of the `Step` of the next finer archive, and larger. Otherwise rows could not be folded from one into the other (section 5.1).

The configuration is validated at start-up, and in the CDK construct at deployment:

1. Each `Step` divides the archive's own `Page`.
2. Each `Step` divides the `Page` of the next finer archive, so a page consolidates without its neighbours.
3. `Retention` grows from one archive to the next, and each is longer than the page span of the archive after it.
4. `LateLimit` plus one hour is shorter than the retention of the finest archive. Otherwise a late sample could change a page already consolidated.
5. The SQS message retention does not exceed `LateLimit`.

<!-- amend F0004 arch.glossary -->
<!-- why: Principle II: the glossary names the terms and identifiers of configuration and page keys -->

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
| database | The opaque name of the place where samples are kept, chosen by the application | `Database`, `DB` |
| configuration | The settings of a whole deployment: how fresh the data is, how late a sample may be, where a flush goes, and the archives. A field that is zero takes its default | `Config` |
| sink | Where a flush goes: to the store itself, or to a queue, which is not implemented yet | `Sink`, `Direct`, `Queue` |
| flush interval | How old the oldest sample may grow before a flush. "Every invocation", written `W` = 0, flushes each time | `Config.FlushInterval`, `EveryInvocation` |
| flush timeout | How long a flush may take to send its data before it keeps it for the next invocation | `Config.FlushTimeout` |
| window | How long a queue collects messages before they are aggregated, in queue mode | `Config.Window` |
| late limit | How late a sample may be | `Config.LateLimit` |
| effective settings | A configuration that is checked, with every default filled in | `Config.Resolve` |
| invalid config | A configuration or an archive with a mistake, so nothing is derived from it | `ErrInvalidConfig` |
| not implemented | A setting that this release does not provide | `ErrNotImplemented` |
| archive | One resolution of the history, with an id, a step, a page span and a retention | `Archive`, `Config.Archives`, `Archive.ID` |
| page | One page span of time in one archive, aligned to the Unix epoch | `Archive.Page` for its span |
| page number | The number of page spans from the Unix epoch to the start of a page | `Slot.Page` |
| retention | How long a page is kept after its end | `Archive.Retention` |
| slot | The place of a time in an archive: its page number, row and expiry | `Slot`, `Archive.At` |
| chunk | A numbered part of a page, from 0 to 1295 | argument of `Slot.SortKey` |
| sort key | The text under which a chunk of a page is stored: archive id, page number and chunk | `Slot.SortKey` |
| expiry | The time after which a page may be deleted: its end plus the retention | `Slot.Expiry` |
| out of range | A time or a chunk that does not fit into a sort key | `ErrOutOfRange` |

<!-- amend F0004 example.key -->
<!-- why: stored keys are permanent, so the base of the chunk is fixed -->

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

The archive, the page number and the chunk are each in lower-case base 36, padded on the left with `0`. A chunk is therefore between 0 and 1295, `00` to `zz`.

<!-- amend F0004 arch.nfr -->
<!-- why: Config is a plain struct that its owner can change, so it is not an immutable value -->

<a id="arch.nfr"></a>
## Non-functional requirements

- **Hot paths**: `Rows.Add`, which the Recorder calls for every sample; `Rows.Merge` and `Schema.Decode`, which the Reader calls for every segment; and `Schema.Encode`, which every flush calls. All have a benchmark that reports allocations.
- **Performance budget**: `Rows.Add` to a cell and bucket that already exist allocates no memory. No time budget is set.
- **Untrusted input**: the memory and the time that `Schema.Decode` uses are bounded by the length of the segment. The caller limits them by the length it accepts. A number in the segment never sizes an allocation.
- **Concurrency guarantees**: every value of package `unwatch` is immutable and safe for concurrent use, except `Rows` and `Config`. `Rows` changes in place, and its user protects it with a lock, as the Recorder does (section 5.2). The owner of a `Config` can change its fields, and its copies share the list of archives; `Resolve` only reads them, and goroutines may share a `Config` while nobody changes it. The package starts no goroutine and keeps no mutable package state.
- **Supported Go versions**: the two most recent releases, 1.26 and 1.27 today. The minimum in `go.mod` is `go 1.26`.
