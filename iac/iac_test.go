//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package iac_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/assertions"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/jsii-runtime-go"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/iac"
)

const defaultArchivesText = "0:60:3600:172800,1:900:14400:2764800,2:14400:86400:34560000"

func tableProperties() object {
	return object{
		"KeySchema": []any{
			object{"AttributeName": "prefix", "KeyType": "HASH"},
			object{"AttributeName": "suffix", "KeyType": "RANGE"},
		},
		"AttributeDefinitions": []any{
			object{"AttributeName": "prefix", "AttributeType": "S"},
			object{"AttributeName": "suffix", "AttributeType": "S"},
		},
		"TimeToLiveSpecification": object{"AttributeName": "t", "Enabled": true},
		"BillingMode":             "PAY_PER_REQUEST",
		"StreamSpecification":     object{"StreamViewType": "OLD_IMAGE"},
		"GlobalSecondaryIndexes":  assertions.Match_Absent(),
		"LocalSecondaryIndexes":   assertions.Match_Absent(),
		"TableName":               assertions.Match_Absent(),

		"PointInTimeRecoverySpecification": assertions.Match_Absent(),
		"SSESpecification":                 assertions.Match_Absent(),
	}
}

func checkTable(t *testing.T, stack awscdk.Stack) string {
	t.Helper()

	id, table := only(t, stack, "AWS::DynamoDB::Table")
	err := holds(func() {
		assertions.Template_FromStack(stack, nil).HasResourceProperties(jsii.String("AWS::DynamoDB::Table"), tableProperties())
	})

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(textOf(table["DeletionPolicy"]), "Retain"),
		it.Equal(textOf(table["UpdateReplacePolicy"]), "Retain"),
	)

	return id
}

func checkFunction(t *testing.T, stack awscdk.Stack, tableID string) (string, string) {
	t.Helper()

	id, function := only(t, stack, "AWS::Lambda::Function")
	properties := at(function, "Properties")
	variables := object{
		"UNWATCH_TABLE":    object{"Ref": tableID},
		"UNWATCH_ARCHIVES": defaultArchivesText,
		"UNWATCH_SCHEMA":   "1c,2h",
	}
	role := listOf(at(properties, "Role", "Fn::GetAtt"))
	it.Then(t).Must(it.Equal(len(role), 2))

	it.Then(t).Should(
		it.Equal(jsonOf(at(properties, "Environment", "Variables")), jsonOf(variables)),
		it.Equal(jsonOf(at(properties, "Timeout")), "60"),
		it.Equal(jsonOf(at(properties, "MemorySize")), "256"),
		it.Equal(jsonOf(at(properties, "Architectures")), `["arm64"]`),
	)

	return id, textOf(role[0])
}

func checkMapping(t *testing.T, stack awscdk.Stack, tableID, bucketID, functionID string) {
	t.Helper()

	_, mapping := only(t, stack, "AWS::Lambda::EventSourceMapping")
	properties := at(mapping, "Properties")

	for name, want := range map[string]any{
		"EventSourceArn":             attributeOf(tableID, "StreamArn"),
		"FunctionName":               object{"Ref": functionID},
		"StartingPosition":           "TRIM_HORIZON",
		"FunctionResponseTypes":      []any{"ReportBatchItemFailures"},
		"BisectBatchOnFunctionError": true,
		"BatchSize":                  100,
		"MaximumRetryAttempts":       10,
		"MaximumRecordAgeInSeconds":  43200,
		"DestinationConfig":          object{"OnFailure": object{"Destination": attributeOf(bucketID, "Arn")}},
		"MetricsConfig":              nil,
	} {
		it.Then(t).Should(it.Equal(name+" "+jsonOf(at(properties, name)), name+" "+jsonOf(want)))
	}
}

