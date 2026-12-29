# Data Model: Reader

The exported types are in [contracts/api.md](contracts/api.md). This page gives their contents, the unexported values between them, and the exact rules. The reasons are in [research.md](research.md).

## Exported

| Type | Holds | Rules |
| --- | --- | --- |
| `Reader` | resolved `Config`, `Schema`, `Store`, clock | Made by `NewReader`. Immutable. A nil or zero one returns `ErrInvalidConfig` |
| `Query` | `Stream`, `Func`, `From`, `To`, `MaxPoints` | Plain value. Checked by `Fetch` |
| `Func` | kind, percentile | Comparable. The zero value is invalid |
| `Point` | `Time`, `Value`, `Count`, `Known` | As in [read.percentiles]. Unknown means value 0 and count 0 |
| `Snapshot` | bounds, schema, `XFF`, tracks, whether the range has any row | Immutable. The zero one has no streams, so `Series` returns an error |
| `Config.XFF` | the unknown limit | 0 is 0.5; otherwise above 0 and at most 1 |

## Unexported

| Value | Holds |
| --- | --- |
| resolution | the selected archive and the multiple `k`; the archives to read |
| bounds | in rows of the selected archive: first row to read, first and last row of the range, rows per point, first row within the retention of the coarsest archive, row of the clock |
| track | the rows of one stream number and label: row number → summary |

## Checks of a query, in order

1. The Reader was made by `NewReader`, else `ErrInvalidConfig`.
2. The stream is present and not zero, else `ErrInvalidQuery`.
3. The schema has its number and type, else `ErrUnknownStream`.
4. The function is valid and belongs to the type (table below), and a percentile is from 0 to 1, else `ErrInvalidQuery`.
5. `MaxPoints` is not negative, else `ErrInvalidQuery`. 0 becomes 500.
6. `To` is after `From`, else the series is empty and there is no error.
7. Both times are from 1970 on and before 2200, else `ErrOutOfRange`.
8. The platform can address the series, else `ErrInvalidQuery`: its points, and the intervals that they are folded from, one for each point and one before them, take no more bytes than a pointer addresses, half of 32 bits on mips and 32 bits on wasm. The check follows the choice of the archive and comes before the store is read. It refuses nothing where the address space has 64 bits.

`FetchAll` makes checks 1 and 5 to 8, and `Snapshot.Series` checks 2 to 4.

## Bounds

All divisions round down. `s` is the step of the selected archive in seconds and `k` the multiple.

| Bound | Value |
| --- | --- |
| first second `F`, last second `L` | `From` rounded down; the last whole second that begins before `To` |
| points with a step of `x` seconds | `L/x − F/x + 1` |
| first and last interval | `F/(k·s)` and `L/(k·s)` |
| rows of the range | from `k · first interval` to `k · (last interval + 1)`, exclusive |
| first row to read, counter or histogram | the first row of the range |
| first row to read, gauge | the row that holds the start of the range minus one interval minus the heartbeat, but at least the row that holds the clock minus the retention of the selected archive, and at most the first row of the range |
| first row within retention | the row that holds the clock minus the retention of the coarsest archive |
| row of the clock | the last row that has begun |

A row that ends exactly when retention begins is outside it. The request to the store goes from the start of the first row to read to the last second of the last row of the range. Rows outside these bounds, which the store returns because it returns whole pages, are ignored.

## State of a row

The first line that applies decides.

| Row | Counter, histogram | Gauge |
| --- | --- | --- |
| has samples | known | known; its last value and time are remembered |
| has not begun | not counted | not counted |
| before the retention of the coarsest archive | unknown | unknown |
| starts no later than the last sample before it plus the heartbeat | zero | carried: known, no samples |
| anything else | zero | unknown |

In the interval before the range, which only serves `Delta`, rows before the first row to read are unknown.

## From rows to a point

- `n` is the number of rows that count, `u` the number of unknown ones.
- The point is known only if `u < n` and `u / n ≤ XFF`.
- The summaries of the rows with samples are merged by the merge of `Rows`. `Count` is the merged count, and 0 for a counter.
- If a gauge point has no samples but a carried row, its value for average, minimum, maximum and last is the last carried value.

## Functions

`t` is the length of the interval in seconds.

| Function | Counter | Gauge | Histogram | Without samples, but known |
| --- | --- | --- | --- | --- |
| `Rate` | sum / t | – | count / t | 0 |
| `Sum` | sum | – | sum | 0 |
| `Average` | – | sum / count | sum / count | gauge: carried; histogram: unknown |
| `Min`, `Max` | – | yes | yes | gauge: carried; histogram: unknown |
| `Last` | – | yes | – | carried |
| `Quantile` | – | – | yes | unknown |
| `Delta` | – | last − last of the interval before | – | from the carried values |

`Delta` is unknown if either point is unknown or the later value is smaller. The difference is taken on integers and then converted, so large totals lose no precision before it.

## Percentile of a merged summary

1. `rank` = `count` for `q` = 1. Otherwise it is `q · count` less its 10^-12 part, but less at most half a sample, rounded up, from 1 to `count`.
2. Rank 1 is the minimum, and rank `count` the maximum.
3. A rank up to the number of zeros (count minus the sum of the buckets) is 0.
4. Otherwise the buckets are added in ascending order until they reach the rank. Bucket `i` gives `2^((2i+1)/16)`, limited to the minimum and maximum.

## Empty series

A series has no points if the range is empty, or if no stream has a row in the range and, for a gauge, no row of the range is carried.

## Dropping duplicates

1. For each archive but the finest: every segment id of 7 characters, in every returned chunk, names the sort key `id of the next finer archive + segment id`.
2. A chunk whose sort key is named is ignored. Its segment ids count as seen for its page.
3. In the other chunks, a segment id that was seen for the page is skipped. Otherwise it is decoded and folded.

A segment with an 8-character id in a coarser archive names nothing and is folded like any other.
