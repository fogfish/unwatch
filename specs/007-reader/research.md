# Research: Reader

Every open point was decided from the cited blocks, the accepted ADRs and the present code. No external source was needed. The numbers in R10 are calculated.

## R1. The call for one pass

- **Decision**: `FetchAll(ctx, db, from, to, maxPoints) (Snapshot, error)`. `Snapshot.Series(stream, function) ([]Point, error)` takes a series from it, and `Snapshot.Step()` tells the step.
- **Rationale**: the charts of a dashboard differ in stream and function, and one stream often needs several functions, such as P50 and P99. One read has the data for all of them. `Fetch` uses the same path, so both give equal series.
- **Alternatives considered**:
  - A list of queries in one call: the result has to be matched to the queries, and all queries need the same range.
  - A map from URN to series: it has one function for all streams, which cannot fit counters and gauges alike.
  - Returning the `Rows`: the gap rules need the range, the clock and the schema, so every caller would repeat them.

## R2. The type of a function

- **Decision**: `Func` is a struct with unexported fields. The named functions are package variables, and `Quantile(q)` returns a `Func`. An invalid `q`, NaN included, is reported by `Fetch` and `Series`, not by `Quantile`.
- **Rationale**: [read.path] writes `Func: unwatch.P99` and `unwatch.Quantile(0.99)`, so both must be values of one type. The zero `Func` is a forgotten field and must be an error.
- **Alternatives considered**:
  - A number as the type, where 0 to 1 are percentiles and other numbers the named functions: constants would be possible, but a forgotten field would silently read the minimum.
  - A string as the type: percentiles would have to be formatted and parsed.
  - A Go function type: its parameters would be unexported types, and it could not be compared.
- **Consequence**: a program could assign to the variables, as to the sentinel errors of the standard library. The values themselves cannot be changed.

## R3. The stream of a query

- **Decision**: `Query.Stream` has an unexported interface type that the three declarations and the three selections implement. A nil value, a nil pointer to a declaration and a zero selection give `ErrInvalidQuery`. A number and type that the schema does not have give `ErrUnknownStream`.
- **Rationale**: it follows `latency.With("query")` in [read.path] and the precedent of `NewSchema`. Consumers do not implement the interface, so Principle IX keeps it unexported. A nil pointer would panic in a promoted method, so the call is guarded, as in `NewSchema`.
- **Alternatives considered**: a URN as text needs parsing and loses the compile-time check. An exported interface would invite implementations.

## R4. Counting time

- **Decision**: a time becomes the number of a row of the selected archive: whole seconds since the epoch divided by the step, rounded down. A point is a run of consecutive rows.
- **Rationale**: `time.Duration` ends at 292 years, and a combined step may be longer than the range itself (R5). Integers also make "ended before retention began" and "has not begun" exact. The limit of the year 2200 keeps every step within a `time.Duration` for any archive step up to 62 years.
- **Alternatives considered**: `time.Time` and `time.Duration` throughout, which overflow silently.

## R5. The choice of the step

- **Decision**: with `F` the first and `L` the last second of the range, a step of `s` seconds gives `L/s − F/s + 1` points in integer division. The first archive that covers `From` and stays within the limit is taken. If there is none, the coarsest one is taken with the smallest multiple `k` that fits. While `k` does not fit, the search jumps to the next `k` at which `L/(k·s)` or `F/(k·s)` changes.
- **Rationale**: the count does not fall evenly with `k`, because intervals are aligned to the epoch, so a division alone does not give the smallest multiple. Between two breakpoints the count is constant, so nothing is skipped, and the number of jumps grows only with the square root of `L/s`.
- **Alternatives considered**: trying every `k` can take billions of steps for a 1-second archive and a long range. Aligning the points to `From` would make the series depend on the range and break FR-003.
- **Covers**: an archive covers `From` if `From` is not before the clock minus its retention. TTL is never early ([storage.consolidation]), so every page of the range is then complete.

## R6. Reading and dropping duplicates

- **Decision**: read all archives in order and keep the chunks. Then collect the names of source chunks: in every archive but the finest, a segment id of 7 characters names the chunk whose sort key is the id character of the next finer archive followed by that segment id. Ignored chunks first mark their segment ids as counted for their page. Then the other chunks are folded, and an id that is already counted is skipped.
- **Rationale**: whether a chunk is ignored is known only after the coarser archive was read, and that must be read later ([read.path]). The id is "page number and chunk of the source" ([storage.page]), so the sort key is built without a lookup. An ignored chunk is never decoded, so damage in it does no harm.
- **Alternatives considered**: folding while reading, which cannot take a chunk out again. Ignoring by time range, which is wrong when only some chunks of a page were consolidated.

