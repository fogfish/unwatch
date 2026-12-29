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

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsdynamodb"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
	"github.com/fogfish/unwatch/internal/item"
)

// newTable is the table with the names that the store uses.
func newTable(scope constructs.Construct, props Props) awsdynamodb.Table {
	var name *string
	if props.TableName != "" {
		name = jsii.String(props.TableName)
	}

	return awsdynamodb.NewTable(scope, jsii.String("Table"), &awsdynamodb.TableProps{
		PartitionKey:        textKey(item.HashKey),
		SortKey:             textKey(item.SortKey),
		TimeToLiveAttribute: jsii.String(item.Expiry),
		BillingMode:         awsdynamodb.BillingMode_PAY_PER_REQUEST,
		Stream:              awsdynamodb.StreamViewType_OLD_IMAGE,
		TableName:           name,
		RemovalPolicy:       removalPolicy(props),
	})
}

func textKey(name string) *awsdynamodb.Attribute {
	return &awsdynamodb.Attribute{Name: jsii.String(name), Type: awsdynamodb.AttributeType_STRING}
}

// removalPolicy is that of the table and of the failure bucket.
func removalPolicy(props Props) awscdk.RemovalPolicy {
	return cmp.Or(props.RemovalPolicy, awscdk.RemovalPolicy_RETAIN)
}
