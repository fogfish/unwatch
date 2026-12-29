# Feature Specification: CDK Construct and Consolidator

**Feature Branch**: `009-cdk-construct-and-consolidator`

**Created**: 2026-12-29

**Status**: Draft

**Input**: Issue F0009, "cdk-construct-and-consolidator": a client application gets a working Unwatch deployment by adding one construct to its own CDK app, in Go. Without it the client creates the table by hand, and history ends after 2 days because nothing consolidates expired pages. The normative sources are [storage.page], [storage.chunk], [storage.archives], [storage.consolidation], [storage.dynamodb], [read.path], [config.retention], [config.source], [arch.failure], [arch.security], [arch.packages], [example.tree], [example.item] and [example.consolidated].

**Bugfix**: 2026-12-30 — [BUG-001](bugs/BUG-001.md) The grants also give a function the name of its table, and `ddb.FromEnvironment` reads it: scenarios 3.4 to 3.7, scenario 5.4, FR-007, FR-017, FR-034 to FR-036, SC-009

Terms used below: the **client** is the application that imports the library, and its developer. The **consolidator** is the function that folds expired chunks into the next archive. The **infrastructure** is what the construct creates. The **next archive** of an archive is the one after it in the list of the configuration, whose id need not be the next number. The **failure bucket** is the on-failure destination of the consolidator. **Synthesis** is the run of the client's CDK app that produces the template of a stack.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - History outlives the finest archive (Priority: P1)

An operator looks at last week in a dashboard. The one-minute pages of that time have expired and are deleted, but their content was folded into the next archive, so the series is still there and shows the same values.

**Why this priority**: This is the reason for the feature. Without consolidation all history ends after 2 days.

**Independent Test**: Give recorded deletion events to the consolidator over a store in memory or a stubbed table, and compare what it writes and what the `Reader` returns.

**Acceptance Scenarios**:

1. **Given** the TTL deletion of chunk `00apgx00` that holds only the segment `4k9x02ma`, **When** the consolidator handles the event, **Then** item `102od800` of the same database holds the 24 bytes of [example.consolidated] under the segment id `0apgx00`, with the expiry of its own page.
2. **Given** the same event, **When** it is handled twice, **Then** the item holds one segment, equal to that of the first time.
3. **Given** pages of archive 0 with counters, gauges and histograms, **When** their chunks and then the resulting chunks of archive 1 are deleted and consolidated, **Then** the `Reader` returns the same series before, between and after the two steps.
4. **Given** archives in which a source page spans two pages of the next archive, **When** its chunk is consolidated, **Then** each of the two pages holds the rows of its own time under the same segment id, and the `Reader` counts each sample once.
5. **Given** a configuration whose archive ids are neither consecutive nor ascending, **When** a chunk of an archive expires, **Then** its rows are written to the next archive of the list.
6. **Given** deletions by a user, inserts, updates and TTL deletions of the coarsest archive, **When** the consolidator receives them, **Then** it writes nothing and reports no failure.

---

### User Story 2 - One construct gives a working deployment (Priority: P1)

A developer adds one construct to an existing CDK app, gives it the schema and the configuration that the functions already use, and grants access to the functions that record and to those that read. The table, the consolidator and everything between them are created.

**Why this priority**: It is how a client gets the value of User Story 1, and it replaces the table made by hand.

**Independent Test**: Synthesise a stack with the construct, without AWS access, and check the resources of the template.

**Acceptance Scenarios**:

1. **Given** a valid schema and the default configuration, **When** the stack is synthesised, **Then** it holds the table, the consolidator, their connection, the failure bucket and the permissions with the properties of FR-010 to FR-016.
2. **Given** a configuration with own archives, **When** the stack is synthesised, **Then** the filter admits TTL deletions of exactly those archives that have a next one, named by their own ids.
3. **Given** a function of the client, **When** it is granted write access, **Then** it may call `dynamodb:UpdateItem` on the table and nothing else.
4. **Given** a function of the client, **When** it is granted read access, **Then** it may call `dynamodb:Query` on the table and nothing else.
5. **Given** an invalid configuration, a configuration of queue mode, a schema without streams, settings that do not fit into 4 KB, a table name that DynamoDB does not allow, or a removal policy that a table or a bucket cannot have, **When** the construct is created, **Then** it returns an error that names the cause, and no deployment is possible with a mistake that the client could have seen earlier.
6. **Given** a configuration with one archive, **When** the stack is synthesised, with the alarm asked for and without, **Then** it holds only the table, both grants work, and `Alarm` returns nil.
7. **Given** no other settings than the schema, **When** the stack is synthesised, **Then** the table and the failure bucket are retained when the stack is deleted; **and given** another removal policy, **Then** both follow it.

