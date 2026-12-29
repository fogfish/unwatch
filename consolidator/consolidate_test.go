//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package consolidator_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/consolidator"
)

// Scenario 1.1 from specs/009-cdk-construct-and-consolidator/spec.md
func TestExpiredChunkBecomesASegmentOfTheNextArchive(t *testing.T) {
	t.Parallel()

	event, err := recorded()
	it.Then(t).Must(it.Nil(err), it.Equal(len(event.Records), 1))
	image := event.Records[0].Change.OldImage["4k9x02ma"]
	it.Then(t).Must(it.Equal(image.DataType(), events.DataTypeBinary))
	it.Then(t).Should(it.Equal(fmt.Sprintf("%x", image.Binary()), fmt.Sprintf("%x", exampleSegment())))

	f := consolidating(t, consolidator.Config{})
	failed := f.handled(t, event.Records...)

	it.Then(t).Should(
		it.Equal(len(failed), 0),
		it.Seq(f.written()).Equal(
			update(acme(), "102od800", "0apgx00", time.Unix(1801224000, 0), consolidatedSegment()),
		),
	)
}

// Scenario 1.2 from specs/009-cdk-construct-and-consolidator/spec.md
func TestARepeatedEventLeavesOneSegment(t *testing.T) {
	t.Parallel()

	event, err := recorded()
	it.Then(t).Must(it.Nil(err))
	f := consolidating(t, consolidator.Config{})
	first := f.handled(t, event.Records...)
	once := f.held(t, 1, clock(9, 0))
	second := f.handled(t, event.Records...)

	it.Then(t).Should(
		it.Equal(len(first)+len(second), 0),
		it.Seq(once).Equal(fmt.Sprintf("102od800 0apgx00=%x", consolidatedSegment())),
		it.Seq(f.held(t, 1, clock(9, 0))).Equal(once...),
		it.Equal(len(f.written()), 2),
	)
}

func dayOfSamples() []sampled {
	query := latency.By.Query
	samples := []sampled{}
	for i, at := range []time.Time{clock(5, 10), clock(7, 50), clock(8, 5), clock(9, 30), clock(10, 45), clock(11, 59)} {
		k := int64(i + 1)
		samples = append(samples,
			sampled{requests.Add(k), at}, sampled{storage.Observe(100 * k), at},
			sampled{query.Observe(10 * k), at}, sampled{query.Observe(100 + k), at.Add(time.Second)},
		)
	}

	return samples
}

// morningQueries ask for the two steps of 4 hours from 04:00 to noon.
func morningQueries() []unwatch.Query {
	queries := []unwatch.Query{
		{Stream: requests, Func: unwatch.Sum},
		{Stream: requests, Func: unwatch.Rate},
		{Stream: storage, Func: unwatch.Last},
		{Stream: storage, Func: unwatch.Average},
		{Stream: latency.By.Query, Func: unwatch.Sum},
		{Stream: latency.By.Query, Func: unwatch.P50},
		{Stream: latency.By.Query, Func: unwatch.P99},
		{Stream: latency.By.Query, Func: unwatch.Max},
	}
	for i := range queries {
		queries[i].From, queries[i].To, queries[i].MaxPoints = clock(4, 0), clock(12, 0), 2
	}

	return queries
}

// seriesOf renders the series of every query, read at noon from the store.
func seriesOf(t *testing.T, f fixture, store unwatch.Store, queries []unwatch.Query) []string {
	t.Helper()

	config := unwatch.Config{Archives: f.archives, Clock: func() time.Time { return clock(12, 0) }}
	reader, err := unwatch.NewReader(config, f.schema, store)
	it.Then(t).Must(it.Nil(err))

	lines := []string{}
	for i, query := range queries {
		points, err := reader.Fetch(context.Background(), acme(), query)
		it.Then(t).Must(it.Nil(err))
		for _, p := range points {
			lines = append(lines, fmt.Sprintf("%d %s %g %d %t", i, p.Time.Format(time.RFC3339), p.Value, p.Count, p.Known))
		}
	}

	return lines
}

// Scenario 1.3 from specs/009-cdk-construct-and-consolidator/spec.md
func TestTheReaderReturnsTheSameSeriesAfterEachStep(t *testing.T) {
	t.Parallel()

	f := consolidating(t, consolidator.Config{})
	f.put(t, 0, 0, "aaaaaaaa", dayOfSamples()...)
	queries := morningQueries()
	before := seriesOf(t, f, f.expiring, queries)

	failed := f.handled(t, f.removed(t, 0, clock(5, 0), clock(11, 59))...)
	between := seriesOf(t, f, f.expiring, queries)
	failed = append(failed, f.handled(t, f.removed(t, 1, clock(4, 0), clock(11, 0))...)...)
	after := seriesOf(t, f, f.expiring, queries)

	it.Then(t).Should(
		it.Equal(len(failed), 0),
		it.Equal(len(before), 2*len(queries)),
		it.Seq(between).Equal(before...),
		it.Seq(after).Equal(before...),
	)
}

