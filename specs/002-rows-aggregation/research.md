# Research: Rows Aggregation

No question of the Technical Context is open. These are the design choices and what was rejected.

## R1. One fold for all operations

- **Decision**: `Add` builds a cell of one sample and merges it into the row. `Merge` and `Coarsen` use the same merge of two cells.
- **Rationale**: "Adding directly equals merging" (scenario 3.1) and "coarsening commutes with merging" (4.2) follow from one associative and commutative function, instead of from code paths that must agree.
- **Alternatives considered**: a separate update per sample. It may be faster, but it repeats every rule. A benchmark would have to justify it (Principle XI).

## R2. One set of fields for all cell types

- **Decision**: a cell has sum, count, minimum, maximum, last, time of last, and buckets. A counter uses the sum only. A gauge has no buckets, and a histogram has no last. Unused fields stay zero.
- **Rationale**: the merge is the same for all types: add, take the smaller, take the larger, take the later. Zeros stay zero under each. A cell exists only when it has a sample, so minimum and maximum never start from a false zero.
- **Alternatives considered**: a Go type per cell behind an interface. It makes unused fields impossible, but needs a type switch in the merge, the codec and the Reader, and more exported names.

## R3. The key of a cell

- **Decision**: a comparable struct of the row start, stream number, label index and stream type, in a map to cells. The row start is a `time.Time` in UTC without a monotonic reading, which makes equal instants equal keys. A missing label has the index −1, which also sorts it first.
- **Rationale**: `Rows` sees no schema, so it cannot refuse one number with two types. With the type in the key, such cells stay apart and the merge stays commutative.
- **Alternatives considered**: an error for a type conflict, which would add a failure to `Add` and make the result depend on order; a map of rows to maps of cells, which adds a level that no operation of this feature needs.

## R4. Alignment to the Unix epoch

- **Decision**: with `shift` the remainder of the epoch by the step, a row starts at `at.Add(-shift).Truncate(step).Add(shift)`.
- **Rationale**: `time.Truncate` rounds down to multiples since the year 1, not since 1970. For 1 min, 15 min and 4 h the two agree, but for 7 days they do not (scenario 1.3). Its source shows that it divides the full range of a time and rounds down before the zero time as well. The shift keeps that and moves the origin.
- **Alternatives considered**: a division of `UnixNano`, which is undefined outside the years 1678–2262; steps of whole seconds only, a restriction that no block contains.

## R5. The bucket of a value

- **Decision**: for a value `v` of 2 or more, `e = bits.Len64(v − 1) − 1` gives `2^e < v ≤ 2^(e+1)`. The value is shifted left by `62 − e` and compared with seven thresholds, `floor(2^(62 + j/8))` for `j` = 1 to 7. With `k` the number of thresholds that are smaller, the bucket is `8e + k`. The value 1 gives bucket 0, and 0 gives none.
- **Rationale**: a threshold is irrational, so an integer is above it exactly when it is above its floor. The comparison is therefore exact, and exact powers of two fall into the lower bucket through `v − 1`. By hand: 98 → 8·6 + 4 = 52; 105 → 48 + 5 = 53; 120 → 48 + 7 = 55; 410 → 8·8 + 5 = 69; 2 → 0 + 7 = 7; 1,024 → 72 + 7 = 79; the largest value → 8·62 + 7 = 503.
- **Thresholds**: computed once, when the package is initialised, as three nested integer square roots of `2^(496 + j)` with `math/big`. Nested floors of square roots equal the floor of the eighth root, so the table is exact and holds no copied constants. It never changes afterwards, as Principle X requires.
- **Alternatives considered**: `math.Log2`, which is wrong near powers of two for large values, because a `float64` has 53 bits; literal constants, which a reader cannot check.
- **Test**: for each bucket, the test computes the largest integer within its upper bound with `math/big`, and checks that this value is not above the bucket and that the next one is.

## R6. Storage of buckets

- **Decision**: a slice of (index, count), sorted by index, found by binary search.
- **Rationale**: a cell of one minute has a few buckets out of 504. A slice is cheap to copy, and [example.segment] stores exactly this order.
- **Alternatives considered**: an array of 504 counts, 4 KB per cell; a map, which needs sorting on every read.

## R7. Reading

- **Decision**: `Cells() iter.Seq[Cell]`. A `Cell` has methods for its row, number, label, type and fields, and `Buckets()` returns an `iter.Seq2` of index and count. Each cell owns a copy of its buckets.
- **Rationale**: the maintainer's answer asks for one read-only iterator. One type for position and content keeps the surface small, and methods cannot be assigned to.
- **Alternatives considered**: `iter.Seq2[Key, Cell]`, which needs a second exported type; exported struct fields, which would freeze the layout.

## R8. Errors

- **Decision**: `ErrInvalidStep = faults.Type("invalid step")`, wrapped by unexported reasons that name the steps, in the way `ErrInvalidSchema` is.
- **A nil or zero `Rows`** has the step 0, which never fits. `Merge` and `Coarsen` return the error for it. `Add` has no result and does nothing, and `Cells` yields nothing.

## R9. Generated tests

- **Decision**: `testing/quick` with a generator of its own and a fixed seed.
- **Rationale**: it is in the standard library, so no ADR is needed, and a fixed seed gives the same result on every run. The generator draws from few instants, streams and labels, so that cells and times collide often. It includes the smallest and largest 64-bit values, 0, 1 and exact powers.
- **Check of the generator**: a test asserts that the generated cases contain equal gauge times with different values, overflowing sums and all three types. Without this, the properties could hold for lack of difficult cases.
- **Alternatives considered**: `rapid` or `gopter`, which are new dependencies; fuzz targets, which suit bytes better than sets of samples.
