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
	"github.com/aws/jsii-runtime-go"
	"github.com/fogfish/faults"
	"github.com/fogfish/unwatch"
)

const (
	errGrantee = faults.Safe1[string]("grant of %s: grantee is nil")
	errGrant   = faults.Safe1[string]("grant of %s failed")
)

// The one action of each grant.
const (
	actionWrite = "dynamodb:UpdateItem"
	actionRead  = "dynamodb:Query"
)

// GrantWrite permits the grantee to call dynamodb:UpdateItem on the table, which
// is what a function that records needs. A nil grantee, or a failure of CDK, is
// an error annotation on the construct, which stops the CDK command line.
func (infrastructure *Infrastructure) GrantWrite(grantee awsiam.IGrantable) {
	infrastructure.grant(grantee, actionWrite)
}

// GrantRead permits the grantee to call dynamodb:Query on the table, which is
// what a function that reads needs. A nil grantee, or a failure of CDK, is an
// error annotation on the construct, which stops the CDK command line.
func (infrastructure *Infrastructure) GrantRead(grantee awsiam.IGrantable) {
	infrastructure.grant(grantee, actionRead)
}

func (infrastructure *Infrastructure) grant(grantee awsiam.IGrantable, action string) {
	if infrastructure == nil || infrastructure.table == nil {
		return
	}
	defer infrastructure.annotate(action)

	if grantee == nil {
		infrastructure.fail(errGrantee.With(unwatch.ErrInvalidConfig, action))
		return
	}
	permit(grantee, infrastructure.table, action)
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
