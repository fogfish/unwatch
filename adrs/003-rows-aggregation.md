# ADR 003 - Rows aggregation

**Status**: Accepted
**Date**: 2026-12-28

## Context

The Recorder, the aggregator, the Consolidator and the Reader all fold samples into rows ([ARCHITECTURE.md](../.tars/spec/ARCHITECTURE.md), section 5.1). Their results agree only if one piece of code does the folding and its merge does not depend on the order or the grouping. Segments store what the merge produces, the histogram buckets included, so a rule chosen here cannot be changed for data that is already recorded.

The issue asks for decisions that no block made: the bucket of the value 0 and of an exact power, the gauge sample that wins when two have the same time, and what an overflow does. The signatures of section 5.1 also did not fit the sample type of the first release or Principle IX of the constitution. The maintainer decided the public API on 2026-12-28 ([spec.md](../specs/002-rows-aggregation/spec.md), Assumptions). The alternatives that were rejected are in [research.md](../specs/002-rows-aggregation/research.md).

## Decision

1. **One merge of two cells serves every operation.** `Add` builds the cell of one sample and merges it into its row, `Merge` merges cell by cell, and `Coarsen` merges cells under a longer step. The merge is associative and commutative.
2. **`last` of a gauge is the sample with the latest time**, and among samples of the same time the one with the largest value. The cell keeps that time without rounding.
3. **Every addition that overflows 64 bits wraps around**, for sums, counts and buckets. Nothing fails.
4. **A histogram has the buckets of scale 3.** Bucket `i` holds the values greater than 2^(i/8) and at most 2^((i+1)/8), so an exact power is in the lower bucket. The value 1 is in bucket 0, and the value 0 is in no bucket. A bucket is found with integer arithmetic only, so it is exact for every value.
5. **The public API of rows** is as follows.
   - `NewRows`, `Merge` and `Coarsen` return an error, and `ErrInvalidStep` is the one exported error.
   - `Add` takes a `Sample` and a time.
   - The cells are read through the iterator `Cells`, which yields copies.
6. **`Rows` is the one type of the package that changes in place.** It is not safe for concurrent use, and its user protects it with a lock. Every other value stays immutable.

## Consequences

- Stored buckets cannot be put into other buckets, so another rule would need a new segment version.
- A total that does not fit into 64 bits is wrong, and nothing reports it. Minimum, maximum and `last` stay correct.
- The segment codec (F0003) must carry a sum that wrapped around, which can be negative for a counter or a histogram, and a distance between minimum and maximum that does not fit into a signed 64-bit integer.
- The segment codec must store the time of `last` exactly. A coarser unit would let rows differ after decoding, and give two samples equal times only in some orders of folding.
- The merge does not remove duplicates, so the same samples folded twice count twice.
- A number that two streams of different types share by mistake gives two cells, because `Rows` sees no schema.
