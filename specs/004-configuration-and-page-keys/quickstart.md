# Quickstart: Validate Configuration and Page Keys

**Prerequisites**: Go 1.26 or later and `task`. No network or credentials are needed once the modules are downloaded.

## Verify everything

```sh
task check
```

It formats, vets, builds and runs all tests with the race detector. Expected: exit code 0.

## What proves which result

| Result of the issue | Where |
| --- | --- |
| The default configuration is valid | `config_test.go`, scenario 2.1 |
| Rules 1 to 4 are refused with the archive named | `config_test.go`, scenarios 2.2 to 2.6 |
| `Sink: Queue` is refused as not implemented | `config_test.go`, scenario 2.7 |
| The table of [example.key] | `slot_test.go`, scenario 1.1 |
| The expiry of [example.item] | `slot_test.go`, scenario 1.2 |
| Sort keys order as times do | property test in `slot_test.go`, scenario 1.3 |
| A zero `FlushInterval` differs from every invocation | `config_test.go`, scenarios 3.1 and 3.3 |

## Try it

The examples in `example_test.go` print the sort key and the expiry of 2026-12-28 09:05:20 UTC in archive 0. Expected: `00apgx00` and `1798624800`. The API is described in [contracts/api.md](contracts/api.md), and the checks in [data-model.md](data-model.md).
