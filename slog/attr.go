//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package slog

import (
	"log/slog"

	"github.com/fogfish/unwatch"
)

const (
	keyMetrics  = "metrics"
	keyDatabase = "database"
)

// Metrics returns an attribute that holds samples, for the Handler to record. It
// keeps the given slice, so do not change it before the log call returns.
func Metrics(samples ...unwatch.Sample) slog.Attr {
	return slog.Any(keyMetrics, samples)
}

// Database returns an attribute that names the databases of the samples of a
// record, in place of those of the context. Each sample is recorded once in each
// of them. The attribute of a record replaces the one given to With. As for
// unwatch.WithDatabase, zero databases are ignored, and an attribute that holds
// only such leaves the default of the Recorder. It keeps the given slice, so do
// not change it before the log call returns.
func Database(databases ...unwatch.Database) slog.Attr {
	return slog.Any(keyDatabase, databases)
}

// content is what the attributes of a record hold.
type content struct {
	samples   []unwatch.Sample
	databases []unwatch.Database
	rest      []slog.Attr
}

// split separates the attributes for the Recorder from the rest, also inside
// groups. A group that holds nothing else is left out.
func split(attrs []slog.Attr) content {
	var all content
	for _, attr := range attrs {
		all = all.with(attr)
	}

	return all
}

func (c content) with(attr slog.Attr) content {
	switch attr.Value.Kind() {
	case slog.KindGroup:
		return c.withGroup(attr)
	case slog.KindAny:
		return c.withAny(attr)
	default:
		c.rest = append(c.rest, attr)
		return c
	}
}

func (c content) withGroup(attr slog.Attr) content {
	inner := split(attr.Value.Group())
	switch {
	case inner.plain():
		c.rest = append(c.rest, attr)
	case len(inner.rest) > 0:
		c.rest = append(c.rest, slog.Attr{Key: attr.Key, Value: slog.GroupValue(inner.rest...)})
	}
	c.samples = append(c.samples, inner.samples...)
	c.databases = append(c.databases, inner.databases...)

	return c
}

func (c content) withAny(attr slog.Attr) content {
	switch value := attr.Value.Any().(type) {
	case unwatch.Sample:
		c.samples = append(c.samples, value)
	case []unwatch.Sample:
		c.samples = append(c.samples, value...)
	case []unwatch.Database:
		c.databases = append(c.databases, value...)
	default:
		c.rest = append(c.rest, attr)
	}

	return c
}

// plain reports whether there is nothing for the Recorder.
func (c content) plain() bool {
	return len(c.samples) == 0 && len(c.databases) == 0
}
