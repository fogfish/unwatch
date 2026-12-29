//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package iac_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/assertions"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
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

// tableVariable is written out, so that the tests hold the name that the
// functions of a client read.
const tableVariable = "CONFIG_UNWATCH_DDB"

type granting func(*iac.Infrastructure, awsiam.IGrantable)

var (
	grantWrite granting = (*iac.Infrastructure).GrantWrite
	grantRead  granting = (*iac.Infrastructure).GrantRead
)

// clientFunction is a function of the client with inline code, so that nothing
// is built.
func clientFunction(stack awscdk.Stack, environment *map[string]*string) awslambda.Function {
	return awslambda.NewFunction(stack, jsii.String("Service"), &awslambda.FunctionProps{
		Runtime:     awslambda.Runtime_NODEJS_22_X(),
		Handler:     jsii.String("index.handler"),
		Code:        awslambda.Code_FromInline(jsii.String("exports.handler = async () => {}")),
		Environment: environment,
	})
}

// refOf is the logical id of the resource that the name refers to.
func refOf(stack awscdk.Stack, name *string) string {
	ref, _ := stack.Resolve(name, stack).(object)

	return textOf(ref["Ref"])
}

// variablesOf renders the variables of the function in the template.
func variablesOf(stack awscdk.Stack, function awslambda.Function) string {
	held := resources(stack, "AWS::Lambda::Function")[refOf(stack, function.FunctionName())]

	return jsonOf(at(held, "Properties", "Environment", "Variables"))
}

// permissionsOf lists each action of the role with what it applies to.
func permissionsOf(stack awscdk.Stack, role awsiam.IRole) []string {
	listed := []string{}
	for _, statement := range statementsOf(stack, refOf(stack, role.RoleName())) {
		for _, action := range actionsOf(statement) {
			listed = append(listed, action+" "+resourcesOf(statement))
		}
	}
	slices.Sort(listed)

	return listed
}

// permission is one entry of permissionsOf, on a table.
func permission(action, tableID string) string {
	return action + " " + jsonOf([]any{attributeOf(tableID, "Arn")})
}

// warningsOf counts the warnings of the stack whose message matches.
func warningsOf(stack awscdk.Stack, message any) int {
	found := assertions.Annotations_FromStack(stack).FindWarning(jsii.String("*"), message)

	return len(*found)
}

func checkQuiet(t *testing.T, stack awscdk.Stack) {
	t.Helper()

	it.Then(t).Should(
		it.Equal(errorsOf(stack), 0),
		it.Equal(warningsOf(stack, assertions.Match_AnyValue()), 0),
	)
}

// Scenario 3.4 from specs/009-cdk-construct-and-consolidator/spec.md
func TestAGrantGivesAFunctionTheNameOfTheTable(t *testing.T) {
	for action, grant := range map[string]granting{"dynamodb:UpdateItem": grantWrite, "dynamodb:Query": grantRead} {
		stack, made := created(t, iac.Props{})
		function := clientFunction(stack, nil)
		grant(made, function)
		tableID := refOf(stack, made.Table().TableName())

		it.Then(t).Should(
			it.Equal(variablesOf(stack, function), jsonOf(object{tableVariable: object{"Ref": tableID}})),
			it.Seq(permissionsOf(stack, function.Role())).Equal(permission(action, tableID)),
		)
		checkQuiet(t, stack)
	}
}

// Scenario 3.4 from specs/009-cdk-construct-and-consolidator/spec.md
func TestBothGrantsGiveOneVariableBesideThoseOfTheFunction(t *testing.T) {
	stack, made := created(t, iac.Props{})
	function := clientFunction(stack, &map[string]*string{"OTHER": jsii.String("value")})
	made.GrantWrite(function)
	made.GrantRead(function)
	tableID := refOf(stack, made.Table().TableName())

	it.Then(t).Should(
		it.Equal(variablesOf(stack, function), jsonOf(object{"OTHER": "value", tableVariable: object{"Ref": tableID}})),
		it.Seq(permissionsOf(stack, function.Role())).Equal(
			permission("dynamodb:Query", tableID),
			permission("dynamodb:UpdateItem", tableID),
		),
	)
	checkQuiet(t, stack)
}

