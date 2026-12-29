# ADR 006 - Store port and DynamoDB

**Status**: Accepted
**Date**: 2026-12-29

[ADR 013](013-cdk-construct-and-consolidator.md) supersedes of the Decision: in item 2 that `unwatch/iac` is a separate module, in item 5 the names `db` and `page`, and in item 6 the size of 75 bytes.

## Context

Segments are kept behind the port of [ARCHITECTURE.md](../.tars/spec/ARCHITECTURE.md), section 6.5, and in DynamoDB, on `github.com/fogfish/dynamo/v4` (section 6.6). That library is built on the AWS SDK. Principle VII of the constitution forbids a technology SDK, Principle III asks for a decision when a graduation criterion is met, and [ADR 001](001-system-architecture.md) names both criteria that this meets: a technology SDK, and two interchangeable technologies for one concern, a store in DynamoDB and a store in memory.

The maintainer answered on 2026-12-29 ([questions and answers](../specs/005-dynamodb-store/questions.md), round 1):

> Dependency to DynamoDB and AWS SDK are essential capability. Any over complicated multi-package abstraction do not benefit. Integrated fogfish/dynamo library using it interface as an adapter of other storages in this library

## Decision

1. **The dependencies on DynamoDB and the AWS SDK are essential.** The library does not graduate. It stays one module, and `store/ddb` is a package of it.
2. **This is an exception** to Principles III and VII of the constitution, to item 6 of [ADR 001](001-system-architecture.md), and to its graduation criteria "technology SDK" and "two or more interchangeable technologies". It covers the DynamoDB client and the AWS SDK in the packages that section 15 of [ARCHITECTURE.md](../.tars/spec/ARCHITECTURE.md) places in the root module and that need them. It does not cover the separate modules `unwatch/otel` and `unwatch/iac`. The root package never imports them.
3. **`store/ddb` calls the interface of `dynamo/v4` directly**, with no layer between. Its constructor takes the client interface that `dynamo/v4` declares.
4. **The port is `Store` of section 6.5, and the page key carries the expiry.** A writer can neither forget the expiry nor pass one of another page.
5. **The stored format is one item for each chunk**, with the attributes `db`, `page`, `t` and one attribute for each segment id. Their names and types are permanent within a major version.
6. **The size of an item is the sum of the lengths of its attribute names and values.** The expiry counts one byte for every two digits, rounded up, plus one: 6 bytes for ten digits, which gives the example item of 75 bytes. DynamoDB trims zeros at the end of a number and may count one byte or a few less, so a writer moves to the next chunk slightly early and not late ([research](../specs/005-dynamodb-store/research.md), R7).

### The dependencies

| Concern | `github.com/fogfish/dynamo/v4` | `github.com/aws/aws-sdk-go-v2/service/dynamodb` |
| --- | --- | --- |
| why the standard library is insufficient | it has no client of DynamoDB | the attribute types and the client interface of `dynamo/v4` are those of the SDK |
| version | v4.0.0 of 2026-11-19 | v1.37.1 of 2024-11-18, the version that `dynamo/v4` requires |
| license | MIT | Apache-2.0 |
| maintenance | maintained by the author of Unwatch | maintained by AWS |
| transitive footprint | the modules of the AWS SDK, `smithy-go`, `go-jmespath` and `fogfish/opts` | `smithy-go` and the modules of the AWS SDK that it shares with `dynamo/v4` |

Together `go.mod` gained 20 modules: the 2 direct ones and 18 indirect ones. Of the 20, 16 are modules of the AWS SDK; the others are `dynamo/v4`, `smithy-go`, `go-jmespath` and `fogfish/opts`.

## Consequences

- The SDK modules are requirements of the library, so `govulncheck` and dependency updates cover them. A program that does not import `store/ddb` compiles none of their code.
- Types of the SDK reach the public API through the client that `ddb.New` takes, so a breaking change of `dynamo/v4` or of the SDK client is a breaking change of Unwatch.
- `dynamo/v4` asks for the whole item after an update, so the size costs no further read. It has no upper bound for a key, so a range reads at most one result page beyond its end.
- Without a client `dynamo/v4` loads the AWS configuration from the environment, so `ddb.New` refuses a nil client before it.
- `Update` of `dynamo/v4` v4.0.0 panics when the client reports a failed condition and the update has none. `ddb.New` therefore wraps the client, which hides that report from the library. The wrapper can be removed when the library handles it.
- A later package of the root module that needs the AWS SDK adds no new exception, but each new direct dependency still needs an ADR.
- The capability constitution is considered again when another graduation criterion is met.
