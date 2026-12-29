//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"context"
	stderrors "errors"
	"fmt"
	"iter"
	"math"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/storetest"
)

type (
	Queued       struct{}
	Transactions struct{}
)

const (
	numQueued = numUnlisted + 1 + iota
	numTransactions
)

var (
	queued       = unwatch.Gauge[Gateway, Queued](numQueued, unwatch.Item).Heartbeat(5 * time.Minute)
	transactions = unwatch.Gauge[Gateway, Transactions](numTransactions, unwatch.Item)
)

func readSchema() (unwatch.Schema, error) {
	return unwatch.NewSchema(requests, errors, latency, storage, calls, queued, transactions)
}

func quarter() unwatch.Archive {
	return defaultArchives()[1]
}

func coarsest() unwatch.Archive {
	return defaultArchives()[2]
}

// journal is a store in memory that records the start and the end of every
// Range, runs a hook after the end of a chosen archive and fails on request.
type journal struct {
	*storetest.Memory
	mutex   sync.Mutex
	entries []string
	after   map[int]func()
	failure error
}

func newJournal(config unwatch.Config) (*journal, error) {
	memory, err := storetest.NewMemory(config)

	return &journal{Memory: memory, after: map[int]func(){}}, err
}

func (j *journal) note(what string, archive int) {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	j.entries = append(j.entries, fmt.Sprintf("%s %d", what, archive))
}

func (j *journal) noted() []string {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	return slices.Clone(j.entries)
}

// Range records the end of a request only when the caller reads it to its end.
func (j *journal) Range(ctx context.Context, db unwatch.Database, archive int, from, to time.Time) iter.Seq2[unwatch.Chunk, error] {
	return func(yield func(unwatch.Chunk, error) bool) {
		j.note("begin", archive)
		if j.failure != nil {
			yield(unwatch.Chunk{}, j.failure)
			return
		}

		for chunk, err := range j.Memory.Range(ctx, db, archive, from, to) {
			if !yield(chunk, err) {
				return
			}
		}

		j.note("end", archive)
		if hook := j.after[archive]; hook != nil {
			hook()
		}
	}
}

type readerSetup struct {
	reader *unwatch.Reader
	store  *journal
	clock  *testClock
}

func assembleReader(config unwatch.Config) (readerSetup, error) {
	timer := &testClock{at: exampleTime}
	config.Clock = timer.now
	schema, errSchema := readSchema()
	store, errStore := newJournal(config)
	reader, errReader := unwatch.NewReader(config, schema, store)

	return readerSetup{reader: reader, store: store, clock: timer}, stderrors.Join(errSchema, errStore, errReader)
}

func reading(t *testing.T, config unwatch.Config) readerSetup {
	t.Helper()

	setup, err := assembleReader(config)
	it.Then(t).Must(it.Nil(err))

	return setup
}

func appendSegment(store unwatch.Store, db unwatch.Database, archive unwatch.Archive, at time.Time, chunk int, id string, segment []byte) error {
	slot, errSlot := archive.At(at)
	key, errKey := slot.Key(db, chunk)
	name, errName := unwatch.NewSegmentID(id)
	if err := stderrors.Join(errSlot, errKey, errName); err != nil {
		return err
	}

	_, err := store.Append(context.Background(), key, name, segment)

	return err
}

func byPage(archive unwatch.Archive, records []record) map[time.Time][]record {
	span := seconds(archive.Page)
	found := map[time.Time][]record{}
	for _, r := range records {
		start := time.Unix(r.at.Unix()/span*span, 0).UTC()
		found[start] = append(found[start], r)
	}

	return found
}

// appendRecords folds the records into rows of the step of the archive and
// appends one segment of them to each of their pages.
func appendRecords(store unwatch.Store, schema unwatch.Schema, db unwatch.Database, archive unwatch.Archive, chunk int, id string, records ...record) error {
	for start, held := range byPage(archive, records) {
		segment, err := schema.Encode(rowsOf(archive.Step, held...), start)
		if err != nil {
			return err
		}
		if err := appendSegment(store, db, archive, start, chunk, id, segment); err != nil {
			return err
		}
	}

	return nil
}

