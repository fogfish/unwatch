# Quickstart: Validate the Recorder and the Direct Sink

**Prerequisites**: Go 1.26 or later and `task`. No test needs a network or AWS credentials.

## Verify everything

```sh
task check
```

It formats, vets, builds and runs all tests with the race detector. Expected: exit code 0.

## Measure the hot path

```sh
task bench TARGET=BenchmarkRecorderRecord TIME=1s
```

Expected: no allocation for a sample whose row and bucket already exist.

## The root package stays free of the SDK

```sh
go list -deps . ./sink/direct
```

Expected: no line with `aws` or `dynamo`.

## What proves which result

Scenario numbers are those of [spec.md](spec.md).

| Result of the issue | Where |
| --- | --- |
| Nothing before `W`; then one segment per database and page | `recorder_test.go`, scenarios 1.1 and 1.2 |
| Two databases, a nested binding, an unbound sample | `binding_test.go`, scenarios 2.1, 2.2 and 2.4 |
| A failed but applied update is resent with the same id and counted once; the others are not resent | `failure_test.go`, scenario 3.1, and the property test for SC-003 |
| A flush ends within `FlushTimeout` against a store that hangs, and keeps its data | `failure_test.go`, scenario 3.4 |
| The oldest rows are dropped and counted beyond the cap | `memory_test.go`, scenarios 4.1 and 4.2 |
| The next chunk is used near 1 KB | `sink/direct/chunk_test.go`, scenario 5.1 |
| A controlled clock and the race detector | `Config.Clock` and `testing/synctest`; `task check` |

## Try it

`ExampleRecorder` in `example_test.go` records samples of two databases, moves the clock past `W`, flushes through the direct sink into the store in memory and prints what the store holds. The API is described in [contracts/api.md](contracts/api.md), and the rules in [data-model.md](data-model.md).