---

### User Story 3 - The table that is created is the table that is used (Priority: P1)

A developer deploys the table with the construct, and the store of the library reads and writes it without any setting of key names.

**Why this priority**: A difference in one name makes every request fail in the account of the client, where no test of the library sees it. The names also follow the convention of `github.com/fogfish/dynamo`, and changing them later would cost the clients their history.

**Independent Test**: Compare the synthesised table with the requests that the DynamoDB store sends to a stubbed client, and run the conformance suite of the stores.

**Acceptance Scenarios**:

1. **Given** the synthesised table, **When** the DynamoDB store appends a segment and reads a range, **Then** its requests use exactly the keys of that table, `prefix` and `suffix`, and write the expiry into its TTL attribute, `t`.
2. **Given** the DynamoDB store with these keys, **When** the conformance suite runs, **Then** it passes.
3. **Given** the item of [example.item] with one segment, **When** it is written to the DynamoDB store and to the store in memory, **Then** both report 81 bytes, and 43 bytes more for a further segment of the same size.
4. **Given** a function of the client that declares no table name, **When** it is granted write access, read access or both, **Then** it has one variable `CONFIG_UNWATCH_DDB` that refers to the table, its other variables stay, and there is no annotation. (BUG-001)
5. **Given** a function whose variable `CONFIG_UNWATCH_DDB` names a table, **When** it makes its store with `ddb.FromEnvironment`, **Then** the requests go to that table; **and given** that the variable is missing or empty, **Then** it gets an error that matches `unwatch.ErrInvalidConfig` and names the variable. (BUG-001)
6. **Given** a grantee that takes no variable, **When** it is granted access, **Then** it gets the permission; for an alias, a version or an imported function a warning names the variable, and for a role there is no annotation. (BUG-001)
7. **Given** a function that a grant of one construct has configured, **When** a second construct grants it access, **Then** the synthesis reports an error, the function gets no permission on the second table, and its variable still names the first one. (BUG-001)

---

### User Story 4 - A failed consolidation is contained and kept (Priority: P1)

Once a chunk is deleted, its deletion event is the only copy. An operator can rely on it that no record disappears silently: what cannot be consolidated is kept in the failure bucket, it does not hold up the others, and an alarm can tell about it.

**Why this priority**: The loss would be permanent and would look like a period without samples.

**Independent Test**: Give the consolidator batches with damaged records and a store that fails, and see what is written and what is reported. Check the retry limits, the bucket and the alarm in the synthesised stack.

**Acceptance Scenarios**:

1. **Given** a batch with one malformed record among valid ones, **When** the consolidator handles it, **Then** all others are written, and only the sequence number of that one is reported as failed.
2. **Given** a record with a stream that the schema does not have, **When** the consolidator handles it, **Then** nothing of it is written and it is reported as failed, not skipped.
3. **Given** a store that refuses one of the writes, **When** the batch is handled, **Then** the record of that write is reported as failed, and handling the batch again when the store works leaves one segment for each source chunk and target page.
4. **Given** any failed record, **When** the consolidator reports it, **Then** its logs and errors name the sort key and hold neither the database nor the content of the item.
5. **Given** the default settings, **When** the stack is synthesised, **Then** it has the failure bucket, no alarm and no `EventCount` metrics, and `Alarm` returns nil.
6. **Given** the alarm is asked for, **When** the stack is synthesised, **Then** it has the alarm and the metrics that it needs, the alarm reacts to one record that was delivered to the failure bucket or dropped, and `Alarm` returns it, so that the client can attach its own action.

---

### User Story 5 - The construct fits into the client's own module (Priority: P2)

A developer uses the construct from a separate Go module, also twice in one stack, and the functions of that module do not grow by it.

**Why this priority**: The construct builds the consolidator inside the client's module, where a missing dependency shows only at synthesis. The feature works in the repository of the library without this story, but not for clients.

**Independent Test**: Synthesise the construct from a separate module that is kept as a test fixture, and list the dependencies of the packages that run in functions.

**Acceptance Scenarios**:

