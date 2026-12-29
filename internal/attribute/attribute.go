//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package attribute holds the item of a chunk as the attributes of the AWS SDK,
// and the rules that such an item has to satisfy. The DynamoDB store writes and
// reads items with it, and the consolidator judges the item of a deleted chunk
// with it, so there is one set of rules. A Record is not changed after it is
// made and is safe for concurrent use.
//
//	rec := attribute.Of(attributes)
//	chunk, err := rec.Chunk(db)
package attribute

import (
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/fogfish/faults"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/item"
)

const quotedSortKey = 16

const (
	errItemKey     = faults.Safe1[string]("item %q: prefix and suffix are not the key of a chunk of the database")
	errItemExpiry  = faults.Safe1[string]("item %q: t is not a whole number of seconds")
	errItemSegment = faults.Safe1[string]("item %q: an attribute is not a segment")
)

// Record is one item of the table, as the attributes that it has. It does not
// judge them until Chunk is called, so that a damaged item does not fail the
// result page that holds it. It keeps the maps and bytes that it is given.
type Record struct {
	attributes map[string]types.AttributeValue
}

// Written is the item that an append writes: the key, the expiry and one
// segment. The key and the id have to be checked before.
func Written(key unwatch.PageKey, id unwatch.SegmentID, segment []byte) Record {
	return Of(map[string]types.AttributeValue{
		item.HashKey: &types.AttributeValueMemberS{Value: key.Database().String()},
		item.SortKey: &types.AttributeValueMemberS{Value: key.SortKey()},
		item.Expiry:  &types.AttributeValueMemberN{Value: strconv.FormatInt(key.Expiry().Unix(), 10)},
		id.String():  &types.AttributeValueMemberB{Value: segment},
	})
}

// KeyOf is a key of a query: the database and a sort key or a prefix of one.
func KeyOf(db unwatch.Database, sortKey string) Record {
	return Of(map[string]types.AttributeValue{
		item.HashKey: &types.AttributeValueMemberS{Value: db.String()},
		item.SortKey: &types.AttributeValueMemberS{Value: sortKey},
	})
}

// Of is the item with the given attributes.
func Of(attributes map[string]types.AttributeValue) Record {
	return Record{attributes: attributes}
}

// HashKey returns the database of the item, or "" when it is no text.
func (rec Record) HashKey() string {
	return rec.text(item.HashKey)
}

// SortKey returns the sort key of the item, or "" when it is no text.
func (rec Record) SortKey() string {
	return rec.text(item.SortKey)
}

// MarshalDynamoDBAttributeValue returns the attributes as a map value.
func (rec Record) MarshalDynamoDBAttributeValue() (types.AttributeValue, error) {
	return &types.AttributeValueMemberM{Value: rec.attributes}, nil
}

// UnmarshalDynamoDBAttributeValue keeps the attributes of a map value. It never
// fails.
func (rec *Record) UnmarshalDynamoDBAttributeValue(value types.AttributeValue) error {
	if m, ok := value.(*types.AttributeValueMemberM); ok {
		rec.attributes = m.Value
	}

	return nil
}

// Chunk judges the item as a chunk of the database. It returns
// unwatch.ErrMalformedChunk for another database, a sort key that is no text, an
// expiry that is no whole number of seconds and an attribute that is no
// segment, and the error of unwatch.NewChunk. The error quotes at most 16
// characters of the sort key and nothing else of the item.
func (rec Record) Chunk(db unwatch.Database) (unwatch.Chunk, error) {
	sortKey := rec.SortKey()
	quoted := sortKey[:min(len(sortKey), quotedSortKey)]
	if rec.HashKey() != db.String() || sortKey == "" {
		return unwatch.Chunk{}, errItemKey.With(unwatch.ErrMalformedChunk, quoted)
	}

	expiry, ok := rec.expiry()
	if !ok {
		return unwatch.Chunk{}, errItemExpiry.With(unwatch.ErrMalformedChunk, quoted)
	}

	segments, ok := rec.segments()
	if !ok {
		return unwatch.Chunk{}, errItemSegment.With(unwatch.ErrMalformedChunk, quoted)
	}

	return unwatch.NewChunk(sortKey, time.Unix(expiry, 0), segments)
}

func (rec Record) text(name string) string {
	if s, ok := rec.attributes[name].(*types.AttributeValueMemberS); ok {
		return s.Value
	}

	return ""
}

func (rec Record) expiry() (int64, bool) {
	number, ok := rec.attributes[item.Expiry].(*types.AttributeValueMemberN)
	if !ok {
		return 0, false
	}

	seconds, err := strconv.ParseInt(number.Value, 10, 64)

	return seconds, err == nil
}

func (rec Record) segments() (map[unwatch.SegmentID][]byte, bool) {
	segments := map[unwatch.SegmentID][]byte{}
	for name, value := range rec.attributes {
		if name == item.HashKey || name == item.SortKey || name == item.Expiry {
			continue
		}

		id, err := unwatch.NewSegmentID(name)
		content, ok := value.(*types.AttributeValueMemberB)
		if err != nil || !ok {
			return nil, false
		}

		segments[id] = content.Value
	}

	return segments, true
}
