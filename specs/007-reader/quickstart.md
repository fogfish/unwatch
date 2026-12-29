# Quickstart: validating the Reader

## Prerequisites

Go 1.26 or later and `task`. No network, no AWS account and no credentials are needed.

## Use

```go
reader, err := unwatch.NewReader(config, schema, store)
if err != nil {
	return err
}

series, err := reader.Fetch(ctx, db, unwatch.Query{
	Stream: latency.With("query"), Func: unwatch.P99,
	From: from, To: to, MaxPoints: 500,
})
```

A dashboard reads once and draws all its charts:

```go
snapshot, err := reader.FetchAll(ctx, db, from, to, 500)
if err != nil {
	return err
}

calls, err := snapshot.Series(requests, unwatch.Rate)
slowest, err := snapshot.Series(latency.With("query"), unwatch.P99)
stored, err := snapshot.Series(storage, unwatch.Last)
```

The complete API is in [contracts/api.md](contracts/api.md).

## Check

| Command | Expected |
| --- | --- |
| `task check` | passes: format, vet, build, and all tests under the race detector |
| `go test -run 'Reader\|Snapshot' .` | passes: the scenarios of the Reader |
| `go test -run Quantile .` | passes: the property test of percentiles |
| `go test -run Example .` | passes: the examples of `Fetch`, `FetchAll` and `Quantile` |
| `task bench DIR=. TARGET=BenchmarkReader` | prints the time and allocations of one `Fetch` |
| `tars spec lint` | reports no broken citation |

## What proves the issue

| Condition of the issue | Test file |
| --- | --- |
| One test for each row of the table of [read.path] | `consolidation_test.go` for the first three rows, `gap_test.go` for the next two, `reader_test.go` for the last |
| The same series from fine, consolidated and mixed chunks | `consolidation_test.go` |
| The finer archive is queried first | `consolidation_test.go`, with the store that records each `Range` |
| Percentiles within the error and the stored extremes | `quantile_test.go` |
| Zero, unknown and carried forward | `gap_test.go` |
| An empty range gives an empty series | `reader_test.go` |
| `task check` passes | the whole module |
