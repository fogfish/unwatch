# Contract: Additions to the public API of `github.com/fogfish/unwatch`

This is everything the feature exports. The contracts of [F0001](../../001-schema-and-stream-identity/contracts/api.md) and [F0002](../../002-rows-aggregation/contracts/api.md) do not change.

```go
func (Schema) Encode(rows *Rows, page time.Time) ([]byte, error)
func (Schema) Decode(segment []byte, page time.Time, step time.Duration) (*Rows, error)

const ErrUnknownVersion   = faults.Type("unknown segment version")
const ErrUnknownStream    = faults.Type("unknown stream")
const ErrMalformedSegment = faults.Type("malformed segment")
const ErrInvalidPage      = faults.Type("invalid page")
```

## Both methods

- `page` is the start of the page. It is not stored, so both calls need the same one. Any time zone will do.
- They do not change or keep their arguments. The caller owns the result.
- They do not panic, also not for nil `Rows`, an empty segment or the zero `Schema`.
- `Schema` stays safe for concurrent use. `Rows` must not be changed while they are encoded.
- With an error, the other result is nil.

## Encode

Returns one segment of version 1 with all cells of `rows`. Equal rows give equal bytes. The caller splits rows by page first: `Encode` does not know where the page ends.

| Error | When | The error text contains |
| --- | --- | --- |
| `ErrInvalidStep` | `rows` is nil or zero | the step |
| `ErrInvalidPage` | `page` is not a multiple of the step since the Unix epoch; `rows` has no cells; a row starts before `page`, or more than about 292 years after it | the page start, and the step or the row |
| `ErrUnknownStream` | the schema has no stream with the number and type of a cell | the number and the type |

A label index that the schema does not know is written as it is.

## Decode

Returns new `Rows` of the given step, ready for `Merge` and `Coarsen`. The input is untrusted: memory and time are bounded by its length, so the caller limits both by the length it accepts.

| Error | When | The error text contains |
| --- | --- | --- |
| `ErrInvalidStep` | `step` is not positive | the step |
| `ErrInvalidPage` | `page` is not a multiple of the step since the Unix epoch | the page start and the step |
| `ErrUnknownVersion` | the version is not 1 | the version |
| `ErrUnknownStream` | the schema has no stream with a number in the segment | the number and the position |
| `ErrMalformedSegment` | anything else that `Encode` does not write | the position in bytes and the reason |

- A segment is read completely or not at all.
- A label index that the schema does not know is kept: `Cell.Label` returns it, although `Stream.Labels` has no such position.
- A wrong page start, step or stream type is not detected in general.