func put(t *testing.T, store unwatch.Store, archive unwatch.Archive, chunk int, id string, records ...record) {
	t.Helper()

	schema, errSchema := readSchema()
	err := appendRecords(store, schema, acme(), archive, chunk, id, records...)

	it.Then(t).Must(it.Nil(errSchema), it.Nil(err))
}

// rendered writes each point as its time, value, count and known mark, so that
// whole series are compared at once.
func rendered(series []unwatch.Point) []string {
	lines := make([]string, len(series))
	for i, p := range series {
		lines[i] = fmt.Sprintf("%s %g %d %t", p.Time.Format(time.RFC3339), p.Value, p.Count, p.Known)
	}

	return lines
}

func knownAt(at time.Time, value float64, count uint64) unwatch.Point {
	return unwatch.Point{Time: at, Value: value, Count: count, Known: true}
}

func unknownAt(at time.Time) unwatch.Point {
	return unwatch.Point{Time: at}
}

// zeros is a series of n points that are all zero and known.
func zeros(from time.Time, step time.Duration, n int) []unwatch.Point {
	points := make([]unwatch.Point, n)
	for i := range points {
		points[i] = knownAt(from.Add(time.Duration(i)*step), 0, 0)
	}

	return points
}

// unknowns is a series of n points that are all unknown.
func unknowns(from time.Time, step time.Duration, n int) []unwatch.Point {
	points := make([]unwatch.Point, n)
	for i := range points {
		points[i] = unknownAt(from.Add(time.Duration(i) * step))
	}

	return points
}

func counterFunctions() []unwatch.Func {
	return []unwatch.Func{unwatch.Rate, unwatch.Sum}
}

func gaugeFunctions() []unwatch.Func {
	return []unwatch.Func{unwatch.Average, unwatch.Min, unwatch.Max, unwatch.Last, unwatch.Delta}
}

func histogramFunctions() []unwatch.Func {
	return []unwatch.Func{
		unwatch.Rate, unwatch.Sum, unwatch.Average, unwatch.Min, unwatch.Max,
		unwatch.P50, unwatch.P99, unwatch.P999, unwatch.Quantile(0.25),
	}
}

// asking is the query once for each of the functions.
func asking(query unwatch.Query, functions []unwatch.Func) []unwatch.Query {
	queries := make([]unwatch.Query, len(functions))
	for i, function := range functions {
		queries[i] = query
		queries[i].Func = function
	}

	return queries
}

func summed(series []unwatch.Point) float64 {
	sum := 0.0
	for _, p := range series {
		sum += p.Value
	}

	return sum
}

func fetched(t *testing.T, setup readerSetup, query unwatch.Query) []unwatch.Point {
	t.Helper()

	series, err := setup.reader.Fetch(context.Background(), acme(), query)
	it.Then(t).Should(it.Nil(err))

	return series
}

func lastHour() unwatch.Query {
	return unwatch.Query{Stream: requests, Func: unwatch.Sum, From: exampleTime.Add(-time.Hour), To: exampleTime}
}

// recent is a setup with one sample of requests five minutes ago.
func recent(t *testing.T) readerSetup {
	t.Helper()

	setup := reading(t, unwatch.Config{})
	put(t, setup.store, finest(), 0, "aaaaaaaa", record{requests.Add(1), clock(9, 0, 10)})

	return setup
}

func refuses(t *testing.T, setup readerSetup, query unwatch.Query, want error) {
	t.Helper()

	series, err := setup.reader.Fetch(context.Background(), acme(), query)

	it.Then(t).Should(
		it.True(series == nil),
		it.True(stderrors.Is(err, want)),
	)
}