1. **Given** a separate client module that is tidied and has its `go.sum`, **When** it synthesises the construct, **Then** the consolidator is built and the synthesis succeeds without a change to that module.
2. **Given** two constructs in one stack, **When** it is synthesised, **Then** their functions have different names, each of at most 64 characters.
3. **Given** the root package, `lambda`, `slog`, `sink/direct`, `store/ddb`, `store/mem` and `internal/cmd/consolidator`, **When** their dependencies are listed, **Then** neither CDK nor scud is among them.
4. **Given** the example app of the repository, **When** it is synthesised, **Then** the template holds the infrastructure and the example function, which has write access to the table and knows its name from the grant alone: the app declares no variable for it (BUG-001).

---

### User Story 6 - Phase 1 works as a whole (Priority: P2)

A maintainer sees the exit demo of Phase 1 as one automated test: a Lambda function records metrics in direct mode, they are read back as series with percentiles, and they are still there after consolidation.

**Why this priority**: It proves that the parts fit together and closes Phase 1. It depends on the stories above.

**Independent Test**: One automated test runs the path from the wrapped handler over the store and the consolidator to the `Reader`, without AWS access.

**Acceptance Scenarios**:

1. **Given** a wrapped handler in direct mode that served requests with known latencies, **When** the samples are flushed and read back, **Then** the rate is exact and the p99 is within 5 % of the exact p99.
2. **Given** the same data, **When** its pages of the finest archive are deleted by TTL and pass through the consolidator, **Then** the series at the step of the second archive, percentiles included, equals the one before.

---

### Edge Cases

- The filter lets a record through that it should not, or the consolidator is connected without a filter: the consolidator checks each record itself.
- A record names an archive that the configuration does not have: it is reported as failed, because its step and page are unknown, and so it reaches the failure bucket.
- A record has no old image, an attribute of a wrong type, a damaged sort key, no expiry or no segments: it is malformed under the same rules as in the DynamoDB store, and reported as failed.
- Different records of one batch belong to one target item: each writes its own segment id, so none overwrites another.
- Several chunks of one source page expire days apart: each is written to the chunk of its own number, as its own segment.
- TTL deletes a page so late that the target page has expired too: the segment is written with that expiry, and the later deletion of the target page consolidates it further.
- A write to the first of two target pages succeeds and the second one fails: the record fails, and its repeat overwrites the first result and adds the second.
- The invocation runs out of time: the records that were not written are reported as failed and are repeated.
- Lambda may repeat records after the failed one of a batch as well: their results are overwritten with equal ones.
- An empty batch: nothing is written, and nothing is reported.
- The consolidator starts with missing or damaged settings: it refuses to start with an error that names the setting, and consumes no record.
- A label that the schema does not know: it is kept, because the types of the streams are enough to consolidate.
- A stream was removed from the schema while segments still hold it: those chunks fail and reach the failure bucket. The documentation of the construct tells how long a stream stays declared.
- `Alarm` is asked for with a single archive: there is nothing to watch, so there is no alarm.
- A table of an earlier release with the keys `db` and `page`: the new release cannot use it, and it is not migrated.
- `ddb.New` gets an empty table name while `CONFIG_UNWATCH_DDB` is set: it still fails, because it reads no environment. (BUG-001)
- A grant has a nil grantee, or a nil or zero `Infrastructure`: as before, the first is an error annotation, and the others do nothing. (BUG-001)

## Requirements *(mandatory)*

### Functional Requirements

**Consolidator**

- **FR-001**: The consolidator MUST process only TTL deletions of chunks whose archive has a next archive. It MUST ignore every other record, also when the filter let it through, except one of an archive that is not configured, which fails.
- **FR-002**: It MUST read the old image of a record under the same rules as the DynamoDB store reads an item. There MUST be one set of rules.
- **FR-003**: It MUST merge all segments of the chunk, fold them to the step of the next archive, split the rows by page of that archive, and append one segment for each page through the port `unwatch.Store`.
- **FR-004**: The id of each segment MUST be the sort key of the source chunk without its archive character, and its chunk number MUST be that of the source chunk. Both are calculated without a read, so a repeated event overwrites its own result.
- **FR-005**: It MUST handle each record of a batch independently and MUST report exactly the failed ones, each by its sequence number. A record that can never succeed MUST fail too and MUST NOT be skipped silently.
- **FR-006**: Its logs and errors MUST name the sort key and MUST NOT hold the database or the content of an item.
- **FR-007**: The handler MUST be the public package `unwatch/consolidator`. The program `internal/cmd/consolidator` MUST read the table name, the archives and the schema from its environment and start that handler. ~~Only this program reads the environment; the library does not.~~ (superseded by BUG-001: a function of the client also needs the name of its table) Only this program reads these settings. The library reads no environment, with the one exception of `ddb.FromEnvironment` (FR-034).
- **FR-008**: The conversion of an old image MUST have a fuzz test, and so MUST the reader of each serialised form and `NewDatabase`, which reads a stored name. Each of the new fuzz tests of the root package and of the consolidator MUST keep its seed corpus under `testdata/fuzz/`.

