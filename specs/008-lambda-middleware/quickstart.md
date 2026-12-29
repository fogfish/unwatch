# Quickstart: validating the Lambda middleware

## Prerequisites

- Go 1.26 or later and `task`.
- No AWS account, credentials or network: every test uses the in-memory store or the loopback interface.

## Verify everything

```sh
task check
```

It checks the format, vets, builds every package, the example function included, and runs all tests with the race detector. Expected: exit code 0.

## What proves which story

| Story | Test file | Expected |
| --- | --- | --- |
| 1. Metrics without managing a flush | `lambda/wrap_test.go` | a due flush overlaps the handler and is joined; `W` = 0 flushes on every call |
| 2. Outcome untouched | `lambda/outcome_test.go` | same result, error and panic value, with a working and a failing sink |
| 3. The invocation keeps its time | `lambda/deadline_test.go` | the sender sees a deadline 100 ms before that of the invocation, or the flush timeout |
| 4. The event names the databases | `lambda/binding_test.go` | samples only in the named databases; unbound ones are counted |
| 5. Phase 1 exit demo | `lambda/history_test.go` | the table in [research.md](research.md), R9 |
| 6. One line and shutdown | `lambda/start_test.go`, `lambda/shutdown_test.go` | responses arrive, and samples are delivered after SIGTERM; the shutdown callback sends everything within the flush timeout |

The rules behind the expected values are in [data-model.md](data-model.md), and the signatures in [contracts/api.md](contracts/api.md).

## The example function

`lambda/example/main.go` is a complete function in direct mode. `task build` compiles it. Deployment is not part of this feature.
