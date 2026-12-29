//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package slog

import (
	"context"
	"log/slog"
	"slices"

	"github.com/fogfish/unwatch"
)

// Handler records the samples of log records and passes the rest on. It
// implements slog.Handler, is immutable, and is safe for concurrent use if the
// next handler is. NewHandler makes it; the zero Handler records and logs
// nothing.
type Handler struct {
	next      slog.Handler
	rec       *unwatch.Recorder
	samples   []unwatch.Sample
	databases []unwatch.Database
}

// NewHandler returns a handler that gives samples to the Recorder and everything
// else to the next handler. A nil next handler logs nothing, and a nil Recorder
// records nothing.
func NewHandler(next slog.Handler, rec *unwatch.Recorder) Handler {
	return Handler{next: next, rec: rec}
}

// Enabled returns true for every level, because a sample is recorded also when
// its record is not logged. Handle asks the next handler for the level.
func (h Handler) Enabled(context.Context, slog.Level) bool {
	return true
}

// Handle records the samples of the record and of the attributes given to
// WithAttrs, and passes the record without them to the next handler if that one
// logs the level. It returns the error of the next handler. A sample that cannot
// be recorded is counted by Recorder.Drops and is no error.
func (h Handler) Handle(ctx context.Context, record slog.Record) error {
	attrs := make([]slog.Attr, 0, record.NumAttrs())
	record.Attrs(func(attr slog.Attr) bool {
		attrs = append(attrs, attr)
		return true
	})
	found := split(attrs)
	h.record(ctx, found)

	if h.next == nil || !h.next.Enabled(ctx, record.Level) {
		return nil
	}
	if found.plain() {
		return h.next.Handle(ctx, record)
	}

	logged := slog.NewRecord(record.Time, record.Level, record.Message, record.PC)
	logged.AddAttrs(found.rest...)

	return h.next.Handle(ctx, logged)
}

func (h Handler) record(ctx context.Context, found content) {
	samples := slices.Concat(h.samples, found.samples)
	if len(samples) == 0 {
		return
	}

	named := found.databases
	if len(named) == 0 {
		named = h.databases
	}
	if len(named) > 0 {
		ctx = unwatch.WithDatabase(ctx, named...)
	}

	h.rec.Record(ctx, samples...)
}

// WithAttrs returns a handler whose records also have the attributes. Samples
// among them are recorded with every record, and Database names the databases of
// every record that does not name its own.
func (h Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	found := split(attrs)
	h.samples = slices.Concat(h.samples, found.samples)
	if len(found.databases) > 0 {
		h.databases = found.databases
	}
	if h.next != nil && len(found.rest) > 0 {
		h.next = h.next.WithAttrs(found.rest)
	}

	return h
}

// WithGroup returns a handler that puts the logged attributes that follow into a
// group. It does not change what is recorded.
func (h Handler) WithGroup(name string) slog.Handler {
	if h.next != nil {
		h.next = h.next.WithGroup(name)
	}

	return h
}
