//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package iac_test

import (
	"testing"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/assertions"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/jsii-runtime-go"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch/iac"
)

func clientRole(stack awscdk.Stack) awsiam.Role {
	return awsiam.NewRole(stack, jsii.String("client"), &awsiam.RoleProps{
		AssumedBy: awsiam.NewServicePrincipal(jsii.String("lambda.amazonaws.com"), nil),
	})
}

// checkGrant checks the one statement of the policy of the role of the client.
func checkGrant(t *testing.T, stack awscdk.Stack, role awsiam.Role, action string) {
	t.Helper()

	tableID, _ := only(t, stack, "AWS::DynamoDB::Table")
	ref, _ := stack.Resolve(role.RoleName(), stack).(object)
	statements := statementsOf(stack, textOf(ref["Ref"]))
	it.Then(t).Must(it.Equal(len(statements), 1))

	it.Then(t).Should(
		it.Seq(actionsOf(statements[0])).Equal(action),
		it.Equal(resourcesOf(statements[0]), jsonOf([]any{attributeOf(tableID, "Arn")})),
		it.Equal(textOf(at(statements[0], "Effect")), "Allow"),
	)
}

// Scenario 2.3 from specs/009-cdk-construct-and-consolidator/spec.md
func TestGrantWritePermitsOnlyTheUpdateOfTheTable(t *testing.T) {
	stack, made := created(t, iac.Props{})
	role := clientRole(stack)
	made.GrantWrite(role)

	checkGrant(t, stack, role, "dynamodb:UpdateItem")
}

// Scenario 2.4 from specs/009-cdk-construct-and-consolidator/spec.md
func TestGrantReadPermitsOnlyTheQueryOfTheTable(t *testing.T) {
	stack, made := created(t, iac.Props{})
	role := clientRole(stack)
	made.GrantRead(role)

	checkGrant(t, stack, role, "dynamodb:Query")
}

func errorsOf(stack awscdk.Stack) int {
	found := assertions.Annotations_FromStack(stack).FindError(jsii.String("*"), assertions.Match_AnyValue())

	return len(*found)
}

func TestAGrantToNobodyIsAnErrorOfTheStack(t *testing.T) {
	stack, made := created(t, iac.Props{})

	write := holds(func() { made.GrantWrite(nil) })
	afterWrite := errorsOf(stack)
	read := holds(func() { made.GrantRead(nil) })

	it.Then(t).Should(
		it.Nil(write),
		it.Nil(read),
		it.True(afterWrite > 0),
		it.True(errorsOf(stack) > afterWrite),
	)
}

func TestTheNilAndTheZeroInfrastructureDoNothing(t *testing.T) {
	stack, made := created(t, iac.Props{})
	it.Then(t).Should(it.True(made.Table() != nil))
	role := clientRole(stack)

	for _, empty := range []*iac.Infrastructure{nil, {}} {
		err := holds(func() {
			empty.GrantWrite(role)
			empty.GrantRead(role)
		})

		it.Then(t).Should(
			it.Nil(err),
			it.True(empty.Table() == nil),
			it.True(empty.Alarm() == nil),
		)
	}
	ref, _ := stack.Resolve(role.RoleName(), stack).(object)
	it.Then(t).Should(it.Equal(len(statementsOf(stack, textOf(ref["Ref"]))), 0))
}
