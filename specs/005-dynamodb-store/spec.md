# Feature Specification: DynamoDB Store

**Feature Branch**: `005-dynamodb-store`

**Created**: 2026-12-29

**Status**: Draft

**Input**: Issue F0005, "DynamoDB store": segments are kept in DynamoDB at about one write unit each, behind a port that another store can implement.

**Normative source**: [storage.port], amended by this feature; [storage.dynamodb], [storage.page], [storage.chunk], [example.item] and [arch.packages]. Where this document and a block differ, the block wins.

The users of this feature are the parts of Unwatch that write or read segments (the Recorder, the aggregator, the Consolidator and the Reader), the Go developers who connect Unwatch to their DynamoDB table, and those who implement another store.

## User Scenarios & Testing *(mandatory)*

"The example item" is that of [example.item]: database `tenant:acme`, archive 0, the page that starts on 2026-12-28 at 09:00 UTC, chunk 0, sort key `00apgx00`, expiry 1798624800. "The default archives" are the three of [storage.archives].

### User Story 1 - Append a segment for one write unit (Priority: P1)

A writer has a segment and the key of a page. It appends the segment with a single request, may safely repeat it, and learns how large the item has become, so that it can move to the next chunk before writes get more expensive.

**Why this priority**: Without it nothing is stored. The single unconditional write is what keeps the cost at about one unit, and the repeatable write is what makes a retry safe.

**Independent Test**: Append segments through a stubbed DynamoDB client, and check the requests it received and the sizes returned.

**Acceptance Scenarios**:

1. **Given** a stubbed DynamoDB client, **When** a segment is appended to the example item, **Then** the client receives exactly one request, an `UpdateItem` with the key `tenant:acme` and `00apgx00`, which sets the segment under its id and `t` to 1798624800, and has no condition.
2. **Given** an empty chunk, **When** a segment of 35 bytes with the id `4k9x02ma` is appended to the example item, **Then** the reported size is 75 bytes, as in [example.item].
3. **Given** the chunk of scenario 2, **When** a second segment of 35 bytes with the id `b71qzz0e` is appended, **Then** the reported size is 118 bytes, and the chunk holds both segments.
4. **Given** a chunk that holds a segment, **When** the same segment is appended again under the same id, **Then** the chunk holds it once, and the reported size is unchanged.
5. **Given** a client that fails, **When** a segment is appended, **Then** the caller receives an error from which the cause can still be matched.

---

### User Story 2 - Read the chunks of a time range (Priority: P1)

A reader asks for one archive of one database between two times. It receives every chunk of the pages in that range, in key order, without knowing how many chunks a page has.

**Why this priority**: Stored segments have no value until they are read, and a chunk that is missed makes a result wrong without a sign of it.

**Independent Test**: Read a range from a stubbed client that splits its answer over several result pages, and compare the chunks with the expected list.

**Acceptance Scenarios**:

1. **Given** pages with one and with several chunks, and a client that returns them over several result pages, **When** a range over them is read, **Then** every chunk of these pages is yielded once, in key order, with all its segments byte for byte as they were appended.
2. **Given** pages before, in and after a range, **When** the range is read, **Then** the chunks of the page that holds `from` and of the page that holds `to` are included, and nothing before the first or after the second is yielded.
3. **Given** a chunk after `to` in the same result page as chunks in the range, **When** the range is read, **Then** reading ends at that chunk, and no further result page is requested.
4. **Given** a database without chunks in the range, **When** the range is read, **Then** nothing is yielded and there is no error.
5. **Given** chunks of another archive and of another database at the same times, **When** a range is read, **Then** none of them is yielded.
6. **Given** a client that fails on the second result page, **When** the range is read, **Then** the chunks of the first are yielded, then the error once, and then the sequence ends.
7. **Given** a reader that stops after the first chunk, **When** more result pages exist, **Then** no more are requested.

---

### User Story 3 - Exchange the store (Priority: P2)

A developer of Unwatch tests a writer or a reader against a store in memory, or implements a store on another technology. One suite of tests tells whether a store behaves as the port promises.

**Why this priority**: Later features depend on it for their tests, but segments are stored and read without it.

**Independent Test**: Run the conformance suite against both stores.

**Acceptance Scenarios**:

