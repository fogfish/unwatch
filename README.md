# unwatch
Round-Robin Database and Observability for Serverless Applications

`unwatch` is a Go library. Today it declares the metric streams of an application as typed values, identifies each one by a URN, checks them into a schema, makes samples and names the database that samples belong to.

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

The number of a stream stands for its URN in stored data. It is positive and unique within a schema, which `NewSchema` checks. Declare the numbers as one constant block with `iota`. Because `iota` numbers by position, add a new constant only at the end of the block and keep the place of a retired stream as `_`. A number that changes or is used again mixes the history of two streams, and `NewSchema` cannot detect it.

The API reference is on [pkg.go.dev](https://pkg.go.dev/github.com/fogfish/unwatch).

## Releases

A push to `main` that changes a Go file, `go.mod` or `go.sum` since the last release is tagged and published as a GitHub Release, once build, tests and `govulncheck` pass. The message of the pushed commit selects the version: `[major]` or `[minor]` increments that part, anything else increments the patch. Release notes leave out commits that start with `docs:`, `test:` or `ci:`. Tags are never pushed by hand.

## Not implemented yet

- recording of samples
- aggregation of samples
- encoding of samples
- slog attributes
- OpenTelemetry mapping
