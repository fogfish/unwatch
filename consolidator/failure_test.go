//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package consolidator_test

import (
	"bytes"
	"context"
	stderrors "errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/consolidator"
	"github.com/fogfish/unwatch/internal/storetest"
	"github.com/fogfish/unwatch/store/mem"
)

// three returns the records of the chunks of the pages of 08:00, 09:00 and 10:00,
// with the sample of each.
func three(t *testing.T, f fixture) ([]events.DynamoDBEventRecord, []sampled) {
	t.Helper()

	samples := []sampled{
		{requests.Add(1), clock(8, 5)}, {requests.Add(2), clock(9, 5)}, {requests.Add(3), clock(10, 5)},
	}
	f.put(t, 0, 0, "aaaaaaaa", samples...)
	records := f.removed(t, 0, clock(8, 0), clock(10, 0))
	it.Then(t).Must(it.Equal(len(records), 3))

	return records, samples
}

func (f fixture) folded(t *testing.T, record sampled) string {
	t.Helper()

	return f.wanted(t, 1, record.at, 0, f.sourceID(t, 0, record.at, 0), record)
}

func sequenceOf(record events.DynamoDBEventRecord) string {
	return record.Change.SequenceNumber
}

// Scenario 4.1 from specs/009-cdk-construct-and-consolidator/spec.md
func TestOnlyTheMalformedRecordFails(t *testing.T) {
	t.Parallel()

	f := consolidating(t, consolidator.Config{})
	records, samples := three(t, f)
	delete(records[1].Change.OldImage, "t")

	failed := f.handled(t, records...)

	it.Then(t).Should(
		it.Seq(failed).Equal(sequenceOf(records[1])),
		it.Seq(f.written()).Equal(f.folded(t, samples[0]), f.folded(t, samples[2])),
	)
}

// Scenario 4.2 from specs/009-cdk-construct-and-consolidator/spec.md
func TestAStreamThatTheSchemaDoesNotHaveFails(t *testing.T) {
	t.Parallel()

	narrow, errNarrow := unwatch.NewSchema(requests, faulted, latency)
	f, err := assembled(consolidator.Config{}, narrow)
	it.Then(t).Must(it.Nil(errNarrow), it.Nil(err))
	record := sampled{requests.Add(3), clock(10, 5)}
	f.put(t, 0, 0, "aaaaaaaa", sampled{requests.Add(1), clock(9, 5)}, sampled{storage.Observe(7), clock(9, 6)}, record)
	records := f.removed(t, 0, clock(9, 0), clock(10, 0))

	failed := f.handled(t, records...)

	it.Then(t).Should(
		it.Seq(failed).Equal(sequenceOf(records[0])),
		it.Seq(f.written()).Equal(f.folded(t, record)),
	)
}

var errRefused = stderrors.New("refused by the client for tenant:acme")

// refusing fails the updates of the segment of the id.
func refusing(id string, cause error) storetest.Plan {
	return func(_ context.Context, made storetest.Update) (bool, error) {
		if made.ID.String() == id {
			return false, cause
		}

		return true, nil
	}
}

// Scenario 4.3 from specs/009-cdk-construct-and-consolidator/spec.md
func TestARefusedWriteIsReportedAndRepeated(t *testing.T) {
	t.Parallel()

	f := consolidating(t, consolidator.Config{})
	records, samples := three(t, f)
	f.store.Script(refusing(f.sourceID(t, 0, samples[1].at, 0), errRefused))
	failed := f.handled(t, records...)
	f.store.Script(nil)
	again := f.handled(t, records...)

	lines := f.held(t, 1, clock(8, 0))
	it.Then(t).Must(it.Equal(len(lines), 1))
	it.Then(t).Should(
		it.Seq(failed).Equal(sequenceOf(records[1])),
		it.Equal(len(again), 0),
		it.Equal(strings.Count(lines[0], "="), 3),
	)
}

type coded struct{}

