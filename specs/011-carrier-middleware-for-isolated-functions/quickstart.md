# Quickstart: Validate the Carrier Middleware

**Prerequisites**: Go as in `go.mod`, and `task`. No test needs a network or AWS credentials.

## Verify everything

```sh
task check
```

It formats, vets, builds and runs all tests with the race detector. Expected: exit code 0.

## See both functions work

```sh
go run ./lambda/example/caller
```

Expected: the rate and the p99 of two tenants, each from its own requests. The isolated handler runs in the same process, and the response passes between the two as JSON.

## The isolated side does not need the AWS SDK

```sh
go list -deps ./lambda/example/isolated
```

Expected: no line with `aws-sdk-go-v2` or `dynamo`. The runtime library `aws-lambda-go` is there.

## What proves which result

Scenario numbers are those of [spec.md](spec.md).

| Result of the issue | Where |
| --- | --- |
| Phase 2 exit demo: two tenants, rate and p99 through a JSON response | `lambda/carrier_history_test.go`, scenario 1.1 |
| A response without `Carrier` does not compile | `lambda/carrier_compile_test.go`, scenario 1.3 |
| Result, error and panic are unchanged | `lambda/carrier_test.go`, scenarios 1.2 and 3.1 to 3.3 |
| Metrics are discarded after an error or a panic | `lambda/carrier_test.go`, scenarios 2.1 to 2.4 |
| The field is optional on both sides | `lambda/carrier_test.go`, scenarios 4.1 to 4.3 |
| Metrics never make a response too long | `lambda/carrier_limit_test.go`, scenarios 5.1 to 5.3 |
| The example runs without credentials and network | `lambda/example/isolated/work/work_test.go`, scenario 6.1, and `lambda/example/caller/main_test.go`, scenario 6.2 |

## Documentation

- The README section "Functions without a route to AWS" says when to use carrier mode, that every caller must absorb, that an error carries no metrics, and what happens at the response limit.
- `WrapCarrier` and `Carrier` are in none of the lists "Not implemented yet" of `README.md`, `doc.go` and `lambda/doc.go`. Flushing through an extension still is in all three.

The API is in [contracts/api.md](contracts/api.md).
