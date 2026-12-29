//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package iac_test

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/assertions"
	"github.com/aws/jsii-runtime-go"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/iac"
)

// TestMain runs the tests without any AWS access and ends the process of jsii.
func TestMain(m *testing.M) {
	for _, name := range []string{"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_SESSION_TOKEN", "AWS_PROFILE"} {
		os.Unsetenv(name)
	}
	os.Setenv("AWS_CONFIG_FILE", "testdata/no-such-file")
	os.Setenv("AWS_SHARED_CREDENTIALS_FILE", "testdata/no-such-file")
	os.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	code := m.Run()
	jsii.Close()
	os.Exit(code)
}

type (
	Gateway  struct{}
	Requests struct{}
	Latency  struct{}
)

var gateway unwatch.Domain[Gateway]

// The number of each stream, unique in the schema. Add new ones at the end only.
const (
	numRequests = iota + 1
	numLatency
)

// declared is a schema of a counter and a histogram.
func declared(t *testing.T) unwatch.Schema {
	t.Helper()

	schema, err := unwatch.NewSchema(
		gateway.Counter[Requests](numRequests),
		gateway.Histogram[Latency](numLatency, unwatch.Millisecond),
	)
	it.Then(t).Must(it.Nil(err))

	return schema
}

// application is an app that synthesises without building the functions.
func application() awscdk.App {
	return awscdk.NewApp(&awscdk.AppProps{
		Context: &map[string]any{"aws:cdk:bundling-stacks": []any{}},
	})
}

func synthesise(t *testing.T, id string, schema unwatch.Schema, props iac.Props) (awscdk.Stack, *iac.Infrastructure, error) {
	t.Helper()

	stack := awscdk.NewStack(application(), jsii.String("stack"), nil)
	made, err := iac.New(stack, id, schema, props)

	return stack, made, err
}

// created is a construct that New made without an error.
func created(t *testing.T, props iac.Props) (awscdk.Stack, *iac.Infrastructure) {
	t.Helper()

	stack, made, err := synthesise(t, "unwatch", declared(t), props)
	it.Then(t).Must(it.Nil(err), it.True(made != nil))

	return stack, made
}

// holds returns the panic of an assertion of CDK as an error.
func holds(assert func()) (err error) {
	defer func() {
		if cause := recover(); cause != nil {
			err = fmt.Errorf("%v", cause)
		}
	}()
	assert()

	return nil
}

type object = map[string]any

// resources returns the resources of the type in the template, by logical id.
func resources(stack awscdk.Stack, kind string) map[string]object {
	found := map[string]object{}
	template := assertions.Template_FromStack(stack, nil)

	for id, resource := range *template.FindResources(jsii.String(kind), nil) {
		found[id] = object(*resource)
	}

	return found
}

// only is the one resource of the type in the template.
func only(t *testing.T, stack awscdk.Stack, kind string) (string, object) {
	t.Helper()

	found := resources(stack, kind)
	it.Then(t).Must(it.Equal(len(found), 1))

	for id, resource := range found {
		return id, resource
	}

	return "", nil
}

// at walks the objects of a resource.
func at(value any, path ...string) any {
	for _, name := range path {
		held, _ := value.(object)
		value = held[name]
	}

	return value
}

// listOf is the list that the value is, or the list of the one value.
func listOf(value any) []any {
	switch held := value.(type) {
	case nil:
		return nil
	case []any:
		return held
	default:
		return []any{held}
	}
}

func textOf(value any) string {
	text, _ := value.(string)

	return text
}

// jsonOf renders a value with the names of its objects in order.
func jsonOf(value any) string {
	text, err := json.Marshal(value)
	if err != nil {
		return err.Error()
	}

	return string(text)
}

func attributeOf(id, name string) object {
	return object{"Fn::GetAtt": []any{id, name}}
}
