//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package ddb_test

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

var errUnsupported = errors.New("not supported by the stub")

type attributes = map[string]types.AttributeValue

type stub struct {
	mutex    sync.Mutex
	table    map[string]attributes
	log      []any
	failures map[int]error
	cut      int
}

func newStub() *stub {
	return &stub{table: map[string]attributes{}, failures: map[int]error{}}
}

func attrS(text string) types.AttributeValue {
	return &types.AttributeValueMemberS{Value: text}
}

func attrN(text string) types.AttributeValue {
	return &types.AttributeValueMemberN{Value: text}
}

func attrB(content string) types.AttributeValue {
	return &types.AttributeValueMemberB{Value: []byte(content)}
}

func textOf(value types.AttributeValue) string {
	if s, ok := value.(*types.AttributeValueMemberS); ok {
		return s.Value
	}

	return ""
}

func show(value types.AttributeValue) string {
	switch v := value.(type) {
	case *types.AttributeValueMemberS:
		return "S:" + v.Value
	case *types.AttributeValueMemberN:
		return "N:" + v.Value
	case *types.AttributeValueMemberB:
		return "B:" + hex.EncodeToString(v.Value)
	default:
		return fmt.Sprintf("%T", value)
	}
}

func showAll(item attributes) []string {
	list := []string{}
	for _, name := range slices.Sorted(maps.Keys(item)) {
		list = append(list, name+"="+show(item[name]))
	}

	return list
}

func cloneValue(value types.AttributeValue) types.AttributeValue {
	switch v := value.(type) {
	case *types.AttributeValueMemberB:
		return &types.AttributeValueMemberB{Value: slices.Clone(v.Value)}
	case *types.AttributeValueMemberS:
		return attrS(v.Value)
	case *types.AttributeValueMemberN:
		return attrN(v.Value)
	default:
		return value
	}
}

func cloneItem(item attributes) attributes {
	copied := attributes{}
	for name, value := range item {
		copied[name] = cloneValue(value)
	}

	return copied
}

func assigned(input *dynamodb.UpdateItemInput) attributes {
	item := attributes{}
	expression := ""
	if input.UpdateExpression != nil {
		expression = strings.TrimPrefix(*input.UpdateExpression, "SET ")
	}

	for _, assignment := range strings.Split(expression, ",") {
		name, value, found := strings.Cut(assignment, "=")
		if found {
			item[input.ExpressionAttributeNames[strings.TrimSpace(name)]] = input.ExpressionAttributeValues[strings.TrimSpace(value)]
		}
	}

	return item
}

func address(item attributes) string {
	return textOf(item["prefix"]) + "\x00" + textOf(item["suffix"])
}

func (client *stub) put(item attributes) {
	client.mutex.Lock()
	defer client.mutex.Unlock()

	client.table[address(item)] = cloneItem(item)
}

func (client *stub) item(db, page string) attributes {
	client.mutex.Lock()
	defer client.mutex.Unlock()

	return cloneItem(client.table[db+"\x00"+page])
}

func (client *stub) requests() []any {
	client.mutex.Lock()
	defer client.mutex.Unlock()

	return slices.Clone(client.log)
}

func (client *stub) reset() {
	client.mutex.Lock()
	defer client.mutex.Unlock()

	client.log = nil
	client.failures = map[int]error{}
}

func (client *stub) fail(request int, cause error) {
	client.mutex.Lock()
	defer client.mutex.Unlock()

	client.failures[request] = cause
}

func (client *stub) record(request any) error {
	client.log = append(client.log, request)

	return client.failures[len(client.log)]
}

