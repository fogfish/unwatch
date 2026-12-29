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
	"slices"
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

func pageOf(archive unwatch.Archive, at time.Time) time.Time {
	span := seconds(archive.Page)

	return time.Unix(at.Unix()/span*span, 0).UTC()
}

func foldedChunk(schema unwatch.Schema, step time.Duration, start time.Time, chunk unwatch.Chunk) (*unwatch.Rows, error) {
	rows, err := unwatch.NewRows(step)
	if err != nil {
		return nil, err
	}

	for _, segment := range chunk.Segments() {
		decoded, err := schema.Decode(segment, start, step)
		if err != nil {
			return nil, err
		}
		if err := rows.Merge(decoded); err != nil {
			return nil, err
		}
	}

	return rows, nil
}

func consolidateChunk(schema unwatch.Schema, into unwatch.Store, source, target unwatch.Archive, db unwatch.Database, chunk unwatch.Chunk) error {
	start := time.Unix(chunk.Page()*seconds(source.Page), 0).UTC()
	rows, errFold := foldedChunk(schema, source.Step, start, chunk)
	coarse, errCoarsen := rows.Coarsen(target.Step)
	if err := stderrors.Join(errFold, errCoarsen); err != nil {
		return err
	}

	page := pageOf(target, start)
	segment, err := schema.Encode(coarse, page)
	if err != nil {
		return err
	}

	return appendSegment(into, db, target, page, 0, chunk.SortKey()[1:], segment)
}

// consolidateInto plays the Consolidator: it folds each chunk of the source
// page of at into rows of the target archive, and appends them to the page of
// the target under the id that names the source chunk.
func consolidateInto(from, into unwatch.Store, source, target unwatch.Archive, db unwatch.Database, at time.Time) error {
	schema, errSchema := readSchema()
	if errSchema != nil {
		return errSchema
	}

	for chunk, err := range from.Range(context.Background(), db, source.ID, at, at) {
		if err != nil {
			return err
		}
		if err := consolidateChunk(schema, into, source, target, db, chunk); err != nil {
			return err
		}
	}

	return nil
}

func consolidate(t *testing.T, store unwatch.Store, source, target unwatch.Archive, db unwatch.Database, at time.Time) {
	t.Helper()

	it.Then(t).Must(it.Nil(consolidateInto(store, store, source, target, db, at)))
}

// forms are the same samples stored all fine, all consolidated, and mixed as in
// the example of a TTL that is behind.
type forms struct {
	fine, consolidated, mixed readerSetup
}

// putInMixed writes one finer page as it is when TTL is behind: consolidated
// only when it is old, partly consolidated for a day, and fine when recent.
func putInMixed(t *testing.T, all forms, start time.Time, first, second []record) {
	t.Helper()

	age := exampleTime.Sub(start)
	if age > 3*day {
		it.Then(t).Must(it.Nil(consolidateInto(all.fine.store, all.mixed.store, finest(), quarter(), acme(), start)))
		return
	}

	put(t, all.mixed.store, finest(), 0, "aaaaaaaa", first...)
	if age > 2*day {
		consolidate(t, all.mixed.store, finest(), quarter(), acme(), start)
	}
	put(t, all.mixed.store, finest(), 1, "bbbbbbbb", second...)
}

// threeForms writes the records, at least two for each page, into two chunks of
// each finer page of the three stores.
func threeForms(t *testing.T, records []record) forms {
	t.Helper()

	all := forms{reading(t, unwatch.Config{}), reading(t, unwatch.Config{}), reading(t, unwatch.Config{})}
	for start, held := range byPage(finest(), records) {
		first, second := held[:len(held)/2], held[len(held)/2:]
		put(t, all.fine.store, finest(), 0, "aaaaaaaa", first...)
		put(t, all.fine.store, finest(), 1, "bbbbbbbb", second...)
		err := consolidateInto(all.fine.store, all.consolidated.store, finest(), quarter(), acme(), start)
		it.Then(t).Must(it.Nil(err))
		putInMixed(t, all, start, first, second)
	}

	return all
}

// hourBy is the query over the hour from 08:00 with at most that many points: 4
// points are the 15 minutes of the second archive, 1 point the 4 hours of the
// third one.
func hourBy(query unwatch.Query, points int) unwatch.Query {
	query.From, query.To, query.MaxPoints = clock(8, 0, 0), clock(9, 0, 0), points

	return query
}

func summedRequests(points int) unwatch.Query {
	return hourBy(unwatch.Query{Stream: requests, Func: unwatch.Sum}, points)
}