**Construct**

- **FR-009**: The package `unwatch/iac` MUST provide exactly the public API that issue F0009 fixes: `New`, `Props` with `Config`, `TableName`, `RemovalPolicy` and `Alarm`, and `Infrastructure` with `Table`, `Alarm`, `GrantWrite` and `GrantRead`.
- **FR-010**: The table MUST have the partition key `prefix` and the sort key `suffix`, both text, TTL on the attribute `t`, on-demand billing, a stream of old images and no secondary index. CloudFormation MUST name it unless `TableName` is given.
- **FR-011**: The consolidator MUST be deployed with `scud.NewFunctionGo` from the module `github.com/fogfish/unwatch` in the version that the client uses, with the table name, the archives and the schema as its settings.
- **FR-012**: The connection of stream and consolidator MUST begin at the oldest record, report failures by record, split a failed batch, retry a bounded number of times, and give up a record before the 24 h have passed that the stream keeps it. Then the complete record goes to the failure bucket.
- **FR-013**: The filter of the connection MUST admit only TTL deletions of the archives that have a next one. Their ids MUST come from the given configuration.
- **FR-014**: The failure bucket MUST always exist beside the consolidator, block public access, be encrypted and refuse connections without TLS.
- **FR-015**: The alarm and the `EventCount` metrics that it needs MUST exist only when `Props.Alarm` is set. The alarm MUST react to a single record that was delivered to the failure bucket or dropped.
- **FR-016**: The consolidator MUST have no permission on the table but `dynamodb:UpdateItem`, besides what reading the stream, writing its logs and writing to the failure bucket need.
- **FR-017**: `GrantWrite` MUST give exactly `dynamodb:UpdateItem` and `GrantRead` exactly `dynamodb:Query`, on the table only. Besides the permission (BUG-001):
  - each MUST set the variable `CONFIG_UNWATCH_DDB` to the name of the table on a grantee that takes variables, such as `awslambda.Function`. Its other variables MUST stay, and both grants of one `Infrastructure` on one function are valid;
  - for another `awslambda.IFunction`, which is an alias, a version or an imported function, a warning annotation on the construct MUST say that the variable cannot be set, and name it;
  - for any other grantee, such as a role, nothing is set and there MUST be no warning. The GoDoc MUST say that the client passes the name;
  - for a function that a grant of another `Infrastructure` has configured, the grant MUST give no permission, leave the variable as it is, and add an error annotation to the construct.
- **FR-018**: `New` MUST return an error for what `Config.Resolve` refuses, for a schema without streams, and for settings of the consolidator above the 4 KB that Lambda allows for the environment. It MUST validate the other fields of `Props` too: a `TableName` that is given, and is no CDK token, has 3 to 255 characters of `A-Z`, `a-z`, `0-9`, `_`, `-` and `.`; a `RemovalPolicy` is one that both a table and a bucket can have. The error names the field.
- **FR-019**: With a single archive `New` MUST create only the table, and `Alarm` MUST return nil, also when the alarm is asked for. The GoDoc MUST say so.
- **FR-020**: Two constructs in one stack MUST have functions with different names of at most 64 characters.
- **FR-021**: The table and the failure bucket MUST have the removal policy of `Props.RemovalPolicy`, and be retained by default.
- **FR-022**: A client module that is tidied MUST be able to synthesise the construct without adding a dependency by hand.

**Root package and store**

- **FR-023**: The root package MUST provide a serialised form of the archives and of the schema, with the way back, a way to make a `Database` from its stored name, and `Rows.Between`, which returns the rows of a span of time as new `Rows`. It MUST export nothing more for this feature. The form of the schema MUST be compact and hold what consolidation needs: the number and the type of each stream.
- **FR-024**: `store/ddb` MUST use the keys `prefix` and `suffix`. The values of the keys, the expiry `t` and the segment ids MUST NOT change. The size that every store reports MUST follow from the new names.
- **FR-025**: Only `iac` and `iac/example` MUST import AWS CDK and scud.

**Documentation, example and records**