func (client *stub) UpdateItem(_ context.Context, input *dynamodb.UpdateItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error) {
	client.mutex.Lock()
	defer client.mutex.Unlock()

	logged := *input
	logged.ExpressionAttributeValues = cloneItem(input.ExpressionAttributeValues)
	if err := client.record(&logged); err != nil {
		return nil, err
	}
	if textOf(input.Key["prefix"]) == "" || textOf(input.Key["suffix"]) == "" {
		return nil, errUnsupported
	}

	item, exists := client.table[address(input.Key)]
	if !exists {
		item = cloneItem(input.Key)
	}

	maps.Copy(item, cloneItem(assigned(input)))
	client.table[address(input.Key)] = item

	return &dynamodb.UpdateItemOutput{Attributes: cloneItem(item)}, nil
}

var keyCondition = regexp.MustCompile(`^prefix = (\S+) and begins_with\(suffix, (\S+)\)$`)

func (client *stub) Query(_ context.Context, input *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
	client.mutex.Lock()
	defer client.mutex.Unlock()

	logged := *input
	if err := client.record(&logged); err != nil {
		return nil, err
	}

	found, err := client.matching(input)
	if err != nil {
		return nil, err
	}

	return client.resultPage(found, input.Limit), nil
}

func (client *stub) matching(input *dynamodb.QueryInput) ([]attributes, error) {
	if input.KeyConditionExpression == nil {
		return nil, errUnsupported
	}

	parts := keyCondition.FindStringSubmatch(*input.KeyConditionExpression)
	if len(parts) != 3 {
		return nil, errUnsupported
	}

	db := textOf(input.ExpressionAttributeValues[parts[1]])
	prefix := textOf(input.ExpressionAttributeValues[parts[2]])

	start := input.ExclusiveStartKey
	if start != nil && (textOf(start["prefix"]) != db || !strings.HasPrefix(textOf(start["suffix"]), prefix)) {
		return nil, fmt.Errorf("start key is outside the key condition: %w", errUnsupported)
	}

	return client.after(db, prefix, textOf(start["suffix"])), nil
}

func (client *stub) after(db, prefix, page string) []attributes {
	found := []attributes{}
	for _, key := range slices.Sorted(maps.Keys(client.table)) {
		item := client.table[key]
		sortKey := textOf(item["suffix"])
		if textOf(item["prefix"]) == db && strings.HasPrefix(sortKey, prefix) && sortKey > page {
			found = append(found, cloneItem(item))
		}
	}

	return found
}

func (client *stub) resultPage(found []attributes, limit *int32) *dynamodb.QueryOutput {
	size := client.cut
	if limit != nil && (size == 0 || int(*limit) < size) {
		size = int(*limit)
	}

	output := &dynamodb.QueryOutput{Items: found}
	if size > 0 && len(found) >= size {
		last := found[size-1]
		output.Items = found[:size]
		output.LastEvaluatedKey = attributes{"prefix": last["prefix"], "suffix": last["suffix"]}
	}
	output.Count = int32(len(output.Items))

	return output
}

func (client *stub) unsupported(name string) error {
	client.mutex.Lock()
	defer client.mutex.Unlock()

	if err := client.record(name); err != nil {
		return err
	}

	return errUnsupported
}

func (client *stub) GetItem(context.Context, *dynamodb.GetItemInput, ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
	return nil, client.unsupported("GetItem")
}

func (client *stub) PutItem(context.Context, *dynamodb.PutItemInput, ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
	return nil, client.unsupported("PutItem")
}

func (client *stub) DeleteItem(context.Context, *dynamodb.DeleteItemInput, ...func(*dynamodb.Options)) (*dynamodb.DeleteItemOutput, error) {
	return nil, client.unsupported("DeleteItem")
}

func (client *stub) BatchGetItem(context.Context, *dynamodb.BatchGetItemInput, ...func(*dynamodb.Options)) (*dynamodb.BatchGetItemOutput, error) {
	return nil, client.unsupported("BatchGetItem")
}

func (client *stub) BatchWriteItem(context.Context, *dynamodb.BatchWriteItemInput, ...func(*dynamodb.Options)) (*dynamodb.BatchWriteItemOutput, error) {
	return nil, client.unsupported("BatchWriteItem")
}
