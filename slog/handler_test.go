//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package slog_test

import (
	"bytes"
	"context"
	"encoding/json"
	stderrors "errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"testing/slogtest"
	"time"

	"github.com/fogfish/gold"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/sink/direct"
	unwatchslog "github.com/fogfish/unwatch/slog"
	"github.com/fogfish/unwatch/store/mem"
)

type (
	Gateway  struct{}
	Requests struct{}
	Latency  struct{}
	Tenant   struct{}
)

// Operations are the labels of latency. Add new ones at the end only.
type Operations struct {
	Query unwatch.Histogram
}

var gateway unwatch.Domain[Gateway]

const (
	numRequests = iota + 1
	numLatency
)

var (
	_ slog.Handler = unwatchslog.Handler{}

	requests = gateway.Counter[Requests](numRequests)
	latency  = gateway.HistogramBy[Latency, Operations](numLatency, unwatch.Millisecond)

	acme   = unwatch.DB(gold.ToIRI[Tenant]("acme"))
	globex = unwatch.DB(gold.ToIRI[Tenant]("globex"))
	home   = unwatch.DB(gold.ToIRI[Tenant]("home"))

	now = time.Date(2026, 12, 28, 9, 5, 20, 0, time.UTC)
)

type fixture struct {
	rec    *unwatch.Recorder
	reader *unwatch.Reader
	out    *bytes.Buffer
	log    *slog.Logger
}

func untimed(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) == 0 && attr.Key == slog.TimeKey {
		return slog.Attr{}
	}

	return attr
}

func setup(t *testing.T) fixture {
	t.Helper()

	config := unwatch.Config{DefaultDatabase: home, Clock: func() time.Time { return now }}
	schema, errSchema := unwatch.NewSchema(requests, latency)
	store, errStore := mem.New(config)
	sink, errSink := direct.New(store, "test", config)
	rec, errRecorder := unwatch.NewRecorder(config, schema, sink)
	reader, errReader := unwatch.NewReader(config, schema, store)
	it.Then(t).Must(it.Nil(stderrors.Join(errSchema, errStore, errSink, errRecorder, errReader)))

	out := &bytes.Buffer{}
	next := slog.NewTextHandler(out, &slog.HandlerOptions{ReplaceAttr: untimed})

	return fixture{rec: rec, reader: reader, out: out, log: slog.New(unwatchslog.NewHandler(next, rec))}
}

// counts returns the requests recorded in acme, globex and home.
func (f fixture) counts(t *testing.T) []float64 {
	t.Helper()
	it.Then(t).Must(it.Nil(f.rec.Flush(context.Background())))

	counts := []float64{}
	for _, db := range []unwatch.Database{acme, globex, home} {
		series, err := f.reader.Fetch(context.Background(), db, unwatch.Query{
			Stream: requests, Func: unwatch.Sum, From: now.Truncate(time.Minute), To: now,
		})
		it.Then(t).Must(it.Nil(err))

		total := 0.0
		for _, point := range series {
			total += point.Value
		}
		counts = append(counts, total)
	}

	return counts
}

