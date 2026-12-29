# Research: CDK Construct and Consolidator

"Read" means that the source of the named version was read in the first session of this step. Nothing was compiled or synthesised. What is marked **To verify** is checked by the first tasks of the implementation, before code depends on it.

## R1. Splitting rows by page

**Decision**: export `func (r *Rows) Between(from, to time.Time) *Rows`, the answer of the maintainer to Q1 ([questions.md](questions.md)). The consolidator takes the distinct target pages from the rows that exist, and calls `Between` once for each.

**Rationale**: `Encode` already asks its caller to split the rows by page. The pages come from the rows and not from the span of the source page, because [config.retention] allows a very long source page beside a very short target page, and most of its pages can be empty.

**Alternatives**: an iterator over pages, repeated decoding of prefixes, and refusing such archives; see the question.

## R2. Versions

`github.com/fogfish/scud` v0.14.2, `github.com/aws/aws-cdk-go/awscdk/v2` v2.280.0, `github.com/aws/constructs-go/constructs/v10` v10.8.1 and `github.com/aws/jsii-runtime-go` v1.145.0. Each was the latest release when it was read, and the first two are those of the prototype in the issue. Their `go` directives are at most 1.26, below the 1.27 of this module. scud requires `aws-lambda-go` v1.55.1, the version that `go.mod` has.

**Licenses** (read in the `LICENSE` file of each module): scud is MIT; `aws-cdk-go`, `constructs-go` and `jsii-runtime-go` are Apache-2.0.

**Footprint**: `go get` added 20 modules to `go.mod`, the 4 above and 16 indirect ones. `go mod tidy` runs once code imports them, and may remove some.

## R3. What scud does (read, v0.14.2)

- `NewFunctionGo` runs `go list -deps` for the hash and `go build` for the binary, both in the working directory of the process. A failed hash panics with an `error`. After a failed build CDK falls back to the Docker image `golang`.
- The function name is `<stack>-<short path>` unless `FunctionName` is set. A resolved name above 64 characters panics.
- Its defaults are a timeout of 1 minute, arm64, JSON logs, and a log group named after the function that is kept 5 days and destroyed with the stack.

**Verified** (`go doc -src`, `handler.go`): `NewFunctionGo` copies the given `FunctionProps` and sets no `Environment`, so it adds no variable to the function. It sets the architecture, the runtime, the handler, the code and, when they are not given, the timeout, the memory, the name, the log group and the log format. The test of the template still expects exactly the three settings.

## R4. The function name

**Decision**: `awscdk.Names_UniqueResourceName` of the construct with the id that the client gives, with a maximum length of 64. It is made from the path of the construct, which starts with the stack, so two constructs differ.

**Verified** (`go doc`): the name has a readable part made from the path and a hash suffix, and a name longer than the maximum is trimmed in the middle. So the fallback, a prefix of the name followed by 8 characters of the construct's `Node().Addr()`, is not needed. The test still uses two ids of 80 characters that differ only in the last one, so it fails if there is no hash.

## R5. A panic of scud or CDK

**Decision**: `New` recovers it and returns an error that keeps the cause. Principle IX forbids a panic across the public API, and a duplicate id or a failed build is reachable by a client. Everything that `New` can check itself is checked before the first resource is created. After a recovered panic the scope may hold a part of the resources, so the GoDoc says to stop the synthesis on any error.

`GrantWrite` and `GrantRead` have no error result in the API that the issue fixes. A nil grantee, or any panic of CDK in them, adds an error annotation to the construct (`awscdk.Annotations_Of`), which makes the CDK command line refuse the stack. On a nil or zero `Infrastructure` they do nothing, and `Table` and `Alarm` return nil.

**Alternatives**: letting the panic through, as CDK code usually does, contradicts Principle IX.

## R6. One set of names and rules for an item

