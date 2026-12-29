//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package ddb

import (
	"os"

	dynamo "github.com/fogfish/dynamo/v4/service/ddb"
	"github.com/fogfish/faults"
	"github.com/fogfish/unwatch"
)

// TableVariable is the environment variable that holds the name of the table of
// a function. The grants of package github.com/fogfish/unwatch/iac set it.
const TableVariable = "CONFIG_UNWATCH_DDB"

const errVariable = faults.Safe1[string]("new: %s is missing or empty, GrantWrite or GrantRead of package iac sets it")

// FromEnvironment is New for the table that TableVariable names. It reads this
// one variable, once, in the call, and nothing else of the environment. It
// returns unwatch.ErrInvalidConfig, with a message that names the variable and
// the grants that set it, when the variable is missing or empty, and otherwise
// the errors of New. It is safe for concurrent use.
func FromEnvironment(client dynamo.DynamoDB, config unwatch.Config) (*Store, error) {
	table := os.Getenv(TableVariable)
	if table == "" {
		return nil, errVariable.With(unwatch.ErrInvalidConfig, TableVariable)
	}

	return New(client, table, config)
}
