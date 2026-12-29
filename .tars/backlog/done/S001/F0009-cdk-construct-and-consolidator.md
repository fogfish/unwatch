---
id: F0009
type: feature
sprint: S001
rank: 190
created: 2026-12-29
---

## F0009 · cdk-construct-and-consolidator — CDK construct and consolidator

* **Value**: a client application gets a working Unwatch deployment by adding one construct to its own CDK app, in Go. Without it the client has to create the table by hand, and history ends after 2 days because nothing consolidates expired pages.
* **Read**: [storage.page], [storage.chunk], [storage.archives], [storage.consolidation], [storage.dynamodb], [read.path], [config.retention], [config.source], [arch.failure], [arch.security], [arch.packages], [example.tree], [example.item], [example.consolidated]; ADR 001, 003, 004, 006, 008 and 009; [scud](https://github.com/fogfish/scud).
* **Scope**: two parts that are useful only together, for direct mode.
  1. **`unwatch/consolidator`**, the handler of the table's stream, and the program `internal/cmd/consolidator`, which reads its settings from the environment and starts it.
  2. **`unwatch/iac`**, a CDK construct that creates the table, deploys the consolidator with `scud.NewFunctionGo`, connects them and grants access to the client's functions.
  3. **What the root package lacks for them**: a serialised form of the archives and of the schema, and a way to make a `Database` from its stored name. Export these and nothing more.
  4. **The key names of the table** in `store/ddb`, changed to `prefix` and `suffix`.
  5. **`iac/example`**, a complete CDK app with a `cdk.json` that deploys the construct together with `lambda/example`, and a README section on how a client integrates it. The README and `doc.go` lists of what is not implemented are updated.
* **Decided by the maintainer**: `github.com/fogfish/scud` and AWS CDK (`github.com/aws/aws-cdk-go/awscdk/v2`, with `github.com/aws/constructs-go/constructs/v10` and `github.com/aws/jsii-runtime-go`) are allowed as direct dependencies despite Principle VII and ADR 001. Do not stop for them. Record the exception, and the dependency table, in a new ADR, as ADR 006 and ADR 009 do. Only `iac` and `iac/example` import them; the root package and everything that runs in a client's Lambda function never do.
* **Placement**: `iac` is a package of the root module, not the separate module that [arch.packages] names. The construct compiles the consolidator from the same module version, so the two cannot differ, and a second module would need a `replace` or a release in two steps, which Principle XIII forbids or complicates. The new ADR records this, supersedes that part of ADR 006, and checks the graduation criterion "three or more independent processes", because consolidation is the third. The recommended answer is that the library does not graduate.
* **Key names**, decided by the maintainer: the table follows the naming convention of `github.com/fogfish/dynamo`, the partition key `prefix` and the sort key `suffix`. `store/ddb` overrides them today with `db` and `page`, so this ticket changes the store first:
  * remove `WithHashKey` and `WithSortKey` from `ddb.New`, so that the defaults of `dynamo/v4` apply, and rename the attributes in `store/ddb/item.go`. The values of the keys, the expiry `t` and the segment ids stay as they are. A segment id has 7 or 8 characters, so it cannot equal `prefix` or `suffix`;
  * correct the item size in `internal/item`, which `store/mem` and `sink/direct` also use: the longer names add 6 bytes, so the item of [example.item] has 81 bytes and not 75, and about 22 segments of that size fit in 1 KB and not 23;
  * the new ADR supersedes item 5 of ADR 006, which makes `db` and `page` permanent, and the 75 bytes of its item 6;
  * this breaks the stored format. DynamoDB cannot rename the keys of a table, so a table with `db` and `page` is not readable by the new release and is not migrated. Announce it with `[minor]` in the title of the pull request and in the README; `apidiff` does not detect it.
* **Construct**: the public API, to be kept this small.

  ```go
  // New creates the infrastructure of one Unwatch deployment.
  func New(scope constructs.Construct, id string, schema unwatch.Schema, props Props) (*Infrastructure, error)

  type Props struct {
  	Config        unwatch.Config        // the same value the client gives to its Recorder and Reader
  	TableName     string                // default: named by CloudFormation
  	RemovalPolicy awscdk.RemovalPolicy  // of the table and the bucket; default RETAIN
  	Alarm         bool                  // create the CloudWatch alarm; default false
  }

  func (*Infrastructure) Table() awsdynamodb.ITable
  func (*Infrastructure) Alarm() awscloudwatch.Alarm          // nil unless Props.Alarm; the client attaches its own action
  func (*Infrastructure) GrantWrite(grantee awsiam.IGrantable) // dynamodb:UpdateItem, for Recorders
  func (*Infrastructure) GrantRead(grantee awsiam.IGrantable)  // dynamodb:Query, for Readers
  ```

  It checks `Config.Resolve` and the schema at synthesis and returns their errors, and refuses a schema without streams. scud and jsii panic when the build or a CDK call fails; whether `New` turns such a panic into an error is a decision of the plan, recorded in the ADR because of Principle IX.
* **Resources**:

  | Resource | Properties |
  | --- | --- |
  | DynamoDB table | partition key `prefix` (S), sort key `suffix` (S), TTL attribute `t` enabled, on-demand billing, stream `OLD_IMAGE`, no secondary index. The key names are the convention of `github.com/fogfish/dynamo`; see **Key names** |
  | Lambda function | `scud.FunctionGoProps` with `SourceCodeModule` `github.com/fogfish/unwatch` and `SourceCodeLambda` `internal/cmd/consolidator`; the table name, the archives and the schema in its environment |
  | Event source mapping | `TRIM_HORIZON`, `ReportBatchItemFailures`, `BisectBatchOnError`, bounded retries and a maximum record age below the 24 h that the stream keeps a record |
  | S3 bucket | the on-failure destination, which receives the complete record; public access blocked, encrypted, TLS enforced |
  | CloudWatch alarm, optional | created only with `Props.Alarm`: at least one record delivered to the on-failure destination, or dropped. It needs the `EventCount` metrics of the mapping, which are switched on only together with it |
  | IAM | the function may only call `dynamodb:UpdateItem` on the table, besides what the stream, its logs and the bucket need |

  The filter of the mapping admits only TTL deletions of the archives that have a coarser one. The archive ids come from `Config`, not from the defaults:

  ```json
  {"eventName": ["REMOVE"],
   "userIdentity": {"type": ["Service"], "principalId": ["dynamodb.amazonaws.com"]},
   "dynamodb": {"Keys": {"suffix": {"S": [{"prefix": "0"}, {"prefix": "1"}]}}}}
  ```

  Here `suffix` is the sort key, and `prefix` is the operator of the filter and not the partition key.

  With a single archive there is nothing to consolidate, so only the table is created, also with `Props.Alarm`. `Infrastructure.Alarm` then returns nil, and the GoDoc says so.
* **Consolidator**, for each record of a batch:
  1. Ignore a record that is not a TTL deletion or is of the coarsest archive, also when the filter let it through.
  2. Read the old image into a `Chunk` under the same rules as `store/ddb`. The event types of `aws-lambda-go` are not those of the AWS SDK, so convert them and do not write a second set of rules.
  3. Decode every segment with the page start and step of its archive, merge them, and `Coarsen` them to the step of the next archive of the list, which need not have the next id.
  4. Split the rows by page of that archive. With the default archives there is always one page, but [config.retention] allows a source page that spans several.
  5. `Append` one segment for each page through the port `unwatch.Store`. Its id is the sort key of the source without the archive character, 7 characters, as the Reader expects (ADR 008, item 8).
  6. Write it to the chunk with the same number as the source chunk. This is calculated, so a repeated event overwrites its own result without a read. A repeat that chose another chunk would leave two copies, and these would count twice after the next consolidation.
  7. Report each failed record by its sequence number, so that Lambda does not repeat the batch as a whole. A record that can never succeed, such as one with an unknown stream, also fails and so reaches the bucket; it is never skipped silently.

  Logs and errors name the sort key and never the database, as in ADR 008. `consolidation_test.go` already plays the consolidator in the tests of the Reader; use its algorithm as the start, and run those tests against the real one.
* **Known traps**, the first two confirmed with a prototype on scud v0.14.2 and CDK v2.280.0:
  * scud builds the function inside the client's module. After `go mod tidy` there, `go.sum` lacks the modules that only `internal/cmd/consolidator` imports, and synthesis fails with "missing go.sum entry". Therefore `iac` imports `unwatch/consolidator`, and the program imports nothing that `iac` does not also reach.
  * scud names the function `<stack>-<short path>`, so two constructs in one stack would get the same name. Set `FunctionName` so that they differ and stay within 64 characters.
  * A segment does not hold the types of its streams, so the consolidator cannot decode without the schema of the client. Only the number and type of each stream are needed; labels it does not know are kept. Lambda limits the whole environment to 4 KB, so use a compact form, and return an error at synthesis when it does not fit.
  * The client declares its schema and `Config` in a package that both its functions and its CDK app import, not in a `main` package. The README shows this layout.
  * A stream stays in the schema until its last segment has expired from every archive, or the consolidator refuses those chunks. The README says this already; repeat it in the GoDoc of `iac`.
  * CDK needs Node.js at synthesis and in tests. The workflows `build` and `check-test` set it up with a pinned version, and the README names it as a requirement of `iac` only.
* **Not yet**: queue mode, its queue and its aggregator (`Config.Resolve` refuses it already); a tool that replays records from the bucket; use of an existing table; global tables, point-in-time recovery and customer-managed keys; dashboards; constructs for other languages than Go.
* **Amend spec**:
  * [storage.page], [storage.dynamodb] and [example.item]: the key names `prefix` and `suffix`, and the item sizes that follow from them.
  * [arch.packages]: `iac` is a package of the root module; the program of the consolidator.
  * [config.source]: only the consolidator gets its settings from the environment. The client's functions share the Go value of `Config` and the schema with the CDK app, because the library does not read the environment (Principle X). The serialised form of the archives and the schema.
  * [storage.consolidation]: the choice of the target chunk, a source page that spans several target pages, what happens to a record that cannot be consolidated, and that the alarm is optional while the on-failure destination is not.
  * [arch.failure]: the bounded retries, the bucket and the optional alarm.
  * [arch.glossary]: consolidator, infrastructure and every new exported identifier.
* **Done when**:
  * a synthesised stack of `iac.New` holds the resources above, except the optional alarm, with these properties, checked with the `assertions` package of CDK, and the filter holds the ids of a custom `Config`;
  * the table that is synthesised has the keys `prefix` and `suffix` and the TTL attribute `t`, and one test checks them against the requests that `store/ddb` sends;
  * `store/ddb` passes the conformance suite with these keys, reports 81 bytes for the item of [example.item], and `store/mem` reports the same;
  * by default the stack has no alarm and no `EventCount` metrics, and `Alarm` returns nil; with `Props.Alarm` it has both;
  * an invalid `Config`, a schema without streams and settings above 4 KB are errors at synthesis;
  * two constructs in one stack synthesise with different function names;
  * a separate client module in `testdata`, tidied and with its `go.sum`, synthesises the construct, which includes the build of the function;
  * `GrantWrite` and `GrantRead` give exactly `dynamodb:UpdateItem` and `dynamodb:Query` on the table;
  * a recorded TTL event of chunk `00apgx00` with only the segment `4k9x02ma` writes the 24 bytes of [example.consolidated] into item `102od800` under the id `0apgx00`, and the same event handled twice leaves one segment;
  * chunks of archive 0 and then of archive 1 pass through the consolidator, and the Reader returns the same series before, between and after;
  * user deletions, inserts, updates and deletions of the coarsest archive write nothing;
  * a batch with one malformed record writes the others and reports only that one;
  * a source page that spans two target pages is written to both, and the Reader counts each sample once;
  * the conversion of an old image has a fuzz test;
  * no test needs AWS access or credentials;
  * the root package, `lambda`, `slog`, `sink/direct`, `store/ddb`, `store/mem` and `internal/cmd/consolidator` do not depend on CDK or scud, checked with `go list -deps`;
  * `task check` passes.
* **UAT**, by the maintainer in an AWS account, because TTL deletions cannot be made by hand: deploy `iac/example`, invoke the function, and see the items in the table. A few days later, once TTL has deleted the first pages, see items whose sort key starts with `1` and an empty failure bucket.

<!-- bookmarks:begin (generated by tars lint --fix) -->
[arch.failure]: ../../../spec/ARCHITECTURE.md#arch.failure "11. Failure behaviour"
[arch.packages]: ../../../spec/ARCHITECTURE.md#arch.packages "15. Packages"
[arch.security]: ../../../spec/ARCHITECTURE.md#arch.security "12. Security and isolation"
[config.retention]: ../../../spec/ARCHITECTURE.md#config.retention "9.2 Retention"
[config.source]: ../../../spec/ARCHITECTURE.md#config.source "9.3 One source of truth"
[example.consolidated]: ../../../spec/ARCHITECTURE.md#example.consolidated "A.5 The same data after consolidation"
[example.item]: ../../../spec/ARCHITECTURE.md#example.item "A.3 An item"
[example.tree]: ../../../spec/ARCHITECTURE.md#example.tree "A.1 From database to cell"
[read.path]: ../../../spec/ARCHITECTURE.md#read.path "7. Read path"
[storage.archives]: ../../../spec/ARCHITECTURE.md#storage.archives "6.3 Archives"
[storage.chunk]: ../../../spec/ARCHITECTURE.md#storage.chunk "6.2 The 1 KB rule"
[storage.consolidation]: ../../../spec/ARCHITECTURE.md#storage.consolidation "6.4 Consolidation on expiry"
[storage.dynamodb]: ../../../spec/ARCHITECTURE.md#storage.dynamodb "6.6 DynamoDB store: `dynamo/v4` and `gold`"
[storage.page]: ../../../spec/ARCHITECTURE.md#storage.page "6.1 Page"
<!-- bookmarks:end -->
