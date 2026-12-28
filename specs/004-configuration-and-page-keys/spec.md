# Feature Specification: Configuration and Page Keys

**Feature Branch**: `004-configuration-and-page-keys`

**Created**: 2026-12-28

**Status**: Draft

**Input**: Issue F0004, "Configuration and page keys": freshness and retention are set in one validated place, and any writer or reader derives a storage key from a timestamp alone.

**Normative source**: [config.freshness] and [config.retention], both amended by this feature; [config.overview], [storage.page], [storage.archives], [example.key] and [example.item]. Where this document and a block differ, the block wins.

The users of this feature are the Go developers who configure Unwatch, and the parts of Unwatch that store or read pages: the Recorder, the aggregator, the Consolidator and the Reader.

## User Scenarios & Testing *(mandatory)*

"The default archives" are the three of [storage.archives]: 0 (step 1 minute, page 1 hour, retention 2 days), 1 (15 minutes, 4 hours, 32 days) and 2 (4 hours, 1 day, 400 days). "The example time" is 2026-12-28 09:05:20 UTC, Unix time 1798448720.

### User Story 1 - Derive a storage key from a timestamp (Priority: P1)

A writer or a reader has a timestamp and an archive. It calculates the page, the row and the expiry without asking anyone, and gets the same answer as every other writer and reader.

**Why this priority**: Everything stored is found again only by this calculation, and keys are permanent once written.

**Independent Test**: Calculate the keys of the example time in the default archives and compare them with the published table.

**Acceptance Scenarios**:

1. **Given** the example time and chunk 0, **When** the key is derived in each default archive, **Then** page number, row and sort key are those of [example.key]:

   | Archive | Page number | Row | Sort key |
   | --- | --- | --- | --- |
   | 0 | 499569 | 5 | `00apgx00` |
   | 1 | 124892 | 4 | `102od800` |
   | 2 | 20815 | 2 | `200g2700` |

2. **Given** the example time and archive 0, **When** the expiry is derived, **Then** it is Unix time 1798624800, 2026-12-30 10:00 UTC, as in [example.item].
3. **Given** any two times and one archive, **When** their sort keys are derived with the same chunk, **Then** the keys order as text in the order of the pages that hold the times, and are equal exactly when both times are in one page.
4. **Given** two chunks of one page, **When** their sort keys are derived, **Then** they order as the chunks do, and both come before every key of the next page.
5. **Given** the first and the last nanosecond of a page, **When** keys are derived, **Then** both have the same page number, with the first and the last row of the page; one nanosecond later begins row 0 of the next page.
6. **Given** one instant in two time zones, **When** keys are derived, **Then** they are equal.

---

### User Story 2 - Refuse a configuration that would lose data (Priority: P1)

A developer changes archives or limits. A mistake is refused at start-up, with the archive named, before anything is written.

**Why this priority**: A wrong step or retention destroys history silently, and is noticed only weeks later.

**Independent Test**: Validate the default configuration, then one variant for each rule.

**Acceptance Scenarios**:

1. **Given** the default configuration, **When** it is validated, **Then** it is accepted.
2. **Given** archive 0 with a step of 7 minutes and a page of 1 hour, as the only archive, **When** it is validated, **Then** it is refused by rule 1 of [config.retention], and the error names archive 0.
3. **Given** the default archives with a step of 2 hours and a page of 4 hours in archive 1, **When** it is validated, **Then** it is refused by rule 2, because 2 hours do not divide the page of archive 0, and the error names archive 1.
4. **Given** the default archives with a retention of 32 days in archive 2, equal to that of archive 1, **When** it is validated, **Then** it is refused by rule 3, and the error names archive 2.
5. **Given** the default archives with a page of 2 days in archive 1, equal to the retention of archive 0, **When** it is validated, **Then** it is refused by rule 3, and the error names archive 0.
6. **Given** the default archives and a `LateLimit` of 47 hours, **When** it is validated, **Then** it is refused by rule 4, and the error names archive 0. With 46 hours it is accepted.
7. **Given** `Sink` set to `Queue`, **When** it is validated, **Then** it is refused with a "not implemented" error, which a caller can tell apart from an invalid configuration without reading the text.

---

