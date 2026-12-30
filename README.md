# unwatch
Round-Robin Database and Observability for Serverless Applications

`unwatch` is a Go library. Today it declares the metric streams of an application as typed values, identifies each one by a URN, checks them into a schema, makes samples, aggregates them into rows of time, encodes those rows as compact segments and names the database that samples belong to. It also checks the configuration of a deployment, derives the page key under which the data of a timestamp is stored, and keeps segments under such keys in a store: one `Store` interface, with an implementation on DynamoDB and one in memory. Its `Recorder` collects the samples of an environment in memory and writes them to the store about once a minute, and its `Reader` turns what the store holds into series: rates, sums, averages, percentiles and the values of gauges over a range of time. In a Lambda function the middleware of package `unwatch/lambda` flushes the `Recorder`, so that the application does not. One construct of the AWS CDK, in package `unwatch/iac`, [deploys](#deployment-with-cdk) the table and the consolidator, which folds expired data into coarser archives, so that history outlives the finest one.

## Installation

```sh
go get github.com/fogfish/unwatch
```

Go 1.27 or later is required, because the declaration of streams uses generic methods. Node.js is needed for package `unwatch/iac` only.

## Tour

[`example/tour`](example/tour/main.go) is a program that shows the features of the library. It needs no AWS account: it plays three hours of traffic on a simulated clock, writes it to a store in memory and reads it back.

```sh
git clone https://github.com/fogfish/unwatch
cd unwatch
go run ./example/tour
```

It declares a schema, records through the direct sink for two tenants and their fleet, looks into the stored chunks, prints a dashboard with a quiet period and an incident, and shows how the step of a series is chosen and what the `Recorder` drops.

## Quick start

Two Go types name a stream, the namespace and the stream itself, so a misspelt name does not compile. A `Domain` is the namespace and declares its streams. The labels of a stream are the fields of a struct, so a misspelt label does not compile either.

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

// Operations are the labels of latency. Add new ones at the end only.
type Operations struct {
	Query  unwatch.Histogram
	Mutate unwatch.Histogram
}

var gateway unwatch.Domain[Gateway]

// The number of each stream, unique in the schema. Add new ones at the end only.
const (
	numRequests = iota + 1
	numErrors
	numLatency
	numStorage
)

var (
	requests = gateway.Counter[Requests](numRequests)
	errors   = gateway.Counter[Errors](numErrors)
	latency  = gateway.HistogramBy[Latency, Operations](numLatency, unwatch.Millisecond)
	storage  = gateway.Gauge[Storage](numStorage, unwatch.Byte).Heartbeat(24 * time.Hour)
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

	sample := latency.By.Query.Observe(12)
	fmt.Println(sample.URN(), sample.Value(), sample.Valid())

	tenant := unwatch.DB(gold.ToIRI[Tenant]("acme"))
	fmt.Println(tenant != unwatch.Database{})
}
```

### Record and write

A `Recorder` holds the samples of one environment, such as one Lambda instance, in memory and sends them through a sink. The sink of package `sink/direct` writes each segment to a `Store` with one update. You supply the store, such as one of [Storage](#storage). Add these functions to the program above, with the imports `context` and `github.com/fogfish/unwatch/sink/direct`:

```go
// Setup makes the Recorder of one environment. Call it once. The name of the
// environment, such as its log stream name, tells the writers of one page
// apart, so two environments that run at the same time must not share it.
func Setup(store unwatch.Store, environment string) (*unwatch.Recorder, error) {
	schema, err := Schema()
	if err != nil {
		return nil, err
	}

	config := unwatch.Config{}
	sink, err := direct.New(store, environment, config)
	if err != nil {
		return nil, err
	}

	return unwatch.NewRecorder(config, schema, sink)
}

// Handle serves one request of a tenant.
func Handle(ctx context.Context, rec *unwatch.Recorder, tenant unwatch.Database) {
	wait := rec.FlushIfDue(ctx)
	rec.Record(unwatch.WithDatabase(ctx, tenant), requests.Add(1), latency.By.Query.Observe(12))
	wait()
	rec.FlushIfEveryCall(ctx)
}

// Shutdown writes what is still in memory.
func Shutdown(ctx context.Context, rec *unwatch.Recorder) error {
	return rec.Flush(ctx)
}
```

The application starts every flush, and in a Lambda function the [middleware](#lambda) does it:

- `FlushIfDue` starts a flush when the oldest sample is older than `FlushInterval`, 60 s by default, or when a segment did not arrive. The flush runs beside the request, and `wait` waits for it, so call it before the handler returns.
- `Record` does no I/O and does not wait for a flush. `WithDatabase` names the databases of its samples; `Config.DefaultDatabase` receives those of a context that names none.
- `FlushIfEveryCall` flushes only when `FlushInterval` is `EveryInvocation`.
- `Flush`, at shutdown, sends everything that is left and is the only one that returns an error.

A flush ends within `FlushTimeout`, 1 s by default, when the store respects its context. What did not arrive is kept and sent again, unchanged, by the next flush that sends. At most `MemoryCap` rows, 10,000 by default, wait to be sent. `rec.Drops()` counts what was dropped: invalid, undeclared and unbound samples, rows that were late or beyond the memory cap or the payload limit, and payloads that `Absorb` refused (`Refused`).

### Log with slog

Package `unwatch/slog` records metrics through `log/slog`, so the application calls one API for logs and metrics. Its handler gives the samples of a log record to the `Recorder` and passes the rest to your own handler. Add this function to the program above, with the imports `context`, `log/slog`, `os` and `unwatchslog "github.com/fogfish/unwatch/slog"`:

```go
func Log(ctx context.Context, rec *unwatch.Recorder, tenant unwatch.Database) {
	log := slog.New(unwatchslog.NewHandler(slog.NewJSONHandler(os.Stdout, nil), rec))

	log.InfoContext(ctx, "request",
		unwatchslog.Metrics(requests.Add(1), latency.By.Query.Observe(12)),
		unwatchslog.Database(tenant),
		slog.String("op", "query"),
	)
}
```

Samples are recorded also when the level of the record is not logged. Keep this handler outermost: a handler around it that drops records drops their samples too. `Database` replaces the databases of the context; give it to `log.With` to name them once for a logger. The handler does not flush, so keep the flushes above or the [middleware](#lambda). [`example/slog`](example/slog/main.go) is a complete program that connects the library once and then calls only the logger. It records and reads back counters, histograms and gauges, with labels and without: `go run ./example/slog`.

### Lambda

Package `unwatch/lambda` connects a `Recorder` to the life cycle of a Lambda function, in place of `Handle` and `Shutdown` above. Make the `Recorder` once, with `Setup(store, lambdacontext.LogStreamName)`. `Start` is then the one line in `main`: it runs your handler with the flushes around it, and flushes at shutdown. Add these declarations to the program above, with the imports `context` and `unwatchlambda "github.com/fogfish/unwatch/lambda"`:

```go
type Event struct {
	Tenant string `json:"tenant"`
}

type Reply struct {
	Tenant string `json:"tenant"`
}

// Serve runs the function. It does not return.
func Serve(rec *unwatch.Recorder) {
	unwatchlambda.Start(rec, func(ctx context.Context, event Event) (Reply, error) {
		tenant := unwatch.DB(gold.ToIRI[Tenant](event.Tenant))
		rec.Record(unwatch.WithDatabase(ctx, tenant), requests.Add(1))
		return Reply(event), nil
	})
}
```

`WrapFor` takes a rule that names the databases of each event, so the handler records with its context. Start it with `lambda.StartWithOptions`, and give `OnShutdown` to the runtime library for the flush at shutdown. Add these declarations too, with the import `github.com/aws/aws-lambda-go/lambda`:

```go
type Fleet struct{}

// Databases names the databases of an event: its tenant and the whole fleet.
func Databases(_ context.Context, event Event) []unwatch.Database {
	if event.Tenant == "" {
		return nil
	}

	return []unwatch.Database{
		unwatch.DB(gold.ToIRI[Tenant](event.Tenant)),
		unwatch.DB(gold.ToIRI[Fleet]("all")),
	}
}

// ServeTenants runs the function for several tenants. It does not return.
func ServeTenants(rec *unwatch.Recorder) {
	count := func(ctx context.Context, event Event) (Reply, error) {
		rec.Record(ctx, requests.Add(1))
		return Reply(event), nil
	}

	lambda.StartWithOptions(
		unwatchlambda.WrapFor(rec, Databases, count),
		lambda.WithEnableSIGTERM(unwatchlambda.OnShutdown(rec)),
	)
}
```

A due flush runs beside the handler and is joined before the return. With `EveryInvocation` as `FlushInterval`, each invocation sends its own samples before it returns. No flush runs into the last 100 ms of an invocation, and the result, error and panic of the handler are not changed. The flush at shutdown is a best effort. [`lambda/example`](lambda/example/main.go) is a complete function in direct mode on DynamoDB. [`iac/example`](iac/example/main.go) deploys it, and its grant gives the function the name of the table, which `ddb.FromEnvironment` reads.

### Functions without a route to AWS

Use carrier mode in a function that has no route to AWS or to a database, such as one in a VPC without endpoints. The sink of package `sink/carrier` sends nothing: the function returns what it has recorded inside its response, as one payload, and its caller merges that into the database that it chooses. The middleware `WrapCarrier` of package `unwatch/lambda` puts the payload into each response that embeds `Carrier`, as the field `_metrics`. Add these declarations to the program above, with the import `github.com/fogfish/unwatch/sink/carrier`:

```go
type Answer struct {
	unwatchlambda.Carrier
	Tenant string `json:"tenant"`
}

// Isolated makes the Recorder of the isolated function. Call it once.
func Isolated() (*unwatch.Recorder, error) {
	schema, err := Schema()
	if err != nil {
		return nil, err
	}

	return unwatch.NewRecorder(unwatch.Config{}, schema, carrier.New())
}

// ServeIsolated runs the isolated function. It does not return.
func ServeIsolated(rec *unwatch.Recorder) {
	work := func(ctx context.Context, event Event) (Answer, error) {
		rec.Record(ctx, requests.Add(1))
		return Answer{Tenant: event.Tenant}, nil
	}

	lambda.Start(unwatchlambda.WrapCarrier(rec, work))
}

// Merge is the part of the caller, after it has decoded the response.
func Merge(rec *unwatch.Recorder, tenant unwatch.Database, response Answer) {
	rec.Absorb(tenant, response.Metrics)
}
```

- A response has only the samples of its own invocation. The result, error and panic of the handler are not changed.
- Every caller must absorb, also one that invokes the function for asynchronous work, otherwise the metrics of that call are lost.
- The payload names no database: the caller gives it to `Absorb`, and its own flushes send it.
- A response with an error carries no metrics: the samples of that invocation are discarded.
- A response that would be longer than 6,291,456 bytes with its metrics goes out without them.
- A response that cannot embed `Carrier` takes the payload in a field of its own. The handler then calls `Drain`, which returns everything that the `Recorder` holds and leaves it empty: at the start, deferred and into the response, so that nothing of one invocation reaches another.
- A payload is at most `Config.PayloadLimit` bytes long, 262,144 by default. `Drain` leaves out the oldest rows that do not fit and counts them as `Overflow`.
- `Absorb` returns nothing. It drops a payload that it cannot use whole, and `rec.Drops().Refused` of the caller counts it.
- The caller needs the streams of the isolated function, with the same numbers and types, and the same `Step` of the finest archive. Deploy a new stream to the caller first; until then its payloads are refused.

[`lambda/example/isolated`](lambda/example/isolated/main.go) is a complete function in carrier mode, and [`lambda/example/caller`](lambda/example/caller/main.go) invokes it and absorbs its metrics. The caller runs both in one process, without AWS: `go run ./lambda/example/caller`.

### Read

A `Reader` reads the series of one database from the store. `Fetch` answers one query: one function of one stream over a range of time, which includes `From` and excludes `To`. One read returns every stream of the database, so a dashboard calls `FetchAll` once and takes all its charts from the `Snapshot`. Add this function to the program above, with the import `context`, and call it with your store and a database:

```go
// Report prints the latency of the last hour and reads a dashboard of it.
func Report(ctx context.Context, store unwatch.Store, db unwatch.Database) error {
	schema, err := Schema()
	if err != nil {
		return err
	}

	reader, err := unwatch.NewReader(unwatch.Config{}, schema, store)
	if err != nil {
		return err
	}

	to := time.Now()
	from := to.Add(-time.Hour)

	series, err := reader.Fetch(ctx, db, unwatch.Query{
		Stream: latency.By.Query, Func: unwatch.P99,
		From: from, To: to, MaxPoints: 500,
	})
	if err != nil {
		return err
	}
	for _, point := range series {
		fmt.Println(point.Time.Format("15:04"), point.Value, point.Count, point.Known)
	}

	snapshot, err := reader.FetchAll(ctx, db, from, to, 500)
	if err != nil {
		return err
	}
	calls, err := snapshot.Series(requests, unwatch.Rate)
	if err != nil {
		return err
	}
	slowest, err := snapshot.Series(latency.By.Query, unwatch.P99)
	if err != nil {
		return err
	}
	stored, err := snapshot.Series(storage, unwatch.Last)
	if err != nil {
		return err
	}
	fmt.Println(snapshot.Step(), len(calls), len(slowest), len(stored))
	return nil
}
```

The step of the points follows the range: the finest archive whose retention covers `From` and that needs at most `MaxPoints` points, 500 by default, or else a multiple of the step of the coarsest one. Give at least 2, because intervals are aligned to the Unix epoch and a single point can be much longer than the range.

| Function | Counter | Gauge | Histogram |
| --- | :---: | :---: | :---: |
| `Rate`, `Sum` | yes | | yes |
| `Average`, `Min`, `Max` | | yes | yes |
| `Last`, `Delta` | | yes | |
| `Quantile(q)`, `P50`, `P99`, `P999` | | | yes |

A point with `Known` false has no value. Within retention, an interval without samples is zero for a counter and for the rate and sum of a histogram, and unknown for its other functions. A gauge carries its last value for its heartbeat. An interval without samples that has not begun is unknown. A point that combines several rows of an archive is unknown when the share of its unknown rows is above `Config.XFF`, 0.5 by default.

### Stream numbers

The number of a stream stands for its URN in stored data. It is positive and unique within a schema, which `NewSchema` checks. Declare the numbers as one constant block with `iota`. Because `iota` numbers by position, add a new constant only at the end of the block. A number that changes or is used again mixes the history of two streams, and `NewSchema` cannot detect it.

A stream stays declared, with its type, until the last segment that holds it has expired from every archive, also when nothing records it any more, because consolidation and reads decode segments with the schema, and `Schema.Decode` refuses a whole segment with a number that the schema does not have. Only then remove the stream from the schema and replace its constant by `_`.

### Labels

`CounterBy`, `GaugeBy` and `HistogramBy` declare a stream with labels. Each label is a stream of its own, and `By` has one field for each: `latency.By.Query.Observe(12)`. `latency.Observe(12)` records without a label.

- **A name known only at run time**, such as an error code, goes through `Match`: `latency.Match(op).Observe(12)`. A name that is not a label is recorded as `other`, so it cannot add streams without limit.
- **The name of a label** is the name of its field in lower case. A tag sets another one: `` GiftCard unwatch.Counter `unwatch:"gift-card"` ``.
- **The order of the fields is permanent**, because stored data holds the position of a label. Add a new field only at the end, and replace a removed one by a field `_` of the same type. `NewSchema` cannot detect a changed order.

`NewSchema` refuses labels that are not a struct, and a field that is not exported or not a `Counter`, `Gauge` or `Histogram` as the stream needs.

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
	query := latency.By.Query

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

A segment is the compact form of the rows of one page, a span of time that starts at a multiple of the step. `Encode` writes it and `Decode` reads it back. `Encode` writes all rows and does not know where the page ends, so take the rows of one page first, with `rows.Between(start, end)`. A segment stores neither the page start nor the step nor the schema, so give `Decode` the same ones. `Decode` takes input from anywhere and refuses what `Encode` does not write; its memory and time grow with the length of the input, so limit the length of a segment that you accept. Add this function to the program above, and end `Aggregate` with `return Store(first)` in place of `return nil`:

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

### Configuration and page keys

`Config` says how a deployment flushes and which archives keep the history. A field that is zero takes its default, so `Config{}` is the default configuration: a flush every 60 s, and three archives with rows of 1 minute, 15 minutes and 4 hours. `EveryInvocation` as `FlushInterval` flushes on every invocation. `Resolve` returns the configuration with every default filled in and refuses one that would lose data, naming the field or the archive.

`Archive.At` gives the page number, row and expiry of a timestamp, and `SortKey` the key of one of its chunks. A sort key is permanent once stored, and a change of the `Step` or `Page` of an archive needs a new id. Add this function to the program above and call it from `main`:

```go
func Keys() error {
	config, err := unwatch.Config{}.Resolve()
	if err != nil {
		return err
	}

	at := time.Date(2026, 12, 28, 9, 5, 20, 0, time.UTC)
	slot, err := config.Archives[0].At(at)
	if err != nil {
		return err
	}

	key, err := slot.SortKey(0)
	if err != nil {
		return err
	}

	fmt.Println(slot.Page(), slot.Row(), key, slot.Expiry().Unix())
	return nil
}
```

It prints:

```text
499569 5 00apgx00 1798624800
```

### Storage

A `Store` keeps segments and returns them by database, archive and time. The store of package `store/ddb` keeps them in one DynamoDB table, with the client that you supply, such as the one of `dynamodb.NewFromConfig`. The table has the hash key `prefix` and the sort key `suffix`, both text, the naming convention of [`dynamo`](https://github.com/fogfish/dynamo), and its TTL attribute is `t`. The package neither creates the table nor switches on its TTL; the [construct](#deployment-with-cdk) does both. `ddb.New` takes the name of the table as an argument, and `ddb.FromEnvironment` takes it from the variable that the grants of the construct set. Earlier releases named the keys `db` and `page`. DynamoDB cannot rename the keys of a table, so such a table is not readable by this release and is not migrated.

`Slot.Key` gives the key of a chunk, one of the parts in which a page is stored, and `NewSegmentID` the name of a segment inside the chunk, 7 or 8 characters of `0-9a-z`. `Append` writes the segment under that name, so a repeated call leaves one segment, and returns the size of the stored item. `Range` yields the chunks of the pages between two times, in the order of their sort keys. Add this function to the program above, with the imports `context`, `github.com/aws/aws-sdk-go-v2/service/dynamodb` and `github.com/fogfish/unwatch/store/ddb`, and call it with your client and a segment:

```go
func Persist(ctx context.Context, client *dynamodb.Client, segment []byte) error {
	store, err := ddb.New(client, "unwatch", unwatch.Config{})
	if err != nil {
		return err
	}

	config, err := unwatch.Config{}.Resolve()
	if err != nil {
		return err
	}

	at := time.Date(2026, 12, 28, 9, 5, 20, 0, time.UTC)
	slot, err := config.Archives[0].At(at)
	if err != nil {
		return err
	}

	key, err := slot.Key(unwatch.DB(gold.ToIRI[Tenant]("acme")), 0)
	if err != nil {
		return err
	}

	id, err := unwatch.NewSegmentID("4k9x02ma")
	if err != nil {
		return err
	}

	size, err := store.Append(ctx, key, id, segment)
	if err != nil {
		return err
	}
	fmt.Println(key.SortKey(), size)

	for chunk, err := range store.Range(ctx, key.Database(), config.Archives[0].ID, at, at) {
		if err != nil {
			return err
		}
		for id, segment := range chunk.Segments() {
			fmt.Println(chunk.SortKey(), id, len(segment))
		}
	}
	return nil
}
```

The store of package `store/mem` keeps the segments in the memory of the process, for the tests of your application, for local development and to study the library. It takes the place of the DynamoDB store wherever a `Store` is asked for, passes the same conformance suite and reports the same item sizes:

```go
func Local(config unwatch.Config) (unwatch.Store, error) {
	return mem.New(config)
}
```

It is not for production: the segments are lost when the process ends and are never deleted before that. It does not emulate the throttling, the eventually consistent reads or the item size limit of DynamoDB.

The API reference is on [pkg.go.dev](https://pkg.go.dev/github.com/fogfish/unwatch).

## Deployment with CDK

Package `unwatch/iac` is one construct of the AWS CDK for Go. It creates the DynamoDB table with its TTL, the consolidator, which folds each chunk that TTL deletes into the next archive, what connects the two, and the bucket that keeps the records that the consolidator gave up. Your functions get one permission each on the table, and its name.

Declare the schema and the configuration in a package of their own, not in a `main` package, so that your functions and your CDK app import the same values. The consolidator decodes stored data with them:

```go
// Package telemetry declares what the service records, for its functions and for
// its infrastructure.
package telemetry

import "github.com/fogfish/unwatch"

type (
	Service  struct{}
	Requests struct{}
)

var service unwatch.Domain[Service]

// The number of each stream, unique in the schema. Add new ones at the end only.
const (
	numRequests = iota + 1
)

var Served = service.Counter[Requests](numRequests)

func Schema() (unwatch.Schema, error) {
	return unwatch.NewSchema(Served)
}

// Config is the configuration of the deployment. The zero value is the default.
func Config() unwatch.Config {
	return unwatch.Config{}
}
```

The CDK app calls `iac.New`, then `GrantWrite` for each function that records and `GrantRead` for each function that reads. A grant also sets the variable `CONFIG_UNWATCH_DDB` of the function to the name of the table, so you write that name nowhere. Here the module is `example.com/service`, with the functions in `cmd/api` and `cmd/dashboard`, built with [`scud`](https://github.com/fogfish/scud):

```go
package main

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/jsii-runtime-go"
	"github.com/fogfish/scud"
	"github.com/fogfish/unwatch/iac"

	"example.com/service/telemetry"
)

