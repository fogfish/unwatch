# Contract: Additions to the public API of `github.com/fogfish/unwatch`

This is everything the feature exports. The contract of [F0001](../../001-schema-and-stream-identity/contracts/api.md) does not change. All fields are unexported.

## Rows

```go
type Rows struct{ /* unexported */ }

func NewRows(step time.Duration) (*Rows, error)
func (*Rows) Add(sample Sample, at time.Time)
func (*Rows) Merge(other *Rows) error
func (*Rows) Coarsen(step time.Duration) (*Rows, error)
func (*Rows) Cells() iter.Seq[Cell]

const ErrInvalidStep = faults.Type("invalid step")
```

- `Rows` changes in place and is not safe for concurrent use without a lock.
- `Add` does nothing for an invalid sample. The caller checks `Sample.Valid` and counts what it drops.
- `Merge` changes the receiver only. `Coarsen` changes nothing and returns new `Rows`. Neither shares data with its argument, receiver or result.
- `Cells` yields the cells in the order of row, stream number and label, a cell without a label first. `Rows` must not be changed during the iteration.
- On an error, `NewRows` and `Coarsen` return nil, and `Merge` has changed nothing.

| Call | Returns `ErrInvalidStep` when | The error text contains |
| --- | --- | --- |
| `NewRows(step)` | the step is not positive | the step |
| `Merge(other)` | the steps differ, or either `Rows` is nil or zero | both steps |
| `Coarsen(step)` | the step is not a positive multiple of the present one, or the receiver is nil or zero | both steps |

`Add` on nil or zero `Rows` does nothing, and `Cells` yields nothing. No call panics.

## Cell

```go
type Cell struct{ /* unexported */ }

func (Cell) Row() time.Time                       // start of the row, UTC
func (Cell) Number() int                          // number of the stream
func (Cell) Label() (index int, labelled bool)    // position in Stream.Labels
func (Cell) Type() StreamType

func (Cell) Sum() int64                           // all types
func (Cell) Count() uint64                        // gauge, histogram
func (Cell) Min() int64                           // gauge, histogram
func (Cell) Max() int64                           // gauge, histogram
func (Cell) Last() (value int64, at time.Time)    // gauge; at in UTC
func (Cell) Buckets() iter.Seq2[int, uint64]      // histogram: index and count, ascending
```

- A `Cell` is a copy: it never changes, and it is safe for concurrent use.
- A field that the type does not have is zero, and `Buckets` yields nothing.
- `Label` returns `0, false` without a label, and `0, true` for `other`.
- The zero `Cell` has an empty type and no content. None of its methods panics.

## Meaning of the bucket index

| Value | Bucket |
| --- | --- |
| 0 | none; the number of zeros is `Count` minus the sum of the buckets |
| 1 | 0 |
| 2, 3, 4 | 7, 12, 15 |
| 98, 105, 120, 410 | 52, 53, 55, 69 |
| 1,024, 1,025 | 79, 80 |
| the largest `int64` | 503 |
