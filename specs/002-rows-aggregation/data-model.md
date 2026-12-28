# Data Model: Rows Aggregation

The exported form is in [contracts/api.md](contracts/api.md). The rules come from [write.aggregation] and [model.stream-types].

## Rows

| Field | Type | Rule |
| --- | --- | --- |
| step | duration | Positive, fixed by `NewRows` or `Coarsen`. Zero in a nil or zero `Rows`, which holds nothing |
| cells | map of key to cell | A cell exists only if it has at least one sample |

`Rows` owns its cells. No other `Rows` and no reader shares them.

## Key

| Field | Type | Rule |
| --- | --- | --- |
| row | time | Start of the row, in UTC, a multiple of the step since the Unix epoch |
| number | integer | Number of the stream |
| label | integer | Label index; −1 when the sample has no label |
| type | `StreamType` | Keeps streams apart that share a number by mistake |

Cells are read in the order of these fields. The order of types is counter, gauge, histogram, which is also the order of their text.

## Cell

| Field | Type | Counter | Gauge | Histogram | Merge |
| --- | --- | --- | --- | --- | --- |
| sum | `int64` | yes | yes | yes | addition that wraps |
| count | `uint64` | 0 | yes | yes | addition that wraps |
| minimum | `int64` | 0 | yes | yes | the smaller |
| maximum | `int64` | 0 | yes | yes | the larger |
| last | `int64` | 0 | yes | 0 | that of the later time; at equal times the larger |
| time of last | time, UTC | zero | yes | zero | the later |
| buckets | sorted (index, count) | none | none | yes | union; counts of one index are added and wrap |

Invariants of a histogram cell:

- Bucket indexes are unique, ascending, and from 0 to 503.
- The number of zeros is the count minus the sum of the bucket counts.

## A cell of one sample

| Type | Content for a value `v` at time `t` |
| --- | --- |
| Counter | sum `v` |
| Gauge | sum, minimum, maximum and last `v`; count 1; time of last `t` |
| Histogram | sum, minimum and maximum `v`; count 1; one bucket with count 1, or none if `v` is 0 |

## Operations

| Operation | Effect |
| --- | --- |
| `Add` | Merges the cell of one sample into the key of its row. Nothing happens for an invalid sample |
| `Merge` | Merges each cell of the other `Rows` into the same key. A missing cell is copied. Merging `Rows` into themselves doubles sums and counts |
| `Coarsen` | Creates `Rows` at the new step and merges each cell into the key whose row contains the old one |

A row of the old step lies within one row of the new step, because both start at multiples since the epoch and the new step is a multiple of the old.
