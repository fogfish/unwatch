# F0001 schema-and-stream-identity — questions and answers

What an agent asked the maintainer while it delivered the issue, and the answers.

# Round 1 — 2026-12-28

## Q1 Decide: F0001 is blocked: the declared API conflicts with the constitution

Step: specify. No spec.md was written and nothing changed on the branch.

Two decisions are needed. The first stops the work. The second needs your
acceptance before implementation, so it is cheaper to settle both now.

### 1. `Labels` and `Heartbeat` are options, which Principle IX forbids

**What the issue fixes.** The scope asks for "`Labels` and `Heartbeat` options",
and "Done when" requires the declarations of [schema.streams] to compile:

```go
requests = unwatch.Counter[Gateway, Requests](1)
latency  = unwatch.Histogram[Gateway, Latency](3, unwatch.Millisecond, unwatch.Labels("query", "mutate"))
storage  = unwatch.Gauge[Gateway, Storage](4, unwatch.Byte, unwatch.Heartbeat(24*time.Hour))
```

These need a variadic option parameter on the constructors.

**What the constitution says** (Principle IX, Public API Design):

- "Optional settings are fields of an exported `Config` struct";
- "Functional options (`type Option func(*config)`, `WithX(...) Option`) are
  FORBIDDEN in exported APIs".

Implementing an option as a struct or an interface instead of a function would
avoid the literal `func(*config)`, but not the first rule or the evident intent
of the second. I did not take that reading on your behalf. For a Principle IX
rule that cannot be satisfied, the constitution says to stop, escalate to the
maintainers and record any exception in an ADR. The only ADR, 001, grants none.

**Options**

- **A (recommended): amend [schema.streams] to the builder shape.** Principle IX
  allows it for complex domain values such as schemas. Each step returns a new
  value, and collecting the streams into a schema is the terminal step that
  validates and returns an error:

  ```go
  latency = unwatch.Histogram[Gateway, Latency](3, unwatch.Millisecond).Labels("query", "mutate")
  storage = unwatch.Gauge[Gateway, Storage](4, unwatch.Byte).Heartbeat(24 * time.Hour)
  ```

  It needs no exception, `Counter[Gateway, Requests](1)` stays as written, and
  nothing has been released yet. It changes the public API the issue fixes, so
  it needs your approval. F0001 could make the amendment itself; "the
  declarations of [schema.streams] compile" then refers to the amended block.
- B: keep the API of [schema.streams] and accept an ADR that records an
  exception to Principle IX for stream declarations, with options that are
  immutable values and not functions. No specification change, but a permanent
  exception.
- C: amend [schema.streams] to a config struct, for example
  `Histogram[Gateway, Latency](3, unwatch.Millisecond, unwatch.StreamConfig{Labels: []string{"query", "mutate"}})`.
  This follows the rule most literally, but Go has no optional parameters, so a
  stream without settings must also pass an empty struct.

**The same conflict comes back later.** [write.binding] declares
`unwatch.NewRecorder(cfg, sink, unwatch.DefaultDatabase(db))`, which is also an
option. With A or C, the default database would become a `Config` field or
similar; with B, the ADR should say whether it covers this too.

### 2. `github.com/fogfish/gold` has no ADR

The issue, [arch.packages] and decision 7 of [arch.decisions] require `gold`.
Principle VII requires an ADR for every new direct dependency outside the
mandated libraries, and `gold` is not one of them. ADR 001 (Decision, item 6)
also limits the target dependencies to the standard library and the mandated
ones. Without an accepted ADR the dependency must not be implemented.

- **A (recommended)**: authorise F0001 to add an ADR for `gold` with status
  Accepted, on the strength of decision 7. It would cover the points Principle
  VII asks for: why the standard library is insufficient, license, maintenance
  status and transitive footprint. I have not checked those yet.
- B: write and accept that ADR yourself before the run resumes.

### To resume

Record your choices, for example "1A, 2A", where the next run of F0001 can read
them: in the issue, or as an accepted ADR for 1B or 2B.

### Not a blocker for this issue

The constitution's Sync Impact Report says ARCHITECTURE.md conflicts with
Principles III, VII and XIII and that an ADR must decide. The planned AWS
packages and separate modules meet the graduation criteria of ADR 001. F0001
adds none of them, but the later tickets that do will need that ADR.

**Answer** (@fogfish, 2026-12-28):

> A. amend [schema.streams] to the builder shape. The decision about Optional concern the library config. unwatch MUST be configurable via config struct. The stream creation is a function of the library where variadic experience benefits developers. 
> 
> The decisions about github.com/fogfish/gold , github.com/fogfish/dynamo are architectural made before the project setup. These dependencies are give.

# Round 2 — 2026-12-28

## Q1 Decide: F0001 is blocked: the command that adds the license headers was denied

Step: implement-review, round 1 of pull request 3. Task V1-02 is done, verified and committed. Task V1-01 (review comment 5077066335, the license header in every source file) is open, and no file has a header yet.

### The denied call

A bulk edit that prepends the header to every Go file of the repository root, then shows two of them:

    sed -i '' '1i\
    //\
    // Copyright (C) 2026 Dmitry Kolesnikov\
    //\
    // This file may be modified and distributed under the terms\
    // of the MIT license.  See the LICENSE file for details.\
    // https://github.com/fogfish/unwatch\
    //\

    ' *.go && head -n 12 urn.go doc.go

The rules of the run forbid doing the same job with another tool after a denial, so the headers were not added with the file editing tool either.

### Permission needed

`sed -i ''` on the `*.go` files of the worktree, in the form above. The denial did not say which part it rejected: the multi-line script, the `*.go` pattern or the `&& head` that follows.

### Options

- **A (recommended)**: allow the run to add the headers with the file editing tool, one edit per file (14 files). It needs no change of the allowlist.
- B: allow the `sed -i ''` command above and resume the step.
- C: add the headers to the branch yourself and tick V1-01.

The header goes above the `package` clause, or above the package comment in `doc.go`, and is followed by a blank line so that it is not taken as GoDoc. Nothing in the repository enforces it for new files; a check in `task fmt` would, if you want one.

**Answer** (@fogfish, 2026-12-28):

> yes, add header per line.
