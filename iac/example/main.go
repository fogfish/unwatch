//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Command example is a CDK app that deploys the construct of package iac together
// with the function of github.com/fogfish/unwatch/lambda/example. Run it in its
// directory with "cdk deploy".
package main

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/jsii-runtime-go"
	"github.com/fogfish/scud"
	"github.com/fogfish/unwatch/iac"
	"github.com/fogfish/unwatch/lambda/example/telemetry"
)

func main() {
	defer jsii.Close()

	schema, err := telemetry.Schema()
	if err != nil {
		panic(err)
	}

	app := awscdk.NewApp(nil)
	stack := awscdk.NewStack(app, jsii.String("unwatch-example"), nil)

	deployment, err := iac.New(stack, "Unwatch", schema, iac.Props{Config: telemetry.Config()})
	if err != nil {
		panic(err)
	}

	deployment.GrantWrite(newService(stack, deployment.Table().TableName()))

	app.Synth(nil)
}

// newService is the function of the client. The variable TABLE, which tells it
// the name of the table, is a choice of this function and not of the library.
func newService(stack awscdk.Stack, table *string) awslambda.Function {
	return scud.NewFunctionGo(stack, jsii.String("Service"), &scud.FunctionGoProps{
		SourceCodeModule: "github.com/fogfish/unwatch",
		SourceCodeLambda: "lambda/example",
		FunctionProps: &awslambda.FunctionProps{
			Environment: &map[string]*string{"TABLE": table},
		},
	})
}