func (coded) Error() string     { return "secret words of the client" }
func (coded) ErrorCode() string { return "ProvisionedThroughputExceededException" }

// refusals are a batch of four records that fail: a damaged item, a damaged
// segment with a long sort key, and two writes that the store refuses.
func refusals(t *testing.T, f fixture) []events.DynamoDBEventRecord {
	t.Helper()

	records, samples := three(t, f)
	long := copied(records[0], "long")
	long.Change.Keys["suffix"] = events.NewStringAttribute("00apgx00abcdefghXYZ")
	damaged := copied(records[0], "damaged")
	damaged.Change.OldImage["bbbbbbbb"] = events.NewBinaryAttribute([]byte("\x01secretsegment"))
	plain := refusing(f.sourceID(t, 0, samples[1].at, 0), errRefused)
	code := refusing(f.sourceID(t, 0, samples[2].at, 0), coded{})
	f.store.Script(func(ctx context.Context, made storetest.Update) (bool, error) {
		if apply, err := plain(ctx, made); err != nil {
			return apply, err
		}

		return code(ctx, made)
	})

	return []events.DynamoDBEventRecord{long, damaged, records[1], records[2]}
}

// Scenario 4.4 from specs/009-cdk-construct-and-consolidator/spec.md
func TestAFailureNamesTheSortKeyAndNoContent(t *testing.T) {
	t.Parallel()

	log := &bytes.Buffer{}
	f := consolidating(t, consolidator.Config{Logger: slog.New(slog.NewTextHandler(log, nil))})
	records := refusals(t, f)

	failed := f.handled(t, records...)

	text := log.String()
	it.Then(t).Should(
		it.Equal(len(failed), 4),
		it.Equal(strings.Count(text, "\n"), 4),
		it.True(strings.Contains(text, "00apgx00abcdefgh")),
		it.True(strings.Contains(text, records[2].Change.Keys["suffix"].String())),
		it.True(strings.Contains(text, records[3].Change.Keys["suffix"].String())),
		it.True(strings.Contains(text, "ProvisionedThroughputExceededException")),
	)
	for _, secret := range []string{"XYZ", "acme", "secretsegment", "73656372657473", "secret words", "refused by"} {
		it.Then(t).Should(it.True(!strings.Contains(text, secret)))
	}
}

func setBoth(record events.DynamoDBEventRecord, name, text string) {
	record.Change.Keys[name] = events.NewStringAttribute(text)
	record.Change.OldImage[name] = events.NewStringAttribute(text)
}

// damages change a valid record into one that cannot be consolidated.
func damages() map[string]func(*events.DynamoDBEventRecord) {
	image := func(name string, value events.DynamoDBAttributeValue) func(*events.DynamoDBEventRecord) {
		return func(r *events.DynamoDBEventRecord) { r.Change.OldImage[name] = value }
	}
	binary := events.NewBinaryAttribute(exampleSegment())

	return map[string]func(*events.DynamoDBEventRecord){
		"no sort key":           func(r *events.DynamoDBEventRecord) { delete(r.Change.Keys, "suffix") },
		"archive not there":     func(r *events.DynamoDBEventRecord) { setBoth(*r, "suffix", "90apgx00") },
		"no old image":          func(r *events.DynamoDBEventRecord) { r.Change.OldImage = nil },
		"no expiry":             func(r *events.DynamoDBEventRecord) { delete(r.Change.OldImage, "t") },
		"expiry of text":        image("t", events.NewStringAttribute("1798624800")),
		"no segment":            func(r *events.DynamoDBEventRecord) { delete(r.Change.OldImage, "aaaaaaaa") },
		"segment of text":       image("aaaaaaaa", events.NewStringAttribute("text")),
		"damaged segment id":    image("NOTANID!", binary),
		"another sort key":      image("suffix", events.NewStringAttribute("00apgx01")),
		"another database":      image("prefix", events.NewStringAttribute("tenant:globex")),
		"attribute of no value": image("aaaaaaaa", events.DynamoDBAttributeValue{}),
		"database of no kind":   func(r *events.DynamoDBEventRecord) { setBoth(*r, "prefix", "acme") },
	}
}

