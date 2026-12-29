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

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch/iac"
)

// Scenario 4.5 from specs/009-cdk-construct-and-consolidator/spec.md
func TestTheDefaultHasTheFailureBucketAndNoAlarm(t *testing.T) {
	stack, made := created(t, iac.Props{})

	only(t, stack, "AWS::S3::Bucket")
	_, mapping := only(t, stack, "AWS::Lambda::EventSourceMapping")

	it.Then(t).Should(
		it.Equal(len(resources(stack, "AWS::CloudWatch::Alarm")), 0),
		it.True(at(mapping, "Properties", "MetricsConfig") == nil),
		it.True(made.Alarm() == nil),
	)
}

// metricsOf are the metrics of the alarm, by name, with their ids, and the
// expression over them.
func metricsOf(t *testing.T, alarm object, mappingID string) (map[string]string, string) {
	t.Helper()

	ids, expression := map[string]string{}, ""
	for _, query := range listOf(at(alarm, "Properties", "Metrics")) {
		if text := textOf(at(query, "Expression")); text != "" {
			expression = text
			continue
		}
		metric := at(query, "MetricStat", "Metric")
		dimensions := listOf(at(metric, "Dimensions"))
		it.Then(t).Must(it.Equal(len(dimensions), 1))
		it.Then(t).Should(
			it.Equal(textOf(at(metric, "Namespace")), "AWS/Lambda"),
			it.Equal(textOf(at(dimensions[0], "Name")), "EventSourceMappingUUID"),
			it.True(strings.Contains(jsonOf(at(dimensions[0], "Value")), mappingID)),
			it.Equal(textOf(at(query, "MetricStat", "Stat")), "Sum"),
			it.Equal(jsonOf(at(query, "MetricStat", "Period")), "300"),
		)
		ids[textOf(at(metric, "MetricName"))] = textOf(at(query, "Id"))
	}

	return ids, expression
}

func checkAlarm(t *testing.T, alarm object) {
	t.Helper()

	properties := at(alarm, "Properties")
	for name, want := range map[string]any{
		"Threshold":               1,
		"ComparisonOperator":      "GreaterThanOrEqualToThreshold",
		"EvaluationPeriods":       1,
		"TreatMissingData":        "notBreaching",
		"AlarmActions":            nil,
		"OKActions":               nil,
		"InsufficientDataActions": nil,
	} {
		it.Then(t).Should(it.Equal(name+" "+jsonOf(at(properties, name)), name+" "+jsonOf(want)))
	}
}

// Scenario 4.6 from specs/009-cdk-construct-and-consolidator/spec.md
func TestTheAlarmReactsToOneRecordThatIsGivenUp(t *testing.T) {
	stack, made := created(t, iac.Props{Alarm: true})

	mappingID, mapping := only(t, stack, "AWS::Lambda::EventSourceMapping")
	alarmID, alarm := only(t, stack, "AWS::CloudWatch::Alarm")
	ids, expression := metricsOf(t, alarm, mappingID)
	names := []string{}
	for name := range ids {
		names = append(names, name)
	}
	slices.Sort(names)
	checkAlarm(t, alarm)

	it.Then(t).Should(
		it.Equal(jsonOf(at(mapping, "Properties", "MetricsConfig")), jsonOf(object{"Metrics": []any{"EventCount"}})),
		it.Seq(names).Equal("DroppedEventCount", "OnFailureDestinationDeliveredEventCount"),
		it.True(strings.Contains(expression, "+")),
	)
	for _, id := range ids {
		it.Then(t).Should(it.True(strings.Contains(expression, id)))
	}
	it.Then(t).Must(it.True(made.Alarm() != nil))
	it.Then(t).Should(it.Equal(
		jsonOf(stack.Resolve(made.Alarm().AlarmArn(), stack)),
		jsonOf(attributeOf(alarmID, "Arn")),
	))
}
