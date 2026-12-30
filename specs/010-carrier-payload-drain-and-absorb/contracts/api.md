# Contract: Public API of Carrier Mode

Only additions; no existing signature changes. Rules and their order are in [data-model.md](../data-model.md).

## Package `github.com/fogfish/unwatch`

```go
type Config struct {
	// ... the existing fields

	// PayloadLimit is the greatest length in bytes of a carrier payload that
	// Drain returns and Absorb accepts. The default is 262144.
	PayloadLimit int
}

type Drops struct {
	// ... the existing fields

	// Refused counts payloads that Absorb dropped whole.
	Refused uint64
}

// Drain returns everything that a Recorder in carrier mode holds as one payload
// and leaves it empty. It returns nil if there is nothing to return, and for a
// Recorder with any other sink, whose data stays for its next flush.
func (*Recorder) Drain() []byte

// Absorb merges a payload into the database, so that the next flush sends it
// with the rest. A payload that it cannot use is dropped whole and counted.
func (*Recorder) Absorb(db Database, payload []byte)
```

## Package `github.com/fogfish/unwatch/sink/carrier`

```go
// Sink puts a Recorder into carrier mode. It implements unwatch.Sender and
// sends nothing.
type Sink struct{ /* unexported */ }

// New returns the sink. It needs no store, no credentials and no network.
func New() Sink

// Send delivers nothing: it returns all deliveries, and an error if there are any.
func (Sink) Send(ctx context.Context, deliveries []unwatch.Delivery) (kept []unwatch.Delivery, err error)
```

## Use

```go
// isolated function
rec, err := unwatch.NewRecorder(config, schema, carrier.New())

func handler(ctx context.Context, req Request) (Response, error) {
	rec.Drain()       // start empty
	defer rec.Drain() // leave nothing behind
	rec.Record(ctx, requests.Add(1))
	return Response{Body: body, Metrics: rec.Drain()}, nil
}

// caller, after it has decoded the response
rec.Absorb(tenant, response.Metrics)
```

`Metrics` is a `[]byte`, which `encoding/json` writes as base64 text.

## Guarantees

- **Neither function fails**: no error, no panic, no I/O, whatever the arguments are.
- **`Drain`**: each recorded sample is in at most one payload. The payload is within `PayloadLimit`; the oldest rows that do not fit count as `Overflow`. It names no database. The caller owns the bytes.
- **`Absorb`**: a payload counts completely or not at all, before `LateLimit` and `MemoryCap` apply. It does not change or keep the bytes. A payload that is absorbed twice counts twice.
- **Zero database**: `Absorb` uses the `DefaultDatabase`. Without one, all rows count as `Unbound`.
- **Memory and time** of `Absorb` are bounded by the length of the payload, and so by `PayloadLimit`.
- **Freshness**: a flush is due when absorbed rows have waited for the `FlushInterval`.
- **Concurrency**: both are safe for concurrent use with every method of `Recorder`. Neither starts a goroutine or waits for a flush.
- **Carrier mode**: the context binding and the `DefaultDatabase` are ignored, and the flush methods do nothing and return nil. A `Sender` that holds a `carrier.Sink` in a named field does not put a Recorder into carrier mode; a type that embeds `carrier.Sink` has its methods and does.

## Errors

| Function | Error |
| --- | --- |
| `Config.Resolve` | in addition `ErrInvalidConfig` for a negative `PayloadLimit` |
| `carrier.Sink.Send` | an error that no caller is expected to match, for one delivery or more |

No exported error is added.

## Permanence and deployment

- The bytes of version 1 do not change. Another layout gets another version, and callers that read it are deployed first.
- The caller needs the streams of the isolated function, with the same numbers and types, and the same `Step` of the finest archive. Deploy a new stream to the caller first; until then its payloads are refused and counted.