func longPageArchives() []unwatch.Archive {
	return []unwatch.Archive{
		{ID: 0, Step: time.Minute, Page: 4 * time.Hour, Retention: 48 * time.Hour},
		{ID: 1, Step: 15 * time.Minute, Page: time.Hour, Retention: 768 * time.Hour},
	}
}

// Scenario 1.4 from specs/009-cdk-construct-and-consolidator/spec.md
func TestASourcePageIsSplitByThePagesOfTheNextArchive(t *testing.T) {
	t.Parallel()

	f := consolidating(t, consolidator.Config{Archives: longPageArchives()})
	early := sampled{requests.Add(1), clock(8, 15)}
	late := sampled{requests.Add(2), clock(10, 30)}
	f.put(t, 0, 0, "aaaaaaaa", early, late)
	failed := f.handled(t, f.removed(t, 0, clock(8, 0), clock(8, 0))...)
	id := f.sourceID(t, 0, clock(8, 0), 0)

	it.Then(t).Should(
		it.Equal(len(failed), 0),
		it.Seq(f.written()).Equal(
			f.wanted(t, 1, clock(8, 0), 0, id, early),
			f.wanted(t, 1, clock(10, 0), 0, id, late),
		),
	)

	query := unwatch.Query{Stream: requests, Func: unwatch.Sum, From: clock(8, 0), To: clock(12, 0), MaxPoints: 16}
	for _, store := range []unwatch.Store{f.expiring, f.memory} {
		it.Then(t).Should(it.Equal(totalOf(t, f, store, query), 3))
	}
}

func totalOf(t *testing.T, f fixture, store unwatch.Store, query unwatch.Query) float64 {
	t.Helper()

	config := unwatch.Config{Archives: f.archives, Clock: func() time.Time { return clock(12, 0) }}
	reader, errReader := unwatch.NewReader(config, f.schema, store)
	it.Then(t).Must(it.Nil(errReader))
	points, err := reader.Fetch(context.Background(), acme(), query)
	it.Then(t).Must(it.Nil(err))

	total := 0.0
	for _, p := range points {
		total += p.Value
	}

	return total
}

func unorderedArchives() []unwatch.Archive {
	return []unwatch.Archive{
		{ID: 7, Step: time.Minute, Page: time.Hour, Retention: 48 * time.Hour},
		{ID: 12, Step: 15 * time.Minute, Page: 4 * time.Hour, Retention: 768 * time.Hour},
		{ID: 3, Step: 4 * time.Hour, Page: 24 * time.Hour, Retention: 9600 * time.Hour},
	}
}

// Scenario 1.5 from specs/009-cdk-construct-and-consolidator/spec.md
func TestTheNextArchiveIsTheNextOfTheList(t *testing.T) {
	t.Parallel()

	f := consolidating(t, consolidator.Config{Archives: unorderedArchives()})
	record := sampled{requests.Add(1), clock(9, 5)}
	f.put(t, 0, 0, "aaaaaaaa", record)
	failed := f.handled(t, f.removed(t, 0, clock(9, 0), clock(9, 0))...)
	failed = append(failed, f.handled(t, f.removed(t, 1, clock(9, 0), clock(9, 0))...)...)

	it.Then(t).Should(
		it.Equal(len(failed), 0),
		it.Seq(f.written()).Equal(
			f.wanted(t, 1, clock(9, 5), 0, f.sourceID(t, 0, clock(9, 5), 0), record),
			f.wanted(t, 2, clock(9, 5), 0, f.sourceID(t, 1, clock(9, 5), 0), record),
		),
	)
}

// copied returns the record with its own maps and identity, and the sequence
// number, so that a change of it changes nothing else.
func copied(record events.DynamoDBEventRecord, sequence string) events.DynamoDBEventRecord {
	keys, image := map[string]events.DynamoDBAttributeValue{}, map[string]events.DynamoDBAttributeValue{}
	for name, value := range record.Change.Keys {
		keys[name] = value
	}
	for name, value := range record.Change.OldImage {
		image[name] = value
	}
	record.Change.Keys, record.Change.OldImage = keys, image
	record.Change.SequenceNumber = sequence
	if record.UserIdentity != nil {
		identity := *record.UserIdentity
		record.UserIdentity = &identity
	}

	return record
}

// ignoredRecords are changes of a deletion that are no TTL deletion.
func ignoredRecords(expired events.DynamoDBEventRecord) []events.DynamoDBEventRecord {
	byUser := copied(expired, "by-user")
	byUser.UserIdentity = nil
	byRole := copied(expired, "by-role")
	byRole.UserIdentity.Type = "IAMUser"
	inserted := copied(expired, "inserted")
	inserted.EventName = "INSERT"
	modified := copied(expired, "modified")
	modified.EventName = "MODIFY"

	return []events.DynamoDBEventRecord{byUser, byRole, inserted, modified}
}

