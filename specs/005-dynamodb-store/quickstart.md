# Quickstart: Validate the DynamoDB Store

**Prerequisites**: Go 1.26 or later and `task`. The first build downloads the modules. After that no network is needed, and AWS credentials never are.

## Verify everything

```sh
task check
```

It formats, vets, builds and runs all tests with the race detector. Expected: exit code 0.

## Fuzz the decoding

```sh
task fuzz:list
task fuzz:list DIR=store/ddb
task fuzz DIR=store/ddb TARGET=FuzzRange TIME=30s
task fuzz TARGET=FuzzNewChunk TIME=30s
```

Expected: no failure and no new file under `testdata/fuzz/`.

## The root package stays free of the SDK

```sh
go list -deps .
```

Expected: no line with `aws` or `dynamo`. The same holds for `internal/storetest`.

## What proves which result

| Result of the issue | Where |
| --- | --- |
| One `UpdateItem` without a condition that sets the segment and `t` | `store/ddb/append_test.go`, scenario 1.1 |
| The size is computed from the returned item | conformance suite, scenarios 1.2 and 1.3; `store/ddb/append_test.go` with an item that already holds another segment |
| The same id twice leaves one segment | conformance suite, scenario 1.4 |
| Every chunk in key order, across several result pages | `store/ddb/range_test.go`, scenario 2.1, and the property test |
| Nothing after `to`, and no further request | `store/ddb/range_test.go`, scenarios 2.2 and 2.3 |
| No chunks is no error | conformance suite, scenario 2.4 |
| One suite for both stores | `store/ddb/conform_test.go` and `internal/storetest/memory_test.go`, scenario 3.1 |

## Try it

The example in `store/ddb/example_test.go` appends a segment to the example item through the stubbed client and reads it back. Expected: the sort key `00apgx00` and the size 75. The API is described in [contracts/api.md](contracts/api.md), and the checks in [data-model.md](data-model.md).
