# unwatch
Round-Robin Database and Observability for Serverless Applications

`unwatch` is a Go library. Today it declares the metric streams of an application as typed values, identifies each one by a URN, checks them into a schema, makes samples, aggregates them into rows of time, encodes those rows as compact segments and names the database that samples belong to.

## Installation

```sh
go get github.com/fogfish/unwatch
```

The supported Go versions are 1.26 and 1.27.

## Quick start

Two Go types name a stream, the namespace and the stream itself, so a misspelt name does not compile.

```go
package main

import (
	"fmt"
	"time"

	"github.com/fogfish/gold"
	"github.com/fogfish/unwatch"
)

type Gateway struct{}

type (
	Requests struct{}
	Errors   struct{}
	Latency  struct{}
	Storage  struct{}
)

type Tenant struct{}

// The number of each stream, unique in the schema. Add new ones at the end only.
const (
	numRequests = iota + 1
	numErrors
	numLatency
	numStorage
)

var (
	requests = unwatch.Counter[Gateway, Requests](numRequests)
	errors   = unwatch.Counter[Gateway, Errors](numErrors)
	latency  = unwatch.Histogram[Gateway, Latency](numLatency, unwatch.Millisecond).Labels("query", "mutate")
	storage  = unwatch.Gauge[Gateway, Storage](numStorage, unwatch.Byte).Heartbeat(24 * time.Hour)
)

func Schema() (unwatch.Schema, error) {
	return unwatch.NewSchema(requests, errors, latency, storage)
}

func main() {
	schema, err := Schema()
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, stream := range schema.Streams() {
		fmt.Println(stream.URN(), stream.Number(), stream.Type(), stream.Unit(), stream.Labels())
	}

	sample := latency.With("query").Observe(12)
	fmt.Println(sample.URN(), sample.Value(), sample.Valid())

	tenant := unwatch.DB(gold.ToIRI[Tenant]("acme"))
	fmt.Println(tenant != unwatch.Database{})
}
```

### Stream numbers

The number of a stream stands for its URN in stored data. It is positive and unique within a schema, which `NewSchema` checks. Declare the numbers as one constant block with `iota`. Because `iota` numbers by position, add a new constant only at the end of the block. A number that changes or is used again mixes the history of two streams, and `NewSchema` cannot detect it.

A stream stays declared, with its type, until the last segment that holds it has expired, also when nothing records it any more, because `Schema.Decode` refuses a whole segment with a number that the schema does not have. Only then remove the stream from the schema and replace its constant by `_`.

### Aggregation

`Rows` fold samples into cells, one for each row of one step, stream and label. `Add` puts a sample into the row that holds its time and ignores an invalid sample. `Merge` unites the `Rows` of many writers that have the same step, in any order and grouping. `Coarsen` makes new `Rows` of a longer step, and `Cells` reads them. `Rows` change in place, so guard them with a lock when goroutines share them. Add this function to the program above and call it from `main`:

```go
func Aggregate() error {
	first, err := unwatch.NewRows(time.Minute)
	if err != nil {
		return err
	}
	second, err := unwatch.NewRows(time.Minute)
	if err != nil {
		return err
	}

	at := time.Date(2026, 12, 28, 9, 5, 0, 0, time.UTC)
	query := latency.With("query")

	first.Add(requests.Add(3), at)
	first.Add(errors.Add(1), at)
	first.Add(query.Observe(98), at)
	first.Add(query.Observe(120), at)
	first.Add(query.Observe(410), at)

	second.Add(requests.Add(1), at.Add(time.Minute))
	second.Add(query.Observe(105), at.Add(time.Minute))

	if err := first.Merge(second); err != nil {
		return err
	}

	quarter, err := first.Coarsen(15 * time.Minute)
	if err != nil {
		return err
	}

	for cell := range quarter.Cells() {
		fmt.Println(cell.Row().Format("15:04"), cell.Number(), cell.Type(), cell.Sum(), cell.Count())
	}
	return nil
}
```

It prints:

```text
09:00 1 counter 4 0
09:00 2 counter 1 0
09:00 3 histogram 733 4
```

### Segments

A segment is the compact form of the rows of one page, a span of time that starts at a multiple of the step. `Encode` writes it and `Decode` reads it back. A segment stores neither the page start nor the step nor the schema, so give `Decode` the same ones. `Decode` takes input from anywhere and refuses what `Encode` does not write; its memory and time grow with the length of the input, so limit the length of a segment that you accept. Add this function to the program above, and end `Aggregate` with `return Store(first)` in place of `return nil`:

```go
func Store(rows *unwatch.Rows) error {
	schema, err := Schema()
	if err != nil {
		return err
	}

	page := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	segment, err := schema.Encode(rows, page)
	if err != nil {
		return err
	}

	restored, err := schema.Decode(segment, page, time.Minute)
	if err != nil {
		return err
	}

	fmt.Println(len(segment), "bytes")
	for cell := range restored.Cells() {
		fmt.Println(cell.Row().Format("15:04"), cell.Number(), cell.Type(), cell.Sum(), cell.Count())
	}
	return nil
}
```

After the lines of `Aggregate` it prints:

```text
35 bytes
09:05 1 counter 3 0
09:05 2 counter 1 0
09:05 3 histogram 628 3
09:06 1 counter 1 0
09:06 3 histogram 105 1
```

The API reference is on [pkg.go.dev](https://pkg.go.dev/github.com/fogfish/unwatch).

## Releases

A push to `main` that changes a Go file, `go.mod` or `go.sum` since the last release is tagged and published as a GitHub Release, once build, tests and `govulncheck` pass. The message of the pushed commit selects the version: `[major]` or `[minor]` increments that part, anything else increments the patch. Release notes leave out commits that start with `docs:`, `test:` or `ci:`. Tags are never pushed by hand.

## Not implemented yet

- recording of samples
- removal of duplicates
- segment ids
- chunks and storage of segments
- the carrier payload of rows of absolute time
- percentiles and other read functions
- slog attributes
- OpenTelemetry mapping
