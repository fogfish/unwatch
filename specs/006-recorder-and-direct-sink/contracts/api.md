# Contract: Public API of the Recorder and the Direct Sink

Only additions; nothing existing changes. Rules and their order are in [data-model.md](../data-model.md).

## Package `github.com/fogfish/unwatch`

```go
type Config struct {
	// ... the existing fields

	// MemoryCap is how many rows may wait in a Recorder to be sent, those of
	// kept segments included. The rows that a running flush is sending do not
	// count. The default is 10,000.
	MemoryCap int
	// DefaultDatabase receives the samples of requests that are not bound to a
	// database. The zero Database, the default, means that there is none.
	DefaultDatabase Database
	// Clock tells the time. Nil, the default, stands for time.Now.
	Clock func() time.Time
}

// WithDatabase binds a context to databases. It replaces an outer binding, and
// a nil context stands for context.Background.
func WithDatabase(ctx context.Context, databases ...Database) context.Context

// Recorder holds the samples of one environment and sends them to a sink.
type Recorder struct{ /* unexported */ }

func NewRecorder(config Config, schema Schema, sender Sender) (*Recorder, error)

func (*Recorder) Record(ctx context.Context, samples ...Sample)
func (*Recorder) FlushIfDue(ctx context.Context) (wait func())
func (*Recorder) FlushIfEveryCall(ctx context.Context)
func (*Recorder) Flush(ctx context.Context) error
func (*Recorder) Drops() Drops

// Drops counts what a Recorder dropped since it was created.
type Drops struct {
	Invalid    uint64 // samples
	Undeclared uint64 // samples
	Unbound    uint64 // samples
	Late       uint64 // rows
	Overflow   uint64 // rows
}

// Sender is what a sink implements.
type Sender interface {
	// Send delivers segments and returns those that were not delivered.
	Send(ctx context.Context, deliveries []Delivery) (kept []Delivery, err error)
}

// Delivery is a segment on its way to a page.
type Delivery struct {
	Database Database
	Slot     Slot
	Segment  []byte
	Key      PageKey   // zero until the sink fixes it
	ID       SegmentID // zero until the sink fixes it
	/* unexported */
}
```

## Package `github.com/fogfish/unwatch/sink/direct`

```go
// Sink writes each segment to a store with one update. It implements unwatch.Sender.
type Sink struct{ /* unexported */ }

// New returns the sink of an environment. The name of the environment, such as
// its log stream name, tells the writers of one page apart.
func New(store unwatch.Store, environment string, config unwatch.Config) (*Sink, error)

// A nil context stands for context.Background.
func (*Sink) Send(ctx context.Context, deliveries []unwatch.Delivery) (kept []unwatch.Delivery, err error)
```

## Use

```go
sink, err := direct.New(store, environment, config)
rec, err := unwatch.NewRecorder(config, schema, sink)

// each request
wait := rec.FlushIfDue(ctx)
rec.Record(unwatch.WithDatabase(ctx, tenant), requests.Add(1))
wait()
rec.FlushIfEveryCall(ctx)

// shutdown
err = rec.Flush(ctx)
```

## What a `Recorder` guarantees

- **Record** returns nothing, does no I/O and does not wait for a flush. It drops what it cannot record and counts it. A context that is done, or nil, does not stop it.
- **FlushIfDue** never returns nil. The function it returns waits for the flush, may be called more than once, and does nothing if nothing was due. Call it before the handler returns.
- **Time**: each flush ends within `FlushTimeout`, or at an earlier deadline of the context, if the sink returns when its context is done.
- **Failure**: only `Flush` returns an error. It matches the cause with `errors.Is`. What was not delivered is kept and sent again, unchanged, by the next flush that sends anything.
- **Memory**: at most `MemoryCap` rows wait to be sent, those of kept segments included. A running flush holds at most as many again.
- **Concurrency**: all methods are safe for concurrent use. Only `FlushIfDue` starts a goroutine, one for each due flush, which ends with that flush.
- **Counts** never go down. Reading them does not reset them, and they are written nowhere.

## What every `Sender` guarantees

- It fixes `Key` and `ID` of a delivery that has none before the first attempt, and never changes ones that are set.
- It returns every delivery that may not have arrived, with key and id, and an error if there is one. It returns no other delivery.
- It returns when the context is done, and leaves no goroutine behind.
- It changes neither the given slice nor the bytes of a segment. It is safe for concurrent use.
- The caller gives at most one new delivery for each database and page in one call.

## What `direct.Sink` guarantees in addition

- One `Store.Append` for each delivery, at most 16 at the same time, and no retry of its own.
- New segments go to the first chunk with room as far as it knows, and a chunk is left before it exceeds 1 KB by its own writes, unless one segment alone is larger.
- An environment name must not be used by two sinks that run at the same time.
- It reads no environment variables. It remembers the chunks of at most `MemoryCap` pages between two calls.

## Errors

| Function | Error |
| --- | --- |
| `Config.Resolve` | in addition `ErrInvalidConfig` for a negative `MemoryCap` |
| `NewRecorder` | the errors of `Resolve`; `ErrInvalidConfig` for a schema without streams or a nil sender |
| `direct.New` | the errors of `Resolve`; `ErrInvalidConfig` for a nil store or an empty environment name |
| `Recorder.Flush` | the error of the context or of the sink |
| `Sink.Send` | the first cause, with the number of kept deliveries |

Our texts hold neither the bytes of a segment nor the name of a database. An error of the store is passed on as it is. No exported type is added for an error.

## Permanence

The way a segment id is calculated is not a stored format. It may change, as long as ids stay unique within a page.