1. **Given** the in-memory store and the DynamoDB store on a stubbed client, **When** the same conformance suite runs against each, **Then** both pass it without a case made for one of them.
2. **Given** the same appends to both stores, **When** the reported sizes and the chunks of a range are compared, **Then** they are equal.
3. **Given** many goroutines that append different segments to one chunk of the in-memory store, **When** all have finished, **Then** the chunk holds every segment.
4. **Given** a segment that was appended to or read from the in-memory store, **When** the caller changes its bytes, **Then** the stored segment is unchanged.

### Edge Cases

- **A segment id that is not 7 or 8 characters of `0-9a-z`** is refused with a typed error, before any request. This also keeps an id from overwriting `db`, `page` or `t`.
- **A key without a database, or a chunk below 0 or above 1295**, is refused with a typed error, before any request. So is an empty segment, which no encoder writes.
- **An archive that the store does not know, or a time before 1970 or after the last page number**, makes a range yield one typed error, without a request.
- **`from` after `to`** is an empty range: nothing is yielded, without a request or an error. When both are in one page, that page is read only if `from` is not after `to`.
- **`to` exactly at the start of a page** includes that page.
- **An expired chunk that is not yet deleted** is yielded like any other, because deletion may be late ([storage.consolidation]).
- **A chunk written again after a change of retention** gets the new expiry ([storage.port]).
- **An item that this store does not write**, such as one with a damaged sort key, without an expiry, or with an attribute that is no segment, gives a typed error that names the item's key. It is never skipped silently, and never causes a panic.
- **A cancelled context** ends both operations with an error that matches the reason of the cancellation.

## Requirements *(mandatory)*

### Functional Requirements

**Port**

- **FR-001**: The root package MUST provide the `Store` port with the two operations of [storage.port], and the types `PageKey`, `SegmentID` and `Chunk` that they use.
- **FR-002**: A page key MUST carry the database, the page of an archive, the chunk number and the expiry of the page. Page and expiry MUST come from the same slot, so that a caller cannot give an expiry of another page.
- **FR-003**: A segment id MUST consist of 7 or 8 characters of `0-9a-z` ([storage.page], [storage.dynamodb]).
- **FR-004**: A chunk that was read MUST tell its archive, page number, chunk number and expiry, and each of its segments with its id.

**Append**

- **FR-005**: `Append` MUST write with exactly one unconditional update, which sets the segment under its id and the expiry in Unix seconds, and MUST NOT read first.
- **FR-006**: `Append` MUST be idempotent: the same id in the same chunk leaves one segment.
- **FR-007**: `Append` MUST report the size of the whole item after the write: the lengths of all attribute names and values, counted as in [example.item]. The DynamoDB store MUST calculate it from the item that the update returns, without a further request.

**Range**

- **FR-008**: `Range` MUST yield every existing chunk of the pages from the one that holds `from` to the one that holds `to`, both included, in the order of their sort keys, and no other chunk.
- **FR-009**: `Range` MUST read a contiguous range of keys inside one database, over as many result pages as needed, and MUST NOT request a result page after a key beyond the range has been seen or after the caller has stopped.
- **FR-010**: `Range` without chunks MUST yield nothing, and no error. After an error it MUST yield nothing more.

**Stores**

- **FR-011**: The DynamoDB store MUST be the package `unwatch/store/ddb` in the module of the library, built on `github.com/fogfish/dynamo/v4` ([storage.dynamodb], [arch.packages]). The names of its key attributes MUST be `db` and `page`, and that of the expiry `t`.
- **FR-012**: The caller MUST supply the DynamoDB client, the table and the archives. The store MUST NOT read the environment or credentials.
- **FR-013**: An in-memory store MUST be available to the tests of this and of later features, behave as the port says, and report the same sizes as the DynamoDB store.
- **FR-014**: The root package MUST NOT import `dynamo/v4` or the AWS SDK, directly or through another package.

**Contract and evidence**