- `dynamo/v4` v4.0.0 has the default keys `prefix` and `suffix` (read, `service/ddb/options.go`).
- The names move into constants of `internal/item`, which the size calculation, the rules below and `iac` use, so the table and the store cannot differ. `internal/item` stays free of the AWS SDK, because `store/mem` and `sink/direct` import it.
- `record` of `store/ddb/item.go` moves into the package `internal/attribute`, which `store/ddb` and `consolidator` import. The consolidator converts the attribute values of the event into those of the SDK, and that package judges them.
- The accessors of `events.DynamoDBAttributeValue` panic on a value of another type (read, v1.55.1), so the conversion asks `DataType` first. A zero value reports a type but holds no value, so it is recognised by comparison with `events.DynamoDBAttributeValue{}` before that. Whatever is not text, a number or bytes becomes a value that the rules refuse.

## R7. The settings, and a trap with `LateLimit`

The environment holds only the table name, the archives and the schema. `unwatch.Config{Archives: archives}` then takes the default `LateLimit` of 24 h, and `Config.Resolve` refuses it when the finest archive is kept 25 h or less, although the client's own `Config` with a shorter `LateLimit` is valid.

**Decision**: the consolidator and its program resolve the archives with the smallest positive `LateLimit`, 1 ns. The consolidator has no use for the value. A test covers a configuration with a short retention. `consolidator.New` takes only the archives and not an `unwatch.Config`, so a caller cannot fall into the trap either.

## R8. The modules of the program

**Decision**: the start of the program is the package `internal/launch`, which both `internal/cmd/consolidator` and `iac` import. The program gives it `os.Getenv` and a logger. What the program needs is then always reached by `iac`, so `go.sum` of a tidied client is complete by construction. `iac` uses from it only the names and the text of the settings, so what is written at synthesis and what is read at start are one piece of code.

**Alternatives**: a blank import of `consolidator` in `iac` is what the issue proposes. It is correct only as long as nobody adds an import to the program.

## R9. The alarm