func quarterRecords() []record {
	return []record{
		{requests.Add(1), clock(8, 0, 10)}, {requests.Add(2), clock(8, 7, 0)},
		{requests.Add(3), clock(8, 14, 59)}, {requests.Add(4), clock(8, 20, 0)},
	}
}

func quarterSeries() []unwatch.Point {
	points := zeros(clock(8, 0, 0), 15*time.Minute, 4)
	points[0].Value, points[1].Value = 6, 4

	return points
}

// Scenario 2.1 from specs/007-reader/spec.md
func TestReaderFoldsAFinerPageToACoarserStep(t *testing.T) {
	t.Parallel()

	setup := reading(t, unwatch.Config{})
	put(t, setup.store, finest(), 0, "aaaaaaaa", quarterRecords()...)
	quarters := fetched(t, setup, summedRequests(4))
	hours := fetched(t, setup, summedRequests(1))

	it.Then(t).Should(
		it.Seq(rendered(quarters)).Equal(rendered(quarterSeries())...),
		it.Seq(rendered(hours)).Equal(rendered([]unwatch.Point{knownAt(clock(8, 0, 0), 10, 0)})...),
	)
}

// Scenario 2.2 from specs/007-reader/spec.md
func TestReaderUsesAConsolidatedSegment(t *testing.T) {
	t.Parallel()

	finer, setup := reading(t, unwatch.Config{}), reading(t, unwatch.Config{})
	put(t, finer.store, finest(), 0, "aaaaaaaa", quarterRecords()...)
	err := consolidateInto(finer.store, setup.store, finest(), quarter(), acme(), clock(8, 0, 0))
	series := fetched(t, setup, summedRequests(4))

	it.Then(t).Should(
		it.Nil(err),
		it.Seq(rendered(series)).Equal(rendered(quarterSeries())...),
	)
}

// Scenario 2.3 from specs/007-reader/spec.md
func TestReaderIgnoresTheSourceChunkOfASegment(t *testing.T) {
	t.Parallel()

	setup := reading(t, unwatch.Config{})
	put(t, setup.store, finest(), 0, "aaaaaaaa", quarterRecords()...)
	consolidate(t, setup.store, finest(), quarter(), acme(), clock(8, 0, 0))
	series := fetched(t, setup, summedRequests(4))

	it.Then(t).Should(it.Seq(rendered(series)).Equal(rendered(quarterSeries())...))
}

// weekOfSamples spreads five samples about every 3 hours over the last 7 days.
func weekOfSamples() []record {
	step := 3*time.Hour + 7*time.Minute + 13*time.Second
	query := latency.With("query")
	found := [][]record{}
	for k := range int64(54) {
		found = append(found, recordsAt(exampleTime.Add(-time.Duration(k)*step),
			requests.Add(k+1), query.Observe(10*k+1), query.Observe(100+k),
			storage.Observe(1000+k), queued.Observe(k),
		))
	}

	return slices.Concat(found...)
}

func weekQueries() []unwatch.Query {
	return slices.Concat(
		asking(unwatch.Query{Stream: requests}, counterFunctions()),
		asking(unwatch.Query{Stream: latency.With("query")}, histogramFunctions()),
		asking(unwatch.Query{Stream: storage}, gaugeFunctions()),
		asking(unwatch.Query{Stream: queued}, gaugeFunctions()),
	)
}

func lastWeek(query unwatch.Query) unwatch.Query {
	query.From, query.To, query.MaxPoints = exampleTime.Add(-7*day), exampleTime, 1000

	return query
}

func holdsTheWeek(t *testing.T, setup readerSetup) {
	t.Helper()

	added := fetched(t, setup, lastWeek(unwatch.Query{Stream: requests, Func: unwatch.Sum}))
	observed := fetched(t, setup, lastWeek(unwatch.Query{Stream: latency.With("query"), Func: unwatch.Sum}))
	levels := fetched(t, setup, lastWeek(unwatch.Query{Stream: storage, Func: unwatch.Last}))
	it.Then(t).Must(it.Equal(len(levels), 673))

	count := uint64(0)
	for _, p := range observed {
		count += p.Count
	}

	it.Then(t).Should(
		it.Equal(summed(added), 1485),
		it.Equal(count, 108),
		it.Equal(levels[672].Value, 1000),
	)
}

