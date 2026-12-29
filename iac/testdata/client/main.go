//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Command client synthesises the stack of a client module that has the construct
// of Unwatch.
package main

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/jsii-runtime-go"
	"github.com/fogfish/unwatch/iac"

	"example.com/client/telemetry"
)

func main() {
	defer jsii.Close()

	schema, err := telemetry.Schema()
	if err != nil {
		panic(err)
	}

	app := awscdk.NewApp(nil)
	stack := awscdk.NewStack(app, jsii.String("client"), nil)
	deployment, err := iac.New(stack, "unwatch", schema, iac.Props{Config: telemetry.Config()})
	if err != nil {
		panic(err)
	}

	role := awsiam.NewRole(stack, jsii.String("service"), &awsiam.RoleProps{
		AssumedBy: awsiam.NewServicePrincipal(jsii.String("lambda.amazonaws.com"), nil),
	})
	deployment.GrantWrite(role)
	app.Synth(nil)
}