- **FR-026**: `iac/example` MUST be a complete CDK app with a `cdk.json` that deploys the construct together with `lambda/example`.
- **FR-027**: The README MUST show how a client integrates the construct, with the schema and the configuration in a package that both its functions and its CDK app import. It MUST name Node.js as a requirement of `iac` only, and announce the changed key names and that an older table is not readable.
- **FR-028**: The GoDoc of `iac` MUST say that a stream stays declared until its last segment has expired from every archive, and why.
- **FR-029**: The lists of what is not implemented, in the README and in `doc.go`, MUST be updated.
- **FR-030**: The workflows `build` and `check-test` MUST provide a pinned version of Node.js.
- **FR-031**: A new ADR MUST record the dependencies on CDK and scud with their table, the placement of `iac` in the root module, the result of the graduation check of `adrs/001-system-architecture.md#graduation`, the key names, and what `New` does when CDK or scud panics. It MUST supersede the parts of `adrs/006-store-port-and-dynamodb.md#decision` that the issue names.
- **FR-032**: The specification MUST be amended as follows: [storage.page], [storage.dynamodb] and [example.item] with the key names and the sizes; [arch.packages] with the placement of `iac` and the program of the consolidator; [config.source] with who gets settings from the environment and with the serialised forms; [storage.consolidation] with the target chunk, a source page that spans several target pages, records that cannot be consolidated and the optional alarm; [arch.failure] with the bounded retries, the bucket and the optional alarm; [arch.glossary] with consolidator, infrastructure and every new exported identifier.
- **FR-033**: No test MUST need AWS access or credentials.

**Table name of the client's functions (BUG-001)**