// Scenario 2.4 from specs/007-reader/spec.md
func TestReaderGivesTheSameSeriesBeforeAndAfterConsolidation(t *testing.T) {
	t.Parallel()

	all := threeForms(t, weekOfSamples())
	for _, query := range weekQueries() {
		fine := rendered(fetched(t, all.fine, lastWeek(query)))
		it.Then(t).Must(it.Equal(len(fine), 673))

		it.Then(t).Should(
			it.Seq(rendered(fetched(t, all.consolidated, lastWeek(query)))).Equal(fine...),
			it.Seq(rendered(fetched(t, all.mixed, lastWeek(query)))).Equal(fine...),
		)
	}

	holdsTheWeek(t, all.mixed)
}

// Scenario 2.5 from specs/007-reader/spec.md
func TestReaderAsksTheFinerArchiveFirst(t *testing.T) {
	t.Parallel()

	setup := reading(t, unwatch.Config{})
	for _, asked := range []struct {
		back   time.Duration
		points int
		want   []string
	}{
		{time.Hour, 0, []string{"begin 0", "end 0"}},
		{7 * day, 1000, []string{"begin 0", "end 0", "begin 1", "end 1"}},
		{7 * day, 500, []string{"begin 0", "end 0", "begin 1", "end 1", "begin 2", "end 2"}},
	} {
		query := lastHour()
		query.From, query.MaxPoints = exampleTime.Add(-asked.back), asked.points
		earlier := len(setup.store.noted())
		fetched(t, setup, query)

		it.Then(t).Should(it.Seq(setup.store.noted()[earlier:]).Equal(asked.want...))
	}
}

// Scenario 2.6 from specs/007-reader/spec.md
func TestReaderCountsOnceWhatIsConsolidatedBetweenTwoRequests(t *testing.T) {
	t.Parallel()

	setup := reading(t, unwatch.Config{})
	put(t, setup.store, finest(), 0, "aaaaaaaa", quarterRecords()...)
	ran, errHook := 0, error(nil)
	setup.store.after[0] = func() {
		ran++
		errHook = consolidateInto(setup.store.Memory, setup.store, finest(), quarter(), acme(), clock(8, 0, 0))
	}
	series := fetched(t, setup, summedRequests(4))

	it.Then(t).Should(
		it.Equal(ran, 1),
		it.Nil(errHook),
		it.Seq(rendered(series)).Equal(rendered(quarterSeries())...),
	)
}

// Scenario 2.7 from specs/007-reader/spec.md
func TestReaderCountsASegmentIDOnceInAPage(t *testing.T) {
	t.Parallel()

	setup, at := reading(t, unwatch.Config{}), clock(8, 0, 10)
	put(t, setup.store, finest(), 0, "aaaaaaaa", record{requests.Add(5), at})
	put(t, setup.store, finest(), 1, "aaaaaaaa", record{requests.Add(5), at})
	put(t, setup.store, finest(), 2, "bbbbbbbb", record{requests.Add(1), at})

	it.Then(t).Should(it.Equal(summed(fetched(t, setup, summedRequests(4))), 6))
}

func TestReaderIgnoresTheChunkThatAnIgnoredChunkNames(t *testing.T) {
	t.Parallel()

	setup, at := reading(t, unwatch.Config{}), clock(8, 0, 10)
	put(t, setup.store, finest(), 0, "aaaaaaaa", record{requests.Add(1), at})
	consolidate(t, setup.store, finest(), quarter(), acme(), at)
	consolidate(t, setup.store, quarter(), coarsest(), acme(), at)

	it.Then(t).Should(it.Equal(summed(fetched(t, setup, summedRequests(1))), 1))
}

func TestReaderDoesNotDecodeAnIgnoredChunk(t *testing.T) {
	t.Parallel()

	setup, at := reading(t, unwatch.Config{}), clock(8, 0, 10)
	damaged := appendSegment(setup.store, acme(), finest(), at, 0, "aaaaaaaa", []byte{9})
	source, errKey := sortKeyAt(finest(), at, 0)
	it.Then(t).Must(it.Nil(damaged), it.Nil(errKey))
	put(t, setup.store, quarter(), 0, source[1:], record{requests.Add(2), at})

	it.Then(t).Should(it.Equal(summed(fetched(t, setup, summedRequests(4))), 2))
}

func TestReaderFoldsASegmentThatNamesNoChunk(t *testing.T) {
	t.Parallel()

	setup, at := reading(t, unwatch.Config{}), clock(8, 0, 10)
	put(t, setup.store, finest(), 0, "aaaaaaaa", record{requests.Add(1), at})
	put(t, setup.store, quarter(), 0, "bbbbbbbb", record{requests.Add(2), at})

	it.Then(t).Should(it.Equal(summed(fetched(t, setup, summedRequests(4))), 3))
}
