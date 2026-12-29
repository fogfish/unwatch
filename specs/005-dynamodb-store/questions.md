# F0005 dynamodb-store — questions and answers

What an agent asked the maintainer while it delivered the issue, and the answers.

# Round 1 — 2026-12-28

## Q1 Decide: F0005 is blocked: the DynamoDB store needs a graduation decision that only the maintainers can make

Step: specify. No spec.md was written and nothing changed on the branch.

### Q1. May the library contain the DynamoDB store without graduating, and in which module?

**What the issue fixes.** `unwatch/store/ddb` on `github.com/fogfish/dynamo/v4`, which is built on the AWS SDK, and an in-memory store beside it. [arch.packages] marks only `unwatch/otel` and `unwatch/iac` as separate modules, so `store/ddb` belongs to the root module.

**What the constitution and ADR 001 say**

- Principle VII: "The library MUST NOT depend on a technology SDK (cloud provider, database driver, message broker)." A library that needs one has become a capability or needs a nested adapter module, and "both are graduation signals".
- Principle III: when a graduation criterion is met, "the maintainers MUST decide, via an ADR, whether to adopt the capability constitution before adding the feature that triggered them".
- Principle XIII: the library is a single Go module, and needing a second one is a graduation signal.
- ADR 001 names both triggers of this issue: "a technology SDK", and "two or more interchangeable technologies for the same concern (e.g., in-memory and cloud storage backends)".
- "When Constraints Cannot Be Met": for Principles III and VII, stop, and do not implement the deviation without an accepted ADR.

**What is already decided.** In round 1 of F0001 (`specs/001-schema-and-stream-identity/questions.md`) you answered that `gold` and `dynamo` were architectural decisions made before the project setup and are given. I take the dependency on `dynamo/v4` as approved and do not ask about it again. The answer does not say whether the library graduates, or whether the package stays in the root module. ADRs 001 to 005 do not say it either. The same questions file noted that later tickets with AWS packages would need this ADR, and F0005 is the first of them.

**Options**

- **A (recommended)**: do not graduate; keep `store/ddb` in the root module, as [arch.packages] has it. F0005 adds an ADR with status Accepted, on the strength of your answer. It records the exception to Principles III and VII and to decision 6 of ADR 001, limited to adapter packages listed in [arch.packages]. The root package itself never imports an SDK, so a program that does not import `store/ddb` does not compile the SDK. The cost: the SDK modules appear in the `go.mod` requirements of the library, and `govulncheck` and dependency updates cover them.
- B: do not graduate, but make `store/ddb` a nested module with its own `go.mod`. The root `go.mod` stays free of the SDK. The cost: an exception to Principle XIII as well, an amendment of [arch.packages], separate version tags, and changes to `Taskfile.yml` and CI so that they cover two modules. The `store/ddb` module could not use `replace` in a release, so a change to the port and the store would need two releases.
- C: graduate to the capability constitution first, as a ticket of its own, and block F0005 on it. It follows the rules most literally, but changes the package layout and test pattern of the four features already delivered.

With A or B, the ADR would also hold what Principle VII asks of a new dependency: why the standard library is insufficient, license, maintenance status and transitive footprint. I have not checked those facts yet.

**Does the decision cover later tickets?** I recommend that the ADR also covers the other packages that [arch.packages] places in the root module and that need AWS: `unwatch/lambda`, `unwatch/sink/queue`, `unwatch/aggregator` and `unwatch/consolidator`. Otherwise each of them stops here again. The modules `unwatch/otel` and `unwatch/iac` conflict with Principle XIII and would need their own decision, unless you include them now.

### To resume

Answer with the option and the coverage, for example "A, for all AWS packages of [arch.packages]". An accepted ADR of your own works as well.

### Not a blocker

The amendment of [storage.port] for the expiry is within the issue, and the run can decide it. It needs no answer.

**Answer** (tars answer, 2026-12-29):

> Dependency to DynamoDB and AWS SDK are essential capability. Any over complicated multi-package abstraction do not benefit. Integrated fogfish/dynamo library using it interface as an adapter of other storages in this library
