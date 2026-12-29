//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package launch_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	dynamo "github.com/fogfish/dynamo/v4/service/ddb"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/launch"
)

// TestMain runs the tests without any AWS access.
func TestMain(m *testing.M) {
	for _, name := range []string{"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_SESSION_TOKEN", "AWS_PROFILE"} {
		os.Unsetenv(name)
	}
	os.Setenv("AWS_CONFIG_FILE", "testdata/no-such-file")
	os.Setenv("AWS_SHARED_CREDENTIALS_FILE", "testdata/no-such-file")
	os.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	os.Exit(m.Run())
}

type (
	Gateway  struct{}
	Requests struct{}
	Errors   struct{}
	Latency  struct{}
	Storage  struct{}
)

var gateway unwatch.Domain[Gateway]

// The number of each stream, unique in the schema. Add new ones at the end only.
const (
	numRequests = iota + 1
	numErrors
	numLatency
	numStorage
)

func declared(t *testing.T) unwatch.Schema {
	t.Helper()

	schema, err := unwatch.NewSchema(
		gateway.Counter[Requests](numRequests),
		gateway.Counter[Errors](numErrors),
		gateway.Histogram[Latency](numLatency, unwatch.Millisecond),
		gateway.Gauge[Storage](numStorage, unwatch.Byte),
	)
	it.Then(t).Must(it.Nil(err))

	return schema
}

// client records the updates. Any other request is one that nothing shall make.
type client struct {
	dynamo.DynamoDB
	updates []*dynamodb.UpdateItemInput
}

func (c *client) UpdateItem(_ context.Context, input *dynamodb.UpdateItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error) {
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

func settings() map[string]string {
	return map[string]string{
		launch.TableVariable:    "unwatch",
		launch.ArchivesVariable: "0:60:3600:172800,1:900:14400:2764800,2:14400:86400:34560000",
		launch.SchemaVariable:   "1c,2c,3h,4g",
	}
}

func getenv(environment map[string]string) func(string) string {
	return func(name string) string { return environment[name] }
}

func silent() *slog.Logger { return slog.New(slog.DiscardHandler) }

func defaults(t *testing.T) []unwatch.Archive {
	t.Helper()

	config, err := unwatch.Config{}.Resolve()
	it.Then(t).Must(it.Nil(err))

	return config.Archives
}

func expiredChunk(t *testing.T) events.DynamoDBEvent {
	t.Helper()

	event := events.DynamoDBEvent{}
	text, errRead := os.ReadFile("../../consolidator/testdata/ttl-00apgx00.json")
	it.Then(t).Must(it.Nil(errRead), it.Nil(json.Unmarshal(text, &event)))

	return event
}

func TestEnvironmentHoldsTheSettings(t *testing.T) {
	t.Parallel()

	environment := launch.Environment("unwatch", defaults(t), declared(t))

	it.Then(t).Should(it.Equal(fmt.Sprint(environment), fmt.Sprint(settings())))
}

// consolidates gives the expired chunk to the consolidator of the environment and
// checks the one update of its table.
func consolidates(t *testing.T, environment map[string]string) {
	t.Helper()

	table := &client{}
	handler, err := launch.Assemble(getenv(environment), table, silent())
	it.Then(t).Must(it.Nil(err), it.True(handler != nil))

	response, errHandle := handler.Handle(context.Background(), expiredChunk(t))

	it.Then(t).Must(it.Equal(len(table.updates), 1))
	it.Then(t).Should(
		it.Nil(errHandle),
		it.Equal(len(response.BatchItemFailures), 0),
		it.Equal(*table.updates[0].TableName, "unwatch"),
	)
}

func TestAssembleReadsWhatEnvironmentWrites(t *testing.T) {
	t.Parallel()

	consolidates(t, launch.Environment("unwatch", defaults(t), declared(t)))
}

func TestAssembleAcceptsAShortRetention(t *testing.T) {
	t.Parallel()

	archives := defaults(t)[:2]
	archives[0].Retention, archives[1].Page = 2*time.Hour, time.Hour

	consolidates(t, launch.Environment("unwatch", archives, declared(t)))
}

// refused is true for an error of the settings that names the variable.
func refused(err error, variable string) bool {
	return err != nil && strings.Contains(err.Error(), variable) &&
		(errors.Is(err, unwatch.ErrInvalidConfig) || errors.Is(err, unwatch.ErrInvalidSchema))
}

func TestAssembleRefusesAMissingOrDamagedSetting(t *testing.T) {
	t.Parallel()

	for _, setting := range []struct{ variable, value string }{
		{launch.TableVariable, ""},
		{launch.ArchivesVariable, ""},
		{launch.ArchivesVariable, "0:60:3600"},
		{launch.SchemaVariable, ""},
		{launch.SchemaVariable, "1x"},
	} {
		environment := maps.Clone(settings())
		environment[setting.variable] = setting.value
		table := &client{}

		handler, err := launch.Assemble(getenv(environment), table, silent())

		it.Then(t).Should(
			it.True(refused(err, setting.variable)),
			it.True(handler == nil),
			it.Equal(len(table.updates), 0),
		)
	}
}

func TestStartWithoutSettingsReturnsAnError(t *testing.T) {
	t.Parallel()

	err := launch.Start(getenv(nil), silent())

	it.Then(t).Should(it.True(
		errors.Is(err, unwatch.ErrInvalidConfig) || errors.Is(err, unwatch.ErrInvalidSchema),
	))
}