### User Story 3 - Set only what differs from the defaults (Priority: P2)

A developer starts with an empty configuration and sets one field, such as the flush interval, knowing what every field left out means.

**Why this priority**: It makes the common case short and safe. The other stories work without it when all fields are given.

**Independent Test**: Read the effective settings of an empty configuration and of one with a single field set.

**Acceptance Scenarios**:

1. **Given** `Config{}`, **When** its effective settings are read, **Then** they are: sink `Direct`, `FlushInterval` 60 s, `FlushTimeout` 1 s, `Window` 300 s, `LateLimit` 24 hours and the default archives.
2. **Given** a configuration that sets only `FlushInterval` to 5 minutes, **When** its effective settings are read, **Then** that field is 5 minutes and all others have their defaults.
3. **Given** `FlushInterval` set to `EveryInvocation`, **When** it is validated and its effective settings are read, **Then** it is accepted and stays distinct from both the default and any positive interval.
4. **Given** `FlushInterval` of −1 minute, **When** it is validated, **Then** it is refused, and the error names the field.
5. **Given** effective settings that were read from a configuration, **When** the caller changes the archives in one of the two, **Then** the other is unchanged.

### Edge Cases

- **A time before 1970, or after the last page number** of five base 36 characters, has no key. It is refused with a typed error, and never wraps to the key of another time. The last page number is 60466175.
- **A chunk below 0 or above 1295**, the most that two base 36 characters hold, is refused in the same way.
- **An archive that was not validated**, such as the zero `Archive`, gives a typed error and no panic when a key is derived from it.
- **An empty list of archives** means the default archives. An archive in a list has no defaults: a zero step, page or retention is refused, and the archive is named.
- **One archive alone** is valid when it satisfies rules 1 and 4. Rules 2 and 3 compare neighbours.
- **An archive id outside 0 to 35, or used twice**, is refused, and so is a step, page or retention that is not a positive whole number of seconds, or a page shorter than 1 minute.
- **Archives in the wrong order**, or a step that is not a larger multiple of the step before it, are refused. For example, steps of 4 and 6 minutes with pages of 1 hour satisfy rules 1 and 2, but rows of 4 minutes cannot be folded into rows of 6.
- **A negative `FlushTimeout`, `Window` or `LateLimit`, a `Window` above 300 s, or a sink that does not exist** is refused, and the error names the field. `Window` is checked in direct mode too.
- **Several mistakes at once** are refused; the error names at least one of them. `Sink: Queue` is reported first.

## Requirements *(mandatory)*

### Functional Requirements

**Configuration**

- **FR-001**: The root package MUST provide `Config` and `Archive` with the fields of [config.overview], and the sinks `Direct` and `Queue`.
- **FR-002**: The zero value of every field of `Config` MUST mean its default, and `Config{}` MUST be valid. The defaults MUST be those of [config.overview], and the default archives those of [storage.archives].
- **FR-003**: `EveryInvocation` MUST be the only way to ask for a flush on every invocation, as [config.freshness] says. Every other negative interval MUST be refused.
- **FR-004**: A caller MUST be able to read the effective settings, with each default filled in. They MUST share no data with the configuration they come from.

**Validation**

- **FR-005**: A caller MUST be able to validate a configuration without writing or reading any data.
- **FR-006**: Validation MUST apply to the effective settings, and MUST refuse a violation of rules 1 to 4 of [config.retention] and of the conditions on a single archive in that block.
- **FR-007**: A refusal that concerns an archive MUST name it by its id. For a comparison of two archives, rule 2 names the coarser one; rule 3 names the coarser one when its retention does not grow, and the finer one when its retention does not exceed the next page span. Rule 4 names the finest archive. Any other refusal MUST name the field.
- **FR-008**: Validation MUST refuse `Sink: Queue` with a typed "not implemented" error, distinct from the typed error of an invalid configuration.
- **FR-009**: Validation MUST NOT change, clamp or ignore a value.

**Keys**