func checkBucket(t *testing.T, stack awscdk.Stack) string {
	t.Helper()

	id, bucket := only(t, stack, "AWS::S3::Bucket")
	properties := at(bucket, "Properties")
	blocked := object{
		"BlockPublicAcls": true, "BlockPublicPolicy": true,
		"IgnorePublicAcls": true, "RestrictPublicBuckets": true,
	}
	encrypted := []any{object{"ServerSideEncryptionByDefault": object{"SSEAlgorithm": "AES256"}}}
	_, policy := only(t, stack, "AWS::S3::BucketPolicy")

	it.Then(t).Should(
		it.Equal(jsonOf(at(properties, "PublicAccessBlockConfiguration")), jsonOf(blocked)),
		it.Equal(jsonOf(at(properties, "BucketEncryption", "ServerSideEncryptionConfiguration")), jsonOf(encrypted)),
		it.Equal(textOf(bucket["DeletionPolicy"]), "Retain"),
		it.Equal(textOf(bucket["UpdateReplacePolicy"]), "Retain"),
		it.True(deniesWithoutTLS(policy)),
	)

	return id
}

func deniesWithoutTLS(policy object) bool {
	for _, statement := range listOf(at(policy, "Properties", "PolicyDocument", "Statement")) {
		transport := textOf(at(statement, "Condition", "Bool", "aws:SecureTransport"))
		if textOf(at(statement, "Effect")) == "Deny" && transport == "false" {
			return true
		}
	}

	return false
}

// statementsOf are the statements of the policies of the role.
func statementsOf(stack awscdk.Stack, roleID string) []any {
	statements := []any{}
	for _, policy := range resources(stack, "AWS::IAM::Policy") {
		if !strings.Contains(jsonOf(at(policy, "Properties", "Roles")), jsonOf(object{"Ref": roleID})) {
			continue
		}
		statements = append(statements, listOf(at(policy, "Properties", "PolicyDocument", "Statement"))...)
	}
	if role, found := resources(stack, "AWS::IAM::Role")[roleID]; found {
		for _, policy := range listOf(at(role, "Properties", "Policies")) {
			statements = append(statements, listOf(at(policy, "PolicyDocument", "Statement"))...)
		}
	}

	return statements
}

func actionsOf(statement any) []string {
	actions := []string{}
	for _, action := range listOf(at(statement, "Action")) {
		actions = append(actions, textOf(action))
	}

	return actions
}

// resourcesOf renders what a statement applies to, without the values that CDK
// removes.
func resourcesOf(statement any) string {
	kept := []any{}
	for _, resource := range listOf(at(statement, "Resource")) {
		if textOf(at(resource, "Ref")) != "AWS::NoValue" {
			kept = append(kept, resource)
		}
	}

	return jsonOf(kept)
}

// classOf names what a statement of the function permits, and is "" for a
// statement that the contract does not have.
func classOf(statement any, tableID, bucketID string) string {
	actions, resource := actionsOf(statement), resourcesOf(statement)
	every := func(allowed func(string) bool) bool {
		return len(actions) > 0 && !slices.ContainsFunc(actions, func(a string) bool { return !allowed(a) })
	}
	streams := []string{"dynamodb:ListStreams", "dynamodb:DescribeStream", "dynamodb:GetRecords", "dynamodb:GetShardIterator"}

	switch {
	case resource == jsonOf([]any{attributeOf(tableID, "Arn")}) && slices.Equal(actions, []string{"dynamodb:UpdateItem"}):
		return "table"
	case every(func(a string) bool { return slices.Contains(streams, a) }):
		return "stream"
	case strings.Contains(resource, bucketID) && every(func(a string) bool { return strings.HasPrefix(a, "s3:") }):
		return "bucket"
	case every(func(a string) bool { return strings.HasPrefix(a, "logs:") }):
		return "logs"
	default:
		return ""
	}
}