func main() {
	defer jsii.Close()

	schema, err := telemetry.Schema()
	if err != nil {
		panic(err)
	}

	app := awscdk.NewApp(nil)
	stack := awscdk.NewStack(app, jsii.String("service"), nil)

	deployment, err := iac.New(stack, "Unwatch", schema, iac.Props{Config: telemetry.Config()})
	if err != nil {
		panic(err)
	}

	function := func(name string) awslambda.Function {
		return scud.NewFunctionGo(stack, jsii.String(name), &scud.FunctionGoProps{
			SourceCodeModule: "example.com/service",
			SourceCodeLambda: "cmd/" + name,
		})
	}
	deployment.GrantWrite(function("api"))
	deployment.GrantRead(function("dashboard"))

	app.Synth(nil)
}
```

Each function makes its store with `ddb.FromEnvironment`, in the place of `ddb.New`:

```go
store, err := ddb.FromEnvironment(dynamodb.NewFromConfig(cfg), telemetry.Config())
```

It returns `ErrInvalidConfig` when the variable is missing or empty. What a grant can do depends on what it is given:

| Grantee | Permission | Name of the table |
| --- | --- | --- |
| a function that takes variables, such as `awslambda.Function` | yes | set in `CONFIG_UNWATCH_DDB`; the other variables stay, and a value that you gave to this one is replaced |
| an alias, a version or an imported function | yes | not set, and the synthesis warns of it: give the variable to the function yourself |
| anything else, such as a role | yes | not set: pass it to what runs with the role, or call `ddb.New` with it |

A function serves one construct through its grants. A grant of a second one is an error of the synthesis, which gives no permission and changes no variable; such a function takes the name of the other table from you and opens it with `ddb.New`.

Then run one `go mod tidy` in your module, which also adds what the consolidator needs: it is built from your module, in the version of the library that your functions use. Put `{"app": "go run ."}` in the `cdk.json` beside the app and run `cdk deploy` there, as in [`iac/example`](iac/example/main.go), which deploys the construct together with [`lambda/example`](lambda/example/main.go). The CDK command line needs Node.js and an AWS account that is bootstrapped for it, and the synthesis also needs the Go toolchain.

- **Stop the synthesis on any error** of `iac.New`.
- **The table and the bucket are retained** when the stack is deleted. `Props.RemovalPolicy` changes that, and `Props.TableName` names the table.
- **A record that cannot be consolidated** is retried a limited number of times and then kept in the bucket. `Props.Alarm` adds a CloudWatch alarm on such records, and `Alarm` returns it, so that you can attach your action.
- **With a single archive** there is nothing to consolidate, so only the table is created.
- **Deploy the construct again after a change of the schema**, so that the consolidator knows a new stream before its first data expires.

## Releases

A push to `main` that changes a Go file, `go.mod` or `go.sum` since the last release is tagged and published as a GitHub Release, once build, tests and `govulncheck` pass. The message of the pushed commit selects the version: `[major]` or `[minor]` increments that part, anything else increments the patch. Release notes leave out commits that start with `docs:`, `test:` or `ci:`. Tags are never pushed by hand.

## Not implemented yet

- a store without TTL events, with the scheduled job that calls the Consolidator
- queue mode, with its queue sink, its queue and its aggregator: a `Config` with the sink `Queue` is refused with `ErrNotImplemented`, also by `iac.New`
- a tool that replays records from the failure bucket of the consolidator: the bucket keeps the records
- use of an existing table, and a migration of a table with the keys `db` and `page`
- the archives and the schema in the environment of your functions: they share the Go values
- one helper that makes the AWS client, the store, the sink and the `Recorder` together
- several deployments for one function through the grants: a grant of a second construct is an error of the synthesis
- global tables, point-in-time recovery and customer-managed keys
- a CDK app that deploys the example of carrier mode in a VPC
- metrics in a Go error: a response with an error carries none
- flushing after the response through a Lambda extension: every flush is joined before the return
- OpenTelemetry mapping
- read-only archives kept after a change of step or page
- a user interface
- dashboards
- constructs for other languages than Go
- alerting
