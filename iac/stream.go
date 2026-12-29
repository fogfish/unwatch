//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package iac

import (
	"strconv"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatch"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsdynamodb"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambdaeventsources"
	"github.com/aws/aws-cdk-go/awscdk/v2/awss3"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
	"github.com/fogfish/scud"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/item"
)

// The program that is deployed as the consolidator.
const (
	programModule = "github.com/fogfish/unwatch"
	programPath   = "internal/cmd/consolidator"
)

const (
	nameLimit      = 64
	timeoutSeconds = 60
	memoryMB       = 256
	batchSize      = 100
	retries        = 10
	recordAgeHours = 12
)

// connect creates the consolidator and the failure bucket, and connects the
// stream of the table to them. It returns the alarm, or nil when props do not ask
// for one.
func connect(scope constructs.Construct, table awsdynamodb.Table, environment map[string]string, archives []unwatch.Archive, props Props) awscloudwatch.Alarm {
	function := newFunction(scope, environment)
	permit(function, table, actionWrite)
	source := newSource(table, newBucket(scope, props), archives, props)
	function.AddEventSource(source)
	if !props.Alarm {
		return nil
	}

	return newAlarm(scope, source.EventSourceMappingId())
}

func newFunction(scope constructs.Construct, environment map[string]string) awslambda.Function {
	variables := map[string]*string{}
	for name, value := range environment {
		variables[name] = jsii.String(value)
	}

	return scud.NewFunctionGo(scope, jsii.String("Consolidator"), &scud.FunctionGoProps{
		SourceCodeModule: programModule,
		SourceCodeLambda: programPath,
		FunctionProps: &awslambda.FunctionProps{
			FunctionName: awscdk.Names_UniqueResourceName(scope, &awscdk.UniqueResourceNameOptions{MaxLength: jsii.Number(nameLimit)}),
			Timeout:      awscdk.Duration_Seconds(jsii.Number(timeoutSeconds)),
			MemorySize:   jsii.Number(memoryMB),
			Environment:  &variables,
		},
	})
}

// newBucket is the bucket that keeps the records that the consolidator gave up.
func newBucket(scope constructs.Construct, props Props) awss3.Bucket {
	return awss3.NewBucket(scope, jsii.String("Failures"), &awss3.BucketProps{
		BlockPublicAccess: awss3.BlockPublicAccess_BLOCK_ALL(),
		Encryption:        awss3.BucketEncryption_S3_MANAGED,
		EnforceSSL:        jsii.Bool(true),
		RemovalPolicy:     removalPolicy(props),
	})
}

// metricsOf is the metrics of the mapping that the alarm needs.
func metricsOf(props Props) *awslambda.MetricsConfig {
	if !props.Alarm {
		return nil
	}

	return &awslambda.MetricsConfig{Metrics: &[]awslambda.MetricType{awslambda.MetricType_EVENT_COUNT}}
}

func newSource(table awsdynamodb.Table, bucket awss3.Bucket, archives []unwatch.Archive, props Props) awslambdaeventsources.DynamoEventSource {
	return awslambdaeventsources.NewDynamoEventSource(table, &awslambdaeventsources.DynamoEventSourceProps{
		MetricsConfig:           metricsOf(props),
		StartingPosition:        awslambda.StartingPosition_TRIM_HORIZON,
		ReportBatchItemFailures: jsii.Bool(true),
		BisectBatchOnError:      jsii.Bool(true),
		BatchSize:               jsii.Number(batchSize),
		RetryAttempts:           jsii.Number(retries),
		MaxRecordAge:            awscdk.Duration_Hours(jsii.Number(recordAgeHours)),
		OnFailure:               awslambdaeventsources.NewS3OnFailureDestination(bucket),
		Filters:                 &[]*map[string]any{awslambda.FilterCriteria_Filter(expiredOf(archives))},
	})
}

// expiredOf is the pattern of the records of the chunks that TTL deleted from an
// archive that has a next one, which the first character of the sort key names.
func expiredOf(archives []unwatch.Archive) *map[string]any {
	named := []any{}
	for _, archive := range archives[:len(archives)-1] {
		named = append(named, map[string]any{"prefix": strconv.FormatInt(int64(archive.ID), 36)})
	}

	return &map[string]any{
		"eventName":    []any{"REMOVE"},
		"userIdentity": map[string]any{"type": []any{"Service"}, "principalId": []any{"dynamodb.amazonaws.com"}},
		"dynamodb":     map[string]any{"Keys": map[string]any{item.SortKey: map[string]any{"S": named}}},
	}
}
