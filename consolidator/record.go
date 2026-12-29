//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package consolidator

import (
	"slices"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/fogfish/faults"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/attribute"
)

const (
	errSortKey = faults.Type("no sort key in the keys")
	errArchive = faults.Type("sort key names no configured archive")
	errImage   = faults.Type("no old image")
	errKeys    = faults.Type("old image has another sort key than the keys")
)

// The identity under which TTL deletes an item.
const (
	ttlType      = "Service"
	ttlPrincipal = "dynamodb.amazonaws.com"
)

// expired is a chunk that TTL deleted, with its database, the archive that it
// was in and the next one.
type expired struct {
	db     unwatch.Database
	chunk  unwatch.Chunk
	source unwatch.Archive
	target unwatch.Archive
}

// judge reads a record of the stream. The bool is true for a chunk that has to
// be folded. It is false without an error for a record that is ignored, and
// with an error for one that fails.
func (c *Consolidator) judge(record events.DynamoDBEventRecord) (expired, bool, error) {
	if !isExpiry(record) {
		return expired{}, false, nil
	}

	keys := attribute.Of(attributesOf(record.Change.Keys))
	if keys.SortKey() == "" {
		return expired{}, false, errSortKey
	}

	at := c.archiveOf(keys.SortKey())
	switch {
	case at < 0:
		return expired{}, false, errArchive
	case at == len(c.archives)-1:
		return expired{}, false, nil
	}

	db, chunk, err := chunkOf(keys, record.Change.OldImage)
	if err != nil {
		return expired{}, false, err
	}

	return expired{db: db, chunk: chunk, source: c.archives[at], target: c.archives[at+1]}, true, nil
}

func isExpiry(record events.DynamoDBEventRecord) bool {
	who := record.UserIdentity

	return record.EventName == string(events.DynamoDBOperationTypeRemove) &&
		who != nil && who.Type == ttlType && who.PrincipalID == ttlPrincipal
}

// archiveOf returns the position in the list of the archive that the first
// character of the sort key names, or -1.
func (c *Consolidator) archiveOf(sortKey string) int {
	return slices.IndexFunc(c.archives, func(archive unwatch.Archive) bool {
		return strconv.FormatInt(int64(archive.ID), 36) == sortKey[:1]
	})
}

// chunkOf judges the old image by the rules of the store, as the item with
// these keys.
func chunkOf(keys attribute.Record, image map[string]events.DynamoDBAttributeValue) (unwatch.Database, unwatch.Chunk, error) {
	if len(image) == 0 {
		return unwatch.Database{}, unwatch.Chunk{}, errImage
	}

	db, err := unwatch.NewDatabase(keys.HashKey())
	if err != nil {
		return unwatch.Database{}, unwatch.Chunk{}, err
	}

	chunk, err := attribute.Of(attributesOf(image)).Chunk(db)
	if err == nil && chunk.SortKey() != keys.SortKey() {
		err = errKeys
	}

	return db, chunk, err
}

func attributesOf(values map[string]events.DynamoDBAttributeValue) map[string]types.AttributeValue {
	attributes := make(map[string]types.AttributeValue, len(values))
	for name, value := range values {
		attributes[name] = converted(value)
	}

	return attributes
}

// converted is the value as a type of the SDK. The accessors of an event value
// panic on another type, and the zero value reports a type that it does not
// hold, so both are asked first. Whatever is not text, a number or bytes
// becomes null, which the rules of the store refuse.
func converted(value events.DynamoDBAttributeValue) types.AttributeValue {
	if value != (events.DynamoDBAttributeValue{}) {
		switch value.DataType() {
		case events.DataTypeString:
			return &types.AttributeValueMemberS{Value: value.String()}
		case events.DataTypeNumber:
			return &types.AttributeValueMemberN{Value: value.Number()}
		case events.DataTypeBinary:
			return &types.AttributeValueMemberB{Value: value.Binary()}
		}
	}

	return &types.AttributeValueMemberNULL{Value: true}
}
