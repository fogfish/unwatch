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
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch/consolidator"
)

// textOf is the text of a string attribute, and "" for any other value.
func textOf(value events.DynamoDBAttributeValue) string {
	if value.DataType() != events.DataTypeString {
		return ""
	}

	return value.String()
}

// isExpiredChunk tells whether the record is the TTL deletion of a chunk of one
// of the two finer archives.
func isExpiredChunk(record events.DynamoDBEventRecord) bool {
	identity := record.UserIdentity
	if record.EventName != "REMOVE" || identity == nil {
		return false
	}

	sortKey := textOf(record.Change.Keys["suffix"])

	return identity.Type == "Service" && identity.PrincipalID == "dynamodb.amazonaws.com" &&
		len(sortKey) > 0 && (sortKey[0] == '0' || sortKey[0] == '1')
}

// holdsNoRow tells whether every segment of the old image is a segment without a
// row, the version alone, from which nothing is written.
func holdsNoRow(record events.DynamoDBEventRecord) bool {
	segments := 0
	for name, value := range record.Change.OldImage {
		if name == "prefix" || name == "suffix" || name == "t" {
			continue
		}
		if value == (events.DynamoDBAttributeValue{}) || value.DataType() != events.DataTypeBinary {
			return false
		}
		if !bytes.Equal(value.Binary(), []byte{1}) {
			return false
		}
		segments++
	}

	return segments > 0
}

func isWritten(f fixture, record events.DynamoDBEventRecord) bool {
	db, sortKey := textOf(record.Change.Keys["prefix"]), textOf(record.Change.Keys["suffix"])

	for _, made := range f.store.Updates() {
		if made.Key.Database().String() == db && made.ID.String() == sortKey[1:] {
			return true
		}
	}

	return false
}

func checkAnswered(t *testing.T, f fixture, records []events.DynamoDBEventRecord, failed []string) {
	t.Helper()

	for _, record := range records {
		if !isExpiredChunk(record) {
			continue
		}
		reported := slices.Contains(failed, record.Change.SequenceNumber)

		it.Then(t).Should(it.True(reported || isWritten(f, record) || holdsNoRow(record)))
	}
}

func FuzzHandle(f *testing.F) {
	recordedEvent, errRead := os.ReadFile("testdata/ttl-00apgx00.json")
	schema, errSchema := declared()
	if errRead != nil || errSchema != nil {
		f.Fatal(errRead, errSchema)
	}
	f.Add(recordedEvent)

	f.Fuzz(func(t *testing.T, data []byte) {
		event := events.DynamoDBEvent{}
		if json.Unmarshal(data, &event) != nil {
			return
		}
		made, errMade := assembled(consolidator.Config{}, schema)
		it.Then(t).Must(it.Nil(errMade))

		response, err := made.handler.Handle(context.Background(), event)

		it.Then(t).Should(it.Nil(err))
		checkAnswered(t, made, event.Records, failuresOf(response))
	})
}
