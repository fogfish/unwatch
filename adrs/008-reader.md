# ADR 008 - Reader

**Status**: Accepted
**Date**: 2026-12-29

## Context

Until now an application can only write data. The Reader gives it series of any declared stream, for its own dashboards ([ARCHITECTURE.md](../.tars/spec/ARCHITECTURE.md), section 7). The same samples lie in fine pages, in consolidated segments or in both, because TTL deletes a page at an unpredictable time (section 6.4). A chart must not change with the progress of the deletion, and no sample may count twice.

The blocks leave open how a dashboard reads once, what a function is, which step is used when no archive is good enough, how a source chunk is recognised, what an unknown limit of a combined point means and how a percentile is taken from a bucket. The reasons and the rejected alternatives are in [research.md](../specs/007-reader/research.md), and the exact rules in [data-model.md](../specs/007-reader/data-model.md).

## Decision

### The API

1. **`NewReader(config, schema, store)` returns a `*Reader`.** Required dependencies are parameters. It refuses what `Config.Resolve` refuses, a schema without streams and a nil store.
2. **`Fetch` returns one series, and `FetchAll` returns a `Snapshot` of one read**, from which `Snapshot.Series` takes the series of any stream, label and function without access to the store. `Fetch` is one read followed by one `Series`, so both give equal series.
3. **A `Reader` and a `Snapshot` never change.** A series is a slice and not an iterator, because `MaxPoints` bounds its length.
4. **A function is a value of `Func`, an opaque and comparable struct.** `Rate`, `Sum`, `Average`, `Min`, `Max`, `Last`, `Delta`, `P50`, `P99` and `P999` are its named values, and `Quantile(q)` makes any percentile. `Quantile` does not fail: `Fetch` and `Series` refuse a `q` outside 0 to 1. The zero `Func` is no function.
5. **`Delta` is the difference between rows**: the last value of an interval minus that of the interval before it. A decrease is a reset of the total, so that point is unknown.

```go
func NewReader(config Config, schema Schema, store Store) (*Reader, error)
func (r *Reader) Fetch(ctx context.Context, db Database, query Query) ([]Point, error)
func (r *Reader) FetchAll(ctx context.Context, db Database, from, to time.Time, maxPoints int) (Snapshot, error)
func (s Snapshot) Series(stream selectable, function Func) ([]Point, error)
func (s Snapshot) Step() time.Duration
```

### The step

6. **The finest archive that covers `From` and stays within `MaxPoints` is selected.** If there is none, the coarsest one is selected with the smallest multiple of its step that fits. The search jumps from one multiple to the next at which the number of points can change, so it does not try every multiple. The choice uses the query, the configuration and the clock only.
7. **Time is counted in rows of the selected archive**, as `int64` numbers since the Unix epoch. A time before 1970 or from the year 2200 on is refused with `ErrOutOfRange`, unless the range is empty.

### Reading and folding

8. **All archives from the finest to the selected one are read before any segment is decoded.** In every archive but the finest, a segment id of 7 characters names a source chunk: the sort key made of the id character of the next finer archive and the segment id. A chunk that any returned segment names is ignored and never decoded, and its segment ids count as seen for its page. In the other chunks a segment id counts once per page.
9. **Segments are decoded at the step of their archive, merged per archive and coarsened once** to the step of the selected archive, with `Rows`. The results are merged and grouped by stream, label and row.

### Gaps

10. **The gap rules apply to the rows of the selected archive**, which are then folded to points. A row has samples, is zero, is carried, is unknown or has not begun. A point is known if at least one row is known and the share of unknown rows among those that have begun is not above `Config.XFF`, which is above 0 and at most 1 and 0.5 by default.
11. **For a gauge the read starts one interval and one heartbeat before the range**, but not before the first row that ended after the retention of the selected archive began. Older rows may or may not be deleted, so they are not used.

### Percentiles

12. **The percentile `q` is the sample of rank `q · count`, rounded up.** The first rank is the stored minimum and the last one the stored maximum. A rank up to the number of zeros gives 0. Otherwise the bucket `i` that holds the rank gives its geometric middle `2^((2i+1)/16)`, limited to the minimum and maximum. The error is at most 4.43 %.

### Errors

13. **One error is new, `ErrInvalidQuery`**: no stream or function, a function that the type does not have, a percentile outside 0 to 1, a negative number of points or a series of more points than the platform can address, which needs a 32-bit address space. The query is checked first, then the empty range, then the times, then the number of points, before the store is read.
14. **A segment that cannot be read fails the read.** The error names the sort key and the segment id, never the database.

### External interfaces

15. **The Reader needs only `Store.Range` of the port `Store` and `Config.Clock`.** It declares no new interface for consumers. `selectable`, the type of `Query.Stream`, is unexported, and only the three stream types, their labelled forms and the types `Counter`, `Gauge` and `Histogram` of one label implement it.

## Consequences

- No new dependency. `Config` gains the field `XFF`, and everything else in the API is added, so the release is MINOR.
- A read holds all chunks of its range in memory. The memory grows with the chunks and with the number of points, not with the length of the range.
- A gauge with a heartbeat of 24 h makes a query of one hour read about 25 pages.
- Consolidation does not change a series, because every rule uses what a consolidated row keeps: the cells and the exact time of `last` ([ADR 003](003-rows-aggregation.md#decision)). For the same reason `xff` cannot be a share of the finest rows.
- The named functions are package variables. A program could assign to them, as to the sentinel errors of the standard library.
- A segment that a newer release wrote with a new stream or version makes a read fail, so a new stream is deployed to the readers first ([ADR 004](004-segment-format.md#consequences)).
- If one of two chunks with the same segment id is consolidated and deleted, its id is lost and the samples count twice. This is a limit of the storage design.
- **No graduation criterion of [ADR 001](001-system-architecture.md#graduation) is newly met**, which [ADR 006](006-store-port-and-dynamodb.md#consequences) asks to check. The read path is the second independent process beside the write path, and the criterion is three. There is no new package, technology or SDK, and no interface that consumers implement. `NewReader` takes the store that it is given, which is an ordinary constructor argument and no composition step. The Consolidator will be the third process, so its feature has to check the criterion again.
