# Feature Specification: Schema and Stream Identity

**Feature Branch**: `001-schema-and-stream-identity`

**Created**: 2026-12-28

**Status**: Draft

**Input**: Issue F0001, "Schema and stream identity": an application declares its metrics once, as typed streams with a stable URN, and a wrong name is a compile error.

**Normative source**: [schema.streams] and [model.stream-types], both amended by this feature; [arch.packages], [arch.decisions] and [example.segment]. Where this document and a block differ, the block wins.

The user of this feature is a Go developer who instruments an application with Unwatch. The names of the public API below come from the issue and the cited blocks, so they are requirements and not design.

## User Scenarios & Testing *(mandatory)*

The scenarios use the declarations of [schema.streams]: `requests` (counter, 1), `errors` (counter, 2), `latency` (histogram, 3, milliseconds, labels `query` and `mutate`) and `storage` (gauge, 4, bytes, heartbeat of 24 h), all in the namespace `Gateway`.

### User Story 1 - Declare typed streams with a stable identity (Priority: P1)

A developer declares each metric once, as a counter, gauge or histogram bound to Go types. Every stream and every label value then has one URN, the same in every process.

**Why this priority**: The URN is the identity on which queries, logs, errors and the read API depend. Nothing else in Unwatch can be built without it.

**Independent Test**: Declare the four streams of [schema.streams] and compare their URNs with the expected text.

**Acceptance Scenarios**:

1. **Given** the declarations of [schema.streams], **When** they are compiled as a Go example, **Then** they compile, and the example prints the URNs of the streams.
2. **Given** `latency`, **When** the developer asks for the URN of the label `query`, **Then** it is `urn:gateway:latency:query`.
3. **Given** `latency`, **When** the developer asks for its URN without a label, **Then** it is `urn:gateway:latency`.
4. **Given** `latency`, **When** the developer asks for the URN of the undeclared label `delete`, **Then** it is `urn:gateway:latency:other`.
5. **Given** a declaration, **When** the developer adds labels, a heartbeat or a unit to it, **Then** the result is a new declaration and the original is unchanged.

---

### User Story 2 - Collect streams into a checked schema (Priority: P1)

A developer collects the streams into one schema that writers and readers share. A mistake in the declarations is refused when the schema is built, with an error that says which stream to fix.

**Why this priority**: Numbers and label positions are written into stored segments. A mistake that is not refused mixes the history of two metrics, and that cannot be repaired later.

**Independent Test**: Build a schema from correct declarations and read its content back; then build one from each kind of wrong declaration and check the error.

**Acceptance Scenarios**:

1. **Given** the four streams of [schema.streams], **When** a schema is built, **Then** it succeeds and holds them in the order given, each with its URN, number, type, unit, labels and heartbeat.
2. **Given** two streams with the same number, **When** a schema is built, **Then** it is refused, and the error names both streams and the number.
3. **Given** a stream with the number zero or a negative number, **When** a schema is built, **Then** it is refused, and the error names the stream.
4. **Given** a stream that declares one label twice, in one step or in two, **When** a schema is built, **Then** it is refused, and the error names the stream and the label.
5. **Given** a stream with an empty label, a label that contains `:`, or the label `other`, **When** a schema is built, **Then** it is refused, and the error names the stream.
6. **Given** two streams with the same URN and different numbers, **When** a schema is built, **Then** it is refused, and the error names the URN.
7. **Given** a gauge with a negative heartbeat, **When** a schema is built, **Then** it is refused, and the error names the stream.
8. **Given** a stream whose Go type gives no usable name, such as `[]string`, **When** a schema is built, **Then** it is refused without a panic, and the error gives the position and the number of the stream.

---

### User Story 3 - Keep label positions stable (Priority: P1)

A developer adds a label to a stream that already has stored history. Everything stored before keeps its meaning.

**Why this priority**: A segment stores the position of a label and not its text, as [example.segment] shows. If a position moved, old data would silently appear under another label.

**Independent Test**: Compare the label indexes of a stream before and after a label is appended.