func TestMalformedRecordsAreReported(t *testing.T) {
	t.Parallel()

	f := consolidating(t, consolidator.Config{})
	record := sampled{requests.Add(1), clock(9, 5)}
	f.put(t, 0, 0, "aaaaaaaa", record)
	valid := f.removed(t, 0, clock(9, 0), clock(9, 0))[0]

	for name, damage := range damages() {
		changed := copied(valid, name)
		damage(&changed)

		it.Then(t).Should(it.Seq(f.handled(t, changed)).Equal(name))
	}
	it.Then(t).Should(it.Equal(len(f.written()), 0))

	failed := f.handled(t, valid)

	it.Then(t).Should(it.Equal(len(failed), 0), it.Seq(f.written()).Equal(f.folded(t, record)))
}

func TestAFailureOfTheSecondTargetPageIsRepeated(t *testing.T) {
	t.Parallel()

	f := consolidating(t, consolidator.Config{Archives: longPageArchives()})
	f.put(t, 0, 0, "aaaaaaaa", sampled{requests.Add(1), clock(8, 15)}, sampled{requests.Add(2), clock(10, 30)})
	records := f.removed(t, 0, clock(8, 0), clock(8, 0))
	f.store.Script(func(_ context.Context, made storetest.Update) (bool, error) {
		if made.Key.Expiry().After(clock(9, 0).Add(f.archives[1].Retention)) {
			return false, errRefused
		}

		return true, nil
	})
	failed := f.handled(t, records...)
	f.store.Script(nil)
	again := f.handled(t, records...)

	first, second := f.held(t, 1, clock(8, 0)), f.held(t, 1, clock(10, 0))
	it.Then(t).Must(it.Equal(len(first), 1), it.Equal(len(second), 1))
	it.Then(t).Should(
		it.Seq(failed).Equal(sequenceOf(records[0])),
		it.Equal(len(again), 0),
		it.Equal(strings.Count(first[0]+second[0], "="), 2),
	)
}

func (f fixture) handledWithin(t *testing.T, ctx context.Context, records []events.DynamoDBEventRecord) []string {
	t.Helper()

	response, err := f.handler.Handle(ctx, events.DynamoDBEvent{Records: records})
	it.Then(t).Should(it.Nil(err))

	return failuresOf(response)
}

func TestNothingIsWrittenWhenTheInvocationEnds(t *testing.T) {
	t.Parallel()

	ended, cancel := context.WithCancel(context.Background())
	cancel()
	short, stop := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer stop()
	long, release := context.WithTimeout(context.Background(), 10*time.Second)
	defer release()

	f := consolidating(t, consolidator.Config{})
	records, _ := three(t, f)
	ignored := copied(records[0], "inserted")
	ignored.EventName = "INSERT"
	batch := append([]events.DynamoDBEventRecord{ignored}, records...)
	want := []string{sequenceOf(records[0]), sequenceOf(records[1]), sequenceOf(records[2])}

	for _, ctx := range []context.Context{ended, short} {
		it.Then(t).Should(it.Seq(f.handledWithin(t, ctx, batch)).Equal(want...))
	}
	it.Then(t).Should(it.Equal(len(f.written()), 0))

	failed := f.handledWithin(t, long, batch)

	it.Then(t).Should(it.Equal(len(failed), 0), it.Equal(len(f.written()), 3))
}

func TestARecordWithoutSequenceNumberGivesAnEmptyIdentifier(t *testing.T) {
	t.Parallel()

	f := consolidating(t, consolidator.Config{})
	records, _ := three(t, f)
	nameless := copied(records[0], "")
	nameless.Change.OldImage = nil

	it.Then(t).Should(it.Seq(f.handled(t, nameless)).Equal(""))
}