// Scenario 1.1 from specs/007-reader/spec.md
func TestReaderSumsAnHourByMinutes(t *testing.T) {
	t.Parallel()

	setup := reading(t, unwatch.Config{})
	put(t, setup.store, finest(), 0, "aaaaaaaa",
		record{requests.Add(1), clock(8, 0, 10)}, record{requests.Add(1), clock(8, 0, 50)},
		record{requests.Add(5), clock(8, 30, 0)}, record{requests.Add(2), clock(8, 59, 59)},
	)

	series := fetched(t, setup, unwatch.Query{
		Stream: requests, Func: unwatch.Sum, From: clock(8, 0, 0), To: clock(9, 0, 0), MaxPoints: 500,
	})
	want := zeros(clock(8, 0, 0), time.Minute, 60)
	want[0].Value, want[30].Value, want[59].Value = 2, 5, 2

	it.Then(t).Should(it.Seq(rendered(series)).Equal(rendered(want)...))
}

// Scenario 1.2 from specs/007-reader/spec.md
func TestReaderSelectsTheStepThatFits(t *testing.T) {
	t.Parallel()

	setup := recent(t)
	query := unwatch.Query{Stream: requests, Func: unwatch.Sum, From: exampleTime.Add(-7 * day), To: exampleTime, MaxPoints: 1000}
	fine := fetched(t, setup, query)
	query.MaxPoints = 500
	coarse := fetched(t, setup, query)

	it.Then(t).Must(it.Equal(len(fine), 673), it.Equal(len(coarse), 43))
	it.Then(t).Should(
		it.Equal(fine[1].Time.Sub(fine[0].Time), 15*time.Minute),
		it.Equal(coarse[1].Time.Sub(coarse[0].Time), 4*time.Hour),
		it.Equal(summed(fine), 1),
		it.Equal(summed(coarse), 1),
	)
}

func coversWith(t *testing.T, series []unwatch.Point, from time.Time, step time.Duration) {
	t.Helper()

	it.Then(t).Must(it.True(len(series) > 1), it.True(len(series) <= 500), it.True(step > 0))
	first, last := series[0].Time, series[len(series)-1].Time

	it.Then(t).Should(
		it.Equal(series[1].Time.Sub(first), step),
		it.Equal(first.Unix()%seconds(step), 0),
		it.True(!first.After(from) && first.Add(step).After(from)),
		it.True(last.Before(exampleTime) && !last.Add(step).Before(exampleTime)),
	)
}

// Scenario 1.3 from specs/007-reader/spec.md
func TestReaderFoldsTheCoarsestArchiveOverALongRange(t *testing.T) {
	t.Parallel()

	from := exampleTime.Add(-400 * day)
	series := fetched(t, recent(t), unwatch.Query{
		Stream: requests, Func: unwatch.Sum, From: from, To: exampleTime, MaxPoints: 500,
	})

	coversWith(t, series, from, 20*time.Hour)
}

// Scenario 1.4 from specs/007-reader/spec.md
func TestReaderAnswersARangeBeyondRetention(t *testing.T) {
	t.Parallel()

	from := exampleTime.Add(-500 * day)
	series := fetched(t, recent(t), unwatch.Query{
		Stream: requests, Func: unwatch.Sum, From: from, To: exampleTime, MaxPoints: 500,
	})

	coversWith(t, series, from, 28*time.Hour)
}

// Scenario 1.5 from specs/007-reader/spec.md
func TestReaderReturnsNothingForADatabaseWithoutPages(t *testing.T) {
	t.Parallel()

	setup := recent(t)
	empty, err := setup.reader.Fetch(context.Background(), globex(), lastHour())
	found := fetched(t, setup, lastHour())

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(len(empty), 0),
		it.True(len(found) > 0),
	)
}