- **FR-034**: `store/ddb` MUST export the constant `TableVariable`, with the value `CONFIG_UNWATCH_DDB`, and `FromEnvironment(client, config)`, which is `New` for the table that the variable names, and nothing more for this fix. It MUST read this one variable, once, in the call. When the variable is missing or empty, it MUST return `unwatch.ErrInvalidConfig` with a message that names the variable and the two grants. `New` MUST NOT change and MUST NOT read the environment.
- **FR-035**: `iac/example` and the README MUST declare no variable for the table name, and `lambda/example` MUST call `ddb.FromEnvironment`. The variable `TABLE` MUST NOT be left in code, comments or documentation. The README, `store/ddb/doc.go`, `iac/doc.go` and the GoDoc of both grants MUST describe the variable, and MUST NOT say any more that the construct passes nothing or that the whole package `store/ddb` reads no environment.
- **FR-036**: A new ADR, 014, MUST record the exception to Principle X, for `ddb.FromEnvironment` only, and the behaviour of the grants. It MUST refer to [ADR 009](../../adrs/009-lambda-middleware.md#decision), item 6, and [ADR 013](../../adrs/013-cdk-construct-and-consolidator.md#decision), item 6. No accepted ADR is edited. [config.source] and [arch.glossary] are amended with the fix.

### Out of Scope

- Queue mode, its queue and its aggregator. `Config.Resolve` refuses it already.
- A tool that replays records from the failure bucket.
- Use of an existing table, and a migration of a table with the old key names.
- Global tables, point-in-time recovery and customer-managed keys.
- Dashboards.
- Constructs for other languages than Go.
- The archives and the schema in the environment of the client's functions, one helper that makes the AWS client, store, sink and Recorder together, and several deployments for one function through the grants. (BUG-001)

### Key Entities

- **Consolidator**: takes the deletion events of expired chunks and writes one coarser segment for each target page. It keeps no state.
- **Infrastructure**: the resources of one Unwatch deployment in a stack of the client, with the grants for its functions.
- **Source chunk and target chunk**: the expired chunk, and the chunk with the same number in the page of the next archive that receives its rows.
- **Settings of the consolidator**: the table name, the archives and the schema in serialised form. The client's functions do not get them; they share the Go values of the archives and the schema.
- **Table variable**: `CONFIG_UNWATCH_DDB`, the name of the table for a function of the client. A grant sets it, and `ddb.FromEnvironment` reads it. It is not one of the settings of the consolidator. (BUG-001)
- **Failure bucket**: keeps the complete record of each consolidation that was given up.
- **Alarm**: optional, and tells that at least one record reached the failure bucket or was dropped.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A client that already has a schema and a configuration gets a complete deployment by adding one construct and one grant for each function, and creates no table, function or permission by hand.
- **SC-002**: With the default archives, the history of a stream can be read for 400 days instead of 2.
- **SC-003**: Every series that is read at the step of the coarser archive has the same values before and after consolidation, and no sample counts twice, however often an event is repeated.
- **SC-004**: 100 % of the records that cannot be consolidated are reported as failed, and no valid record of the same batch is reported.
- **SC-005**: The published example is reproduced exactly: 24 bytes in item `102od800` under `0apgx00`, and 81 bytes for the item of [example.item].
- **SC-006**: Every mistake in the configuration, the schema, the other properties of the construct or the size of the settings that can be known before the deployment stops the synthesis.
- **SC-007**: A function of a client that records or reads depends on no additional package because of the construct.
- **SC-008**: The exit demo of Phase 1 runs as an automated test, and `task check` passes without AWS access.
- **SC-009**: ~~A function that has a grant~~ (too wide: FR-017 leaves the name to the client for a role, an alias, a version and an imported function) A function that is itself the grantee and takes variables, such as `awslambda.Function`, and that makes its store with `ddb.FromEnvironment`, uses the table of that grant, and the client writes the name of the table nowhere. (BUG-001)

## Assumptions

- **The decisions of the maintainer in issue F0009 are given**: the dependencies on CDK and scud, the placement of `iac` in the root module, the key names, and that the library does not graduate, unless the check in the ADR finds a reason against it.
- **The names of the new identifiers of the root package are left to the plan.** The issue fixes what they do and that there are no others. They are added to [arch.glossary] in this feature.
- **`Rows.Between` is an export beyond the list of the issue**, which the maintainer allowed in the answer to Q1 ([questions.md](questions.md)). Without it the consolidator cannot split rows by page.
- **The numbers of retries, the maximum record age and the batch size are left to the plan.** The issue fixes only their bounds: retries are finite, and the age is below 24 h.
- **Whether `New` turns a panic of scud or CDK into an error is a decision of the plan**, as the issue says, recorded in the ADR. The errors of FR-018 are returned in any case.
- **A record of an archive that is not configured fails** instead of being ignored. The issue asks to ignore only the coarsest archive and records that are no TTL deletion, and that nothing is skipped silently.
- **The 4 KB count everything that the construct puts into the environment**, names and values. The length of a table name that is known only at deployment is counted as the longest one that DynamoDB allows, so the check may refuse slightly early and never late.
- **The compact schema has no URNs, units, label names or heartbeats.** A schema read back from it serves decoding and encoding, and not the `Reader`.
- **The serialised forms are read by the consolidator of the same release only**, since both are deployed together. They are no stored format and give no promise between versions.
- **`lambda/example` changes so that it can be deployed**: its schema moves from its `main` package into a package that the example app imports too, and the program gets the table name from its environment, through `ddb.FromEnvironment` (BUG-001). It is an application, so Principle X does not apply to it.
- **The maintainer approved the exception to Principle X on 2026-12-30** (issue B0012), for `ddb.FromEnvironment` only: the application asks for the read by calling that function. (BUG-001)
- **There is no separate grant for functions, such as `GrantWriteTo`.** `GrantWrite` on a function would then still compile and leave it without its table. (BUG-001)
- **A value that the client has itself given to `CONFIG_UNWATCH_DDB` is replaced by the grant** without an annotation, because CDK replaces it and the issue asks only for a check of two constructs. The GoDoc of the grants says so. (BUG-001)
- **The client module in `testdata` refers to the library in the repository with a `replace` directive.** Principle XIII forbids that in the released `go.mod`, which this is not: the fixture is never released, and it is no second module of the library.
- **Tests that synthesise need Node.js and the module cache, but no AWS access.** `task check` therefore needs Node.js on the machine of a contributor, while clients that do not use `iac` never need it.
- **The changed key names break the stored format.** The version is 0.x, so a minor release may do so when it is announced, by `[minor]` in the title of the pull request and in the README.
- **Item sizes in the specifications of earlier features stay as they are**, because they describe what those features delivered.
- **That TTL deletes pages in a real account is checked by the maintainer**, as the UAT of the issue says. Automated tests use recorded events.
- **`New` also checks `TableName` and `RemovalPolicy`**, although the issue names only `Config.Resolve` and the schema: Principle IX asks a constructor to validate the whole of its settings. It adds no export and no new error constant.
- **Only queue mode returns a "not implemented" error**, because `Config.Sink` is the one way to ask for an item of "Out of Scope". The others get no function or field that only refuses, which would export more than the issue allows; they are named as not implemented in the documentation.
