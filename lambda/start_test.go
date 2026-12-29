//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

//go:build unix

package lambda_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strconv"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	unwatchlambda "github.com/fogfish/unwatch/lambda"
)

const childMark = "UNWATCH_LAMBDA_CHILD"

// TestMain runs the tests, or, in the child process of a test, a program whose
// main is the one line with Start.
func TestMain(m *testing.M) {
	if os.Getenv(childMark) != "" {
		child()
		return
	}
	os.Exit(m.Run())
}

func child() {
	schema, errSchema := unwatch.NewSchema(requests, latency)
	sender := reporting{url: "http://" + os.Getenv("AWS_LAMBDA_RUNTIME_API") + "/test/delivery"}
	rec, errRecorder := unwatch.NewRecorder(unwatch.Config{}, schema, sender)
	if err := errors.Join(errSchema, errRecorder); err != nil {
		panic(err)
	}
	unwatchlambda.Start(rec, childHandler(rec))
}

func childHandler(rec *unwatch.Recorder) handler {
	return func(ctx context.Context, in request) (response, error) {
		if in.Latency < 0 {
			panic("negative latency")
		}
		rec.Record(unwatch.WithDatabase(ctx, acme()), requests.Add(1))
		return response{Echo: in.Tenant}, nil
	}
}

type report struct {
	Database string `json:"database"`
	Page     int64  `json:"page"`
	Segment  []byte `json:"segment"`
}

// reporting is the sender of the child, which posts each delivery to the
// stand-in of the runtime.
type reporting struct{ url string }

// Send posts the deliveries in turn and returns those from the first that
// failed.
func (r reporting) Send(ctx context.Context, deliveries []unwatch.Delivery) ([]unwatch.Delivery, error) {
	for i, delivery := range deliveries {
		if err := r.post(ctx, delivery); err != nil {
			return deliveries[i:], err
		}
	}

	return nil, nil
}

func (r reporting) post(ctx context.Context, delivery unwatch.Delivery) error {
	body, errBody := json.Marshal(report{
		Database: delivery.Database.String(), Page: delivery.Slot.Page(), Segment: delivery.Segment,
	})
	req, errRequest := http.NewRequestWithContext(ctx, http.MethodPost, r.url, bytes.NewReader(body))
	if err := errors.Join(errBody, errRequest); err != nil {
		return err
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}

	return res.Body.Close()
}

// runtimeAPI stands in for the runtime and extensions API of Lambda.
type runtimeAPI struct {
	events      chan request
	responses   chan []byte
	failures    chan []byte
	deliveries  chan report
	released    chan struct{}
	invocations atomic.Int64
}

func (api *runtimeAPI) routes(t *testing.T) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /2018-06-01/runtime/invocation/next", api.next)
	mux.HandleFunc("POST /2018-06-01/runtime/invocation/{id}/response", accept(api.responses))
	mux.HandleFunc("POST /2018-06-01/runtime/invocation/{id}/error", accept(api.failures))
	mux.HandleFunc("POST /2020-01-01/extension/register", register)
	mux.HandleFunc("GET /2020-01-01/extension/event/next", api.block)
	mux.HandleFunc("POST /test/delivery", api.delivery)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unknown request %s %s", r.Method, r.URL.Path)
		http.NotFound(w, r)
	})

	return mux
}

func (api *runtimeAPI) next(w http.ResponseWriter, r *http.Request) {
	select {
	case event := <-api.events:
		deadline := time.Now().Add(10 * time.Second).UnixMilli()
		w.Header().Set("Lambda-Runtime-Aws-Request-Id", strconv.FormatInt(api.invocations.Add(1), 10))
		w.Header().Set("Lambda-Runtime-Deadline-Ms", strconv.FormatInt(deadline, 10))
		_ = json.NewEncoder(w).Encode(event)
	case <-api.released:
	case <-r.Context().Done():
	}
}

func register(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Lambda-Extension-Identifier", "unwatch-test")
}

func (api *runtimeAPI) block(_ http.ResponseWriter, r *http.Request) {
	select {
	case <-api.released:
	case <-r.Context().Done():
	}
}

func accept(into chan<- []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		into <- body
		w.WriteHeader(http.StatusAccepted)
	}
}

func (api *runtimeAPI) delivery(w http.ResponseWriter, r *http.Request) {
	var made report
	if err := json.NewDecoder(r.Body).Decode(&made); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	api.deliveries <- made
}

