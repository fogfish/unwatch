//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package iac_test

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/assertions"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/iac"
)

func resourceCount(stack awscdk.Stack) int {
	template := assertions.Template_FromStack(stack, nil).ToJSON()
	held, _ := at(object(*template), "Resources").(object)

	return len(held)
}

// refusedBy checks that New returns an error of the sentinel that names the
// cause, creates nothing, and accepts a valid call afterwards.
func refusedBy(t *testing.T, schema unwatch.Schema, props iac.Props, sentinel error, cause string) {
	t.Helper()

	stack, _, err := synthesise(t, "unwatch", schema, props)

	it.Then(t).Must(it.True(err != nil))
	it.Then(t).Should(
		it.True(errors.Is(err, sentinel)),
		it.True(strings.Contains(err.Error(), cause)),
		it.Equal(resourceCount(stack), 0),
	)

	valid, _ := created(t, iac.Props{})
	only(t, valid, "AWS::DynamoDB::Table")
}

// Scenario 2.5 from specs/009-cdk-construct-and-consolidator/spec.md
func TestAConfigurationThatDoesNotResolveIsRefused(t *testing.T) {
	archives := ownArchives()
	archives[0], archives[1] = archives[1], archives[0]

	refusedBy(t, declared(t), iac.Props{Config: unwatch.Config{Archives: archives}}, unwatch.ErrInvalidConfig, "")
}

// Scenario 2.5 from specs/009-cdk-construct-and-consolidator/spec.md
func TestQueueModeIsRefused(t *testing.T) {
	props := iac.Props{Config: unwatch.Config{Sink: unwatch.Queue}}

	refusedBy(t, declared(t), props, unwatch.ErrNotImplemented, "Queue")
}

// Scenario 2.5 from specs/009-cdk-construct-and-consolidator/spec.md
func TestASchemaWithoutStreamsIsRefused(t *testing.T) {
	refusedBy(t, unwatch.Schema{}, iac.Props{}, unwatch.ErrInvalidConfig, "")
}

// counters is the text of a schema of n counters.
func counters(n int) string {
	streams := []string{}
	for number := 1; number <= n; number++ {
		streams = append(streams, strconv.Itoa(number)+"c")
	}

	return strings.Join(streams, ",")
}

// Scenario 2.5 from specs/009-cdk-construct-and-consolidator/spec.md
func TestSettingsAbove4KBAreRefused(t *testing.T) {
	schema, errParse := unwatch.ParseSchema(counters(1000))
	it.Then(t).Must(it.Nil(errParse))

	refusedBy(t, schema, iac.Props{}, unwatch.ErrInvalidConfig, "4 KB")
}

// Scenario 2.5 from specs/009-cdk-construct-and-consolidator/spec.md
func TestATableNameThatDynamoDBDoesNotAllowIsRefused(t *testing.T) {
	for _, name := range []string{"ab", "bad name", strings.Repeat("a", 256)} {
		refusedBy(t, declared(t), iac.Props{TableName: name}, unwatch.ErrInvalidConfig, "TableName")
	}
}

// Scenario 2.5 from specs/009-cdk-construct-and-consolidator/spec.md
func TestARemovalPolicyThatATableCannotHaveIsRefused(t *testing.T) {
	props := iac.Props{RemovalPolicy: awscdk.RemovalPolicy_SNAPSHOT}

	refusedBy(t, declared(t), props, unwatch.ErrInvalidConfig, "RemovalPolicy")
}

func TestASecondConstructOfTheSameNameReturnsAnError(t *testing.T) {
	stack, _ := created(t, iac.Props{})
	only(t, stack, "AWS::DynamoDB::Table")

	var err error
	raised := holds(func() {
		_, err = iac.New(stack, "unwatch", declared(t), iac.Props{})
	})

	it.Then(t).Should(it.Nil(raised), it.True(err != nil))
}
