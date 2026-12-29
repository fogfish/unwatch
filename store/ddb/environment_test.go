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
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/store/ddb"
)

// tableVariable is written out, so that the tests hold the name that the grants
// of package iac set.
const tableVariable = "CONFIG_UNWATCH_DDB"

// tablesOf lists the table of each request that the client received.
func tablesOf(client *stub) []string {
	tables := []string{}
	for _, request := range client.requests() {
		switch input := request.(type) {
		case *dynamodb.UpdateItemInput:
			tables = append(tables, *input.TableName)
		case *dynamodb.QueryInput:
			tables = append(tables, *input.TableName)
		}
	}

	return tables
}

// Scenario 3.5 from specs/009-cdk-construct-and-consolidator/spec.md
func TestFromEnvironmentUsesTheTableOfTheVariable(t *testing.T) {
	t.Setenv(tableVariable, "history")
	client := newStub()

	store, err := ddb.FromEnvironment(client, unwatch.Config{})
	it.Then(t).Must(it.Nil(err), it.True(store != nil))
	_, errAppend := store.Append(context.Background(), keyAt(t, 0, 0), segmentID(t, "4k9x02ma"), []byte("segment"))
	chunks := 0
	for _, errRange := range store.Range(context.Background(), acme(), 0, exampleTime(), exampleTime()) {
		it.Then(t).Should(it.Nil(errRange))
		chunks++
	}

	it.Then(t).Should(
		it.Equal(ddb.TableVariable, tableVariable),
		it.Nil(errAppend),
		it.Equal(chunks, 1),
		it.Seq(tablesOf(client)).Equal("history", "history"),
	)
}

// checkNoTable checks the error of a function whose variable names no table.
func checkNoTable(t *testing.T) {
	t.Helper()

	client := newStub()
	store, err := ddb.FromEnvironment(client, unwatch.Config{})
	text := fmt.Sprint(err)

	it.Then(t).Should(
		it.True(errors.Is(err, unwatch.ErrInvalidConfig)),
		it.True(store == nil),
		it.True(strings.Contains(text, tableVariable)),
		it.True(strings.Contains(text, "GrantWrite")),
		it.True(strings.Contains(text, "GrantRead")),
		it.Equal(len(client.requests()), 0),
	)
}

// Scenario 3.5 from specs/009-cdk-construct-and-consolidator/spec.md
func TestFromEnvironmentRefusesAMissingVariable(t *testing.T) {
	t.Setenv(tableVariable, "")
	it.Then(t).Must(it.Nil(os.Unsetenv(tableVariable)))

	checkNoTable(t)
}

// Scenario 3.5 from specs/009-cdk-construct-and-consolidator/spec.md
func TestFromEnvironmentRefusesAnEmptyVariable(t *testing.T) {
	t.Setenv(tableVariable, "")

	checkNoTable(t)
}

func TestFromEnvironmentGivesTheErrorsOfNew(t *testing.T) {
	t.Setenv(tableVariable, "history")

	_, errClient := ddb.FromEnvironment(nil, unwatch.Config{})
	_, errConfig := ddb.FromEnvironment(newStub(), unwatch.Config{Sink: unwatch.Queue})

	it.Then(t).Should(
		it.True(errors.Is(errClient, unwatch.ErrInvalidConfig)),
		it.True(errors.Is(errConfig, unwatch.ErrNotImplemented)),
	)
}

func TestNewReadsNoEnvironment(t *testing.T) {
	t.Setenv(tableVariable, "history")
	client := newStub()

	store, err := ddb.New(client, "", unwatch.Config{})

	it.Then(t).Should(
		it.True(errors.Is(err, unwatch.ErrInvalidConfig)),
		it.True(store == nil),
		it.Equal(len(client.requests()), 0),
	)
}
