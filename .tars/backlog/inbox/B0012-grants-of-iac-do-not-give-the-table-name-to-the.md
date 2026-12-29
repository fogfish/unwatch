---
id: B0012
type: bug
priority:
found_in:
fixes:
sprint: null
rank: null
created: 2026-12-30
---

## B0012 · grants-of-iac-do-not-give-the-table-name-to-the — Grants of iac do not give the table name to the function

* **Value**: a function that has `GrantWrite` or `GrantRead` finds its table by itself, so a client can no longer deploy a function that has the permission but no table name, or the wrong one.
* **Breaks**: F0009 (`specs/009-cdk-construct-and-consolidator`). It is a spec gap, not a drift: the code does what FR-009, FR-017 and [config.source] say, "The functions of the client get no settings from the construct". The new constructor in `store/ddb` is part of this fix and is no bug of F0005.
* **Read**: [config.source], [arch.packages], [arch.glossary], [storage.dynamodb]; ADR 009 (item 6), ADR 013 (item 6); Principles IX and X of the constitution; `iac/grant.go`, `store/ddb/ddb.go`, `internal/launch/launch.go`.
* **Evidence**: the grant and the table name are two separate steps, and nothing checks that they agree.
  * README, "Deployment with CDK", and `iac/example/main.go` declare `Environment: {"TABLE": deployment.Table().TableName()}` on each function, and then call `GrantWrite`.
  * `lambda/example/main.go` reads the same name again with `os.Getenv("TABLE")`. The name is a private agreement between two programs that the compiler does not check.
  * `grant` in `iac/grant.go` only adds the IAM statement.
* **Reproducer** (from reading the code, not run): in `iac/example/main.go`, remove `Environment` from `newService`, or misspell `TABLE`. Nothing in the construct reports it at synthesis. The function gets an empty name from `os.Getenv`, and `ddb.New` refuses it at the start of the function with "new: table name is empty".
* **Requested by the maintainer**: the infrastructure declares one common variable, such as `CONFIG_UNWATCH_DDB`; the grants give the permission and also set the variable, in a dedicated `GrantWriteTo` that takes `awslambda.Function` or within `GrantWrite`; the helpers of Unwatch read the variable, so that the developer of a function does nothing special.
* **Open decision, for the maintainer**: Principle X says that the library "MUST NOT read environment variables", and the request needs that. The maintainer has not yet approved an exception. If this item does not record an answer when the run starts, ask in QUESTIONS.md before any code is written, and do not edit the constitution.
  * **A (recommended)**: an exception for `ddb.FromEnvironment` only, recorded in a new ADR 014. The application asks for the read by calling that function, as it asks for that of `Start` in ADR 009, item 6. `New` still reads nothing.
  * B: no exception. The library exports only the constant, and the function calls `ddb.New(client, os.Getenv(ddb.TableVariable), config)`. The name is then shared and checked by the compiler, but the function is not configured by itself.
* **Scope**: the grants configure the function, and the store reads what they wrote. This fix belongs to F0009 (`specs/009-cdk-construct-and-consolidator`). Read the whole ticket file first: its **Open decision** (may `ddb.FromEnvironment` read the environment, despite Principle X) needs the answer of the maintainer before any code is written, and its **Known facts** save a prototype. With answer A:
  1. **`store/ddb`** gets two exports and nothing more. `New` does not change; it stays the way to name a table explicitly, for tests and for a function that uses several tables.

     ```go
     // TableVariable is the environment variable that holds the name of the table.
     // The grants of package iac set it.
     const TableVariable = "CONFIG_UNWATCH_DDB"

     // FromEnvironment is New for the table that TableVariable names.
     func FromEnvironment(client dynamo.DynamoDB, config unwatch.Config) (*Store, error)
     ```

     When the variable is missing or empty, it returns `unwatch.ErrInvalidConfig` with a message that names the variable and the two grants. It reads this one variable, once, in the call.
  2. **`iac`**: `GrantWrite` and `GrantRead` keep their signatures. Besides the permission, each sets `ddb.TableVariable` to the name of the table, depending on the grantee:

     | Grantee | Permission | Variable |
     | --- | --- | --- |
     | has `AddEnvironment`, such as `awslambda.Function` | yes | set |
     | another `awslambda.IFunction`: an alias, a version, an imported function | yes | cannot be set: a warning annotation on the construct says so and names the variable |
     | anything else, such as a role | yes | not set, without a warning; the GoDoc says that the client sets it |
     | a function that a grant of another `Infrastructure` has configured | no | unchanged: an error annotation on the construct, because the second table would silently replace the first |

     Both grants of one `Infrastructure` on the same function are valid.
  3. **Example and documentation**: `iac/example` and the README declare no `Environment`, `lambda/example` calls `ddb.FromEnvironment`, and `TABLE` disappears from code, comments and documentation. Correct what is no longer true: "The construct passes nothing to your functions" in the README, and "It reads no environment" in `store/ddb/doc.go`, which stays true of `New`. Describe the variable in `iac/doc.go` and in the GoDoc of both grants.
  4. **ADR 014**, for the exception and the behaviour of the grants. It refers to ADR 009 and ADR 013, and no accepted ADR is edited.
