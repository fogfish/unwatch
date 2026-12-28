# Quickstart: Validate Schema and Stream Identity

**Prerequisites**: Go 1.26 or later, and [Task](https://taskfile.dev). Run everything at the repository root.

| Step | Command | Expected |
| --- | --- | --- |
| 1 | `task deps` | Modules download, and `go.mod` is unchanged |
| 2 | `task check` | Format, vet, build and all tests with the race detector pass |
| 3 | `go test -run Example -v .` | The example with the declarations of [schema.streams] passes |
| 4 | `task cover` | Every exported function is covered |
| 5 | `go mod tidy`, then `git diff --exit-code go.mod go.sum` | No difference |

## What the example must print

The example declares the four streams of [schema.streams] and prints these URNs:

```text
urn:gateway:requests
urn:gateway:errors
urn:gateway:latency
urn:gateway:storage
urn:gateway:latency:query
urn:gateway:latency:other
```

The last line comes from an undeclared label.

## Where each "Done when" of the issue is proved

| Done when | Scenarios of [spec.md](spec.md) |
| --- | --- |
| `latency.URN("query")` is `urn:gateway:latency:query` | 1.2 |
| duplicate number, zero number and duplicate label are refused, and the error names the stream | 2.2, 2.3, 2.4 |
| an undeclared label resolves to `other`, and appending keeps the indexes | 3.2, 3.3 |
| the declarations compile as a Go example | 1.1 |
| `task check` passes | step 2 above |

The API is in [contracts/api.md](contracts/api.md).