**Acceptance Scenarios**:

1. **Given** `latency`, **When** the label indexes are read, **Then** `other` has 0, `query` has 1 and `mutate` has 2.
2. **Given** `latency`, **When** the label `delete` is appended, **Then** `delete` has index 3, and `other`, `query` and `mutate` keep theirs.
3. **Given** `latency`, **When** the undeclared label `delete` is selected, **Then** it resolves to `other` with index 0.

---

### User Story 4 - Make samples of a stream (Priority: P2)

A developer writes `requests.Add(1)` or `latency.With("query").Observe(105)` and gets a sample that carries the stream, the label and the value, ready for the recording of a later issue.

**Why this priority**: Samples are how declarations are used, but they have no visible effect until recording exists.

**Independent Test**: Make samples and read back the URN, the value and the validity of each.

**Acceptance Scenarios**:

1. **Given** `requests`, **When** `Add(1)` is called, **Then** the sample has the URN `urn:gateway:requests` and the value 1.
2. **Given** `latency`, **When** `With("query")` is selected and 105 is observed, **Then** the sample has the URN `urn:gateway:latency:query` and the value 105.
3. **Given** `latency`, **When** 105 is observed without a label, **Then** the sample belongs to `urn:gateway:latency` and not to `other`.
4. **Given** `latency`, **When** an undeclared label is selected and 105 is observed, **Then** the sample has the URN `urn:gateway:latency:other`.
5. **Given** a counter or a histogram, **When** a negative value is given, **Then** the sample is invalid, keeps no substitute value, and nothing fails or panics.
6. **Given** `storage`, **When** a negative value is observed, **Then** the sample is valid.

---

### User Story 5 - Name a database (Priority: P2)

A developer names the database that samples belong to, using any `gold` identity of the application, such as a tenant.

**Why this priority**: Recording and reading need it, but it is independent of streams.

**Independent Test**: Make databases from identities and compare them.

**Acceptance Scenarios**:

1. **Given** the identity of tenant `acme`, **When** a database is made from it twice, **Then** the two are equal.
2. **Given** the identities of tenant `acme` and of instance `acme`, **When** a database is made from each, **Then** the two differ.

### Edge Cases

- **Zero as a value** is valid for all three types.
- **The largest and smallest 64-bit values** are carried unchanged; only the sign decides validity.
- **A label on a stream that declares none** is undeclared, so it resolves to `other`.
- **An empty label value in `With` or `URN`** is undeclared, so it resolves to `other`.
- **More than one label value in `URN`** names no declared label, so it resolves to `other`.
- **A label that looks like a URN**, such as `urn:a:b`, is refused as a declaration and resolves to `other` as a value. Neither panics.
- **Labels are case-sensitive**: `Query` is not `query`.
- **Several mistakes in one schema**: the error reports the first one in the order of the streams.
- **A schema without streams** is valid and holds nothing.
- **A missing (nil) stream** passed to a schema is refused with an error that gives its position, because it has no name.
- **The URN of a stream without a usable name** is empty; asking for it does not panic.
- **An empty identity passed to `DB`** gives the zero `Database`, which means no database.
- **An identity whose Go type gives no usable name**, such as one of `[]string` or of a generic type, also gives the zero `Database`. `DB` does not panic.
- **A declaration written without its constructor** (the zero value of a stream type) has the number zero, so a schema refuses it. Nothing it is asked for panics.
- **A selection written without `With`** (the zero value of a selection type) has no stream: its samples are invalid and have an empty URN.
- **The caller changes a list** of labels or streams after passing it: the declaration and the schema are not affected.
- **A number reused from an earlier release** cannot be detected, because a schema sees only the present declarations.

## Requirements *(mandatory)*

### Functional Requirements

**Module**

- **FR-001**: The repository MUST provide the Go module `github.com/fogfish/unwatch`, and everything in this feature MUST be in its root package ([arch.packages]).

**Declaration**