- **FR-015**: Callers MUST be able to match each typed error, and the cause of a failed request, without its text. No input or stored item may cause a panic. Error texts MUST NOT contain the bytes of a segment.
- **FR-016**: Both stores MUST be safe for concurrent use, and neither may keep or share the bytes of a segment with a caller.
- **FR-017**: One conformance suite MUST run against both stores. No test may need AWS access, credentials or a network.
- **FR-018**: The decoding of a stored item MUST have a fuzz test, because its content is untrusted.
- **FR-019**: This feature MUST add an accepted ADR that records the decision of the maintainer on the DynamoDB and AWS SDK dependencies, before the dependency is added.

**Out of scope**: creating the table and its TTL, which the CDK construct does; the Consolidator; a store without TTL events, and the scheduled job it needs; choosing the chunk and moving to the next one when the size approaches 1 KB; calculating a segment id; decoding segments into rows; retries beyond those of the client that the caller supplies.

### Key Entities

- **Store**: keeps segments and returns them by database, archive and time.
- **Page key**: where a segment is written: database, page of an archive and chunk number, with the expiry of the page.
- **Segment id**: the name of a segment inside its chunk, fixed before the first attempt to write it.
- **Chunk**: one stored item: a numbered part of a page, with its expiry and its segments.
- **Size**: the bytes of a chunk as stored, on which the price of the next write depends.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Storing a segment takes one request, and one write unit while the chunk stays within 1 KB.
- **SC-002**: The published example item is reproduced exactly: key, expiry and the size of 75 bytes, and 43 bytes more for each further segment of 35 bytes.
- **SC-003**: Repeating any write any number of times leaves the stored data as after the first.
- **SC-004**: In all generated cases, a range returns exactly the chunks of its pages, in order, for any split into result pages.
- **SC-005**: Both stores pass the same conformance suite.
- **SC-006**: A program that uses only the root package compiles no code of a database driver or cloud SDK.
- **SC-007**: Every acceptance scenario above has a passing test, all tests pass without network access, and `task check` passes.

## Assumptions

**Decided by the maintainer** (answer to Q1 in [questions.md](questions.md))

- **The dependencies on DynamoDB and the AWS SDK are essential, and packages are not multiplied for them.** This is read as option A: the library does not graduate, stays a single module, and `store/ddb` is a package of it. The ADR of FR-019 records this as the exception to Principles III and VII of the constitution and to ADR 001.
- **The ADR covers the DynamoDB client and the AWS SDK** in those packages that [arch.packages] places in the root module and that need them. It does not cover the separate modules `unwatch/otel` and `unwatch/iac`, which the answer does not mention.
- **"Using its interface as an adapter"** is read as: `store/ddb` calls the interface of `dynamo/v4` directly, with no further abstraction between them. The `Store` port stays, because the issue and [storage.port] fix it.

**Decided by the amendment of this feature**

- **`Append` receives the expiry in the page key**, and its signature does not change. A further parameter would let a caller combine a page with the expiry of another one. A store that calculates the expiry itself would need the start of the page, which the sort key does not give without the archive.
- **`Range` keeps the archive as a number**, as [storage.port] has it. The page number depends on the page span, so a store is given the archives when it is created.
- **Both ends of a range are included**, by page. A reader selects the rows it needs.

**Chosen as conservative defaults**

- **The three "Not yet" items of the issue get no `not implemented` error.** The task step was asked to return one for each, but the contract has no function or field through which a caller can ask for the creation of the table and its TTL, for the Consolidator or for a store without TTL events, and adding one would extend the public API beyond the issue. Each stays absent and is named as not implemented in GoDoc and README, as `specs/004-configuration-and-page-keys/tasks.md` did for its own such items.
- The size counts the expiry as 6 bytes, which gives the 75 bytes of [example.item]. The plan checks that rule against the documentation of DynamoDB; the published example decides.
- Segment ids are limited to the two lengths that [storage.page] lists. A wider rule can be added later without breaking anyone.
- An unknown attribute in an item is an error, not ignored, because skipping it could hide lost data.
- The in-memory store and the conformance suite are for the tests of this module and are not a public API. They can be published later without breaking anyone.
- The names of constructors, accessors and typed errors are not fixed by the issue. The plan chooses them, reuses the existing typed errors where they fit, and exports only what a scenario needs.
- The plan adds the new terms to [arch.glossary], and the guarantees for untrusted items to [arch.nfr].
- `CLAUDE.md` is not among the tracked files of this repository, so only the constitution was applied.
