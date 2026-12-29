# Quickstart: validating the construct and the consolidator

## Prerequisites

- Go 1.27 or later and `task`.
- Node.js in the version that `.github/workflows/check-test.yml` pins, for the packages `iac` and `iac/example` only.
- The Go modules, which `go` downloads once. No AWS account and no credentials.

## Verify everything

```sh
task check
```

It checks the format, vets, builds every package and runs all tests with the race detector. Expected: exit code 0.

## What proves which story

| Story | Test file | Expected |
| --- | --- | --- |
| 1. History outlives the finest archive | `consolidator/consolidate_test.go`, `consolidation_test.go` | 24 bytes in `102od800` under `0apgx00`; a repeat changes nothing; series are equal before, between and after; two target pages; own archive ids; other records write nothing |
| 2. One construct | `iac/iac_test.go`, `iac/grant_test.go`, `iac/refused_test.go` | the template of [contracts/infrastructure.md](contracts/infrastructure.md); errors before anything is created |
| 3. The table created is the table used | `iac/table_test.go`, `iac/grant_test.go`, `store/ddb/conform_test.go`, `store/ddb/environment_test.go`, `internal/storetest` | keys and TTL attribute of the template equal those in the requests; 81 and 124 bytes; a granted function has `CONFIG_UNWATCH_DDB`, and `ddb.FromEnvironment` uses the table that it names |
| 4. Contained failures | `consolidator/failure_test.go`, `iac/alarm_test.go` | only the failed sequence numbers are reported; logs without database and content; alarm only when asked for |
| 5. Fits into the client's module | `iac/client_test.go`, `iac/iac_test.go`, `iac/dependency_test.go`, `iac/example/main_test.go` | the fixture `iac/testdata/client` synthesises unchanged; two constructs give two function names; neither CDK nor scud in the packages of functions |
| 6. Phase 1 exit demo | `consolidator/history_test.go` | exact rate, p99 within 5 %, and the same series after consolidation |

## Fuzz

```sh
task fuzz DIR=consolidator TARGET=FuzzHandle
task fuzz TARGET=FuzzParseArchives
task fuzz TARGET=FuzzParseSchema
task fuzz TARGET=FuzzNewDatabase
```

Expected: no failure. An event is either written or reported, a text that is accepted is the one that the writer gives, and a name that is accepted is the one that `String` gives.

## The fixture of a client

After a change of the dependencies of the library, run `go mod tidy` in `iac/testdata/client`. Otherwise `iac/client_test.go` fails with a missing `go.sum` entry or an outdated `go.mod`.

## In an AWS account (UAT, by the maintainer)

1. In `iac/example`, run `cdk deploy`.
2. Invoke the example function with `{"tenant":"acme"}` and see items in the table.
3. After a few days, once TTL has deleted the first pages, see items whose sort key starts with `1`, and an empty failure bucket.
4. Compare one TTL record with `consolidator/testdata/ttl-00apgx00.json`, which is written after the documentation.
