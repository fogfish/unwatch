# Quickstart: Validate the Segment Codec

**Prerequisites**: Go 1.26 or later and `task`. No network or credentials are needed once the modules are downloaded.

## Verify everything

```sh
task check
```

It formats, vets, builds and runs all tests with the race detector, the seeds of the fuzz test included. Expected: exit code 0.

## What proves which result

| Result of the issue | Where |
| --- | --- |
| The segments of [example.segment] and [example.consolidated] encode to exactly the bytes shown | `encode_test.go`, scenarios 1.1 and 1.2 |
| They decode back | `decode_test.go`, scenarios 2.1 and 2.2 |
| Decode after encode returns the same rows for every cell type | property tests in `decode_test.go` |
| No input makes the decoder panic or allocate without a bound | `FuzzSchemaDecode` in `fuzz_test.go`, and scenario 3.2 in `malformed_test.go` |
| An unknown version is a typed error | `version_test.go`, scenario 4.1 |
| Encode and decode are measured | `bench_test.go` |

## Fuzz the decoder

```sh
task fuzz:list DIR=.
task fuzz DIR=. TARGET=FuzzSchemaDecode TIME=60s
```

Expected: the first command prints `FuzzSchemaDecode`; the second ends without a failing input. A failing input is saved under `testdata/fuzz/FuzzSchemaDecode/` and becomes a seed.

## Measure encoding and decoding

```sh
task bench DIR=. TARGET='Schema' TIME=1s
```

Expected: one line each for encoding and decoding, with `ns/op`, `B/op` and `allocs/op`.

## Try it

The example of story 1 in `example_test.go` encodes the rows of [example.segment] and prints the 35 bytes in hexadecimal. The API is described in [contracts/api.md](contracts/api.md), and the layout in [data-model.md](data-model.md).