- **FR-002**: Developers MUST be able to declare a `Counter`, a `Gauge` and a `Histogram`, each bound to a namespace type and a stream type, with a number. A gauge and a histogram also take a unit; a counter counts items unless a unit is given in a further step.
- **FR-003**: The units MUST cover those that [model.stream-types] names: items, bytes, milliseconds, microseconds and per mille.
- **FR-004**: Developers MUST be able to add labels to any stream, and a heartbeat to a gauge, as steps on the declaration ([schema.streams]). Each step MUST return a new declaration and leave the original unchanged. Adding labels again MUST append them.
- **FR-005**: A wrong namespace, stream name, or operation for a stream type MUST be a compile error: `Add` exists only on counters, `Observe` only on gauges and histograms, a heartbeat only on gauges.
- **FR-006**: A declaration MUST NOT fail or panic, whatever its values; mistakes are reported when the schema is built. This includes a declaration or a selection written without its constructor, as the zero value of its type.

**Identity**

- **FR-007**: The URN of a stream MUST be `urn:{namespace}:{stream}`, and that of a label value `urn:{namespace}:{stream}:{label}`, as typed `gold` URNs.
- **FR-008**: An undeclared label value MUST resolve to `other`, in URNs and in samples.
- **FR-009**: `other` MUST have label index 0, and declared labels MUST have 1, 2, 3 and so on in the order of declaration.

**Schema**

- **FR-010**: Developers MUST be able to collect streams of all types into one schema, which writers and readers receive as an ordinary value. There MUST NOT be a global registry of streams.
- **FR-011**: Building a schema MUST return an error for each of the seven mistakes listed in [schema.streams]: a number that is not positive, a duplicate number, a duplicate URN, a duplicate label, a label that is not allowed, a negative heartbeat, and a Go type without a usable name.
- **FR-012**: Each of these errors MUST name the stream by its URN and state the reason. A stream without a usable name has no URN, so its error MUST give its position and number. For two conflicting streams it MUST name both.
- **FR-013**: A schema MUST let its user read the streams in the order given, each with its URN, number, type, unit, labels with their indexes, and heartbeat.
- **FR-014**: A schema and a declaration MUST be unchangeable once made, and safe for concurrent use.

**Samples and databases**

- **FR-015**: `Add` and `Observe` MUST make a sample from a 64-bit integer in the declared unit, without converting it. `With` MUST select a label value first.
- **FR-016**: A sample MUST let its user read its URN, its value and whether it is valid. Making a sample MUST NOT have any other effect.
- **FR-017**: A negative value on a counter or a histogram MUST make an invalid sample, and MUST NOT be replaced by zero ([model.stream-types]).
- **FR-018**: `DB` MUST make an opaque `Database` from any `gold` identity. Databases MUST be comparable, and equal only when their identities, including the kind, are equal. An identity that is empty, or whose kind has no usable name, MUST give the zero `Database`, without a panic.

**Out of scope**: recording, aggregation and encoding of samples; dropping and counting invalid samples, which belongs to recording; the slog attributes; the OpenTelemetry mapping; binding a database to a request.

### Key Entities

- **Stream**: one declared metric. It has a URN, a positive number, a type, a unit, labels and, for a gauge, a heartbeat.
- **Label**: one of a small declared set of values of a stream, with a fixed index. Each value is a stream of its own.
- **Schema**: the checked collection of an application's streams, shared by its writers and readers.
- **Sample**: one value of one stream or label value, valid or invalid.
- **Database**: the opaque name of the place where samples are kept, chosen by the application.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: The declarations of [schema.streams] can be copied from the documentation into an application and work without a change.
- **SC-002**: All seven kinds of mistake in a schema are refused before any data is written, and each error is enough to find the stream to correct.
- **SC-003**: Appending labels changes the index of none of the existing ones, for any number of labels.
- **SC-004**: No input that a developer can pass to a declaration, a label, a sample, a schema or a database makes the application crash.
- **SC-005**: Every acceptance scenario above has a passing test, and `task check` passes.

## Assumptions

