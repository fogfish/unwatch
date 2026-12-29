# Data Model: DynamoDB Store

## Values of the root package

| Type | Fields (unexported) | Made by | Zero value |
| --- | --- | --- | --- |
| `PageKey` | database, sort key, expiry in Unix seconds | `Slot.Key` | refused by `Append` |
| `SegmentID` | text | `NewSegmentID` | refused by `Append` |
| `Chunk` | sort key, archive, page number, chunk number, expiry, segments by id | `NewChunk` | no segments; never yielded |

`PageKey` and `SegmentID` are comparable. The expiry is not a part of the identity of a stored chunk: two keys that differ only in it address the same item.

## The stored item

| Attribute | Type | Content | Size in bytes |
| --- | --- | --- | --- |
| `db` | S | `Database.String()` | 2 + its length |
| `page` | S | sort key, 8 characters | 4 + 8 |
| `t` | N | expiry, Unix seconds | 1 + (digits + 1) / 2, rounded down, + 1 |
| segment id | B | segment | length of the id + length of the segment |

The size is the sum of the last column. [example.item] has 13 + 12 + 7 + 43 = 75.

## Checks and their order

**`Slot.Key(db, chunk)`**

1. The database is not zero: `ErrInvalidKey`.
2. The slot was made by `Archive.At`, so its expiry is after the epoch: `ErrInvalidKey`.
3. The chunk is from 0 to 1295: `ErrOutOfRange`, from `SortKey`.

**`NewSegmentID(text)`**: 7 or 8 characters, each of `0-9a-z`: `ErrInvalidKey`.

**`NewChunk(sortKey, expiry, segments)`**, all `ErrMalformedChunk`, with the sort key in the text:

1. The sort key has 8 characters of `0-9a-z`. The text of a wrong one is quoted and cut to 16 bytes.
2. The expiry is after the Unix epoch.
3. There is at least one segment, no id is zero, and no segment is empty.

**`ddb.New(client, table, config)`**: client not nil, table not empty, both `ErrInvalidConfig`; then `Config.Resolve`.

**`Append(ctx, key, id, segment)`**, before any request:

1. Key not zero, id not zero: `ErrInvalidKey`.
2. Segment not empty: `ErrMalformedSegment`.
3. The context is not done: its error.
4. The store is made by `ddb.New`: `ErrInvalidConfig`.

**`Range(ctx, db, archive, from, to)`**, when iteration starts and before any request:

1. Database not zero: `ErrInvalidKey`.
2. The archive id is configured: `ErrInvalidConfig`, with `archive N`.
3. `from` and `to` have a slot: `ErrOutOfRange`.
4. `from` is after `to`: nothing is yielded.
5. The context is not done: its error. This check is repeated before each request.

**Decoding an item** in `store/ddb`, all `ErrMalformedChunk`:

1. `db` and `page` are of type S, and `db` is the requested database.
2. `t` is of type N and a decimal whole number that fits into an `int64`.
3. Every other attribute is of type B, with a name that `NewSegmentID` accepts.
4. `NewChunk` accepts the parts.

## Operations

**Append** in `store/ddb`

```text
check ─► item{db, page, t, id: segment} ─► Update ─► decode the returned item ─► size
```

**Range** in `store/ddb`

```text
check ─► first, last = page prefixes of from, to
      ─► MatchKey(db, archive; cursor = first or the last cursor, limit = 100)
           for each item: page prefix > last ─► end
                          decode fails       ─► yield the error, end
                          otherwise          ─► yield the chunk; end if the caller stops
      ─► no cursor returned ─► end, else repeat
```

The comparison with `last` uses the first 6 characters of the raw `page` attribute, before the item is decoded. An item whose `page` is not a text of at least 6 characters is decoded, and so refused.

**The in-memory store** maps database and sort key to an expiry and segments, under a mutex. `Append` replaces the expiry and the segment of that id. `Range` copies the matching chunks under the lock, in key order, then yields them without it.

## Conformance suite

Each case opens an empty store with the default archives.

| Case | Scenarios of spec.md |
| --- | --- |
| the example item and its sizes, 75 and 118 | 1.2, 1.3 |
| the same segment twice | 1.4 |
| the same key with a later expiry | edge case |
| several pages and chunks in key order, bytes unchanged | 2.1 |
| both end pages included, neighbours not | 2.2 |
| nothing in range; `from` after `to` | 2.4 |
| another archive and another database | 2.5 |
| the caller stops early; the sequence is iterated twice | 2.7 |
| changed bytes after `Append` and after `Range` | 3.4 |
| concurrent appends to one chunk | 3.3 |
| each refused argument, and a cancelled context | edge cases |
| property: any appends and any range give the chunks of a simple model | SC-004 |

Requests, result pages, failures of the client and foreign items are tested in `store/ddb` only: scenarios 1.1, 1.5, 2.1, 2.3, 2.6 and 2.7.
