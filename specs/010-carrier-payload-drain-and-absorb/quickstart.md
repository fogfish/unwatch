# Quickstart: Validate Carrier Mode

**Prerequisites**: Go as in `go.mod`, and `task`. No test needs a network or AWS credentials.

## Verify everything

```sh
task check
```

It formats, vets, builds and runs all tests with the race detector. Expected: exit code 0.

## Fuzz the payload

```sh
task fuzz TARGET=FuzzRecorderAbsorb TIME=30s
```

Expected: no failure. The seed corpus also runs in `task check`.

## Recording stays free of allocations

```sh
task bench TARGET=BenchmarkRecorderRecord TIME=1s
```

Expected: 0 allocations for a sample whose row and bucket already exist, as before this feature.

## The carrier sink does not need AWS

```sh
go list -deps ./sink/carrier
```

Expected: no line with `aws` or `dynamo`.

## What proves which result

Scenario numbers are those of [spec.md](spec.md).

| Result of the issue | Where |
| --- | --- |
| The `Reader` gives the same counts, sums, gauges and percentiles, labels included | `absorb_test.go`, scenarios 1.1 to 1.4 |
| The time of the measurement is kept; `LateLimit` and the memory cap apply | `absorb_test.go`, scenarios 1.3 and 5.1 to 5.4 |
| Carrier mode needs no database and ignores a binding; the payload holds none | `drain_test.go`, scenarios 2.1 to 2.4 |
| A second `Drain` is empty; an empty payload counts nothing | `drain_test.go`, scenarios 3.1 to 3.4 |
| A bad payload is dropped whole and counted | `refused_payload_test.go`, scenarios 4.1 to 4.6, and `FuzzRecorderAbsorb` |
| The payload limit of `Drain`, and another sink | `drain_test.go`, scenarios 5.5 and 7.1 |
| Concurrent use | `absorb_test.go`, scenarios 6.1 and 6.2, under `task check` |
| The bytes of version 1 | `drain_test.go`, the example of [data-model.md](data-model.md) |

## Try it

`ExampleRecorder_Absorb` in `example_test.go` records in carrier mode, drains, absorbs into a tenant, flushes into the store in memory and prints what the `Reader` returns. The API is in [contracts/api.md](contracts/api.md).