**Decided by the maintainer** (questions.md, round 1)

- The declarations use the builder shape, so [schema.streams] is amended, and "the declarations of [schema.streams] compile" refers to the amended block. The answer also values a variadic experience when a stream is created; this is read as the variadic `Labels("query", "mutate")` step, not as option parameters, because the answer selects option A.
- The library itself is configured by a config struct. This feature has no such configuration.
- `gold` is a given dependency. Principle VII still asks for a record, so this feature adds an ADR that documents the decision, together with the builder shape of the declarations (Principle I).

**Decided by the amendments of this feature**

- `other` takes index 0. It is the only position that never moves when labels are appended, and it leaves 1 to the first declared label, as [example.segment] requires.
- A schema is an explicit value from `NewSchema`, built by code that writers and readers share. A global registry would be mutable package state, which Principle X forbids. A variant that panics instead of returning an error is left out until it is needed.
- A negative value on a counter or a histogram makes an invalid sample. An error return would burden every call, a panic would break the application, and a zero would falsify the count of a histogram.

**Chosen as conservative defaults**

- Two streams with one URN are refused, although the issue lists only duplicate numbers, because the URN is the identity everywhere outside a segment.
- A Go type without a usable name is refused, because `gold` panics on it and FR-006 and SC-004 forbid a crash. Found while planning; [schema.streams] is amended accordingly.
- Reserved or malformed labels are refused, because `other` would be ambiguous and `:` separates the parts of a URN.
- A sample without a label on a stream that declares labels belongs to the stream itself. [example.segment] encodes a cell without a label separately, and [adapter.slog] records `latency` this way.
- A gauge uses `Observe`, because `Add` suggests an increment.
- A counter may need a unit other than items, since [model.stream-types] counts bytes with one. It is a step, so that `Counter[Gateway, Requests](1)` stays as written.
- An elapsed time is passed as an integer in the declared unit. The examples of [write.binding] and [adapter.slog] do not show the type of `elapsed`.
- The error contract, meaning which errors are exported for matching, is designed in the plan.
- ARCHITECTURE.md has no glossary, which Principle II requires. The plan adds the terms of this feature through an amendment.
- The zero values of the exported types must not panic, because a consumer can construct them and Principle IX forbids it. A zero declaration keeps the URN and stream type of its Go types and has the number zero; a zero selection has no stream. Found by the analysis of the artifacts.
- `DB` has no error result, so a kind without a usable name gives the zero `Database`, as an empty identity does. A usable name is judged as for streams: not empty and without `:`. It also keeps two unnamed kinds from sharing one database. Found by the analysis of the artifacts.

**Decided while writing the tasks**

- The request for tasks asks that every "Not yet" item return a typed "not implemented" error naming the capability. No function of this feature could be asked to record, aggregate, encode, or map to slog or OpenTelemetry. Adding such functions would extend the public API beyond the issue and fix the shape that later issues design. So no error and no stub is added: each capability stays absent and is named as not implemented in the documentation.
- The text values of the constants are `item`, `byte`, `ms`, `us` and `permille` for units, and `counter`, `gauge` and `histogram` for stream types. No block fixes them.

- A stream in a schema never reports an empty unit: one declared without a unit, or with `""`, reports `Item`, the documented meaning of the zero value. Settled while checking the API contract.

**Decided in the review of pull request 3, round 1**

- "const + atoi" in comment V1-02 is read as a `const` block with `iota`, because `atoi` converts text to a number and declares no constant. [schema.streams] is amended so that its declarations show this form; the other examples follow it. The numbers and URNs of the scenarios do not change.
- The license header of comment V1-01 is a legal notice and not commentary on code, so it is read as compatible with the rule of Principle IV against inline and block comments. It stays apart from the package clause by a blank line, so that it is not taken as GoDoc.

**Found, but not changed here**

- [write.binding] passes the default database as an option, `unwatch.DefaultDatabase(db)`. The maintainer's answer makes it a config field; the issue that builds the Recorder must amend that block.
