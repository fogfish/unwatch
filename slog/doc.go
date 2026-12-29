//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package slog records metrics through log/slog, so that an application calls
// one API for its logs and its metrics. Its Handler takes the samples out of
// each log record, gives them to a Recorder and passes the rest to the next
// handler:
//
//	import (
//		"log/slog"
//
//		unwatchslog "github.com/fogfish/unwatch/slog"
//	)
//
//	log := slog.New(unwatchslog.NewHandler(slog.NewJSONHandler(os.Stdout, nil), rec))
//
//	log.InfoContext(ctx, "request",
//		unwatchslog.Metrics(requests.Add(1), latency.By.Query.Observe(12)),
//		slog.String("op", "query"),
//	)
//
// The samples are recorded also when the next handler does not log the level. A
// production system can log errors only and still measure every request.
//
// The databases of the samples are those of the attribute Database, or else of
// the context, which unwatch.WithDatabase binds, or else the DefaultDatabase of
// the Recorder. Attributes that are given to With belong to every record of that
// logger, so a logger can name the database once:
//
//	tenantLog := log.With(unwatchslog.Database(tenant, fleet))
//
// The Handler never flushes, because a log call does no I/O for metrics. Flush
// the Recorder as without this package, or with the middleware of package
// github.com/fogfish/unwatch/lambda.
package slog
