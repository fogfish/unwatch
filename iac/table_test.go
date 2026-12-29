//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package iac_test

import (
	"context"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	dynamo "github.com/fogfish/dynamo/v4/service/ddb"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/iac"
	"github.com/fogfish/unwatch/store/ddb"
)

// capture records the requests of the store and answers them with nothing.
type capture struct {
	dynamo.DynamoDB
	updates []*dynamodb.UpdateItemInput
	queries []*dynamodb.QueryInput
}

func (c *capture) UpdateItem(_ context.Context, input *dynamodb.UpdateItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error) {
	c.updates = append(c.updates, input)

	return &dynamodb.UpdateItemOutput{Attributes: updated(input)}, nil
}

// updated is the item that the update of an item without segments leaves: its
// key with what the update assigns, as DynamoDB returns it.
func updated(input *dynamodb.UpdateItemInput) map[string]types.AttributeValue {
	item := maps.Clone(input.Key)
	for _, assignment := range strings.Split(strings.TrimPrefix(*input.UpdateExpression, "SET "), ",") {
		name, value, _ := strings.Cut(assignment, "=")
		item[input.ExpressionAttributeNames[strings.TrimSpace(name)]] = input.ExpressionAttributeValues[strings.TrimSpace(value)]
	}

	return item
}

func (c *capture) Query(_ context.Context, input *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
	c.queries = append(c.queries, input)

	return &dynamodb.QueryOutput{}, nil
}

// schemaOfTable are the names of the keys and of the expiry of the table.
type schemaOfTable struct{ hash, sort, expiry string }

func synthesisedTable(t *testing.T) schemaOfTable {
	t.Helper()

	stack, _ := created(t, iac.Props{})
	_, table := only(t, stack, "AWS::DynamoDB::Table")
	keys := listOf(at(table, "Properties", "KeySchema"))
	types := map[string]string{}
	for _, attribute := range listOf(at(table, "Properties", "AttributeDefinitions")) {
		types[textOf(at(attribute, "AttributeName"))] = textOf(at(attribute, "AttributeType"))
	}
	it.Then(t).Must(it.Equal(len(keys), 2))

	made := schemaOfTable{
		hash:   textOf(at(keys[0], "AttributeName")),
		sort:   textOf(at(keys[1], "AttributeName")),
		expiry: textOf(at(table, "Properties", "TimeToLiveSpecification", "AttributeName")),
	}
	it.Then(t).Should(it.Equal(types[made.hash], "S"), it.Equal(types[made.sort], "S"), it.Equal(len(types), 2))

	return made
}

// used calls Append and Range of the store with the client.
func used(t *testing.T, client *capture) {
	t.Helper()

	config, errConfig := unwatch.Config{}.Resolve()
	store, errStore := ddb.New(client, "unwatch", config)
	db, errDB := unwatch.NewDatabase("tenant:acme")
	it.Then(t).Must(it.Nil(errConfig), it.Nil(errStore), it.Nil(errDB))

	at := time.Date(2026, time.December, 28, 9, 5, 0, 0, time.UTC)
	slot, errSlot := config.Archives[0].At(at)
	key, errKey := slot.Key(db, 0)
	id, errID := unwatch.NewSegmentID("4k9x02ma")
	it.Then(t).Must(it.Nil(errSlot), it.Nil(errKey), it.Nil(errID))
	_, errAppend := store.Append(context.Background(), key, id, []byte{1})
	it.Then(t).Should(it.Nil(errAppend))
	for _, err := range store.Range(context.Background(), db, config.Archives[0].ID, at, at) {
		it.Then(t).Should(it.Nil(err))
	}
}

// namesOfNumbers are the attributes that the update sets to a number.
func namesOfNumbers(input *dynamodb.UpdateItemInput) []string {
	found := []string{}
	for _, assignment := range strings.Split(strings.TrimPrefix(*input.UpdateExpression, "SET "), ",") {
		name, value, _ := strings.Cut(assignment, "=")
		if _, number := input.ExpressionAttributeValues[strings.TrimSpace(value)].(*types.AttributeValueMemberN); number {
			found = append(found, input.ExpressionAttributeNames[strings.TrimSpace(name)])
		}
	}

	return found
}

// Scenario 3.1 from specs/009-cdk-construct-and-consolidator/spec.md
func TestTheStoreUsesTheKeysOfTheTable(t *testing.T) {
	table := synthesisedTable(t)
	client := &capture{}
	used(t, client)
	it.Then(t).Must(it.Equal(len(client.updates), 1), it.Equal(len(client.queries), 1))

	keys := []string{}
	for name, value := range client.updates[0].Key {
		_, text := value.(*types.AttributeValueMemberS)
		it.Then(t).Should(it.True(text))
		keys = append(keys, name)
	}
	slices.Sort(keys)
	condition := "^" + regexp.QuoteMeta(table.hash) + ` = \S+ and begins_with\(` + regexp.QuoteMeta(table.sort) + `, \S+\)$`
	matched, errMatch := regexp.MatchString(condition, *client.queries[0].KeyConditionExpression)

	it.Then(t).Should(
		it.Seq(keys).Equal(table.hash, table.sort),
		it.Nil(errMatch),
		it.True(matched),
		it.Seq(namesOfNumbers(client.updates[0])).Equal(table.expiry),
		it.Equal(table.hash+" "+table.sort+" "+table.expiry, "prefix suffix t"),
	)
}
