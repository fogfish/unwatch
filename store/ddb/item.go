//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package ddb

import (
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/fogfish/faults"
	"github.com/fogfish/unwatch"
)

const (
	attributeHash   = "db"
	attributeSort   = "page"
	attributeExpiry = "t"
	quotedSortKey   = 16
)

const (
	errItemKey     = faults.Safe1[string]("item %q: db and page are not the key of a chunk of the database")
	errItemExpiry  = faults.Safe1[string]("item %q: t is not a whole number of seconds")
	errItemSegment = faults.Safe1[string]("item %q: an attribute is not a segment")
)

// record is one item of the table, as the attributes that it has. It does not
// judge them, so that a damaged item does not fail the result page that holds
// it.
type record struct {
	attributes map[string]types.AttributeValue
}

func written(key unwatch.PageKey, id unwatch.SegmentID, segment []byte) record {
	return record{attributes: map[string]types.AttributeValue{
		attributeHash:   &types.AttributeValueMemberS{Value: key.Database().String()},
		attributeSort:   &types.AttributeValueMemberS{Value: key.SortKey()},
		attributeExpiry: &types.AttributeValueMemberN{Value: strconv.FormatInt(key.Expiry().Unix(), 10)},
		id.String():     &types.AttributeValueMemberB{Value: segment},
	}}
}

// keyOf is a key of a query: the database and a prefix of the sort key.
func keyOf(db unwatch.Database, page string) record {
	return record{attributes: map[string]types.AttributeValue{
		attributeHash: &types.AttributeValueMemberS{Value: db.String()},
		attributeSort: &types.AttributeValueMemberS{Value: page},
	}}
}

// HashKey returns the database of the item, or "" when it is no text.
func (rec record) HashKey() string {
	return rec.text(attributeHash)
}

// SortKey returns the sort key of the item, or "" when it is no text.
func (rec record) SortKey() string {
	return rec.text(attributeSort)
}

// MarshalDynamoDBAttributeValue returns the attributes as a map value.
func (rec record) MarshalDynamoDBAttributeValue() (types.AttributeValue, error) {
	return &types.AttributeValueMemberM{Value: rec.attributes}, nil
}

// UnmarshalDynamoDBAttributeValue keeps the attributes of a map value. It never
// fails.
func (rec *record) UnmarshalDynamoDBAttributeValue(value types.AttributeValue) error {
	if m, ok := value.(*types.AttributeValueMemberM); ok {
		rec.attributes = m.Value
	}

	return nil
}

func (rec record) text(name string) string {
	if s, ok := rec.attributes[name].(*types.AttributeValueMemberS); ok {
		return s.Value
	}

	return ""
}

func (rec record) chunk(db unwatch.Database) (unwatch.Chunk, error) {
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

func (rec record) expiry() (int64, bool) {
	number, ok := rec.attributes[attributeExpiry].(*types.AttributeValueMemberN)
	if !ok {
		return 0, false
	}

	seconds, err := strconv.ParseInt(number.Value, 10, 64)

	return seconds, err == nil
}

func (rec record) segments() (map[unwatch.SegmentID][]byte, bool) {
	segments := map[unwatch.SegmentID][]byte{}
	for name, value := range rec.attributes {
		if name == attributeHash || name == attributeSort || name == attributeExpiry {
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