// Scenario 1.6 from specs/007-reader/spec.md
func TestReaderDoesNotReadAnEmptyRange(t *testing.T) {
	t.Parallel()

	setup := recent(t)
	query := lastHour()
	query.To = query.From
	same := fetched(t, setup, query)
	query.To = query.From.Add(-time.Hour)
	reversed := fetched(t, setup, query)
	asked := len(setup.store.noted())
	fetched(t, setup, lastHour())

	it.Then(t).Should(
		it.Equal(len(same)+len(reversed), 0),
		it.Equal(asked, 0),
		it.True(len(setup.store.noted()) > 0),
	)
}

// Scenario 1.7 from specs/007-reader/spec.md
func TestReaderCountsTheSamplesOfOneLabel(t *testing.T) {
	t.Parallel()

	setup, at := reading(t, unwatch.Config{}), clock(8, 0, 10)
	put(t, setup.store, finest(), 0, "aaaaaaaa",
		record{latency.With("query").Observe(10), at}, record{latency.Observe(100), at},
		record{latency.Observe(200), at}, record{calls.With("read").Add(3), at},
		record{calls.Add(7), at}, record{calls.With("write").Add(11), at},
	)

	sums := []float64{}
	for _, query := range []unwatch.Query{
		{Stream: latency.With("query")}, {Stream: latency}, {Stream: calls.With("read")}, {Stream: calls},
	} {
		query.Func, query.From, query.To = unwatch.Sum, clock(8, 0, 0), clock(9, 0, 0)
		sums = append(sums, summed(fetched(t, setup, query)))
	}

	it.Then(t).Should(it.Seq(sums).Equal(10, 300, 3, 7))
}

// Scenario 1.8 from specs/007-reader/spec.md
func TestReaderRefusesAQueryThatItCannotAnswer(t *testing.T) {
	t.Parallel()

	setup := recent(t)
	for _, refused := range []struct {
		query unwatch.Query
		want  error
	}{
		{unwatch.Query{Stream: requests, Func: unwatch.Quantile(0.5)}, unwatch.ErrInvalidQuery},
		{unwatch.Query{Stream: unlisted, Func: unwatch.Sum}, unwatch.ErrUnknownStream},
		{unwatch.Query{Stream: latency, Func: unwatch.Quantile(1.5)}, unwatch.ErrInvalidQuery},
		{unwatch.Query{Stream: latency, Func: unwatch.Quantile(-0.1)}, unwatch.ErrInvalidQuery},
		{unwatch.Query{Stream: latency, Func: unwatch.Quantile(math.NaN())}, unwatch.ErrInvalidQuery},
		{unwatch.Query{Stream: requests, Func: unwatch.Sum, MaxPoints: -1}, unwatch.ErrInvalidQuery},
	} {
		query := refused.query
		query.From, query.To = exampleTime.Add(-time.Hour), exampleTime
		refuses(t, setup, query, refused.want)
	}
}

func TestReaderRefusesAQueryWithoutStreamOrFunction(t *testing.T) {
	t.Parallel()

	setup := recent(t)
	for _, query := range []unwatch.Query{
		{Func: unwatch.Sum},
		{Stream: (*unwatch.CounterStream[Gateway, Requests])(nil), Func: unwatch.Sum},
		{Stream: unwatch.CounterSelection{}, Func: unwatch.Sum},
		{Stream: requests},
	} {
		query.From, query.To = exampleTime.Add(-time.Hour), exampleTime
		refuses(t, setup, query, unwatch.ErrInvalidQuery)
	}

	empty := unwatch.Query{Stream: requests, Func: unwatch.P99, From: exampleTime, To: exampleTime}
	refuses(t, setup, empty, unwatch.ErrInvalidQuery)
}

func TestReaderRefusesATimeThatNoPageHolds(t *testing.T) {
	t.Parallel()

	setup := recent(t)
	early, late := time.Date(1969, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2200, 1, 1, 0, 0, 0, 0, time.UTC)

	query := lastHour()
	query.From = early
	refuses(t, setup, query, unwatch.ErrOutOfRange)

	query = lastHour()
	query.To = late
	refuses(t, setup, query, unwatch.ErrOutOfRange)

	query.From, query.To = early, early
	before := fetched(t, setup, query)
	query.From, query.To = late, late

	it.Then(t).Should(it.Equal(len(before)+len(fetched(t, setup, query)), 0))
}

