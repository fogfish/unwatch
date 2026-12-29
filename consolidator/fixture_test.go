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
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/fogfish/gold"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/consolidator"
	"github.com/fogfish/unwatch/internal/storetest"
	"github.com/fogfish/unwatch/store/mem"
)

type (
	Gateway  struct{}
	Requests struct{}
	Errors   struct{}
	Latency  struct{}
	Storage  struct{}
	Tenant   struct{}
)

// Operations are the labels of latency. Add new ones at the end only.
type Operations struct {
	Query  unwatch.Histogram
	Mutate unwatch.Histogram
}

var gateway unwatch.Domain[Gateway]

// The number of each stream, unique in the schema. Add new ones at the end only.
const (
	numRequests = iota + 1
	numErrors
	numLatency
	numStorage
)

var (
	requests = gateway.Counter[Requests](numRequests)
	faulted  = gateway.Counter[Errors](numErrors)
	latency  = gateway.HistogramBy[Latency, Operations](numLatency, unwatch.Millisecond)
	timed    = gateway.Histogram[Latency](numLatency, unwatch.Millisecond)
	storage  = gateway.Gauge[Storage](numStorage, unwatch.Byte).Heartbeat(24 * time.Hour)
)

func declared() (unwatch.Schema, error) {
	return unwatch.NewSchema(requests, faulted, latency, storage)
}

func acme() unwatch.Database {
	return unwatch.DB(gold.ToIRI[Tenant]("acme"))
}

func clock(hour, minute int) time.Time {
	return time.Date(2026, time.December, 28, hour, minute, 0, 0, time.UTC)
}

func standard() []unwatch.Archive {
	config, err := unwatch.Config{}.Resolve()
	if err != nil {
		return nil
	}

	return config.Archives
}

func exampleSegment() []byte {
	return bytesOf("01 05 03 02 03 04 01 07 01 03 f4 04 62 b8 02 03 34 01 03 01 0e 01" +
		"01 02 02 01 07 01 01 69 69 00 01 35 01")
}

func consolidatedSegment() []byte {
	return bytesOf("01 04 03 02 04 04 01 07 01 04 dd 05 62 b8 02 04 34 01 01 01 02 01 0e 01")
}

func bytesOf(text string) []byte {
	data, err := hex.DecodeString(strings.ReplaceAll(text, " ", ""))
	if err != nil {
		return nil
	}

	return data
}

// recorded is the event of the TTL deletion of the example item.
func recorded() (events.DynamoDBEvent, error) {
	event := events.DynamoDBEvent{}
	text, err := os.ReadFile("testdata/ttl-00apgx00.json")
	if err != nil {
		return event, err
	}

	return event, json.Unmarshal(text, &event)
}

type sampled struct {
	sample unwatch.Sample
	at     time.Time
}

func rowsOf(step time.Duration, records ...sampled) (*unwatch.Rows, error) {
	rows, err := unwatch.NewRows(step)
	if err != nil {
		return nil, err
	}

	for _, record := range records {
		rows.Add(record.sample, record.at)
	}

	return rows, nil
}

func byPage(archive unwatch.Archive, records []sampled) map[time.Time][]sampled {
	found := map[time.Time][]sampled{}
	for _, record := range records {
		start := record.at.Truncate(archive.Page)
		found[start] = append(found[start], record)
	}

	return found
}

// appendRecords appends one segment of the records to each of their pages of the
// archive.
func appendRecords(store unwatch.Store, schema unwatch.Schema, archive unwatch.Archive, chunk int, id string, records ...sampled) error {
	for start, held := range byPage(archive, records) {
		rows, errRows := rowsOf(archive.Step, held...)
		segment, errEncode := schema.Encode(rows, start)
		slot, errSlot := archive.At(start)
		key, errKey := slot.Key(acme(), chunk)
		name, errName := unwatch.NewSegmentID(id)
		if err := errors.Join(errRows, errEncode, errSlot, errKey, errName); err != nil {
			return err
		}
		if _, err := store.Append(context.Background(), key, name, segment); err != nil {
			return err
		}
	}

	return nil
}

// fixture is a store in memory with a consolidator. The store of the handler
// records its updates, and the chunks that expiring deletes are no longer read.
type fixture struct {
	memory   *mem.Store
	store    *storetest.Observer
	expiring *storetest.Expiring
	handler  *consolidator.Consolidator
	schema   unwatch.Schema
	archives []unwatch.Archive
}

