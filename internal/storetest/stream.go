//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package storetest

import (
	"context"
	"iter"
	"maps"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/fogfish/unwatch"
)

// Removed returns the record that the stream of a table holds after TTL deleted
// the chunk of the database, with the sequence number. It shares no bytes with
// the chunk. The names of the attributes are written out, so that a test sees
// what a table stores and not what the library calls it.
func Removed(db unwatch.Database, chunk unwatch.Chunk, sequence string) events.DynamoDBEventRecord {
	keys := map[string]events.DynamoDBAttributeValue{
		"prefix": events.NewStringAttribute(db.String()),
		"suffix": events.NewStringAttribute(chunk.SortKey()),
	}

	return events.DynamoDBEventRecord{
		EventName:    string(events.DynamoDBOperationTypeRemove),
		UserIdentity: &events.DynamoDBUserIdentity{Type: "Service", PrincipalID: "dynamodb.amazonaws.com"},
		Change: events.DynamoDBStreamRecord{
			Keys:           keys,
			OldImage:       imageOf(keys, chunk),
			SequenceNumber: sequence,
		},
	}
}

func imageOf(keys map[string]events.DynamoDBAttributeValue, chunk unwatch.Chunk) map[string]events.DynamoDBAttributeValue {
	image := maps.Clone(keys)
	image["t"] = events.NewNumberAttribute(strconv.FormatInt(chunk.Expiry().Unix(), 10))
	for id, segment := range chunk.Segments() {
		image[id.String()] = events.NewBinaryAttribute(slices.Clone(segment))
	}

	return image
}

// Expiring is a store whose chunks can be deleted as TTL deletes them. A deleted
// chunk is not yielded again, even when something is appended to it later. It
// implements unwatch.Store and is safe for concurrent use.
type Expiring struct {
	store    unwatch.Store
	mutex    sync.Mutex
	deleted  map[string]bool
	sequence int
}

// Expire returns the expiring form of the store, which passes every Append
// through.
func Expire(store unwatch.Store) *Expiring {
	return &Expiring{store: store, deleted: map[string]bool{}}
}

// Append appends to the store.
func (expiring *Expiring) Append(ctx context.Context, key unwatch.PageKey, id unwatch.SegmentID, segment []byte) (int, error) {
	return expiring.store.Append(ctx, key, id, segment)
}

// Range yields the chunks of the store that are not deleted.
func (expiring *Expiring) Range(ctx context.Context, db unwatch.Database, archive int, from, to time.Time) iter.Seq2[unwatch.Chunk, error] {
	return func(yield func(unwatch.Chunk, error) bool) {
		for chunk, err := range expiring.store.Range(ctx, db, archive, from, to) {
			if err == nil && expiring.hides(db, chunk) {
				continue
			}
			if !yield(chunk, err) {
				return
			}
		}
	}
}

// Delete deletes every chunk of the range, which is that of Range, and returns
// the records of the deletions in the order of the sort keys, with rising
// sequence numbers.
func (expiring *Expiring) Delete(db unwatch.Database, archive int, from, to time.Time) ([]events.DynamoDBEventRecord, error) {
	records := []events.DynamoDBEventRecord{}
	for chunk, err := range expiring.Range(context.Background(), db, archive, from, to) {
		if err != nil {
			return nil, err
		}
		records = append(records, expiring.remove(db, chunk))
	}

	return records, nil
}

func (expiring *Expiring) hides(db unwatch.Database, chunk unwatch.Chunk) bool {
	expiring.mutex.Lock()
	defer expiring.mutex.Unlock()

	return expiring.deleted[itemOf(db, chunk)]
}

func (expiring *Expiring) remove(db unwatch.Database, chunk unwatch.Chunk) events.DynamoDBEventRecord {
	expiring.mutex.Lock()
	defer expiring.mutex.Unlock()

	expiring.deleted[itemOf(db, chunk)] = true
	expiring.sequence++

	return Removed(db, chunk, strconv.Itoa(expiring.sequence))
}

func itemOf(db unwatch.Database, chunk unwatch.Chunk) string {
	return chunk.SortKey() + db.String()
}