func TestNewRefusesWhatItCannotUse(t *testing.T) {
	t.Parallel()

	schema, errSchema := declared()
	memory, errMemory := mem.New(unwatch.Config{})
	it.Then(t).Must(it.Nil(errSchema), it.Nil(errMemory))
	reversed := standard()
	reversed[0], reversed[1] = reversed[1], reversed[0]

	for _, refused := range []func() (*consolidator.Consolidator, error){
		func() (*consolidator.Consolidator, error) {
			return consolidator.New(consolidator.Config{}, unwatch.Schema{}, memory)
		},
		func() (*consolidator.Consolidator, error) {
			return consolidator.New(consolidator.Config{}, schema, nil)
		},
		func() (*consolidator.Consolidator, error) {
			return consolidator.New(consolidator.Config{Archives: reversed}, schema, memory)
		},
	} {
		handler, err := refused()

		it.Then(t).Should(it.True(stderrors.Is(err, unwatch.ErrInvalidConfig)), it.True(handler == nil))
	}
}

func TestNewAcceptsAShortRetention(t *testing.T) {
	t.Parallel()

	archives := standard()[:2]
	archives[0].Retention, archives[1].Page = 2*time.Hour, time.Hour
	schema, errSchema := declared()
	memory, errMemory := mem.New(unwatch.Config{Archives: archives, LateLimit: time.Minute})
	it.Then(t).Must(it.Nil(errSchema), it.Nil(errMemory))
	store := storetest.Observe(memory)
	handler, err := consolidator.New(consolidator.Config{Archives: archives}, schema, store)
	it.Then(t).Must(it.Nil(err))

	errPut := appendRecords(memory, schema, archives[0], 0, "aaaaaaaa", sampled{requests.Add(1), clock(9, 5)})
	records, errDelete := storetest.Expire(memory).Delete(acme(), 0, clock(9, 0), clock(9, 0))
	_, errHandle := handler.Handle(context.Background(), events.DynamoDBEvent{Records: records})

	it.Then(t).Should(
		it.Nil(errPut),
		it.Nil(errDelete),
		it.Nil(errHandle),
		it.Equal(len(store.Updates()), 1),
	)
}

func TestANilContextStandsForTheBackground(t *testing.T) {
	t.Parallel()

	f := consolidating(t, consolidator.Config{})
	records, samples := three(t, f)
	var none context.Context

	failed := f.handledWithin(t, none, records)

	it.Then(t).Should(
		it.Equal(len(failed), 0),
		it.Seq(f.written()).Equal(f.folded(t, samples[0]), f.folded(t, samples[1]), f.folded(t, samples[2])),
	)
}

func TestTheZeroConsolidatorReturnsAnError(t *testing.T) {
	t.Parallel()

	var handler consolidator.Consolidator
	_, err := handler.Handle(context.Background(), events.DynamoDBEvent{})

	it.Then(t).Should(it.True(stderrors.Is(err, unwatch.ErrInvalidConfig)))
}

func TestConcurrentCallsOfHandle(t *testing.T) {
	t.Parallel()

	f := consolidating(t, consolidator.Config{})
	samples := []sampled{}
	for hour := range 8 {
		samples = append(samples, sampled{requests.Add(1), clock(8+hour, 5)})
	}
	f.put(t, 0, 0, "aaaaaaaa", samples...)
	records := f.removed(t, 0, clock(8, 0), clock(15, 0))
	failed := make([]string, len(records))

	group := sync.WaitGroup{}
	for i, record := range records {
		group.Go(func() {
			response, err := f.handler.Handle(context.Background(), events.DynamoDBEvent{Records: []events.DynamoDBEventRecord{record}})
			failed[i] = fmt.Sprint(len(response.BatchItemFailures), err)
		})
	}
	group.Wait()

	for _, outcome := range failed {
		it.Then(t).Should(it.Equal(outcome, "0 <nil>"))
	}
	it.Then(t).Should(it.Equal(len(f.written()), 8))
}
