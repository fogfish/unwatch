# Contract: public API of the Reader

Package `github.com/fogfish/unwatch`. Only additions; nothing existing changes its signature or meaning. The rules behind the values are in [data-model.md](../data-model.md).

```go
// Reader reads the series of a database. It is immutable and safe for
// concurrent use, starts no goroutine and never writes.
type Reader struct{ /* unexported */ }

func NewReader(config Config, schema Schema, store Store) (*Reader, error)

// Fetch reads one series.
func (r *Reader) Fetch(ctx context.Context, db Database, query Query) ([]Point, error)

// FetchAll reads a database once, for the series of every stream.
func (r *Reader) FetchAll(ctx context.Context, db Database, from, to time.Time, maxPoints int) (Snapshot, error)

// Query asks for one function of one stream over a range of time.
type Query struct {
	Stream    selectable // a declared stream, or With of it
	Func      Func
	From      time.Time // included
	To        time.Time // excluded
	MaxPoints int       // 0 stands for 500
}

// Point is the value of one interval of time.
type Point struct {
	Time  time.Time // start of the interval, in UTC
	Value float64   // 0 when it is unknown
	Count uint64    // samples behind Value; histograms and gauges
	Known bool      // false when the value is unknown
}

// Snapshot is what one read of a database returned. It is immutable and safe
// for concurrent use.
type Snapshot struct{ /* unexported */ }

func (s Snapshot) Series(stream selectable, function Func) ([]Point, error)
func (s Snapshot) Step() time.Duration

// Func is what a point shows of the samples of its interval. It is comparable,
// and its zero value is no function.
type Func struct{ /* unexported */ }

var (
	Rate    Func // per second: the sum of a counter, the samples of a histogram
	Sum     Func // counter, histogram
	Average Func // gauge, histogram
	Min     Func // gauge, histogram
	Max     Func // gauge, histogram
	Last    Func // gauge
	Delta   Func // gauge: the last value minus the one of the interval before
	P50     Func // Quantile(0.50)
	P99     Func // Quantile(0.99)
	P999    Func // Quantile(0.999)
)

func Quantile(q float64) Func

type Config struct {
	// … existing fields …

	// XFF is the largest share of unknown rows with which a point that combines
	// several rows of an archive is still known. It is above 0 and at most 1.
	// The default is 0.5.
	XFF float64
}

const ErrInvalidQuery = faults.Type("invalid query")
```

`selectable` is unexported. `CounterStream`, `GaugeStream`, `HistogramStream`, `CounterSelection`, `GaugeSelection` and `HistogramSelection` implement it.

## Errors

With an error, the series is nil and the `Snapshot` is zero. Match errors with `errors.Is`.

| Error | From | When |
| --- | --- | --- |
| `ErrInvalidConfig` | `NewReader` | a schema without streams, a nil store, or what `Config.Resolve` refuses, `XFF` included |
| `ErrInvalidConfig` | `Fetch`, `FetchAll` | the Reader was not made by `NewReader` |
| `ErrNotImplemented` | `NewReader` | the sink `Queue`, as `Config.Resolve` says |
| `ErrInvalidQuery` | `Fetch`, `Series` | no stream, no function, a function that the type does not have, a percentile outside 0 to 1 |
| `ErrInvalidQuery` | `Fetch`, `FetchAll` | a negative number of points, or a series of more points than the platform can address, which needs a 32-bit address space |
| `ErrUnknownStream` | `Fetch`, `Series` | the schema does not have the stream |
| `ErrUnknownStream`, `ErrUnknownVersion`, `ErrMalformedSegment` | `Fetch`, `FetchAll` | a stored segment cannot be read. The text holds the sort key and the segment id |
| `ErrOutOfRange` | `Fetch`, `FetchAll` | a time before 1970, from 2200 on, or without a page |
| the errors of `Store.Range` | `Fetch`, `FetchAll` | the zero database, a malformed chunk, a cancelled context, a failed request |

## Guarantees

- The store is read with `Range` only: once for each archive from the finest to the selected one, in that order, each to its end. An empty range reads nothing.
- `Series` does no I/O, and equals what `Fetch` returns for the same stream, function, range, stored data and clock.
- A series has at most `MaxPoints` points, in ascending order and without a hole.
- The caller owns the returned slices. The store, the schema and the clock are kept. A nil context stands for `context.Background`.
- No input makes the Reader panic.
