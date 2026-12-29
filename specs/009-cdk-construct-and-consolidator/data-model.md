# Data Model: CDK Construct and Consolidator

The signatures are in [contracts/api.md](contracts/api.md), and the resources in [contracts/infrastructure.md](contracts/infrastructure.md).

## The stored item

| Attribute | Type | Value | Change |
| --- | --- | --- | --- |
| `prefix` | S | database | was `db` |
| `suffix` | S | archive, page number, chunk: 8 characters | was `page` |
| `t` | N | expiry in Unix seconds | none |
| segment id, 7 or 8 characters | B | segment | none |

**Size**: the lengths of all names and values, where the expiry counts as before. The item of [example.item] has 81 bytes: `prefix` 6 + `tenant:acme` 11 + `suffix` 6 + 8 + `t` 1 + 6 + segment id 8 + segment 35. Each further segment of that size adds 43, so 22 of them fit in 1 KB.

## Serialised settings

| Variable | Content | Example |
| --- | --- | --- |
| `UNWATCH_TABLE` | name of the table | `unwatch` |
| `UNWATCH_ARCHIVES` | archives, finest first | `0:60:3600:172800,1:900:14400:2764800,2:14400:86400:34560000` |
| `UNWATCH_SCHEMA` | number and type of each stream, in the order of the schema | `1c,2c,3h,4g` |

```text
archives = archive *( "," archive )
archive  = id ":" step ":" page ":" retention      ; decimal, the last three in seconds
schema   = stream *( "," stream )
stream   = number ( "c" / "g" / "h" )              ; counter, gauge, histogram
```

Rules of the readers:

- The text is exactly what the writer gives for the value that was read. So there are no signs, spaces or leading zeros, and no number overflows.
- Archives satisfy the rules of [config.retention] that concern archives. `LateLimit` is not part of the text and is not checked.
- A schema has at least one stream; its numbers are positive and unique. The schema that is read has no URNs, units, labels or heartbeats, so it serves `Encode` and `Decode`.
- They are read by the consolidator of the same release only and are no stored format.

## Name of a database

`NewDatabase` accepts a kind and an identity, both not empty, separated by the first `:`. Every name that `DB` makes has this form, and `NewDatabase(db.String())` equals `db`.

## What becomes of a record

The checks run in this order, and the first that applies decides.

| Record | Outcome |
| --- | --- |
| not `REMOVE`, or not by `Service` / `dynamodb.amazonaws.com` | ignored |
| no sort key in its keys | failed |
| sort key names the coarsest archive | ignored |
| sort key names an archive that is not configured | failed |
| no old image, or one that the rules of the store refuse, or with another sort key than its keys | failed |
| a database name that `NewDatabase` refuses | failed |
| a segment that `Schema.Decode` refuses, an unknown stream included | failed |
| the context has ended, or an append fails | failed |
| all target pages are written | done |

**Failed** means: one entry in the response with the sequence number of the record, and one line in the log. A record without a sequence number gives an empty identifier, which Lambda takes as a failure of the whole batch, so it is not lost either.

Handling never stops at a failed record. It ends 1 s before the deadline of the invocation, and the records that are left fail.

## From a source chunk to its target chunks

Let `S` be the archive of the chunk and `T` the next one in the list.

1. The source page starts at page number × `S.Page`.
2. Each segment is decoded with that start and `S.Step`, and all are merged.
3. The rows are coarsened to `T.Step`.
4. The target pages are the distinct pages of `T` that hold a row. By [config.retention] a row never crosses the border of a page.
5. For each target page, in ascending order, one append:

| Part | Value |
| --- | --- |
| database | that of the item |
| sort key | id of `T`, number of the target page, **chunk number of the source** |
| segment id | sort key of the source without its first character |
| expiry | end of the target page + `T.Retention`, also when that is past |
| segment | the rows of that page |

No step reads the store, uses a clock or a random number. The same record therefore gives the same appends with the same bytes.

**Example**: item `00apgx00` with segment `4k9x02ma` gives one append of 24 bytes to `102od800` under `0apgx00`.

**Example of two pages**: with a source page of 4 h, 08:00–12:00, and a target page of 1 h, rows at 08:15 and 10:30 give two appends, to the pages of 08:00 and of 10:00, under the same segment id. The pages of 09:00 and 11:00 are not written.

**Size of a target chunk.** Its number is that of the source, so the item may exceed 1 KB when several source pages share a target page. Its updates then cost more than one write unit. Choosing another chunk would need a read, and a repeat could choose differently and count twice.

## Life of a source chunk

```text
stored ─► expired ─► deleted by TTL ─► record in the stream ─► consolidated
                                              │
                                              ├─ failed ─► repeated, at most 10 times and up to 12 h
                                              └─ given up ─► failure bucket (alarm, if asked for)
```

## Settings of the construct

| `Props` | Zero value | Effect |
| --- | --- | --- |
| `Config` | default configuration | archives of the filter and of the settings; the other fields are only checked |
| `TableName` | named by CloudFormation | |
| `RemovalPolicy` | `RETAIN` | of the table and the failure bucket |
| `Alarm` | no alarm, no `EventCount` metrics | |

With one archive there is only the table. `Alarm` returns nil then, whatever `Props.Alarm` is.

`New` checks `Props` before it creates anything, and returns `unwatch.ErrInvalidConfig` with the name of the field:

| Field | Accepted |
| --- | --- |
| `TableName` | empty; a CDK token; or 3 to 255 characters of `A-Z`, `a-z`, `0-9`, `_`, `-` and `.` |
| `RemovalPolicy` | zero, `DESTROY`, `RETAIN` or `RETAIN_ON_UPDATE_OR_DELETE`; not `SNAPSHOT` |
