//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// The program tour shows the features of Unwatch on a store in memory. It needs
// no AWS account and no network:
//
//	go run github.com/fogfish/unwatch/example/tour
//
// It plays three hours of an API that serves two tenants, on a simulated clock,
// so it ends at once and prints the same text each time. Read the files in this
// order:
//
//   - schema.go declares the streams and the databases;
//   - main.go connects the Recorder, the direct sink, the store and the Reader;
//   - traffic.go records samples and flushes, as a request handler does;
//   - report.go reads the history back as series.
//
// To keep the history in DynamoDB, change one line of assemble and give the
// Config no Clock:
//
//	store, err := ddb.New(dynamodb.NewFromConfig(awsConfig), "unwatch", config)
//
// A Lambda function also leaves the flushes to the middleware of package
// github.com/fogfish/unwatch/lambda, as the program lambda/example does.
//
// The simulated time stays below two days on purpose. The finest archive keeps
// its rows that long, and nothing consolidates them into the coarser archives
// yet.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/sink/direct"
	"github.com/fogfish/unwatch/store/mem"
)

func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// tour is what the chapters of the program share.
type tour struct {
	out    io.Writer
	clock  *clock
	config unwatch.Config
	schema unwatch.Schema
	store  unwatch.Store
	rec    *unwatch.Recorder
	reader *unwatch.Reader
}

// run plays the traffic and prints the chapters one after another.
func run(ctx context.Context, out io.Writer) error {
	t, err := assemble(out)
	if err != nil {
		return err
	}

	chapters := []func(context.Context) error{
		t.showStreams,
		t.playTraffic,
		t.showStorage,
		t.showDashboard,
		t.showIncident,
		t.showTotals,
		t.showZoom,
		t.showDrops,
	}
	for _, chapter := range chapters {
		if err := chapter(ctx); err != nil {
			return err
		}
	}

	return nil
}

// assemble connects the parts. The Recorder writes through the direct sink to
// the store that the Reader reads, and all of them have the same configuration.
// The name "laptop" tells the writers of a page apart: in a Lambda function it
// is the name of the log stream.
func assemble(out io.Writer) (*tour, error) {
	clock := newClock(opening)
	config := unwatch.Config{Clock: clock.Now}

	schema, errSchema := unwatch.NewSchema(requests, failures, latency, storage)
	store, errStore := mem.New(config)
	sink, errSink := direct.New(store, "laptop", config)
	rec, errRecorder := unwatch.NewRecorder(config, schema, sink)
	reader, errReader := unwatch.NewReader(config, schema, store)

	return &tour{
		out:    out,
		clock:  clock,
		config: config,
		schema: schema,
		store:  store,
		rec:    rec,
		reader: reader,
	}, errors.Join(errSchema, errStore, errSink, errRecorder, errReader)
}