func TestReaderIsNotMadeFromAWrongArgument(t *testing.T) {
	t.Parallel()

	schema, errSchema := readSchema()
	store, errStore := newJournal(unwatch.Config{})
	it.Then(t).Must(it.Nil(errSchema), it.Nil(errStore))

	for _, wrong := range []struct {
		config unwatch.Config
		schema unwatch.Schema
		store  unwatch.Store
	}{
		{unwatch.Config{}, unwatch.Schema{}, store},
		{unwatch.Config{}, schema, nil},
		{unwatch.Config{FlushInterval: -2}, schema, store},
	} {
		reader, err := unwatch.NewReader(wrong.config, wrong.schema, wrong.store)

		it.Then(t).Should(
			it.True(reader == nil),
			it.True(stderrors.Is(err, unwatch.ErrInvalidConfig)),
		)
	}
}

func messageOf(err error) string {
	if err == nil {
		return ""
	}

	return err.Error()
}

func TestReaderRefusesQueueMode(t *testing.T) {
	t.Parallel()

	schema, errSchema := readSchema()
	store, errStore := newJournal(unwatch.Config{})
	it.Then(t).Must(it.Nil(errSchema), it.Nil(errStore))

	_, err := unwatch.NewReader(unwatch.Config{Sink: unwatch.Queue}, schema, store)

	it.Then(t).Should(
		it.True(stderrors.Is(err, unwatch.ErrNotImplemented)),
		it.String(messageOf(err)).Contain("queue mode"),
	)
}

func TestReaderThatNewReaderDidNotMake(t *testing.T) {
	t.Parallel()

	for _, reader := range []*unwatch.Reader{nil, {}} {
		series, err := reader.Fetch(context.Background(), acme(), lastHour())
		_, errAll := reader.FetchAll(context.Background(), acme(), exampleTime.Add(-time.Hour), exampleTime, 500)

		it.Then(t).Should(
			it.True(series == nil),
			it.True(stderrors.Is(err, unwatch.ErrInvalidConfig)),
			it.True(stderrors.Is(errAll, unwatch.ErrInvalidConfig)),
		)
	}
}

func TestReaderKeepsTheContextOfTheCaller(t *testing.T) {
	t.Parallel()

	setup := recent(t)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	series, err := setup.reader.Fetch(cancelled, acme(), lastHour())

	var none context.Context
	served, errNone := setup.reader.Fetch(none, acme(), lastHour())

	it.Then(t).Should(
		it.True(series == nil),
		it.True(stderrors.Is(err, context.Canceled)),
		it.Nil(errNone),
		it.True(len(served) > 0),
	)
}

func TestReaderPassesOnTheErrorOfTheStore(t *testing.T) {
	t.Parallel()

	setup := recent(t)
	_, errZero := setup.reader.Fetch(context.Background(), unwatch.Database{}, lastHour())
	setup.store.failure = errStoreFailed
	refuses(t, setup, lastHour(), errStoreFailed)
	_, errAll := setup.reader.FetchAll(context.Background(), acme(), exampleTime.Add(-time.Hour), exampleTime, 500)

	it.Then(t).Should(
		it.True(stderrors.Is(errZero, unwatch.ErrInvalidKey)),
		it.True(stderrors.Is(errAll, errStoreFailed)),
	)
}

type unreadable struct {
	segment []byte
	want    error
}

func unreadableSegments(t *testing.T) []unreadable {
	t.Helper()

	newer, errSchema := unwatch.NewSchema(unlisted)
	unknown, err := newer.Encode(rowsOf(time.Minute, record{unlisted.Add(1), clock(8, 0, 0)}), clock(8, 0, 0))
	it.Then(t).Must(it.Nil(errSchema), it.Nil(err))

	return []unreadable{
		{[]byte{9}, unwatch.ErrUnknownVersion},
		{[]byte{1, 0, 1}, unwatch.ErrMalformedSegment},
		{unknown, unwatch.ErrUnknownStream},
	}
}

