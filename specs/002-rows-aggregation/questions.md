# F0002 rows-aggregation — questions and answers

What an agent asked the maintainer while it delivered the issue, and the answers.

# Round 1 — 2026-12-28

[write.aggregation] fixes three signatures: `Add(stream Stream, at time.Time, value int64)`, `Merge(other *Rows)` and `Coarsen(step time.Duration) *Rows`. They do not fit the types that F0001 delivered or the constitution in three places. The Recorder, the segment codec, the aggregator, the Consolidator and the Reader all build on the answers. The four items under "Amend spec" of the issue are not asked here; the specification step decides them.

## Q1. How does `Add` receive the label of a stream?

Each label value is a stream of its own ([schema.streams]), so `latency:query` and `latency:mutate` need separate cells. The `Stream` type of F0001 describes a whole declaration and carries no selected label, so `Add(stream Stream, …)` as written can only fill the cell without a label. F0001 also delivered `Sample`, which carries the stream, the resolved label, the value and its validity.

- **A (recommended)**: `Add(sample Sample, at time.Time)`, for example `rows.Add(latency.With("query").Observe(105), at)`. It needs no new type, and the Recorder already receives samples. An invalid sample changes nothing; the caller checks `Valid` and counts it, as [model.stream-types] asks of the Recorder. [write.aggregation] is amended.
- B: Keep `Add(stream Stream, at time.Time, value int64)` and add a method `Stream.With(label string) Stream`. The signature stays as written, but there are then two ways to select a label, and `Add` must check negative values again.
- C: Keep the signature and add a label argument: `Add(stream Stream, label string, at time.Time, value int64)`. An empty label means no label.

**Answer** (@fogfish, 2026-12-28):

> A.

## Q2. What happens when the steps do not fit?

`Merge` needs two `Rows` of the same step, and `Coarsen` needs a positive multiple of the present step. The signatures have no result for a mistake, while Principle IX requires a function that can fail to return an error and forbids a panic. The blocks also name no way to create `Rows` with a step.

- **A (recommended)**: Return errors: `NewRows(step time.Duration) (*Rows, error)`, `Merge(other *Rows) error` and `Coarsen(step time.Duration) (*Rows, error)`, with one exported error, `ErrInvalidStep`. A refused `Merge` leaves the receiver unchanged. [write.aggregation] is amended.
- B: Keep `Merge` and `Coarsen` as written, and create with `NewRows(step time.Duration) *Rows`. A mismatch is a documented no-op for `Merge` and gives empty `Rows` for `Coarsen`. No block changes, but a mistake silently loses data.

**Answer** (@fogfish, 2026-12-28):

> A.

## Q3. How is the content of `Rows` read?

The issue names only `Add`, `Merge` and `Coarsen`. Principle VIII requires black-box acceptance tests through the exported API, and a test must see sums, counts, `last` and buckets to prove the "Done when" list. No block defines such access.

- **A (recommended)**: Export one read-only iterator over the cells, in the order of row, stream number and label. Each entry gives the start of the row, the stream number, the label index if there is one, and a copy of the cell. The cell exposes its type and the fields that [model.stream-types] lists, plus the time of `last`. The plan fixes the exact names. Callers cannot change `Rows` through it.
- B: Export nothing for reading, and test the cells from inside the package until the codec and the Reader exist. The API stays smallest, but this needs an exception from Principle VIII, approved by the maintainer.

**Answer** (@fogfish, 2026-12-28):

> A.

## Recommendation

A for all three. Together they give:

```go
func NewRows(step time.Duration) (*Rows, error)
func (r *Rows) Add(sample Sample, at time.Time)
func (r *Rows) Merge(other *Rows) error
func (r *Rows) Coarsen(step time.Duration) (*Rows, error)
// and one read-only iterator over the cells
```
