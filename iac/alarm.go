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
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatch"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

const alarmMinutes = 5

// newAlarm is the alarm on the records that the consolidator gave up. It has no
// action.
func newAlarm(scope constructs.Construct, mappingID *string) awscloudwatch.Alarm {
	return awscloudwatch.NewAlarm(scope, jsii.String("Alarm"), &awscloudwatch.AlarmProps{
		Metric:             givenUpOf(mappingID),
		Threshold:          jsii.Number(1),
		ComparisonOperator: awscloudwatch.ComparisonOperator_GREATER_THAN_OR_EQUAL_TO_THRESHOLD,
		EvaluationPeriods:  jsii.Number(1),
		TreatMissingData:   awscloudwatch.TreatMissingData_NOT_BREACHING,
	})
}

// givenUpOf is the number of records of the mapping that were given up: those
// that reached the failure bucket and those that were dropped.
func givenUpOf(mappingID *string) awscloudwatch.IMetric {
	return awscloudwatch.NewMathExpression(&awscloudwatch.MathExpressionProps{
		Expression: jsii.String("m1 + m2"),
		UsingMetrics: &map[string]awscloudwatch.IMetric{
			"m1": sumOf(mappingID, "OnFailureDestinationDeliveredEventCount"),
			"m2": sumOf(mappingID, "DroppedEventCount"),
		},
		Period: alarmPeriod(),
	})
}

// sumOf is the sum of one metric of the mapping.
func sumOf(mappingID *string, name string) awscloudwatch.IMetric {
	return awscloudwatch.NewMetric(&awscloudwatch.MetricProps{
		Namespace:     jsii.String("AWS/Lambda"),
		MetricName:    jsii.String(name),
		DimensionsMap: &map[string]*string{"EventSourceMappingUUID": mappingID},
		Statistic:     jsii.String("Sum"),
		Period:        alarmPeriod(),
	})
}

func alarmPeriod() awscdk.Duration {
	return awscdk.Duration_Minutes(jsii.Number(alarmMinutes))
}
