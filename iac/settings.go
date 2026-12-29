//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package iac

import (
	"cmp"
	"encoding/json"
	"maps"
	"strings"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/fogfish/faults"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/launch"
)

const errSettings = faults.Safe1[int]("new: settings of the consolidator are %d bytes, above the 4 KB of a Lambda environment")

const (
	settingsLimit    = 4096
	longestTableName = 255
)

// checkSettings refuses settings that the environment of a function cannot hold.
// A table name that CloudFormation chooses counts as the longest one.
func checkSettings(table string, archives []unwatch.Archive, schema unwatch.Schema) error {
	name := cmp.Or(table, strings.Repeat("a", longestTableName))

	if size := settingsSize(launch.Environment(name, archives, schema)); size > settingsLimit {
		return errSettings.With(unwatch.ErrInvalidConfig, size)
	}

	return nil
}

// settingsSize is the size of the environment as Lambda limits it: the length of
// the JSON object that maps names to values. A value that is a token of the CDK
// counts as the longest name of a table.
func settingsSize(environment map[string]string) int {
	counted := maps.Clone(environment)
	for name, value := range counted {
		if *awscdk.Token_IsUnresolved(value) {
			counted[name] = strings.Repeat("a", longestTableName)
		}
	}
	text, _ := json.Marshal(counted)

	return len(text)
}