## R7. Folding

- **Decision**: decode each segment at the step of its archive, merge all of one archive, coarsen once to the step of the selected archive, and merge the results. The rows are then grouped by stream and label, then by row number.
- **Rationale**: this uses `Schema.Decode`, `Rows.Merge` and `Rows.Coarsen` as they are, which is what FR-010 asks. One coarsening per archive costs less than one per segment. The merge is associative, so the order does not matter ([write.aggregation]).
- **Alternatives considered**: coarsening straight to the combined step loses which rows were missing, which `xff` and carried values need.

## R8. Gaps and `xff`

- **Decision**: each row of the selected archive has one state: it has samples, is zero, is carried, is unknown, or has not begun. A point merges its rows. It is known if at least one row is known and the share of unknown rows among those that have begun is not above `xff`.
- **Rationale**: a consolidated gauge row does not say how many finer rows had samples. Only rows of the selected archive are the same before and after consolidation, so a rule on them is the only one that keeps the series equal. The time of `last` is stored exactly ([ADR 003](../../adrs/003-rows-aggregation.md#decision)), so carrying a value forward does not depend on consolidation either.
- **Bound**: rows before both the retention and the first stored row are unknown, and rows after both the clock and the last stored row have not begun. Both runs are counted without visiting them, so the work does not grow with the length of the range.
- **Alternatives considered**: the share of finest rows, which changes with consolidation. Storing the number of known rows in a gauge cell, which needs a new segment version.

## R9. Reading before the range

- **Decision**: for a gauge, the read starts one interval plus the heartbeat before the range, but not before the first row that ended after the retention of the selected archive began. The interval before the range is evaluated like any other and only serves the first `Delta`.
- **Rationale**: the first difference needs the value before the range, and that value may itself be carried. Older rows may or may not be deleted, so using them would make the result depend on TTL.
- **Alternatives considered**: always leaving the first difference unknown, which would lose the first point of every chart. Choosing the archive by the start of the longer read, which contradicts step 1 of [read.path].

## R10. Percentiles

- **Decision**: the rank is `q` times the count, rounded up, and at least 1. The first rank is the stored minimum and the last one the stored maximum. Ranks up to the number of zeros give 0. Otherwise the bucket `i` that holds the rank gives `2^((2i+1)/16)`, limited to the minimum and maximum.
- **Rationale**: the geometric middle has the smallest worst error of a bucket whose bounds differ by `2^(1/8)`. That error is `2^(1/16) − 1` = 4.43 %, within the 5 % of [read.percentiles] and the 4.5 % of the specification. The limit can only reduce the error, because the exact value is within it.
- **Rounding**: the product is reduced by a factor of 10^-12 before it is rounded up, so that 0.07 of 100 samples is rank 7. In floating point, the product is slightly above 7.
- **Alternatives considered**: interpolation within the bucket, whose worst error is about 9 %. The upper bound of the bucket, with the same worst error.

## R11. The setting of `xff`

- **Decision**: `Config.XFF float64`. 0 stands for 0.5. Negative values, values above 1 and NaN are refused with `ErrInvalidConfig`.
- **Rationale**: 0.5 is the usual value in RRDtool. The configuration is shared by all readers ([config.source]), so every dashboard shows the same gaps. A limit of 0 needs no constant of its own: any value below the share of one row, such as 0.001, has that effect.
- **Alternatives considered**: a field of `Query`, which lets two charts of the same data disagree. A constant without a setting, although [storage.archives] presents it as one.

## R12. Errors

- **Decision**: one new error, `ErrInvalidQuery`, for a missing stream or function, a function that the type does not have, a percentile outside 0 to 1 and a negative `MaxPoints`. All others exist: `ErrUnknownStream`, `ErrOutOfRange`, `ErrInvalidConfig` (from `NewReader`, and for a Reader that `NewReader` did not make), the errors of `Schema.Decode`, and those of the store.
- **Order**: the query is checked first, then the empty range, then the times. A wrong function is thus an error also for an empty range, and an empty range never reaches the store.
- **Alternatives considered**: skipping unreadable segments, which would show too little without a sign. The specification refuses that.

## R13. Tests

- **Decision**: the tests fill the in-memory store. A test helper plays the Consolidator: it decodes a chunk, coarsens it, encodes the result and appends it under the id of its source. A wrapper in the test files records the start and end of every `Range` and can change the store between two of them.
- **Rationale**: the wrapper proves the order of the requests, and it can place a consolidation exactly between two of them, which is the reason for that order.
- **Alternatives considered**: extending `internal/storetest`, which no other package needs.