// Scenario 1.6 from specs/009-cdk-construct-and-consolidator/spec.md
func TestOtherRecordsWriteAndReportNothing(t *testing.T) {
	t.Parallel()

	f := consolidating(t, consolidator.Config{})
	valid := sampled{requests.Add(1), clock(9, 5)}
	f.put(t, 0, 0, "aaaaaaaa", valid)
	f.put(t, 0, 0, "aaaaaaaa", sampled{requests.Add(2), clock(10, 5)})
	f.put(t, 2, 0, "aaaaaaaa", sampled{requests.Add(3), clock(9, 5)})
	records := ignoredRecords(f.removed(t, 0, clock(10, 0), clock(10, 0))[0])
	records = append(records, f.removed(t, 2, clock(9, 0), clock(9, 0))...)
	records = append(records, f.removed(t, 0, clock(9, 0), clock(9, 0))...)

	failed := f.handled(t, records...)

	it.Then(t).Should(
		it.Equal(len(failed), 0),
		it.Seq(f.written()).Equal(f.wanted(t, 1, clock(9, 5), 0, f.sourceID(t, 0, clock(9, 5), 0), valid)),
	)
}

func TestAnEmptyBatchWritesNothing(t *testing.T) {
	t.Parallel()

	f := consolidating(t, consolidator.Config{})
	failed := f.handled(t)
	it.Then(t).Should(it.Equal(len(failed), 0), it.Equal(len(f.written()), 0))

	record := sampled{requests.Add(1), clock(9, 5)}
	f.put(t, 0, 0, "aaaaaaaa", record)
	f.handled(t, f.removed(t, 0, clock(9, 0), clock(9, 0))...)

	it.Then(t).Should(
		it.Seq(f.written()).Equal(f.wanted(t, 1, clock(9, 5), 0, f.sourceID(t, 0, clock(9, 5), 0), record)),
	)
}

func TestSegmentsOfOneChunkAreMerged(t *testing.T) {
	t.Parallel()

	f := consolidating(t, consolidator.Config{})
	first := sampled{requests.Add(1), clock(9, 5)}
	second := sampled{requests.Add(2), clock(9, 6)}
	f.put(t, 0, 0, "aaaaaaaa", first)
	f.put(t, 0, 0, "bbbbbbbb", second)
	f.handled(t, f.removed(t, 0, clock(9, 0), clock(9, 0))...)

	it.Then(t).Should(
		it.Seq(f.written()).Equal(f.wanted(t, 1, clock(9, 5), 0, f.sourceID(t, 0, clock(9, 5), 0), first, second)),
	)
}

func TestChunksOfOnePageKeepTheirNumbers(t *testing.T) {
	t.Parallel()

	f := consolidating(t, consolidator.Config{})
	first := sampled{requests.Add(1), clock(9, 5)}
	second := sampled{requests.Add(2), clock(9, 6)}
	f.put(t, 0, 0, "aaaaaaaa", first)
	f.put(t, 0, 3, "bbbbbbbb", second)
	f.handled(t, f.removed(t, 0, clock(9, 0), clock(9, 0))...)

	it.Then(t).Should(
		it.Seq(f.written()).Equal(
			f.wanted(t, 1, clock(9, 5), 0, f.sourceID(t, 0, clock(9, 5), 0), first),
			f.wanted(t, 1, clock(9, 5), 3, f.sourceID(t, 0, clock(9, 5), 3), second),
		),
	)
}

func TestAnExpiredTargetPageIsWrittenWithItsExpiry(t *testing.T) {
	t.Parallel()

	f := consolidating(t, consolidator.Config{})
	late := time.Date(2025, time.January, 1, 10, 5, 0, 0, time.UTC)
	record := sampled{requests.Add(1), late}
	f.put(t, 0, 0, "aaaaaaaa", record)
	failed := f.handled(t, f.removed(t, 0, late, late)...)

	it.Then(t).Should(
		it.Equal(len(failed), 0),
		it.Seq(f.written()).Equal(f.wanted(t, 1, late, 0, f.sourceID(t, 0, late, 0), record)),
	)
}

func TestAnUnknownLabelIsKept(t *testing.T) {
	t.Parallel()

	narrow, errNarrow := unwatch.NewSchema(requests, faulted, timed, storage)
	f, err := assembled(consolidator.Config{}, narrow)
	it.Then(t).Must(it.Nil(errNarrow), it.Nil(err))
	record := sampled{latency.By.Mutate.Observe(98), clock(9, 5)}
	f.put(t, 0, 0, "aaaaaaaa", record)
	failed := f.handled(t, f.removed(t, 0, clock(9, 0), clock(9, 0))...)

	want := f.wanted(t, 1, clock(9, 5), 0, f.sourceID(t, 0, clock(9, 5), 0), record)
	it.Then(t).Should(it.Equal(len(failed), 0), it.Seq(f.written()).Equal(want))
}
