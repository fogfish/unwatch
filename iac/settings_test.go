//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package iac

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/jsii-runtime-go"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

func jsonLength(t *testing.T, environment map[string]string) int {
	t.Helper()

	text, err := json.Marshal(environment)
	it.Then(t).Must(it.Nil(err))

	return len(text)
}

func TestSettingsSizeIsTheLengthOfTheJSONObject(t *testing.T) {
	environment := map[string]string{"UNWATCH_TABLE": "unwatch", "UNWATCH_SCHEMA": "1c,2h"}

	it.Then(t).Should(it.Equal(settingsSize(environment), jsonLength(t, environment)))
}

func TestANameThatIsATokenCounts255(t *testing.T) {
	environment := map[string]string{"UNWATCH_TABLE": *awscdk.Aws_STACK_NAME()}
	want := jsonLength(t, map[string]string{"UNWATCH_TABLE": ""}) + 255

	it.Then(t).Should(it.Equal(settingsSize(environment), want))
}

// sizedSettings is a schema, and the length of a table name with which the
// settings of the default configuration have exactly 4096 bytes.
func sizedSettings(t *testing.T) (unwatch.Schema, int) {
	t.Helper()

	archives := "0:60:3600:172800,1:900:14400:2764800,2:14400:86400:34560000"
	environment := map[string]string{"UNWATCH_TABLE": "", "UNWATCH_ARCHIVES": archives}
	streams := []string{}
	for number := 1; jsonLength(t, environment) < 4096-100; number++ {
		streams = append(streams, strconv.Itoa(number)+"c")
		environment["UNWATCH_SCHEMA"] = strings.Join(streams, ",")
	}
	schema, err := unwatch.ParseSchema(environment["UNWATCH_SCHEMA"])
	it.Then(t).Must(it.Nil(err))

	return schema, 4096 - jsonLength(t, environment)
}

func newWithName(schema unwatch.Schema, length int) error {
	app := awscdk.NewApp(&awscdk.AppProps{Context: &map[string]any{"aws:cdk:bundling-stacks": []any{}}})
	stack := awscdk.NewStack(app, jsii.String("stack"), nil)
	_, err := New(stack, "unwatch", schema, Props{TableName: strings.Repeat("a", length)})

	return err
}

func TestSettingsOf4096BytesAreAcceptedAndOneMoreIsRefused(t *testing.T) {
	schema, length := sizedSettings(t)
	it.Then(t).Must(it.True(length >= 3 && length < 255))

	accepted := newWithName(schema, length)
	refused := newWithName(schema, length+1)

	it.Then(t).Must(it.True(refused != nil))
	it.Then(t).Should(
		it.Nil(accepted),
		it.True(errors.Is(refused, unwatch.ErrInvalidConfig)),
		it.True(strings.Contains(refused.Error(), "4 KB")),
	)
}
