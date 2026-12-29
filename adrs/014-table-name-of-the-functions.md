# ADR 014 - Table name of the functions

**Status**: Accepted
**Date**: 2026-12-30

## Context

`GrantWrite` and `GrantRead` of `unwatch/iac` gave a function of the client the permission on the table and nothing else. CloudFormation chooses the name of the table at deployment unless the client gives one, so the name cannot be a Go value that the CDK app and the function share, as the archives and the schema are. Each client passed it in a variable of its own choice, which the compiler does not check: a function could be deployed with the permission and without the name, or with the name of another table ([BUG-001](../specs/009-cdk-construct-and-consolidator/bugs/BUG-001.md)).

A function that finds its table by itself reads a variable, and Principle X of the constitution says that a library reads no environment. The maintainer approved an exception on 2026-12-30, in issue B0012. The signatures of the grants are those of CDK and stay. CDK replaces a variable without a message, so it does not tell that two constructs configured one function.

## Decision

1. **`ddb.FromEnvironment` reads one variable, `CONFIG_UNWATCH_DDB`, once, in the call.** It is the exception to Principle X, for this function only. The application asks for the read by calling it, as it does with `Start` ([ADR 009](009-lambda-middleware.md#decision), item 6). `ddb.New` takes the name as an argument, and it and every other function of the library read no environment. A missing and an empty variable are the same error, which matches `unwatch.ErrInvalidConfig` and names the variable and the two grants.
2. **A grant does what its grantee can take, and tells the rest by annotation.** This extends [ADR 013](013-cdk-construct-and-consolidator.md#decision), item 6.

   | Grantee | Permission | Variable | Annotation on the construct |
   | --- | --- | --- | --- |
   | takes variables with `AddEnvironment`, such as `awslambda.Function` | yes | set to the name of the table; the other variables stay | none |
   | another `awslambda.IFunction`: an alias, a version, an imported function | yes | not set | a warning that names the variable |
   | anything else, such as a role | yes | not set | none |
   | a function that a grant of another `Infrastructure` has configured | no | unchanged: it names the first table | an error |

3. **A grant marks the node of the function that it configures** with the address of the node of its construct. The mark is judged before anything is changed, so a refused grant leaves neither a permission nor a variable. It is metadata of the construct tree, which is never written to the template, and it needs no mutable state of the package (Principle X).
4. **`store/ddb` owns the name of the variable**, as the constant `ddb.TableVariable`, and `iac` imports it. `iac` reaches `store/ddb` through `internal/launch` already, so no dependency is added. `store/ddb` imports neither `iac` nor `internal/launch`.
5. **There is no separate grant for functions, such as `GrantWriteTo`.** `GrantWrite` on a function would still compile and leave it without its table, which is the bug.

## Consequences

- A value that the client gave to `CONFIG_UNWATCH_DDB` is replaced by the grant, without an annotation.
- One function serves one construct through its grants. It names further tables itself and opens them with `ddb.New`.
- A role, an alias, a version and an imported function get no variable, so the client passes the name to what runs.
- A function that reads the variable without a grant, or that a client deploys without `iac`, gets an error that names the variable.
- The API only grows: `ddb.TableVariable` and `ddb.FromEnvironment`.
- The variables of the consolidator, `UNWATCH_TABLE`, `UNWATCH_ARCHIVES` and `UNWATCH_SCHEMA`, do not change.
