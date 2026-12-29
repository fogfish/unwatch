//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package lambda_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/fogfish/faults"
	"github.com/fogfish/gold"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/storetest"
	"github.com/fogfish/unwatch/sink/direct"
	"github.com/fogfish/unwatch/store/mem"
)

type (
	Gateway  struct{}
	Requests struct{}
	Latency  struct{}
	Tenant   struct{}
	Fleet    struct{}
)

var gateway unwatch.Domain[Gateway]

const (
	numRequests = iota + 1
	numLatency
)

var (
	requests = gateway.Counter[Requests](numRequests)
	latency  = gateway.Histogram[Latency](numLatency, unwatch.Millisecond)
)

const errStore = faults.Type("store is down")

var intervals = map[string]time.Duration{
	"every invocation": unwatch.EveryInvocation,
	"every minute":     time.Minute,
}

func acme() unwatch.Database {
	return unwatch.DB(gold.ToIRI[Tenant]("acme"))
}

func globex() unwatch.Database {
	return unwatch.DB(gold.ToIRI[Tenant]("globex"))
}

func fleet() unwatch.Database {
	return unwatch.DB(gold.ToIRI[Fleet]("all"))
}

func bound(databases ...unwatch.Database) context.Context {
	return unwatch.WithDatabase(context.Background(), databases...)
}

type request struct {
	Tenant  string `json:"tenant"`
	Latency int    `json:"latency"`
}

type response struct {
	Echo string `json:"echo"`
}

type handler = func(context.Context, request) (response, error)

func answering(context.Context, request) (response, error) {
	return response{Echo: "answered"}, nil
}

func tenantAndFleet(_ context.Context, in request) []unwatch.Database {
	if in.Tenant == "" {
		return nil
	}

	return []unwatch.Database{unwatch.DB(gold.ToIRI[Tenant](in.Tenant)), fleet()}
}

func traffic() []request {
	served := []request{}
	for i := range 60 {
		served = append(served,
			request{Tenant: "acme", Latency: 1 + i},
			request{Tenant: "globex", Latency: 201 + 2*i},
			request{Tenant: "globex", Latency: 202 + 2*i},
		)
	}

	return served
}

type outcome struct {
	out      response
	err      error
	panicked any
}

func observed(h handler, ctx context.Context, in request) (seen outcome) {
	defer func() { seen.panicked = recover() }()
	seen.out, seen.err = h(ctx, in)

	return seen
}

func signalled(signal <-chan struct{}, within time.Duration) bool {
	select {
	case <-signal:
		return true
	case <-time.After(within):
		return false
	}
}

type sending struct {
	began     time.Time
	ended     time.Time
	deadline  time.Time
	bounded   bool
	databases []unwatch.Database
}

type watched struct {
	sender unwatch.Sender
	mutex  sync.Mutex
	hook   func(context.Context)
	sends  []sending
}

// Hook sets what runs before each delivery that follows.
func (w *watched) Hook(hook func(context.Context)) {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	w.hook = hook
}

// Sends returns a copy of what every call of Send saw, in the order of arrival.
func (w *watched) Sends() []sending {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	return slices.Clone(w.sends)
}

// Send records the call, runs the hook and delegates to the observed sender.
func (w *watched) Send(ctx context.Context, deliveries []unwatch.Delivery) ([]unwatch.Delivery, error) {
	turn, hook := w.begin(ctx, deliveries)
	defer w.end(turn)

	if hook != nil {
		hook(ctx)
	}

	return w.sender.Send(ctx, deliveries)
}

func (w *watched) begin(ctx context.Context, deliveries []unwatch.Delivery) (int, func(context.Context)) {
	seen := sending{began: time.Now()}
	seen.deadline, seen.bounded = ctx.Deadline()
	for _, delivery := range deliveries {
		seen.databases = append(seen.databases, delivery.Database)
	}

	w.mutex.Lock()
	defer w.mutex.Unlock()
	w.sends = append(w.sends, seen)

	return len(w.sends) - 1, w.hook
}

func (w *watched) end(turn int) {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	w.sends[turn].ended = time.Now()
}

type fixture struct {
	clock    func() time.Time
	store    *storetest.Observer
	sender   *watched
	recorder *unwatch.Recorder
	reader   *unwatch.Reader
}

func assembled(config unwatch.Config) (fixture, error) {
	memory, errMemory := mem.New(config)
	schema, errSchema := unwatch.NewSchema(requests, latency)
	store := storetest.Observe(memory)
	sink, errSink := direct.New(store, "env-1", config)
	sender := &watched{sender: sink}
	recorder, errRecorder := unwatch.NewRecorder(config, schema, sender)
	reader, errReader := unwatch.NewReader(config, schema, store)

	clock := config.Clock
	if clock == nil {
		clock = time.Now
	}

	made := fixture{clock: clock, store: store, sender: sender, recorder: recorder, reader: reader}
	return made, errors.Join(errMemory, errSchema, errSink, errRecorder, errReader)
}

func assembling(t *testing.T, config unwatch.Config) fixture {
	t.Helper()

	made, err := assembled(config)
	it.Then(t).Must(it.Nil(err))

	return made
}

// pending returns a fixture that holds one sample of acme that is older than
// the flush interval.
func pending(t *testing.T, interval time.Duration) fixture {
	t.Helper()

	f := assembling(t, unwatch.Config{FlushInterval: interval})
	f.recorder.Record(bound(acme()), requests.Add(1))
	time.Sleep(2 * time.Minute)

	return f
}

func forEachInterval(t *testing.T, check func(t *testing.T, interval time.Duration)) {
	for name, interval := range intervals {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) { check(t, interval) })
		})
	}
}

// counting records one request in the databases of its context.
func (f fixture) counting(ctx context.Context, in request) (response, error) {
	f.recorder.Record(ctx, requests.Add(1))

	return response{Echo: in.Tenant}, nil
}

func (f fixture) sum(db unwatch.Database) (float64, error) {
	now := f.clock()
	points, err := f.reader.Fetch(context.Background(), db, unwatch.Query{
		Stream: requests, Func: unwatch.Sum, From: now.Add(-time.Hour), To: now.Add(time.Minute),
	})

	total := 0.0
	for _, point := range points {
		if point.Known {
			total += point.Value
		}
	}

	return total, err
}

func (f fixture) total(t *testing.T, db unwatch.Database) float64 {
	t.Helper()

	total, err := f.sum(db)
	it.Then(t).Must(it.Nil(err))

	return total
}

func failing(context.Context, storetest.Update) (bool, error) {
	return false, errStore
}

func hanging(ctx context.Context, _ storetest.Update) (bool, error) {
	<-ctx.Done()

	return false, ctx.Err()
}