// incapable makes a grantee of a function that takes no variable, and tells the
// role that receives its permission.
type incapable func(awscdk.Stack, awslambda.Function) (awsiam.IGrantable, awsiam.IRole)

func anAlias(stack awscdk.Stack, function awslambda.Function) (awsiam.IGrantable, awsiam.IRole) {
	alias := awslambda.NewAlias(stack, jsii.String("Alias"), &awslambda.AliasProps{
		AliasName: jsii.String("live"),
		Version:   function.CurrentVersion(),
	})

	return alias, function.Role()
}

func aVersion(_ awscdk.Stack, function awslambda.Function) (awsiam.IGrantable, awsiam.IRole) {
	return function.CurrentVersion(), function.Role()
}

func anImported(stack awscdk.Stack, _ awslambda.Function) (awsiam.IGrantable, awsiam.IRole) {
	role := clientRole(stack)
	imported := awslambda.Function_FromFunctionAttributes(stack, jsii.String("Imported"), &awslambda.FunctionAttributes{
		FunctionArn:     jsii.String("arn:aws:lambda:eu-west-1:123456789012:function:other"),
		Role:            role,
		SameEnvironment: jsii.Bool(true),
	})

	return imported, role
}

// Scenario 3.6 from specs/009-cdk-construct-and-consolidator/spec.md
func TestAGrantWarnsOfAFunctionThatTakesNoVariable(t *testing.T) {
	for _, grantee := range []incapable{anAlias, aVersion, anImported} {
		stack, made := created(t, iac.Props{})
		function := clientFunction(stack, nil)
		granted, role := grantee(stack, function)
		made.GrantWrite(granted)
		tableID := refOf(stack, made.Table().TableName())
		named := assertions.Match_StringLikeRegexp(jsii.String(tableVariable))

		it.Then(t).Should(
			it.Seq(permissionsOf(stack, role)).Equal(permission("dynamodb:UpdateItem", tableID)),
			it.Equal(variablesOf(stack, function), "null"),
			it.Equal(errorsOf(stack), 0),
			it.True(warningsOf(stack, named) > 0),
		)
	}
}

// Scenario 3.6 from specs/009-cdk-construct-and-consolidator/spec.md
func TestAGrantToARoleGivesThePermissionWithoutAnAnnotation(t *testing.T) {
	stack, made := created(t, iac.Props{})
	role := clientRole(stack)
	made.GrantWrite(role)
	tableID := refOf(stack, made.Table().TableName())

	it.Then(t).Should(
		it.Seq(permissionsOf(stack, role)).Equal(permission("dynamodb:UpdateItem", tableID)),
	)
	checkQuiet(t, stack)
}

// Scenario 3.7 from specs/009-cdk-construct-and-consolidator/spec.md
func TestAFunctionServesOneConstructThroughItsGrants(t *testing.T) {
	for _, order := range [][2]granting{{grantWrite, grantRead}, {grantRead, grantWrite}} {
		stack, first := created(t, iac.Props{})
		second, err := iac.New(stack, "other", declared(t), iac.Props{})
		it.Then(t).Must(it.Nil(err))
		function := clientFunction(stack, nil)
		order[0](first, function)
		order[1](second, function)

		tableID := refOf(stack, first.Table().TableName())
		otherID := refOf(stack, second.Table().TableName())
		permitted := strings.Join(permissionsOf(stack, function.Role()), "\n")

		it.Then(t).Should(
			it.True(errorsOf(stack) > 0),
			it.True(strings.Contains(permitted, jsonOf(tableID))),
			it.True(!strings.Contains(permitted, jsonOf(otherID))),
			it.Equal(variablesOf(stack, function), jsonOf(object{tableVariable: object{"Ref": tableID}})),
		)
	}
}