func TestReaderFailsOnASegmentThatItCannotRead(t *testing.T) {
	t.Parallel()

	sortKey, errKey := sortKeyAt(finest(), clock(8, 0, 0), 0)
	it.Then(t).Must(it.Nil(errKey))

	for _, broken := range unreadableSegments(t) {
		setup := reading(t, unwatch.Config{})
		errPut := appendSegment(setup.store, acme(), finest(), clock(8, 0, 0), 0, "zzzzzzzz", broken.segment)
		series, err := setup.reader.Fetch(context.Background(), acme(), lastHour())

		it.Then(t).Should(
			it.Nil(errPut),
			it.True(series == nil),
			it.True(stderrors.Is(err, broken.want)),
			it.String(messageOf(err)).Contain(sortKey),
			it.String(messageOf(err)).Contain("zzzzzzzz"),
			it.True(!strings.Contains(messageOf(err), "acme")),
		)
	}
}

func TestReaderAllows500PointsByDefault(t *testing.T) {
	t.Parallel()

	setup, to := recent(t), clock(9, 5, 0)
	query := unwatch.Query{Stream: requests, Func: unwatch.Sum, From: to.Add(-500 * time.Minute), To: to}
	all := fetched(t, setup, query)
	query.From = to.Add(-501 * time.Minute)
	more := fetched(t, setup, query)

	it.Then(t).Should(
		it.Equal(len(all), 500),
		it.Equal(len(more), 35),
	)
}

func TestReaderCoversWholeIntervals(t *testing.T) {
	t.Parallel()

	setup := reading(t, unwatch.Config{})
	put(t, setup.store, finest(), 0, "aaaaaaaa",
		record{requests.Add(1), clock(8, 0, 10)}, record{requests.Add(4), clock(8, 2, 30)},
	)

	series := fetched(t, setup, unwatch.Query{
		Stream: requests, Func: unwatch.Sum, From: clock(8, 0, 30), To: clock(8, 2, 10),
	})
	want := zeros(clock(8, 0, 0), time.Minute, 3)
	want[0].Value, want[2].Value = 1, 4

	it.Then(t).Should(it.Seq(rendered(series)).Equal(rendered(want)...))
}

func TestReaderIsNotDisturbedByALabelOfANewerSchema(t *testing.T) {
	t.Parallel()

	setup, at := reading(t, unwatch.Config{}), clock(9, 0, 10)
	wider := latency.Labels("delete")
	newer, errSchema := unwatch.NewSchema(requests, errors, wider, storage)
	errPut := appendRecords(setup.store, newer, acme(), finest(), 0, "aaaaaaaa",
		record{latency.With("query").Observe(10), at}, record{wider.With("delete").Observe(999), at},
	)
	it.Then(t).Must(it.Nil(errSchema), it.Nil(errPut))

	sums := []float64{}
	for _, query := range []unwatch.Query{
		{Stream: latency.With("query")}, {Stream: latency}, {Stream: latency.With("other")},
	} {
		query.Func, query.From, query.To = unwatch.Sum, clock(9, 0, 0), clock(9, 5, 0)
		sums = append(sums, summed(fetched(t, setup, query)))
	}

	it.Then(t).Should(it.Seq(sums).Equal(10, 0, 0))
}

func TestReaderFetchesFromManyGoroutines(t *testing.T) {
	t.Parallel()

	setup := recent(t)
	results := make(chan []string, 8)
	for range cap(results) {
		go func() {
			series, _ := setup.reader.Fetch(context.Background(), acme(), lastHour())
			results <- rendered(series)
		}()
	}

	first := <-results
	it.Then(t).Should(it.True(len(first) > 0))
	for range cap(results) - 1 {
		it.Then(t).Should(it.Seq(<-results).Equal(first...))
	}
}
