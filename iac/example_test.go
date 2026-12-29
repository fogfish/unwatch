//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package iac_test

import (
	"fmt"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/jsii-runtime-go"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/iac"
)

func ExampleNew() {
	schema, err := unwatch.NewSchema(
		gateway.Counter[Requests](numRequests),
		gateway.Histogram[Latency](numLatency, unwatch.Millisecond),
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	stack := awscdk.NewStack(application(), jsii.String("stack"), nil)
	if _, err := iac.New(stack, "unwatch", schema, iac.Props{}); err != nil {
		fmt.Println(err)
		return
	}

	tables := resources(stack, "AWS::DynamoDB::Table")
	functions := resources(stack, "AWS::Lambda::Function")
	fmt.Println(len(tables), len(functions))
	// Output:
	// 1 1
}
