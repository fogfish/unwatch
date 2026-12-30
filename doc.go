//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package unwatch declares the metric streams of an application, identifies
// them by URN, aggregates their samples and encodes the result. A stream is a
// counter, a gauge or a histogram, and two Go types name it, so a misspelt name
// does not compile. A schema collects the streams and checks them, and a sample
// is one value of a stream. Rows fold samples into cells, one for each row of
// time, stream and label. A segment is the compact form of the rows of one page
// of time. A database name tells where samples belong. A configuration says how
// a deployment flushes and which archives keep the history, and an archive
// gives the key under which the data of a timestamp is stored. A Store keeps
// segments under such keys and returns them by database, archive and time. A
// Reader turns the segments of a Store into the series of a stream.
//
// Each stream also has a number, which stands for its URN in stored data. The
// number is positive and unique within a schema. Declare the numbers as one
// constant block with iota and add new ones only at its end, so that no number
// changes or is used again. A stream stays declared, with its type, until the
// last segment that holds it has expired from every archive, also when nothing
// records it any more, because consolidation and reads decode segments with the
// schema, and Schema.Decode refuses a whole segment with a number that the
// schema does not have. Only then remove the stream from the schema and replace
// its constant by _.
//
// A Domain is the namespace and declares its streams. The labels of a stream are
// the fields of a struct, so a misspelt label does not compile either, and Match
// finds the label of a name that is known only at run time.
//
// Declare the streams, collect them into a schema and make a sample:
//
//	type (
//		Gateway struct{}
//		Latency struct{}
//	)
//
//	type Operations struct {
//		Query  unwatch.Histogram
//		Mutate unwatch.Histogram
//	}
//
//	const (
//		numLatency = iota + 1
//	)
//
//	var gateway unwatch.Domain[Gateway]
//
//	latency := gateway.HistogramBy[Latency, Operations](numLatency, unwatch.Millisecond)
//
//	schema, err := unwatch.NewSchema(latency)
//	if err != nil {
//		return err
//	}
//
//	sample := latency.By.Query.Observe(12)
//	fmt.Println(schema.Streams()[0].URN(), sample.URN(), sample.Value())
//
// It prints urn:gateway:latency urn:gateway:latency:query 12.
//
// Fold samples into rows of one minute, coarsen them to rows of 15 minutes and
// read the cells:
//
//	rows, err := unwatch.NewRows(time.Minute)
//	if err != nil {
//		return err
//	}
//
//	now := time.Now()
//	rows.Add(sample, now)
//
//	quarter, err := rows.Coarsen(15 * time.Minute)
//	if err != nil {
//		return err
//	}
//
//	for cell := range quarter.Cells() {
//		fmt.Println(cell.Row(), cell.Number(), cell.Sum(), cell.Count())
//	}
//
// Encode the rows of the page that starts at a given time as a segment, and
// decode them:
//
//	page := now.Truncate(time.Hour)
//
//	segment, err := schema.Encode(rows, page)
//	if err != nil {
//		return err
//	}
//
//	restored, err := schema.Decode(segment, page, time.Minute)
//	if err != nil {
//		return err
//	}
//
// A segment stores neither the page start nor the step nor the schema, so give
// Decode the same ones. Decode reads input from anywhere, and its memory and
// time grow with the length of the input, so limit the length of a segment that
// you accept. Encode writes all rows that it is given, so take those of one page
// first, with Rows.Between:
//
//	segment, err := schema.Encode(rows.Between(page, page.Add(time.Hour)), page)
//
// Config is the configuration of a deployment. A field that is zero takes its
// default, so Config{} is the default configuration, and the FlushInterval
// EveryInvocation flushes on every invocation. Resolve returns the
// configuration with every default filled in and refuses one that would lose
// data. Archive.At gives the slot of a timestamp: its page number, row, sort
// key and expiry:
//
//	config, err := unwatch.Config{FlushInterval: 5 * time.Minute}.Resolve()
//	if err != nil {
//		return err
//	}
//
//	at := time.Date(2026, 12, 28, 9, 5, 20, 0, time.UTC)
//	slot, err := config.Archives[0].At(at)
//	if err != nil {
//		return err
//	}
//
//	key, err := slot.SortKey(0)
//	if err != nil {
//		return err
//	}
//
//	fmt.Println(slot.Page(), slot.Row(), key, slot.Expiry().Unix())
//
// It prints 499569 5 00apgx00 1798624800. A sort key is permanent once stored.
// A change of the Step or Page of an archive needs a new ID.
//
// A Store keeps the segments. The one in DynamoDB is that of package
// github.com/fogfish/unwatch/store/ddb, and the one in memory, for tests and
// local development, that of github.com/fogfish/unwatch/store/mem. The program
// github.com/fogfish/unwatch/example/tour shows the library on it. Slot.Key gives the key of a chunk, one
// of the parts in which a page is stored, and NewSegmentID the name of a segment
// inside the chunk. Append writes the segment under that name, so a repeated
// call leaves one segment, and returns the size of the stored item. Range yields
// the chunks of the pages between two times:
//
//	key, err := slot.Key(unwatch.DB(gold.ToIRI[Tenant]("acme")), 0)
//	if err != nil {
//		return err
//	}
//
//	id, err := unwatch.NewSegmentID("4k9x02ma")
//	if err != nil {
//		return err
//	}
//
//	size, err := store.Append(ctx, key, id, segment)
//	if err != nil {
//		return err
//	}
//
//	for chunk, err := range store.Range(ctx, key.Database(), 0, at, at) {
//		if err != nil {
//			return err
//		}
//		for id, segment := range chunk.Segments() {
//			fmt.Println(chunk.SortKey(), id, len(segment))
//		}
//	}
//
// A Recorder holds the samples of one environment in memory and sends them as
// segments through a Sender, its sink. The sink of direct mode is that of
// package github.com/fogfish/unwatch/sink/direct, which writes each segment to
// a Store with one update. Make both once in each environment:
//
//	sink, err := direct.New(store, environment, config)
//	if err != nil {
//		return err
//	}
//
//	rec, err := unwatch.NewRecorder(config, schema, sink)
//	if err != nil {
//		return err
//	}
//
// The environment name, such as the log stream name of a Lambda function, tells
// the writers of one page apart, so two sinks that run at the same time must not
// share it.
//
// WithDatabase binds a context to databases, and Record folds each sample into
// the rows of those databases, or of the DefaultDatabase of the configuration if
// the context is bound to none. Record returns nothing, does no I/O and does not
// wait for a flush:
//
//	rec.Record(unwatch.WithDatabase(ctx, tenant), requests.Add(1))
//
// The application starts every flush, itself or, in a Lambda function, with the
// middleware of package github.com/fogfish/unwatch/lambda. Its Start is the one
// line in the main of a function, and it makes the calls below around the
// handler and at shutdown:
//
//	unwatchlambda.Start(rec, handler)
//
// Without the middleware, call FlushIfDue at the start of each
// request, and the function that it returns before the handler returns: a flush
// is due when the oldest sample is older than FlushInterval, or when a segment
// did not arrive. FlushIfEveryCall, at the end of the request, flushes if the
// FlushInterval is EveryInvocation. Flush, at shutdown, sends everything that is
// left, and only it returns an error:
//
//	wait := rec.FlushIfDue(ctx)
//	rec.Record(unwatch.WithDatabase(ctx, tenant), requests.Add(1))
//	wait()
//	rec.FlushIfEveryCall(ctx)
//
//	// at shutdown
//	err = rec.Flush(ctx)
//
// Package github.com/fogfish/unwatch/slog records through log/slog instead of
// Record: its handler takes the samples out of each log record.
//
// A function that has no route to AWS or to a database records in carrier mode.
// Its sink is that of package github.com/fogfish/unwatch/sink/carrier, which
// sends nothing. The function returns what it has recorded inside its response,
// as one payload, and its caller merges that into a database of its own choice,
// which it sends with the rest:
//
//	// isolated function
//	type Response struct {
//		unwatchlambda.Carrier
//		Body string `json:"body"`
//	}
//
//	rec, err := unwatch.NewRecorder(config, schema, carrier.New())
//
//	func handler(ctx context.Context, req Request) (Response, error) {
//		rec.Record(ctx, requests.Add(1))
//		return Response{Body: body}, nil
//	}
//
//	lambda.Start(unwatchlambda.WrapCarrier(rec, handler))
//
//	// caller, after it has decoded the response
//	rec.Absorb(tenant, response.Metrics)
//
// The middleware WrapCarrier of package github.com/fogfish/unwatch/lambda,
// imported as unwatchlambda, drains the Recorder into each response. A response
// that cannot embed Carrier takes the payload in a field of its own: the handler
// calls Drain at its start, deferred and into that field.
//
// Metrics is a []byte, which encoding/json writes as base64 text. The payload
// names no database. Every caller must absorb, otherwise the metrics of that
// call are lost. The caller needs the streams of the isolated function, with the
// same numbers and types, and the same Step of the finest archive, so deploy a
// new stream to the caller first: until then it refuses the whole payload and
// counts it in Drops as Refused. A payload is at most PayloadLimit bytes long,
// 262144 by default. A flush of the caller is due when absorbed rows have waited
// for the FlushInterval.
//
// What did not arrive is kept and sent again, unchanged, by the next flush that
// sends. Drops counts what the Recorder dropped: samples that are not valid,
// whose stream the schema does not have or that have no database, and rows that
// are older than LateLimit or are the oldest beyond MemoryCap or the
// PayloadLimit, and payloads that Absorb refused:
//
//	drops := rec.Drops()
//	fmt.Println(drops.Invalid, drops.Undeclared, drops.Unbound, drops.Late, drops.Overflow, drops.Refused)
//
// Memory is bounded. At most MemoryCap rows wait in a Recorder to be sent, those
// of kept segments included, and a running flush holds at most as many again.
// Between two calls of Send the direct sink remembers the chunks of at most
// MemoryCap pages. A carrier payload may come from anywhere: the memory and the
// time of Absorb are bounded by the length of the payload, which is judged first,
// against PayloadLimit, and no number in it sizes an allocation. Rows.Add to a
// cell and bucket that already exist allocates no memory, and neither does Record
// of a sample whose row and bucket exist. Time is bounded too: a flush ends
// within FlushTimeout, or at an earlier deadline of its context, when the Sender
// returns once its context is done, as the direct sink does over a store that
// respects its context.
//
// A Reader reads the series of a database. Make it with the configuration of the
// deployment, the schema and the store, then ask for one function of one stream
// over a range of time, which includes From and excludes To:
//
//	reader, err := unwatch.NewReader(config, schema, store)
//	if err != nil {
//		return err
//	}
//
//	series, err := reader.Fetch(ctx, tenant, unwatch.Query{
//		Stream: latency.By.Query, Func: unwatch.P99,
//		From: from, To: to, MaxPoints: 500,
//	})
//	if err != nil {
//		return err
//	}
//
//	for _, point := range series {
//		fmt.Println(point.Time, point.Value, point.Count, point.Known)
//	}
//
// One read returns every stream of the database, so a dashboard reads once with
// FetchAll and takes all its charts from the Snapshot, which gives each series
// without another query, equal to what Fetch returns, and the Step of its
// points:
//
//	snapshot, err := reader.FetchAll(ctx, tenant, from, to, 500)
//	if err != nil {
//		return err
//	}
//
//	calls, err := snapshot.Series(requests, unwatch.Rate)
//	if err != nil {
//		return err
//	}
//
//	fmt.Println(snapshot.Step(), len(calls))
//
// The step of the points comes from the range, MaxPoints, the configuration and
// the clock. The Reader takes the finest archive whose retention covers From and
// that needs at most MaxPoints points, or else the coarsest one at the smallest
// multiple of its step that does. MaxPoints of 0 stands for 500. Give at least 2:
// intervals are aligned to the Unix epoch, so a single point that holds a whole
// range can be much longer than the range. There is a point for each interval
// that overlaps the range, and it covers the whole interval. The Reader reads
// the selected archive and every finer one, and counts a sample once: a segment
// id counts once in a page, and a chunk that a consolidated segment names as its
// source is ignored.
//
// Func is what a point shows. Rate, per second, and Sum are those of a counter
// or a histogram. Average, Min and Max are those of a gauge or a histogram. Last,
// and Delta, the last value minus the one of the interval before, are those of a
// gauge. Quantile(q), and with it P50, P99 and P999, is a percentile of a
// histogram, within about 5 % and never outside the smallest and largest sample.
// The Count of a point says how many samples a histogram or a gauge has behind
// it.
//
// A point is known or unknown, and the value of an unknown one is 0. Within the
// retention of the coarsest archive, an interval without samples is zero for a
// counter and for the rate and sum of a histogram, and unknown for its other
// functions. A gauge carries its last value for its heartbeat and is unknown
// after it. An interval without samples that is before that retention, or that
// has not begun, is unknown. A point that combines several rows of an archive is
// unknown when the share of the unknown ones is above Config.XFF, 0.5 by
// default. Delta is unknown when the value of either interval is, and when the
// value decreased. The series is empty, with no error, when no stream has a row
// in the range and the stream carries no value into it.
//
// A read calls Store.Range once for each archive from the finest to the selected
// one, so at most once for each configured archive, and an empty range calls
// none. Its memory grows with the chunks that the store returns and with the
// number of points, not with the length of the range. A stored segment that
// cannot be read fails the whole read.
//
// Every value of this package is immutable and safe for concurrent use, PageKey
// and SegmentID included, except Rows, Config, Chunk, Recorder, Delivery, Drops,
// Query and Point. A Query and a Point are plain values that their holder can
// change, and goroutines may share them while nobody does. Rows changes in place
// and needs a lock when goroutines share it. The
// owner of a Config can change its fields, and its copies share the list of
// archives; Resolve only reads them, and goroutines may share a Config while
// nobody changes it. A Chunk and a Delivery hold the bytes of segments, which
// their owner can change, and goroutines may share them while nobody does. A
// Drops is a plain value that its holder can change, and goroutines may share it
// while nobody does. A Recorder and a direct.Sink change in place and are safe
// for concurrent use. Drain and Absorb are safe for concurrent use with every
// method of a Recorder, start no goroutine and wait for no flush. The bytes of a
// payload belong to whoever got them from Drain, and Absorb neither changes nor
// keeps them. The sink of carrier mode has no state and is safe for concurrent
// use. A Store is safe for concurrent use. It does not keep the
// bytes given to Append, and the bytes of a chunk that it yields belong to the
// caller; NewChunk keeps the map and the bytes that it is given. A Reader and a
// Snapshot are immutable and safe for concurrent use, start no goroutine and
// never write. Only a due flush of a Recorder and Send of the direct sink start
// goroutines, Send at most 16, and none outlives its flush; a store starts none.
// Neither this package, a sink nor a store keeps mutable package state. No
// function of this package panics.
//
// History outlives the finest archive by consolidation. The consolidator of
// package github.com/fogfish/unwatch/consolidator folds each chunk that TTL
// deletes into the next archive, and the Reader reads what it writes. The
// construct of the AWS CDK of package github.com/fogfish/unwatch/iac creates
// the table with its TTL, deploys the consolidator, connects the two and grants
// the functions of the application their access to the table. The application
// declares its schema and Config in a package that both its functions and its
// CDK app import. The consolidator is a program of the library, so the construct
// gives it the archives and the schema as the texts that FormatArchives and
// FormatSchema write, which ParseArchives and ParseSchema read, and the name of
// the database that it reads from a stored item becomes a Database with
// NewDatabase.
//
// Not implemented yet: a store without TTL events, with the scheduled job that
// calls the Consolidator, the OpenTelemetry mapping, queue mode with its queue
// sink, its queue and its aggregator (a Config with the sink Queue is refused
// with ErrNotImplemented), a CDK app that deploys the example of carrier mode in
// a VPC, metrics in a Go error (a response with an error carries none), flushing
// after the response through a Lambda extension (every flush is joined before
// the return), read-only archives, a user interface, dashboards, alerting and a
// tool that replays the records of the failure bucket of the consolidator, which
// keeps them.
package unwatch