func assembled(config consolidator.Config, known unwatch.Schema) (fixture, error) {
	archives := config.Archives
	if len(archives) == 0 {
		archives = standard()
	}

	schema, errSchema := declared()
	memory, errMemory := mem.New(unwatch.Config{Archives: archives})
	store := storetest.Observe(memory)
	handler, errHandler := consolidator.New(config, known, store)

	made := fixture{
		memory: memory, store: store, expiring: storetest.Expire(memory),
		handler: handler, schema: schema, archives: archives,
	}

	return made, errors.Join(errSchema, errMemory, errHandler)
}

func consolidating(t *testing.T, config consolidator.Config) fixture {
	t.Helper()

	schema, errSchema := declared()
	made, err := assembled(config, schema)
	it.Then(t).Must(it.Nil(errSchema), it.Nil(err))

	return made
}

func (f fixture) put(t *testing.T, archive, chunk int, id string, records ...sampled) {
	t.Helper()

	err := appendRecords(f.memory, f.schema, f.archives[archive], chunk, id, records...)

	it.Then(t).Must(it.Nil(err))
}

// removed deletes the chunks of the archive, as TTL does, and returns the records
// of the stream.
func (f fixture) removed(t *testing.T, archive int, from, to time.Time) []events.DynamoDBEventRecord {
	t.Helper()

	records, err := f.expiring.Delete(acme(), f.archives[archive].ID, from, to)
	it.Then(t).Must(it.Nil(err), it.True(len(records) > 0))

	return records
}

func failuresOf(response events.DynamoDBEventResponse) []string {
	failed := []string{}
	for _, failure := range response.BatchItemFailures {
		failed = append(failed, failure.ItemIdentifier)
	}

	return failed
}

func (f fixture) handled(t *testing.T, records ...events.DynamoDBEventRecord) []string {
	t.Helper()

	response, err := f.handler.Handle(context.Background(), events.DynamoDBEvent{Records: records})
	it.Then(t).Should(it.Nil(err))

	return failuresOf(response)
}

func update(db unwatch.Database, sortKey string, id string, expiry time.Time, segment []byte) string {
	return fmt.Sprintf("%s %s %s %d %x", db, sortKey, id, expiry.Unix(), segment)
}

// written renders every append of the consolidator.
func (f fixture) written() []string {
	lines := []string{}
	for _, made := range f.store.Updates() {
		lines = append(lines, update(made.Key.Database(), made.Key.SortKey(), made.ID.String(), made.Key.Expiry(), made.Segment))
	}

	return lines
}

// wanted renders the append to the chunk of the archive that holds the records of
// the page of the time at, folded to its step.
func (f fixture) wanted(t *testing.T, archive int, at time.Time, chunk int, id string, records ...sampled) string {
	t.Helper()

	target := f.archives[archive]
	rows, errRows := rowsOf(target.Step, records...)
	segment, errEncode := f.schema.Encode(rows, at.Truncate(target.Page))
	slot, errSlot := target.At(at)
	sortKey, errKey := slot.SortKey(chunk)
	it.Then(t).Must(it.Nil(errRows), it.Nil(errEncode), it.Nil(errSlot), it.Nil(errKey))

	return update(acme(), sortKey, id, slot.Expiry(), segment)
}

// sourceID is the id of the segment that is made from the chunk of the archive
// that holds the time at.
func (f fixture) sourceID(t *testing.T, archive int, at time.Time, chunk int) string {
	t.Helper()

	slot, errSlot := f.archives[archive].At(at)
	sortKey, errKey := slot.SortKey(chunk)
	it.Then(t).Must(it.Nil(errSlot), it.Nil(errKey), it.Equal(len(sortKey), 8))

	return sortKey[1:]
}

// held renders the chunks of the archive with their segments.
func (f fixture) held(t *testing.T, archive int, at time.Time) []string {
	t.Helper()

	lines := []string{}
	for chunk, err := range f.memory.Range(context.Background(), acme(), f.archives[archive].ID, at, at) {
		it.Then(t).Must(it.Nil(err))
		line := chunk.SortKey()
		for id, segment := range chunk.Segments() {
			line += fmt.Sprintf(" %s=%x", id, segment)
		}
		lines = append(lines, line)
	}

	return lines
}
