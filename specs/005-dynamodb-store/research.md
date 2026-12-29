# Research: DynamoDB Store

The facts about `dynamo/v4` come from the source of v4.0.0, package `service/ddb`. The facts about DynamoDB come from its documentation, read on 2026-12-29.

## R1. How `Append` receives the expiry

- **Decision**: `Slot.Key(db, chunk)` returns a `PageKey` with the database, the sort key and the expiry.
- **Rationale**: a slot has both the page number and the expiry, so they always belong together. The signature of [storage.port] stays.
- **Alternatives**: a further parameter of `Append` can be given the expiry of another page. A store that derives the expiry from the sort key needs the archive for it, and repeats a calculation that the slot has done. A constructor `NewPageKey(db, slot, chunk)` does the same as the method, but is harder to find beside `Slot.SortKey`.

## R2. The types of keys and ids

- **Decision**: `PageKey` and `SegmentID` are comparable structs with unexported fields. `NewSegmentID` accepts 7 or 8 characters of `0-9a-z`.
- **Rationale**: a value is either valid or zero, so a store checks `== PageKey{}` and nothing else. The length rule excludes `db`, `page` and `t`. It also excludes `id`, which `Update` of v4 silently leaves out of the expression.
- **Alternatives**: `type SegmentID string` lets any text be converted, so each store would have to check it. A wider length needs a list of reserved names.

`Slot.Key` refuses the zero `Slot`, whose expiry is the Unix epoch. It is what a caller holds after ignoring an error of `At`. Every slot made by `At` expires later.

## R3. How a store learns the page span

- **Decision**: the constructor takes an `unwatch.Config` and calls `Resolve`.
- **Rationale**: `Range` names the archive by its id, and only the configuration knows its page span. ADR 005 says that later constructors call `Resolve`, so an unchecked archive is never used. Principle IX wants a `Config` passed by value.
- **Alternatives**: `Range(…, archive Archive, …)` changes a signature that [storage.port] fixes. A list of archives would need a second way to validate it.

The bounds need nothing new: `Archive.At` for `from` and `to`, then `Slot.SortKey(0)` without its last two characters.

## R4. The item type

- **Decision**: a struct that holds `map[string]types.AttributeValue`. Its marshaller returns the map, and its unmarshaller keeps the map and never fails. A function of ours decodes the map into a `Chunk`.
- **Rationale**: `match` of v4 decodes a whole result page first, and one failing item discards all of them. A damaged item after `to` would then fail a range that does not contain it, and one inside it would hide the good chunks before it. With raw attributes each item is judged when it is its turn.
- **Alternatives**: decoding inside `UnmarshalDynamoDBAttributeValue` has the problem above. Calling the SDK without v4 contradicts [storage.dynamodb].

Facts that the design relies on:

- `Update` makes one `SET` assignment for each attribute but the keys, with placeholders such as `#__t__`. Without options there is no condition. It asks for `ALL_NEW`.
- `UpdateItem` creates an item that does not exist, and `ALL_NEW` consumes no read capacity.
- `MatchKey` sends `db = … and begins_with(page, …)` with the bare names. Neither `db` nor `page` is a reserved word of DynamoDB.
- `New` of v4 without a client loads the default AWS configuration, which reads the environment. Our `New` refuses a nil client first.
- v4 annotates errors with `faults` and keeps the cause. It uses `Type.New`, which `faults` v0.3.2 still has, although deprecated.
- `ddb.DynamoDB` of v4 has seven methods, and v4 needs all of them. Our `New` takes this interface directly. A smaller one of our own would need a wrapper.

## R5. The cursor before the first page

- **Decision**: the start key is the archive and the page number without the chunk, such as `00apgx`.
- **Rationale**: as text it is after every key of the page before (`00apgwzz`) and before the first key of its own page (`00apgx00`). It begins with the archive, so it stays inside the key condition. It needs no special case for page 0.
- **Alternatives**: chunk `zz` of the page before does not exist for page 0.
- **Open**: the documentation does not say whether the start key must exist or lie inside the key condition. See the assumption in [plan.md](plan.md).

## R6. Result pages and the end of a range

- **Decision**: `Limit` 100, a constant. The store stops at the first key after the last page, without another request.
- **Rationale**: v4 has no upper bound for a key. The limit bounds what is read beyond the end: about 100 KB, or 12.5 read units with eventually consistent reads. Most ranges end now, so nothing lies beyond. A day of archive 0 takes one request at up to four chunks for each page.
- **Alternatives**: a limit calculated from the number of pages is wrong as soon as pages have several chunks. A setting has no scenario that asks for it.

## R7. The size of an item

- **Decision**: the lengths of all names and values. The expiry counts one byte for every two digits, rounded up, plus one: 6 bytes for ten digits.
- **Rationale**: [example.item] gives 75 bytes: 2 + 11 for `db`, 4 + 8 for `page`, 1 + 6 for `t`, 8 + 35 for the segment.
- **Difference to DynamoDB**: its documentation says that zeros at the end of a number are trimmed, and calls its formula approximate. It would count 5 bytes for 1798624800. Ours is never smaller, by at most a few bytes, so a writer changes to the next chunk slightly early rather than late. The published example is normative and decides.

The size is taken from the decoded chunk that the update returned. Decoding refuses unknown attributes, so nothing is left uncounted.

## R8. Where the shared code and the in-memory store live

- **Decision**: `internal/item` for what production code shares, and `internal/storetest` for the in-memory store and the conformance suite. The suite is one function that takes a function to open an empty store.
- **Rationale**: later tickets are in this module and can import both. `internal/storetest` imports `testing`, so no production package may import it. ADR 001 allows `internal/` helpers.
- **Alternatives**: a public `unwatchtest` package is allowed by ADR 001, but no scenario has a user outside the module. Test files of the root package cannot be imported by `store/ddb`.

The in-memory store clones a segment on its way in and out, and copies the matching chunks under its lock before it yields the first. The caller may therefore append while it reads.

## R9. Errors

| Situation | Error | New |
| --- | --- | --- |
| zero database, zero slot, zero page key, wrong or zero segment id | `ErrInvalidKey` | yes |
| a stored item that this store does not write | `ErrMalformedChunk` | yes |
| chunk, or time of a range, without a sort key | `ErrOutOfRange` | no |
| nil client, empty table name, invalid `Config`, archive id not configured | `ErrInvalidConfig` | no |
| `Config` with the sink `Queue` | `ErrNotImplemented` | no |
| empty segment | `ErrMalformedSegment` | no |

A failed request is annotated with an unexported error, and its cause stays matchable. Before each request the store checks the context, so a cancelled one matches `context.Canceled` or `context.DeadlineExceeded` with any client.

## R10. Facts for ADR 006 (Principle VII)

| Concern | `github.com/fogfish/dynamo/v4` | `github.com/aws/aws-sdk-go-v2/service/dynamodb` |
| --- | --- | --- |
| why the standard library is insufficient | it has no client of DynamoDB | the attribute types and the client interface of `dynamo/v4` are those of the SDK |
| version | v4.0.0 of 2026-11-19 | v1.37.1 of 2024-11-18, the version that `dynamo/v4` requires |
| license | MIT | to be read from its `LICENSE` when the ADR is written |
| maintenance | the author of Unwatch | AWS |

The `go.mod` of `dynamo/v4` lists 10 direct modules and 15 indirect ones. Of these, 16 are modules of the AWS SDK, beside `smithy-go` and `go-jmespath`; the rest are `fogfish` modules. `it` and `it/v2` serve its tests. The ADR states what `go mod tidy` really adds.
