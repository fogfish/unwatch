//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"time"

	"github.com/fogfish/gold"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/sink/direct"
	unwatchslog "github.com/fogfish/unwatch/slog"
	"github.com/fogfish/unwatch/store/mem"
)

type (
	// Tenant is the kind of database that holds the history of one tenant.
	Tenant struct{}
	// Fleet is the kind of database that holds the history of all tenants.
	Fleet struct{}
)

var fleet = unwatch.DB(gold.ToIRI[Fleet]("all"))

// library is what the bootstrap has connected.
type library struct {
	log    *slog.Logger
	rec    *unwatch.Recorder
	reader *unwatch.Reader
}

// bootstrap connects the library to a logger. In production leave out the Clock
// and replace mem.New by ddb.New. The name "laptop" stands for the one of the
// instance, and each instance that runs at the same time needs its own.
func bootstrap(out io.Writer, now func() time.Time) (*library, error) {
	config := unwatch.Config{Clock: now}
	streams, errSchema := schema()
	store, errStore := mem.New(config)
	sink, errSink := direct.New(store, "laptop", config)
	rec, errRecorder := unwatch.NewRecorder(config, streams, sink)
	reader, errReader := unwatch.NewReader(config, streams, store)
	if err := errors.Join(errSchema, errStore, errSink, errRecorder, errReader); err != nil {
		return nil, err
	}

	text := slog.NewTextHandler(out, &slog.HandlerOptions{Level: slog.LevelWarn, ReplaceAttr: untimed})

	return &library{log: slog.New(unwatchslog.NewHandler(text, rec)), rec: rec, reader: reader}, nil
}

// untimed leaves the time out of the log, so that each run prints the same text.
func untimed(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) == 0 && attr.Key == slog.TimeKey {
		return slog.Attr{}
	}

	return attr
}

// serve runs a request with the flushes around it, as a middleware does, so the
// application never flushes. A Lambda function uses the middleware of package
// github.com/fogfish/unwatch/lambda instead.
func (l *library) serve(ctx context.Context, request func(context.Context)) {
	wait := l.rec.FlushIfDue(ctx)
	defer wait()

	request(ctx)
}

// tenant returns the logger of a tenant. Its records name the tenant in the log
// and record each sample twice: for the tenant and for the fleet.
func (l *library) tenant(name string) *slog.Logger {
	return l.log.With(
		slog.String("tenant", name),
		unwatchslog.Database(unwatch.DB(gold.ToIRI[Tenant](name)), fleet),
	)
}

// warehouse returns the logger of what belongs to no tenant.
func (l *library) warehouse() *slog.Logger {
	return l.log.With(unwatchslog.Database(fleet))
}

// stop writes what is still in memory.
func (l *library) stop(ctx context.Context) error {
	return l.rec.Flush(ctx)
}