func TestHandler(t *testing.T) {
	t.Parallel()

	one := unwatchslog.Metrics(requests.Add(1))
	bound := unwatch.WithDatabase(context.Background(), acme)

	for name, c := range map[string]struct {
		log    func(*slog.Logger)
		logged string
		counts []float64
	}{
		"removes the samples from the log": {
			func(log *slog.Logger) { log.InfoContext(bound, "hit", one, slog.String("op", "get")) },
			"level=INFO msg=hit op=get\n", []float64{1, 0, 0},
		},
		"records when the level is disabled": {
			func(log *slog.Logger) { log.DebugContext(bound, "hit", one) },
			"", []float64{1, 0, 0},
		},
		"uses the default without a context": {
			func(log *slog.Logger) { log.Info("hit", one) },
			"level=INFO msg=hit\n", []float64{0, 0, 1},
		},
		"prefers the named databases to the context": {
			func(log *slog.Logger) { log.InfoContext(bound, "hit", one, unwatchslog.Database(globex, home)) },
			"level=INFO msg=hit\n", []float64{0, 1, 1},
		},
		"remembers the database of With": {
			func(log *slog.Logger) {
				log = log.With("tenant", "acme", unwatchslog.Database(acme))
				log.Info("hit", one)
				log.Info("hit", one, unwatchslog.Database(globex))
			},
			"level=INFO msg=hit tenant=acme\nlevel=INFO msg=hit tenant=acme\n", []float64{1, 1, 0},
		},
		"records the samples of With with each record": {
			func(log *slog.Logger) {
				log = log.With(one)
				log.InfoContext(bound, "a")
				log.InfoContext(bound, "b", one)
			},
			"level=INFO msg=a\nlevel=INFO msg=b\n", []float64{3, 0, 0},
		},
		"finds samples in groups": {
			func(log *slog.Logger) {
				log.WithGroup("http").InfoContext(bound, "hit",
					slog.Group("in", one, slog.Int("size", 7)), slog.Group("only", one))
			},
			"level=INFO msg=hit http.in.size=7\n", []float64{2, 0, 0},
		},
		"accepts a sample as a value": {
			func(log *slog.Logger) { log.InfoContext(bound, "hit", "requests", requests.Add(2)) },
			"level=INFO msg=hit\n", []float64{2, 0, 0},
		},
		"accepts a sample as an argument": {
			func(log *slog.Logger) {
				args := []any{requests.Add(2), slog.String("op", "get")}
				log.InfoContext(bound, "hit", args...)
			},
			"level=INFO msg=hit op=get\n", []float64{2, 0, 0},
		},
		"passes a plain record on": {
			func(log *slog.Logger) { log.Info("hit", slog.Group("g", slog.Int("n", 1))) },
			"level=INFO msg=hit g.n=1\n", []float64{0, 0, 0},
		},
		"falls back to the default for a zero database": {
			func(log *slog.Logger) { log.InfoContext(bound, "hit", one, unwatchslog.Database(unwatch.Database{})) },
			"level=INFO msg=hit\n", []float64{0, 0, 1},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := setup(t)
			c.log(f.log)

			it.Then(t).Should(
				it.Equal(f.out.String(), c.logged),
				it.Seq(f.counts(t)).Equal(c.counts...),
			)
		})
	}
}

func TestHandlerCountsWhatItCannotRecord(t *testing.T) {
	t.Parallel()

	f := setup(t)
	f.log.Info("hit", unwatchslog.Metrics(requests.Add(-1)))

	it.Then(t).Should(it.Equal(f.rec.Drops().Invalid, uint64(1)))
}

func TestHandlerWithoutParts(t *testing.T) {
	t.Parallel()

	for _, handler := range []slog.Handler{unwatchslog.Handler{}, unwatchslog.NewHandler(nil, nil)} {
		log := slog.New(handler).With("a", 1).WithGroup("g")
		log.Info("hit", unwatchslog.Metrics(requests.Add(1)), slog.Int("n", 1))
	}

	var out bytes.Buffer
	slog.New(unwatchslog.NewHandler(slog.NewTextHandler(&out, &slog.HandlerOptions{ReplaceAttr: untimed}), nil)).
		Info("hit", unwatchslog.Metrics(requests.Add(1)))

	it.Then(t).Should(it.Equal(out.String(), "level=INFO msg=hit\n"))
}

type broken struct{ slog.Handler }

func (broken) Handle(context.Context, slog.Record) error { return io.ErrClosedPipe }

func TestHandlerReturnsErrorOfNext(t *testing.T) {
	t.Parallel()

	handler := unwatchslog.NewHandler(broken{slog.NewTextHandler(io.Discard, nil)}, nil)
	record := slog.NewRecord(now, slog.LevelInfo, "hit", 0)
	record.AddAttrs(unwatchslog.Metrics(requests.Add(1)))

	it.Then(t).Should(it.True(stderrors.Is(handler.Handle(context.Background(), record), io.ErrClosedPipe)))
}

func TestHandlerIsConcurrent(t *testing.T) {
	t.Parallel()

	f := setup(t)
	log := f.log.With(unwatchslog.Database(acme))

	var group sync.WaitGroup
	for range 50 {
		group.Go(func() { log.With("n", 1).Info("hit", unwatchslog.Metrics(requests.Add(1))) })
	}
	group.Wait()

	it.Then(t).Should(it.Seq(f.counts(t)).Equal(50, 0, 0))
}

func TestHandlerConformsToSlog(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	handler := unwatchslog.NewHandler(slog.NewJSONHandler(&out, nil), nil)

	err := slogtest.TestHandler(handler, func() []map[string]any {
		records := []map[string]any{}
		for line := range bytes.Lines(out.Bytes()) {
			record := map[string]any{}
			it.Then(t).Must(it.Nil(json.Unmarshal(line, &record)))
			records = append(records, record)
		}

		return records
	})

	it.Then(t).Should(it.Nil(err))
}
