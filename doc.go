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
// segments under such keys and returns them by database, archive and time.
//
// Each stream also has a number, which stands for its URN in stored data. The
// number is positive and unique within a schema. Declare the numbers as one
// constant block with iota and add new ones only at its end, so that no number
// changes or is used again. A stream stays declared, with its type, until the
// last segment that holds it has expired, also when nothing records it any
// more, because Schema.Decode refuses a whole segment with a number that the
// schema does not have. Only then remove the stream from the schema and replace
// its constant by _.
//
// Declare the streams, collect them into a schema and make a sample:
//
//	type (
//		Gateway struct{}
//		Latency struct{}
//	)
//
//	const (
//		numLatency = iota + 1
//	)
//
//	latency := unwatch.Histogram[Gateway, Latency](numLatency, unwatch.Millisecond).Labels("query", "mutate")
//
//	schema, err := unwatch.NewSchema(latency)
//	if err != nil {
//		return err
//	}
//
//	sample := latency.With("query").Observe(12)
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
// you accept.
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
// github.com/fogfish/unwatch/store/ddb. Slot.Key gives the key of a chunk, one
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
// The application starts every flush. Call FlushIfDue at the start of each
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
// What did not arrive is kept and sent again, unchanged, by the next flush that
// sends. Drops counts what the Recorder dropped: samples that are not valid,
// whose stream the schema does not have or that have no database, and rows that
// are older than LateLimit or are the oldest beyond MemoryCap:
//
//	drops := rec.Drops()
//	fmt.Println(drops.Invalid, drops.Undeclared, drops.Unbound, drops.Late, drops.Overflow)
//
// Memory is bounded. At most MemoryCap rows wait in a Recorder to be sent, those
// of kept segments included, and a running flush holds at most as many again.
// Between two calls of Send the direct sink remembers the chunks of at most
// MemoryCap pages. Rows.Add to a cell and bucket that already exist allocates no
// memory, and neither does Record of a sample whose row and bucket exist. Time
// is bounded too: a flush ends within FlushTimeout, or at an earlier deadline of
// its context, when the Sender returns once its context is done, as the direct
// sink does over a store that respects its context.
//
// Every value of this package is immutable and safe for concurrent use, PageKey
// and SegmentID included, except Rows, Config, Chunk, Recorder, Delivery and
// Drops. Rows changes in place and needs a lock when goroutines share it. The
// owner of a Config can change its fields, and its copies share the list of
// archives; Resolve only reads them, and goroutines may share a Config while
// nobody changes it. A Chunk and a Delivery hold the bytes of segments, which
// their owner can change, and goroutines may share them while nobody does. A
// Drops is a plain value that its holder can change, and goroutines may share it
// while nobody does. A Recorder and a direct.Sink change in place and are safe
// for concurrent use. A Store is safe for concurrent use. It does not keep the
// bytes given to Append, and the bytes of a chunk that it yields belong to the
// caller; NewChunk keeps the map and the bytes that it is given. Only a due
// flush of a Recorder and Send of the direct sink start goroutines, Send at most
// 16, and none outlives its flush; a store starts none. Neither this package, a
// sink nor a store keeps mutable package state. No function of this package
// panics.
//
// Not implemented yet: removal of duplicates, creation of the DynamoDB table and
// its TTL, consolidation of pages, a store without TTL events, with the
// scheduled job that calls the Consolidator, the carrier payload of rows of
// absolute time, percentiles and other read functions, slog attributes, the
// OpenTelemetry mapping, the queue sink of queue mode, the carrier sink, Drain
// and Absorb, the slog handler, and with it the explicit database of a sample,
// the Lambda middleware, the serialised configuration and read-only archives.
package unwatch