- `EventCount` includes `DroppedEventCount` and `OnFailureDestinationDeliveredEventCount`, both for DynamoDB streams. An event that reached the destination does not count as dropped ([Lambda metrics](https://docs.aws.amazon.com/lambda/latest/dg/monitoring-metrics-types.html)).
- The namespace is `AWS/Lambda` and the dimension `EventSourceMappingUUID` ([viewing metrics](https://docs.aws.amazon.com/lambda/latest/dg/monitoring-metrics-view.html)). The page names the dimension for metrics of a mapping in general, not for these two one by one, so the UAT of the issue is the final proof.
- **Decision**: one alarm on the sum of both over 5 minutes, at 1 or more, for one period, where missing data is not breaching. The operator `+` treats missing values as 0 ([metric math](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/using-metric-math.html)).
- **Limit**: when the delivery to the bucket itself fails, Lambda does not emit `OnFailureDestinationDeliveredEventCount`, and the documentation does not say that it counts the event as dropped.

## R10. CDK types that exist (read, v2.280.0)

`awslambdaeventsources.NewDynamoEventSource`, `NewS3OnFailureDestination`, and `MetricsConfig` with `awslambda.MetricType_EVENT_COUNT` in `DynamoEventSourceProps`.

**Verified** (`go doc`): `DynamoEventSourceProps` also has `Filters`, `ReportBatchItemFailures`, `BisectBatchOnError`, `BatchSize`, `RetryAttempts`, `MaxRecordAge` (60 s to 7 days), `StartingPosition` and `OnFailure`. `RemovalPolicy` has `DESTROY`, `RETAIN`, `SNAPSHOT` and `RETAIN_ON_UPDATE_OR_DELETE`. `SNAPSHOT` is documented for some stateful resources only, so `New` refuses it, as it refuses a text that is none of the four.

**To verify**, by the template test only, because the Go binding does not hold the code of CDK: which permissions the event source and the destination add. AWS asks for `s3:PutObject` and `s3:ListBucket` ([stream errors](https://docs.aws.amazon.com/lambda/latest/dg/services-dynamodb-errors.html)). The template test lists all statements of the role.

## R11. Retries, age and batch

The bounds are those of the issue: finite retries, and an age below 24 h. Lambda allows 0 to 10,000 retries, an age of up to 604,800 s and batches of up to 10,000 records ([parameters](https://docs.aws.amazon.com/lambda/latest/dg/services-ddb-params.html)). Splitting a batch does not use up a retry ([stream errors](https://docs.aws.amazon.com/lambda/latest/dg/services-dynamodb-errors.html)).

| Setting | Value | Reason |
| --- | --- | --- |
| batch size | 100 | the default; one update for each record |
| retries | 10 | a record that can never succeed holds up its shard, so it must be given up soon; a short failure of DynamoDB is survived, on top of the retries of the SDK |
| record age | 12 h | half of what the stream keeps, so a mapping that stood still delivers its records to the bucket and does not lose them |
| timeout | 1 minute | 100 updates one after another take seconds |
| memory | 256 MB | a batch holds at most 100 items |

**A failed record does not harm its neighbours.** Lambda repeats a batch from the lowest reported sequence number on, so records after it are repeated as well, and may be delivered to the bucket together with it. The handler therefore never stops at the first failure: every valid record is written in each attempt, and a repeat overwrites it with equal bytes.

## R12. The form of the settings

**Decision**: short text, made and read by four functions of the root package.

- Archives: `id:step:page:retention` in decimal seconds, joined by commas. The default archives are `0:60:3600:172800,1:900:14400:2764800,2:14400:86400:34560000`, 59 characters.
- Schema: the number of each stream followed by `c`, `g` or `h`, joined by commas. The example schema is `1c,2c,3h,4g`.

There is one text for each value. The reader formats what it read and refuses a text that differs, which covers signs, leading zeros and numbers that overflow with one rule.

**Rationale**: a stream takes 3 to 5 characters, so about 700 streams fit. JSON takes several times as much, a binary form in base64 saves little and cannot be read in the console, and methods such as `UnmarshalText` would let a `Schema` change after it is made.

## R13. The 4 KB of the environment

**Decision**: `New` counts the environment as the JSON object that maps names to values, and refuses more than 4,096 bytes. A table name that CloudFormation chooses counts as 255 characters, the longest that DynamoDB allows.

**Rationale**: AWS documents a limit for the total size and not how it is measured. The JSON text holds all names and values and a few characters more, so the check is early by some bytes and never late.

## R14. Errors and logs of the consolidator

A failed record is logged once, with its sort key and a reason. An error of the library itself is safe to log, because its texts hold neither the database nor content ([ADR 008](../../adrs/008-reader.md#decision), item 14). An error of the client is passed through `unwatch.Store` as it is, and AWS decides what it says. The consolidator therefore logs of it only the error code, if it has one, and otherwise that the request failed.

The sort key is taken from the keys of the record, which are present when the old image is missing or damaged, and at most 16 characters of it are quoted.

## R15. Tests that synthesise

- The jsii runtime is one Node.js process for the whole test binary, so the tests of `iac` do not run in parallel, and `TestMain` closes it.
- Building the function for each synthesised stack is slow. The tests of the template set the CDK context `aws:cdk:bundling-stacks` to an empty list, which skips the build; the client module and the example app build it. **Verified** (`runtime.go` of scud): scud builds through the local bundling of a CDK asset, so CDK decides whether to build (`Stack.BundlingRequired`). The hash of the asset is computed by scud itself, with `go env` and `go list -deps`, at every synthesis. **To verify**, by the template tests: that the empty list skips the build. Otherwise the build cache of Go makes the repetition affordable.
- The client module is `iac/testdata/client`, with its own `go.mod`, `go.sum` and a `replace` of the library. A test runs its program with `go run`, which refuses to change `go.mod` and `go.sum`, and reads the template that it wrote. The program is the check of FR-022: a missing `go.sum` entry fails it.
- The fixture must be tidied again whenever the dependencies of the library change. The workflow `check-code` runs `go mod tidy -diff` there too.

## R16. The recorded event

A TTL event cannot be made by hand and no AWS account is available here, so `consolidator/testdata/ttl-00apgx00.json` is written after the documented format of a stream record, with the bytes of [example.item]. The UAT of the issue compares it with a real one.