func checkPermissions(t *testing.T, stack awscdk.Stack, roleID, tableID, bucketID string) {
	t.Helper()

	granted := map[string][]string{}
	for _, statement := range statementsOf(stack, roleID) {
		class := classOf(statement, tableID, bucketID)
		it.Then(t).Should(it.True(class != ""))
		granted[class] = append(granted[class], actionsOf(statement)...)
	}
	_, role := only(t, stack, "AWS::IAM::Role")
	logs := jsonOf(at(role, "Properties", "ManagedPolicyArns")) + strings.Join(granted["logs"], " ")
	bucket := strings.Join(granted["bucket"], " ")

	it.Then(t).Should(
		it.Seq(granted["table"]).Equal("dynamodb:UpdateItem"),
		it.True(strings.Contains(strings.Join(granted["stream"], " "), "dynamodb:GetRecords")),
		it.True(strings.Contains(strings.Join(granted["stream"], " "), "dynamodb:GetShardIterator")),
		it.True(strings.Contains(strings.Join(granted["stream"], " "), "dynamodb:DescribeStream")),
		it.True(strings.Contains(bucket, "s3:PutObject")),
		it.True(strings.Contains(bucket, "s3:List")),
		it.True(strings.Contains(logs, "AWSLambdaBasicExecutionRole") || strings.Contains(logs, "logs:PutLogEvents")),
	)
}

// Scenario 2.1 from specs/009-cdk-construct-and-consolidator/spec.md
func TestTheStackHoldsTheDeployment(t *testing.T) {
	stack, _ := created(t, iac.Props{})

	tableID := checkTable(t, stack)
	functionID, roleID := checkFunction(t, stack, tableID)
	bucketID := checkBucket(t, stack)

	checkMapping(t, stack, tableID, bucketID, functionID)
	checkPermissions(t, stack, roleID, tableID, bucketID)
}

// filterOf is the one filter pattern of the mapping, parsed and rendered.
func filterOf(t *testing.T, stack awscdk.Stack) string {
	t.Helper()

	_, mapping := only(t, stack, "AWS::Lambda::EventSourceMapping")
	filters := listOf(at(mapping, "Properties", "FilterCriteria", "Filters"))
	it.Then(t).Must(it.Equal(len(filters), 1))
	pattern := object{}
	err := json.Unmarshal([]byte(textOf(at(filters[0], "Pattern"))), &pattern)
	it.Then(t).Must(it.Nil(err))

	return jsonOf(pattern)
}

func wantedFilter(first, second string) string {
	return jsonOf(object{
		"eventName":    []any{"REMOVE"},
		"userIdentity": object{"type": []any{"Service"}, "principalId": []any{"dynamodb.amazonaws.com"}},
		"dynamodb": object{"Keys": object{"suffix": object{"S": []any{
			object{"prefix": first}, object{"prefix": second},
		}}}},
	})
}

func ownArchives() []unwatch.Archive {
	return []unwatch.Archive{
		{ID: 7, Step: time.Minute, Page: time.Hour, Retention: 48 * time.Hour},
		{ID: 12, Step: 15 * time.Minute, Page: 4 * time.Hour, Retention: 768 * time.Hour},
		{ID: 3, Step: 4 * time.Hour, Page: 24 * time.Hour, Retention: 9600 * time.Hour},
	}
}

// Scenario 2.2 from specs/009-cdk-construct-and-consolidator/spec.md
func TestTheFilterAdmitsTheArchivesThatHaveANextOne(t *testing.T) {
	defaults, _ := created(t, iac.Props{})
	own, _ := created(t, iac.Props{Config: unwatch.Config{Archives: ownArchives()}})

	it.Then(t).Should(
		it.Equal(filterOf(t, defaults), wantedFilter("0", "1")),
		it.Equal(filterOf(t, own), wantedFilter("7", "c")),
	)

	_, function := only(t, own, "AWS::Lambda::Function")
	it.Then(t).Should(it.Equal(
		textOf(at(function, "Properties", "Environment", "Variables", "UNWATCH_ARCHIVES")),
		"7:60:3600:172800,12:900:14400:2764800,3:14400:86400:34560000",
	))
}

func singleArchive() []unwatch.Archive {
	return []unwatch.Archive{{ID: 0, Step: time.Minute, Page: time.Hour, Retention: 48 * time.Hour}}
}