* **Why the existing grants** and not `GrantWriteTo`: with a second method, `GrantWrite(function)` still compiles and is still incomplete, which is this bug. The signatures stay, so `apidiff` reports only additions.
* **Known facts**, confirmed with a prototype on CDK v2.280.0:
  * A Go type assertion on an interface that holds only `AddEnvironment(*string, *string, *awslambda.EnvironmentOptions) awslambda.Function` succeeds for `awslambda.Function` and fails for a version, an alias, an imported function and a role. The version, the alias and the imported function implement `awslambda.IFunction`; the role does not.
  * `AddEnvironment` replaces an existing value without an error, so CDK does not detect two deployments on one function. A mark on the node can: `Node().AddMetadata("unwatch:table", <Node().Addr() of the construct>, nil)`, read back with `Node().Metadata()`, returned the string. The plan may choose another way, but no mutable package-level state (Principle X).
  * From the imports: `iac` already reaches `store/ddb` through `internal/launch`, so importing the constant adds no dependency. `store/ddb` must not import `iac` or `internal/launch`.
* **Not yet**: the archives and the schema in the environment of the client's functions, which keep sharing the Go values with the CDK app; one helper that makes the AWS client, store, sink and Recorder together; several deployments for one function through the grants. `UNWATCH_TABLE`, `UNWATCH_ARCHIVES` and `UNWATCH_SCHEMA` are private to the consolidator and do not change.
* **Amend spec**:
  * [config.source]: the grants give the functions of a client the name of the table, and only that; `ddb.FromEnvironment` reads it.
  * [arch.glossary]: `ddb.TableVariable` and `ddb.FromEnvironment`, and what the two grants now do.
  * In `specs/009-cdk-construct-and-consolidator`: FR-017, the grants in `contracts/api.md`, and the grants and the example app in `contracts/infrastructure.md`.
* **Done when**: with answer A of the open decision,
  * a function without `Environment` has `CONFIG_UNWATCH_DDB` in the template after `GrantWrite`, and after `GrantRead`, with a `Ref` to the table;
  * the other variables of a function that has its own `Environment` stay;
  * both grants on one function give the two permissions and one variable, and no annotation;
  * a role gets the permission and no annotation; an alias gets the permission and a warning that names the variable;
  * grants of two `Infrastructure` on one function give an error annotation, and the variable still names the first table;
  * a nil grantee, and a nil or zero `Infrastructure`, behave as before, and the permissions are still exactly `dynamodb:UpdateItem` and `dynamodb:Query`;
  * `ddb.FromEnvironment` writes to the table that the variable names, and with a missing or empty variable returns an error that matches `unwatch.ErrInvalidConfig` and names it; `ddb.New` with an empty name still fails, also when the variable is set;
  * the test of `iac/example` finds the variable on the function of the example, which the app does not declare;
  * no `"TABLE"` is left in `README.md`, `iac/example` and `lambda/example`;
  * the test that the functions do not depend on CDK or scud still passes;
  * `task check` passes.

<!-- bookmarks:begin (generated by tars lint --fix) -->
[arch.packages]: ../../spec/ARCHITECTURE.md#arch.packages "15. Packages"
[config.source]: ../../spec/ARCHITECTURE.md#config.source "9.3 One source of truth"
[storage.dynamodb]: ../../spec/ARCHITECTURE.md#storage.dynamodb "6.6 DynamoDB store: `dynamo/v4` and `gold`"
<!-- bookmarks:end -->