// function is the child process and the stand-in that serves it.
type function struct {
	api    *runtimeAPI
	ctx    context.Context
	cmd    *exec.Cmd
	output bytes.Buffer
	exited chan struct{}
}

// started runs the child against a new stand-in and ends both with the test.
func started(t *testing.T) *function {
	t.Helper()

	api := &runtimeAPI{
		events: make(chan request, 8), responses: make(chan []byte, 8), failures: make(chan []byte, 8),
		deliveries: make(chan report, 8), released: make(chan struct{}),
	}
	server := httptest.NewServer(api.routes(t))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(func() {
		cancel()
		close(api.released)
		server.Close()
	})

	f := &function{api: api, ctx: ctx, cmd: exec.CommandContext(ctx, os.Args[0]), exited: make(chan struct{})}
	f.start(t, server.Listener.Addr().String())

	return f
}

func (f *function) start(t *testing.T, address string) {
	t.Helper()

	f.cmd.Env = append(os.Environ(),
		"AWS_LAMBDA_RUNTIME_API="+address,
		"AWS_LAMBDA_FUNCTION_NAME=unwatch-test",
		childMark+"=1",
	)
	f.cmd.Stdout, f.cmd.Stderr = &f.output, &f.output
	it.Then(t).Must(it.Nil(f.cmd.Start()))

	go func() {
		_ = f.cmd.Wait()
		close(f.exited)
	}()
	t.Cleanup(func() { f.stop(t) })
}

func (f *function) stop(t *testing.T) {
	_ = f.cmd.Process.Kill()
	<-f.exited
	if t.Failed() {
		t.Log(f.output.String())
	}
}

// ends waits for the child and tells whether it ended by itself.
func (f *function) ends() bool {
	<-f.exited

	return f.ctx.Err() == nil
}

// received returns the next value that the child sent to the stand-in, and
// fails the test when the child ends or the time is over without one.
func received[T any](t *testing.T, f *function, from <-chan T, what string) T {
	t.Helper()

	select {
	case value := <-from:
		return value
	case <-f.exited:
	case <-f.ctx.Done():
	}

	select {
	case value := <-from:
		return value
	default:
		t.Fatalf("the function gave no %s", what)
	}

	var none T
	return none
}

func (f *function) invoke(t *testing.T, in request) response {
	t.Helper()

	var out response
	f.api.events <- in
	body := received(t, f, f.api.responses, "response")
	it.Then(t).Must(it.Nil(json.Unmarshal(body, &out)))

	return out
}

// stored receives deliveries until they hold the wanted number of requests of
// acme, and returns that number.
func (f *function) stored(t *testing.T, want int64) int64 {
	t.Helper()

	total := int64(0)
	for total < want {
		made := received(t, f, f.api.deliveries, "delivery")
		it.Then(t).Must(it.Equal(made.Database, acme().String()))
		total += countOf(t, made)
	}

	return total
}

func countOf(t *testing.T, made report) int64 {
	t.Helper()

	schema, errSchema := unwatch.NewSchema(requests, latency)
	settings, errSettings := unwatch.Config{}.Resolve()
	it.Then(t).Must(it.Nil(errSchema), it.Nil(errSettings))

	finest := settings.Archives[0]
	start := time.Unix(made.Page*int64(finest.Page/time.Second), 0)
	rows, err := schema.Decode(made.Segment, start, finest.Step)
	it.Then(t).Must(it.Nil(err))

	total := int64(0)
	for cell := range rows.Cells() {
		total += cell.Sum()
	}

	return total
}

// Scenario 6.1 from specs/008-lambda-middleware/spec.md
func TestStartServesAndFlushesAtShutdown(t *testing.T) {
	t.Parallel()

	f := started(t)

	for _, tenant := range []string{"acme", "globex", "initech"} {
		answer := f.invoke(t, request{Tenant: tenant})
		it.Then(t).Should(it.Equal(answer, response{Echo: tenant}))
	}
	early := len(f.api.deliveries)
	it.Then(t).Must(it.Nil(f.cmd.Process.Signal(syscall.SIGTERM)))
	counted := f.stored(t, 3)

	it.Then(t).Should(
		it.Equal(early, 0),
		it.Equal(counted, 3),
	)
}

func TestStartHandlerPanic(t *testing.T) {
	t.Parallel()

	f := started(t)

	f.api.events <- request{Latency: -1}
	failure := received(t, f, f.api.failures, "report of the panic")
	ended := f.ends()

	it.Then(t).Should(
		it.True(bytes.Contains(failure, []byte("negative latency"))),
		it.True(ended),
	)
}