func grantedActions(t *testing.T, stack awscdk.Stack) []string {
	_, policy := only(t, stack, "AWS::IAM::Policy")
	granted := []string{}
	for _, statement := range listOf(at(policy, "Properties", "PolicyDocument", "Statement")) {
		granted = append(granted, actionsOf(statement)...)
	}

	return granted
}

// Scenario 2.6 from specs/009-cdk-construct-and-consolidator/spec.md
func TestOneArchiveNeedsOnlyTheTable(t *testing.T) {
	for _, alarm := range []bool{false, true} {
		stack, made := created(t, iac.Props{Config: unwatch.Config{Archives: singleArchive()}, Alarm: alarm})
		role := awsiam.NewRole(stack, jsii.String("client"), &awsiam.RoleProps{
			AssumedBy: awsiam.NewServicePrincipal(jsii.String("lambda.amazonaws.com"), nil),
		})
		made.GrantWrite(role)
		made.GrantRead(role)

		only(t, stack, "AWS::DynamoDB::Table")
		others := len(resources(stack, "AWS::Lambda::Function")) + len(resources(stack, "AWS::Lambda::EventSourceMapping")) +
			len(resources(stack, "AWS::S3::Bucket")) + len(resources(stack, "AWS::CloudWatch::Alarm")) +
			len(resources(stack, "AWS::Logs::LogGroup"))

		it.Then(t).Should(
			it.Equal(others, 0),
			it.Equal(len(resources(stack, "AWS::IAM::Role")), 1),
			it.Seq(grantedActions(t, stack)).Contain().AllOf("dynamodb:UpdateItem", "dynamodb:Query"),
			it.True(made.Alarm() == nil),
			it.True(made.Table() != nil),
		)
	}
}

// Scenario 2.7 from specs/009-cdk-construct-and-consolidator/spec.md
func TestTheRemovalPolicyAndTheTableNameAreThoseOfTheClient(t *testing.T) {
	stack, _ := created(t, iac.Props{RemovalPolicy: awscdk.RemovalPolicy_DESTROY, TableName: "unwatch-acme"})

	_, table := only(t, stack, "AWS::DynamoDB::Table")
	_, bucket := only(t, stack, "AWS::S3::Bucket")
	for _, resource := range []object{table, bucket} {
		it.Then(t).Should(
			it.Equal(textOf(resource["DeletionPolicy"]), "Delete"),
			it.Equal(textOf(resource["UpdateReplacePolicy"]), "Delete"),
		)
	}
	it.Then(t).Should(it.Equal(textOf(at(table, "Properties", "TableName")), "unwatch-acme"))
}

// Scenario 5.2 from specs/009-cdk-construct-and-consolidator/spec.md
func TestTwoConstructsHaveFunctionsOfTheirOwnNames(t *testing.T) {
	long := strings.Repeat("a", 79)
	stack, _, errFirst := synthesise(t, long+"1", declared(t), iac.Props{})
	_, errSecond := iac.New(stack, long+"2", declared(t), iac.Props{})
	it.Then(t).Must(it.Nil(errFirst), it.Nil(errSecond))

	names := []string{}
	for _, function := range resources(stack, "AWS::Lambda::Function") {
		names = append(names, textOf(at(function, "Properties", "FunctionName")))
	}
	it.Then(t).Must(it.Equal(len(names), 2))

	it.Then(t).Should(
		it.True(names[0] != names[1]),
		it.True(len(names[0]) > 0 && len(names[0]) <= 64),
		it.True(len(names[1]) > 0 && len(names[1]) <= 64),
	)
}

// notCreated are the types of resources of what is not implemented.
var notCreated = []string{
	"AWS::SQS::Queue",
	"AWS::DynamoDB::GlobalTable",
	"AWS::KMS::Key",
	"AWS::CloudWatch::Dashboard",
}

func TestTheTemplateHasNothingThatIsNotImplemented(t *testing.T) {
	stack, _ := created(t, iac.Props{Alarm: true})

	for _, kind := range notCreated {
		it.Then(t).Should(it.Equal(fmt.Sprint(kind, " ", len(resources(stack, kind))), kind+" 0"))
	}
	only(t, stack, "AWS::Lambda::Function")
}
