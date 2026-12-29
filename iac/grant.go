//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package iac

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsdynamodb"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
	"github.com/fogfish/faults"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/store/ddb"
)

const (
	errGrantee = faults.Safe1[string]("grant of %s: grantee is nil")
	errGrant   = faults.Safe1[string]("grant of %s failed")
	errServed  = faults.Safe1[string]("grant of %s: the function has the table of another construct")
)

// The one action of each grant.
const (
	actionWrite = "dynamodb:UpdateItem"
	actionRead  = "dynamodb:Query"
)

const (
	// markTable is the type of the metadata on the node of a function, which holds
	// the address of the construct whose table a grant gave to it.
	markTable = "unwatch:table"
	// warningTable is the id of the warning on a function that takes no variable.
	warningTable = "unwatch:table-variable"
)

// configurable is a grantee that takes variables, such as awslambda.Function.
type configurable interface {
	AddEnvironment(*string, *string, *awslambda.EnvironmentOptions) awslambda.Function
}

// GrantWrite permits the grantee to call dynamodb:UpdateItem on the table, which
// is what a function that records needs, and gives it the name of the table as
// far as the grantee can take it:
//
//   - a grantee that takes variables, such as awslambda.Function, gets the
//     variable ddb.TableVariable, which ddb.FromEnvironment reads. A value that
//     the client gave to it is replaced, and the other variables stay;
//   - another awslambda.IFunction, such as an alias, a version or an imported
//     function, gets a warning on the construct that names the variable;
//   - any other grantee, such as a role, gets the permission only, and the
//     client passes the name of the table to what runs with it.
//
// A function serves one construct through its grants. For a function that a
// grant of another Infrastructure has configured, the grant gives no permission,
// changes no variable and adds an error annotation on the construct. A nil
// grantee, or a failure of CDK, is an error annotation too, which stops the CDK
// command line.
func (infrastructure *Infrastructure) GrantWrite(grantee awsiam.IGrantable) {
	infrastructure.grant(grantee, actionWrite)
}

// GrantRead permits the grantee to call dynamodb:Query on the table, which is
// what a function that reads needs, and gives it the name of the table as far as
// the grantee can take it:
//
//   - a grantee that takes variables, such as awslambda.Function, gets the
//     variable ddb.TableVariable, which ddb.FromEnvironment reads. A value that
//     the client gave to it is replaced, and the other variables stay;
//   - another awslambda.IFunction, such as an alias, a version or an imported
//     function, gets a warning on the construct that names the variable;
//   - any other grantee, such as a role, gets the permission only, and the
//     client passes the name of the table to what runs with it.
//
// A function serves one construct through its grants. For a function that a
// grant of another Infrastructure has configured, the grant gives no permission,
// changes no variable and adds an error annotation on the construct. A nil
// grantee, or a failure of CDK, is an error annotation too, which stops the CDK
// command line.
func (infrastructure *Infrastructure) GrantRead(grantee awsiam.IGrantable) {
	infrastructure.grant(grantee, actionRead)
}

func (infrastructure *Infrastructure) grant(grantee awsiam.IGrantable, action string) {
	if infrastructure == nil || infrastructure.table == nil {
		return
	}
	defer infrastructure.annotate(action)

	switch {
	case grantee == nil:
		infrastructure.fail(errGrantee.With(unwatch.ErrInvalidConfig, action))
	case infrastructure.servedByAnother(grantee):
		infrastructure.fail(errServed.With(unwatch.ErrInvalidConfig, action))
	default:
		permit(grantee, infrastructure.table, action)
		infrastructure.pass(grantee)
	}
}

// pass gives the grantee the name of the table, or warns of a function that
// cannot take it.
func (infrastructure *Infrastructure) pass(grantee awsiam.IGrantable) {
	switch function := grantee.(type) {
	case configurable:
		function.AddEnvironment(jsii.String(ddb.TableVariable), infrastructure.table.TableName(), nil)
		infrastructure.mark(grantee)
	case awslambda.IFunction:
		awscdk.Annotations_Of(infrastructure.construct).AddWarningV2(jsii.String(warningTable),
			jsii.String("grant: the function takes no variable, give it the name of the table in "+ddb.TableVariable), nil)
	}
}

// servedByAnother tells whether a grant of another construct has given the
// grantee its table.
func (infrastructure *Infrastructure) servedByAnother(grantee awsiam.IGrantable) bool {
	address, marked := markOf(grantee)

	return marked && address != *infrastructure.construct.Node().Addr()
}

// mark keeps, on the node of the function, which construct serves it.
func (infrastructure *Infrastructure) mark(grantee awsiam.IGrantable) {
	if _, marked := markOf(grantee); marked {
		return
	}
	if function, is := grantee.(constructs.IConstruct); is {
		function.Node().AddMetadata(jsii.String(markTable), *infrastructure.construct.Node().Addr(), nil)
	}
}

// markOf reads the address that mark has kept on the grantee.
func markOf(grantee awsiam.IGrantable) (any, bool) {
	function, is := grantee.(constructs.IConstruct)
	if !is {
		return nil, false
	}
	for _, entry := range *function.Node().Metadata() {
		if *entry.Type == markTable {
			return entry.Data, true
		}
	}

	return nil, false
}

// annotate turns a panic of CDK into an error annotation on the construct.
func (infrastructure *Infrastructure) annotate(action string) {
	if cause := recover(); cause != nil {
		infrastructure.fail(errGrant.With(asError(cause), action))
	}
}

// fail makes the CDK command line refuse the stack.
func (infrastructure *Infrastructure) fail(err error) {
	awscdk.Annotations_Of(infrastructure.construct).AddError(jsii.String(err.Error()))
}

// permit adds one action on the table, and on nothing else, to the policy of the
// grantee.
func permit(grantee awsiam.IGrantable, table awsdynamodb.ITable, action string) {
	awsiam.Grant_AddToPrincipal(&awsiam.GrantOnPrincipalOptions{
		Grantee:      grantee,
		Actions:      jsii.Strings(action),
		ResourceArns: &[]*string{table.TableArn()},
	})
}
