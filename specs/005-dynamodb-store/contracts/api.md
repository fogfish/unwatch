# Contract: Public API of the Store

Only additions; nothing existing changes. The checks and their order are in [data-model.md](../data-model.md).

## Package `github.com/fogfish/unwatch`

```go
// Store keeps segments and returns them by database, archive and time.
type Store interface {
	Append(ctx context.Context, key PageKey, id SegmentID, segment []byte) (size int, err error)
	Range(ctx context.Context, db Database, archive int, from, to time.Time) iter.Seq2[Chunk, error]
}

// Key returns the key of a chunk of the page, with the expiry of the page.
func (Slot) Key(db Database, chunk int) (PageKey, error)

// PageKey is where a segment is written.
type PageKey struct{ /* unexported */ }

func (PageKey) Database() Database
func (PageKey) SortKey() string
func (PageKey) Expiry() time.Time

// SegmentID is the name of a segment inside its chunk.
type SegmentID struct{ /* unexported */ }

func NewSegmentID(text string) (SegmentID, error)
func (SegmentID) String() string

// Chunk is one stored part of a page.
type Chunk struct{ /* unexported */ }

func NewChunk(sortKey string, expiry time.Time, segments map[SegmentID][]byte) (Chunk, error)
func (Chunk) SortKey() string
func (Chunk) Archive() int
func (Chunk) Page() int64
func (Chunk) Number() int
func (Chunk) Expiry() time.Time
func (Chunk) Segments() iter.Seq2[SegmentID, []byte] // in the order of the ids

// String returns the name under which the data of the database is stored.
func (Database) String() string

const ErrInvalidKey     = faults.Type("invalid key")
const ErrMalformedChunk = faults.Type("malformed chunk")
```

## Package `github.com/fogfish/unwatch/store/ddb`

```go
// Store keeps segments in one DynamoDB table. It implements unwatch.Store.
type Store struct{ /* unexported */ }

// New returns the store of a table. DynamoDB is the client interface of
// github.com/fogfish/dynamo/v4/service/ddb; *dynamodb.Client of the AWS SDK
// implements it.
func New(client DynamoDB, table string, config unwatch.Config) (*Store, error)

func (*Store) Append(ctx context.Context, key unwatch.PageKey, id unwatch.SegmentID, segment []byte) (int, error)
func (*Store) Range(ctx context.Context, db unwatch.Database, archive int, from, to time.Time) iter.Seq2[unwatch.Chunk, error]
```

`DynamoDB` stands for the imported interface; the package declares none of its own.

## What every `Store` guarantees

- **Append** sets the segment under its id and the expiry of the chunk. The same id again leaves one segment. It returns the size of the whole item after the write.
- **Range** yields the chunks of the pages from the one that holds `from` to the one that holds `to`, both included, in the order of their sort keys. No chunks is no error. An error is yielded once, with the zero `Chunk`, and ends the sequence. Each iteration reads anew.
- **Errors** are matched with `errors.Is`:

  | Operation | Errors |
  | --- | --- |
  | `Append` | `ErrInvalidKey`, `ErrMalformedSegment`, `ErrMalformedChunk`, the error of the context, the cause of a failed request |
  | `Range` | `ErrInvalidKey`, `ErrInvalidConfig`, `ErrOutOfRange`, `ErrMalformedChunk`, the error of the context, the cause of a failed request |

  With `ErrMalformedChunk`, `Append` has written the segment, but the item also holds something foreign. After any other failed request the segment may have been written. Repeating the same call is safe.
- **Concurrency**: a store is safe for concurrent use. `PageKey` and `SegmentID` are immutable values.
- **Ownership**: a store does not keep the bytes given to `Append`. The bytes of a yielded chunk belong to the caller, and a `Chunk` is safe to share while nobody changes them. `NewChunk` keeps the map and the bytes that it is given.
- **Error texts** hold neither the bytes of a segment nor the name of the database. An error of the client is passed on as it is.
- **No panic** on any argument, zero values included, or on any stored item.

## What `ddb.Store` guarantees in addition

- `Append` is one `UpdateItem` without a condition and without a read before it. `Range` is one `Query` for each result page of at most 100 chunks, with eventually consistent reads.
- It reads no environment and no credentials, and starts no goroutine. Retries and timeouts are those of the client.
- `New` makes it. `Append` of a zero `Store` returns `ErrInvalidConfig`, and its `Range` yields it for every archive.
- The table has the hash key `db` and the sort key `page`, both text. The expiry is in `t`. The package neither creates the table nor switches on its TTL.

## Permanence

The attribute names, the sort key and the name of the database are a stored format. They do not change within a major version.
