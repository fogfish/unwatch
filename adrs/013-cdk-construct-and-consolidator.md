# ADR 013 - CDK construct and consolidator

**Status**: Accepted
**Date**: 2026-12-29

## Context

A client deploys Unwatch by adding one construct to its own CDK app, and the deployment keeps history: the function of [ARCHITECTURE.md](../.tars/spec/ARCHITECTURE.md), section 6.4, folds each chunk that TTL deletes into the next archive. A construct needs AWS CDK and `github.com/fogfish/scud`, which builds a Go function for it. Both are technology SDKs, which Principle VII of the constitution forbids without a decision. [ADR 006](006-store-port-and-dynamodb.md#decision) placed `unwatch/iac` in a separate module and named the key attributes `db` and `page`. `github.com/fogfish/dynamo/v4`, on which the store is built, names its keys `prefix` and `suffix` by default. The maintainer decided the dependencies, the placement and the key names in issue F0009.

The reasons and the alternatives of each item are in the [research](../specs/009-cdk-construct-and-consolidator/research.md) of the feature.

## Decision

1. **`unwatch/iac` and `unwatch/consolidator` are packages of the one root module.** A separate module needs a `replace` or a release in two steps, and its construct could build another version of the consolidator than the client uses. The program that the construct builds is `internal/cmd/consolidator`, and `internal/launch` holds its settings and its start, which `iac` imports too (R8).
2. **`iac` and `iac/example` depend on AWS CDK and on scud**, as the table below records. No other package imports them, and a test checks that.
3. **The exception of [ADR 006](006-store-port-and-dynamodb.md#decision), which names the AWS SDK, and of [ADR 009](009-lambda-middleware.md#decision), which names `github.com/aws/aws-lambda-go`, extends to `aws-lambda-go` and the types of the AWS SDK in `consolidator`, `internal/attribute` and `internal/launch`**, and to `github.com/aws/aws-sdk-go-v2/config` and the client of DynamoDB in `internal/launch`. The handler receives the events of Lambda, the rules for an item are written on the types of the SDK, and the program needs a client. The helpers of the tests in `internal/storetest` make events of Lambda too. The root package never imports them.
4. **The library does not graduate.** The check of [ADR 001](001-system-architecture.md#graduation):

   | Criterion | Result |
   | --- | --- |
   | three independent processes that share state but should not share code | not met in full. Consolidation is the third process, after recording and reading. The three share their code on purpose, because equal results depend on one merge ([ADR 003](003-rows-aggregation.md#decision)) |
   | technology SDK, nested module | met, and decided by the maintainer for this feature, as ADR 006 did for DynamoDB |
   | more than a handful of packages | can be read as met: the public packages become eight. A function imports three or four of them, a CDK app one, and no client has to implement an interface |
   | composition step | not met: `iac` wires AWS resources, not components of the library |

5. **The attributes of a key are `prefix` and `suffix`**, the defaults of `dynamo/v4`, so the store sets no key name. The names of the attributes are constants of `internal/item`, which the store, the consolidator and `iac` use. The values of the keys, the expiry `t` and the segment ids do not change. The example item of the specification has 81 bytes.
6. **`iac.New` recovers a panic of CDK or scud and returns an error** that keeps the cause, and `GrantWrite` and `GrantRead`, which have no error result, add an error annotation to the construct (R5). The annotation is an exception to Principle IX, recorded here as that principle asks: the issue fixes the signatures of the grants, which are those of CDK itself.
7. **`iac/testdata/client/go.mod` has a `replace` of the library**, so the test of a client module uses the code of the working tree. Principle XIII forbids a `replace` in the released `go.mod`, which this is not: the fixture is never released.
8. **`consolidator.New` takes the archives and not an `unwatch.Config`** (R7). A `Config` that holds only the archives takes the default `LateLimit` of 24 h, which `Resolve` refuses for a finest archive that is kept 25 h or less.
9. **The root package exports `Rows.Between`**, the answer of the maintainer to the question of the plan step ([questions](../specs/009-cdk-construct-and-consolidator/questions.md), Q1). Without it the consolidator cannot split rows by page.
10. **No new interface is declared for consumers.** Of `unwatch.Store` the consolidator calls only `Append`, and it logs to the `*slog.Logger` of its `Config`, where nil discards. `internal/launch` takes what it needs from outside as `dynamo.DynamoDB`, the client interface of `dynamo/v4` that `ddb.New` takes, and as a `func(string) string` for the settings, which only the program gives `os.Getenv`.

### The dependencies

All four are direct requirements of the module, and `iac` and `iac/example` alone import them.

| Module | Why the standard library is insufficient | Version | License | Maintenance |
| --- | --- | --- | --- | --- |
| `github.com/fogfish/scud` | it builds a Go program into a Lambda function of CDK, which the standard library cannot describe | v0.14.2 | MIT | maintained by the author of Unwatch |
| `github.com/aws/aws-cdk-go/awscdk/v2` | the client of a construct is a CDK app, and these are its types | v2.280.0 | Apache-2.0 | maintained by AWS |
| `github.com/aws/constructs-go/constructs/v10` | the scope of a construct is its type | v10.8.1 | Apache-2.0 | maintained by AWS |
| `github.com/aws/jsii-runtime-go` | the Go binding of CDK runs on it, and a construct passes its values through it | v1.145.0 | Apache-2.0 | maintained by AWS |

**Transitive footprint.** Together they add 20 modules to `go.mod`: the 4 above and 16 indirect ones. scud requires `aws-lambda-go` v1.55.1, the version that `go.mod` has, and no version of a module that was there changes.

The 16 indirect modules:

| Module | Version |
| --- | --- |
| `github.com/Masterminds/semver/v3` | v3.5.0 |
| `github.com/cdklabs/awscdk-asset-awscli-go/awscliv1/v2` | v2.2.298 |
| `github.com/cdklabs/awscdk-asset-node-proxy-agent-go/nodeproxyagentv6/v2` | v2.1.3 |
| `github.com/cdklabs/cloud-assembly-schema-go/awscdkcloudassemblyschema/v56` | v56.3.0 |
| `github.com/fatih/color` | v1.19.0 |
| `github.com/mattn/go-colorable` | v0.1.16 |
| `github.com/mattn/go-isatty` | v0.0.24 |
| `github.com/yuin/goldmark` | v1.8.7 |
| `golang.org/x/lint` | v0.0.0-20241112194109-818c5a804067 |
| `golang.org/x/mod` | v0.44.0 |
| `golang.org/x/sync` | v0.25.0 |
| `golang.org/x/sys` | v0.51.0 |
| `golang.org/x/telemetry` | v0.0.0-20261209163622-71384a4e5764 |
| `golang.org/x/tools` | v0.54.0 |
| `golang.org/x/tools/cmd/godoc` | v0.1.0-deprecated |
| `golang.org/x/tools/godoc` | v0.1.0-deprecated |

In `go.sum` alone, the tests of these modules move `github.com/stretchr/testify` from v1.7.2 to v1.12.1 and replace `gopkg.in/yaml.v3` with `go.yaml.in/yaml/v3`. Neither is in `go.mod`.

## Consequences

- This ADR supersedes these parts of [ADR 006](006-store-port-and-dynamodb.md#decision): in item 2 that `unwatch/iac` is a separate module, in item 5 the names `db` and `page`, and in item 6 the size of 75 bytes. Everything else of ADR 006 stays in force.
- The stored format changes. A table of an earlier release cannot be used and is not migrated. The version is 0.x, so a minor release may break it when the break is announced.
- A program that imports neither `iac` nor `iac/example` compiles none of CDK or scud, but its `go.mod` lists their modules.
- Tests of `iac` need Node.js, and so does `task check` in the library. A client that does not use `iac` never needs it.
- `New` of `iac` starts the build of the consolidator that scud does, in the working directory of the CDK app.
- After a recovered panic the scope may hold a part of the resources, so a client stops the synthesis on any error.
- The capability constitution is considered again when another graduation criterion is met.
