# Contract: Public API of `github.com/fogfish/unwatch`

This is the whole exported surface of the feature. Nothing else may be exported. Every type is immutable, safe for concurrent use, and has unexported fields only.

## Declarations

```go
func Counter[N, S any](number int) CounterStream[N, S]
func Gauge[N, S any](number int, unit Unit) GaugeStream[N, S]
func Histogram[N, S any](number int, unit Unit) HistogramStream[N, S]

func (CounterStream[N, S]) Unit(unit Unit) CounterStream[N, S]
func (CounterStream[N, S]) Labels(values ...string) CounterStream[N, S]
func (CounterStream[N, S]) With(label string) CounterSelection
func (CounterStream[N, S]) Add(value int64) Sample
func (CounterStream[N, S]) URN(label ...string) gold.URN[N, S]

func (GaugeStream[N, S]) Labels(values ...string) GaugeStream[N, S]
func (GaugeStream[N, S]) Heartbeat(d time.Duration) GaugeStream[N, S]
func (GaugeStream[N, S]) With(label string) GaugeSelection
func (GaugeStream[N, S]) Observe(value int64) Sample
func (GaugeStream[N, S]) URN(label ...string) gold.URN[N, S]

func (HistogramStream[N, S]) Labels(values ...string) HistogramStream[N, S]
func (HistogramStream[N, S]) With(label string) HistogramSelection
func (HistogramStream[N, S]) Observe(value int64) Sample
func (HistogramStream[N, S]) URN(label ...string) gold.URN[N, S]
```

- None of them fails or panics. Mistakes are reported by `NewSchema`.
- `Labels` appends and copies its arguments.
- `URN()` is the stream. `URN(v)` is the label `v`, or `other` when `v` is not declared. More than one value gives `other`.
- `URN` is empty when a Go type gives no usable name.
- The zero value of a stream type, such as `CounterStream[N, S]{}`, is a declaration with the number zero. It keeps the URN and the stream type of its Go types, so none of its methods panics, and `NewSchema` refuses it because the number is not positive.

## Selections and samples

```go
func (CounterSelection) Add(value int64) Sample
func (GaugeSelection) Observe(value int64) Sample
func (HistogramSelection) Observe(value int64) Sample

func (Sample) URN() string
func (Sample) Value() int64
func (Sample) Valid() bool
```

- `Value` is always the value given, also when the sample is invalid.
- `Valid` is false for a negative value on a counter or a histogram, and for the zero `Sample`.
- The zero value of a selection type, such as `CounterSelection{}`, has no stream. Its `Add` or `Observe` gives an invalid sample with an empty URN, which keeps the value.

## Schema

```go
func NewSchema(streams ...declaration) (Schema, error)
func (Schema) Streams() []Stream

func (Stream) URN() string
func (Stream) Number() int
func (Stream) Type() StreamType
func (Stream) Unit() Unit
func (Stream) Labels() []string
func (Stream) Heartbeat() time.Duration

const ErrInvalidSchema = faults.Type("invalid schema")
```

- `declaration` is an unexported interface that only the three stream types implement (research.md, R6).
- `Streams` and `Labels` return copies that the caller owns.
- The position in `Labels` is the label index; position 0 is always `other`.
- `Stream.Unit` is never empty: a stream declared without a unit, or with `""`, reports `Item`.
- Every error of `NewSchema` matches `ErrInvalidSchema` with `errors.Is`. On an error the schema is empty.

| Mistake | What the error text contains |
| --- | --- |
| number is not positive | URN, number |
| number used twice | both URNs, number |
| URN used twice | URN, both numbers |
| label declared twice | URN, label |
| label not allowed | URN, quoted label |
| negative heartbeat | URN, heartbeat |
| no usable name | position from 1, number |
| nil stream | position from 1 |

A position is written as `position N`, such as `position 3`, so that a test can tell it from the number.

## Constants

```go
type StreamType string // TypeCounter, TypeGauge, TypeHistogram
type Unit string       // Item, Byte, Millisecond, Microsecond, PerMille; "" means Item
```

## Database

```go
type Database struct{ /* unexported */ }

func DB[T any](id gold.IRI[T]) Database
```

- `Database` is comparable with `==`. An empty identity gives the zero `Database`.
- An identity whose kind has no usable name (empty, or containing `:`), such as one of `[]string`, of `struct{}` or of a generic type, gives the zero `Database`. `DB` does not panic.
- An identity without the prefix of its kind receives it, so `gold.IRI[Tenant]("acme")` equals `gold.ToIRI[Tenant]("acme")`.

## Must not compile (FR-005)

Reviewers check these against the signatures; no test can hold them:

- `latency.Add(1)`, `requests.Observe(1)`
- `requests.Heartbeat(time.Hour)`, `latency.Heartbeat(time.Hour)`
- `latency.With("query").With("mutate")`
- `unwatch.NewSchema(latency.With("query"))`
- `unwatch.Counter[Gateway, Requets](1)`, a misspelt type