- **FR-010**: For an archive and a timestamp, a caller MUST be able to derive the page number, the row, the sort key of a given chunk and the expiry, from those values alone.
- **FR-011**: The page number MUST be `floor(time / page span)` and the row `floor((time mod page span) / step)`, both counted from the Unix epoch ([storage.page]).
- **FR-012**: The sort key MUST be the archive id in 1 character, the page number in 5 and the chunk in 2, each in lower-case base 36 padded with zeros ([example.key]).
- **FR-013**: The expiry MUST be the end of the page plus the retention of the archive, in Unix seconds, and MUST be the same for all times of one page.
- **FR-014**: A time or a chunk that does not fit into the key MUST be refused with a typed error.

**Contract and evidence**

- **FR-015**: Callers MUST be able to match each typed error without its text. No input may cause a panic.
- **FR-016**: Neither validation nor derivation of a key may depend on the present time, the environment or the time zone.
- **FR-017**: Tests on the published table and expiry MUST fix the key format, and a property test MUST cover the order of sort keys, for each default archive.

**Out of scope**: queue mode, and with it rule 5 of [config.retention] and a `Window` of 0; the serialised form of the configuration for the environment variable of [config.source]; read-only archives kept after a change of step or page; parsing a sort key back into its parts; choosing the chunk; storing pages; applying `FlushInterval`, `FlushTimeout` and `LateLimit` to samples.

### Key Entities

- **Configuration**: how fresh the data is, how late a sample may be, where a flush goes, and the archives. It applies to a whole deployment.
- **Archive**: one resolution of the history, with an id, a step, a page span and a retention.
- **Page**: one page span of time in one archive, aligned to the Unix epoch and known by its page number.
- **Row**: one step of time within a page, counted from 0.
- **Chunk**: one numbered part of a page.
- **Sort key**: the text of archive, page number and chunk under which a chunk is stored.
- **Expiry**: the time after which a page may be deleted.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: The published table is reproduced exactly for all three archives, and the published expiry to the second.
- **SC-002**: In all generated cases, sort keys of one archive order as their pages do in time, and two times share a key only when they share a page.
- **SC-003**: Each of rules 1 to 4 has a test in which a configuration that breaks only that rule is refused with the right archive named.
- **SC-004**: An empty configuration works, and a developer changes one setting by writing one field.
- **SC-005**: No configuration that is accepted leads to a present-day timestamp without a key.
- **SC-006**: Every acceptance scenario above has a passing test, and `task check` passes.

## Assumptions

**Decided by the amendments of this feature**

- **A zero `FlushInterval` means the default of 60 s, and the named constant `EveryInvocation` means every invocation.** The constitution (Principle IX) prescribes this form: zero is the default, and a meaningful zero gets an explicit sentinel; pointers are forbidden. Other blocks write "`W` = 0" for it; [config.freshness] now defines that notation, so they stay as they are.
- **Only that constant is accepted, not every negative value.** A negative interval is more likely a mistake in a calculation, and accepting it later would not break anyone.
- **`Window` has the same ambiguity.** Its zero means the default too. No constant for a window of 0 is added, because only queue mode could use it.
- **[config.retention] gains conditions on a single archive**, in addition to the amendment that the issue names. Rules 1 to 4 alone accept archives whose keys cannot be calculated or whose rows cannot be folded into the next archive. The rules keep their text and numbers.

**Chosen as conservative defaults**

- "Sort keys order as their times do" is read by page: two times of one page have the same key.
- The chunk is in base 36, like the other parts of the key. The blocks give its width but not its base.
- Rule 4 is strict: with a retention of 48 hours, a limit of 47 hours is refused. "Shorter" is also strict in rule 3.
- `Window` is validated in direct mode as well, because the constitution forbids ignoring an invalid value.
- The names of the operations and of the typed errors are not fixed by the issue. The plan chooses them and exports only what a scenario needs.
- The plan adds the new terms to [arch.glossary].
- The plan amends the concurrency guarantee of [arch.nfr], which calls every value but `Rows` immutable. `Config` has fields and a list of archives that its owner can change. The library only reads them, so goroutines may share a `Config` while nobody changes it.
- Of what the issue does not do yet, only `Sink: Queue` can be asked for, so it alone returns a "not implemented" error, whose text also names rule 5 of [config.retention]. The serialised form and read-only archives get no function that only refuses: they are named as not implemented in the documentation.
- `CLAUDE.md` does not exist in this repository, so only the constitution was applied.
