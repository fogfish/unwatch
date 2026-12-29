//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package mem_test

import (
	"context"
	stderrors "errors"
	"fmt"
	"time"

	"github.com/fogfish/gold"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/sink/direct"
	"github.com/fogfish/unwatch/store/mem"
)

type (
	Gateway  struct{}
	Requests struct{}
	Tenant   struct{}
)

var gateway unwatch.Domain[Gateway]

const (
	numRequests = iota + 1
)

var requests = gateway.Counter[Requests](numRequests)

func acme() unwatch.Database {
	return unwatch.DB(gold.ToIRI[Tenant]("acme"))
}

// What a Recorder writes through the direct sink, a Reader reads from the same
// store.
func ExampleNew() {
	at := time.Date(2026, 12, 28, 9, 5, 20, 0, time.UTC)
	config := unwatch.Config{Clock: func() time.Time { return at }}

	schema, errSchema := unwatch.NewSchema(requests)
	store, errStore := mem.New(config)
	sink, errSink := direct.New(store, "laptop", config)
	rec, errRecorder := unwatch.NewRecorder(config, schema, sink)
	reader, errReader := unwatch.NewReader(config, schema, store)
	if err := stderrors.Join(errSchema, errStore, errSink, errRecorder, errReader); err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()
	rec.Record(unwatch.WithDatabase(ctx, acme()), requests.Add(2), requests.Add(1))
	if err := rec.Flush(ctx); err != nil {
		fmt.Println(err)
		return
	}

	series, err := reader.Fetch(ctx, acme(), unwatch.Query{
		Stream: requests, Func: unwatch.Sum, From: at.Add(-time.Minute), To: at,
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, point := range series {
		fmt.Println(point.Time.Format("15:04"), point.Value, point.Known)
	}
	// Output:
	// 09:04 0 true
	// 09:05 3 true
}
