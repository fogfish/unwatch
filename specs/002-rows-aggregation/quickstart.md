# Quickstart: Validate the Rows Aggregation

**Prerequisites**: Go 1.26 or later and `task`. No network or credentials are needed once the modules are downloaded.

## Verify everything

```sh
task check
```

It formats, vets, builds and runs all tests with the race detector. Expected: exit code 0.

## What proves which result

| Result of the issue | Where |
| --- | --- |
| `Merge` is associative and commutative for all three types, `last` included | property tests in `merge_test.go` |
| `Coarsen` commutes with `Merge`, and two steps equal one | property tests in `coarsen_test.go` |
| 98, 105, 120 and 410 give the buckets 52, 53, 55 and 69 | `bucket_test.go`, and scenario 4.1 in `coarsen_test.go` |
| Buckets are exact at every boundary | the boundary test in `bucket_test.go` |
| The generated cases contain ties, overflows and all types | the check of the generator in `merge_test.go` |

## Measure `Add` and `Merge`

```sh
task bench DIR=. TARGET='Rows' TIME=1s
```

Expected: one line for each benchmark with `ns/op`, `B/op` and `allocs/op`. `Add` to an existing cell and bucket reports `0 allocs/op`.

## Try it

The example of story 4 in `example_test.go` folds the samples of [example.segment] and coarsens them to 15 minutes. It prints the cells of [example.consolidated]: `requests` 4, `errors` 1, and `latency:query` with count 4, sum 733, minimum 98 and maximum 410. The API is described in [contracts/api.md](contracts/api.md).
