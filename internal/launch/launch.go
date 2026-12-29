//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package launch holds the settings of the consolidator and the start of its
// program. The construct of package iac writes the settings, and the program
// internal/cmd/consolidator reads them, so both are one piece of code.
package launch

import (
	"context"
	"log/slog"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	dynamo "github.com/fogfish/dynamo/v4/service/ddb"
	"github.com/fogfish/faults"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/consolidator"
	"github.com/fogfish/unwatch/store/ddb"
)

// The variables of the environment of the consolidator.
const (
	// TableVariable holds the name of the table.
	TableVariable = "UNWATCH_TABLE"
	// ArchivesVariable holds the archives, as unwatch.FormatArchives writes them.
	ArchivesVariable = "UNWATCH_ARCHIVES"
	// SchemaVariable holds the schema, as unwatch.FormatSchema writes it.
	SchemaVariable = "UNWATCH_SCHEMA"
)

const (
	errMissing = faults.Safe1[string]("setting %s is missing")
	errSetting = faults.Safe1[string]("setting %s")
)

// settings are what the environment of the consolidator holds.
type settings struct {
	table    string
	archives []unwatch.Archive
	schema   unwatch.Schema
}

// Environment returns the variables that hold the settings of the consolidator.
func Environment(table string, archives []unwatch.Archive, schema unwatch.Schema) map[string]string {
	return map[string]string{
		TableVariable:    table,
		ArchivesVariable: unwatch.FormatArchives(archives),
		SchemaVariable:   unwatch.FormatSchema(schema),
	}
}

// Assemble returns the Consolidator of the settings that getenv gives, which
// writes to the table through the client. It returns unwatch.ErrInvalidConfig or
// unwatch.ErrInvalidSchema with the name of the variable for a setting that is
// missing or damaged, and makes no request.
func Assemble(getenv func(string) string, client dynamo.DynamoDB, logger *slog.Logger) (*consolidator.Consolidator, error) {
	given, err := read(getenv)
	if err != nil {
		return nil, err
	}

	return given.assemble(client, logger)
}

// Start reads the settings, loads the AWS configuration and hands the process to
// the Lambda runtime with the handler of the Consolidator. It returns the error
// of the settings before it loads anything, and blocks otherwise.
func Start(getenv func(string) string, logger *slog.Logger) error {
	given, err := read(getenv)
	if err != nil {
		return err
	}

	loaded, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		return err
	}

	handler, err := given.assemble(dynamodb.NewFromConfig(loaded), logger)
	if err != nil {
		return err
	}
	lambda.Start(handler.Handle)

	return nil
}

func read(getenv func(string) string) (settings, error) {
	table := getenv(TableVariable)
	if table == "" {
		return settings{}, errMissing.With(unwatch.ErrInvalidConfig, TableVariable)
	}

	archives, err := unwatch.ParseArchives(getenv(ArchivesVariable))
	if err != nil {
		return settings{}, errSetting.With(err, ArchivesVariable)
	}

	schema, err := unwatch.ParseSchema(getenv(SchemaVariable))
	if err != nil {
		return settings{}, errSetting.With(err, SchemaVariable)
	}

	return settings{table: table, archives: archives, schema: schema}, nil
}

// assemble gives the store the smallest late limit, which the consolidator does
// not use, so that no retention that the client accepted is refused here.
func (given settings) assemble(client dynamo.DynamoDB, logger *slog.Logger) (*consolidator.Consolidator, error) {
	store, err := ddb.New(client, given.table, unwatch.Config{Archives: given.archives, LateLimit: 1})
	if err != nil {
		return nil, err
	}

	return consolidator.New(consolidator.Config{Archives: given.archives, Logger: logger}, given.schema, store)
}
