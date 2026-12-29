//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package iac

import (
	"fmt"
	"regexp"
	"slices"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatch"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsdynamodb"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
	"github.com/fogfish/faults"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/launch"
)

const (
	errSchema        = faults.Type("new: schema has no streams")
	errTableName     = faults.Type("new: Props.TableName is not 3 to 255 characters of A-Z, a-z, 0-9, '_', '-' and '.'")
	errRemovalPolicy = faults.Safe1[string]("new: Props.RemovalPolicy %q is not one that a table and a bucket can have")
	errSynthesis     = faults.Type("new: synthesis failed")
)

// Props are the settings of the construct. The zero value of every field is its
// default.
type Props struct {
	// Config is the configuration of the deployment, the one that the functions of
	// the client use. The construct takes its archives and checks the rest.
	Config unwatch.Config
	// TableName is the name of the table: 3 to 255 characters of A-Z, a-z, 0-9,
	// "_", "-" and ".", or a token of the CDK. The default is a name that
	// CloudFormation chooses.
	TableName string
	// RemovalPolicy applies to the table and to the failure bucket: DESTROY,
	// RETAIN or RETAIN_ON_UPDATE_OR_DELETE, which both can have. SNAPSHOT and any
	// other value are refused. The default is to retain both.
	RemovalPolicy awscdk.RemovalPolicy
	// Alarm asks for an alarm on the records that the consolidator gave up. The
	// default is no alarm.
	Alarm bool
}

// Infrastructure is the deployment that New creates: the table and, when there
// are at least two archives, the consolidator, what connects it to the table and
// the failure bucket. It is not safe for concurrent use.
type Infrastructure struct {
	construct constructs.Construct
	table     awsdynamodb.Table
	alarm     awscloudwatch.Alarm
}

// New creates the infrastructure of one deployment of Unwatch. It returns the
// errors of unwatch.Config.Resolve; unwatch.ErrInvalidConfig for a schema without
// streams, for a field of props that cannot be used and for settings of the
// consolidator above 4 KB; and an error with its cause when CDK or scud panics.
// Stop the synthesis on any error. With a single archive only the table exists.
func New(scope constructs.Construct, id string, schema unwatch.Schema, props Props) (made *Infrastructure, err error) {
	defer recovered(&made, &err)

	config, err := props.Config.Resolve()
	if err != nil {
		return nil, err
	}

	if err := check(schema, config.Archives, props); err != nil {
		return nil, err
	}

	return deploy(constructs.NewConstruct(scope, jsii.String(id)), schema, config.Archives, props), nil
}

// Table is the table of the deployment.
func (infrastructure *Infrastructure) Table() awsdynamodb.ITable {
	if infrastructure == nil {
		return nil
	}

	return infrastructure.table
}

// Alarm is the alarm on the records that the consolidator gave up, to which the
// client attaches its action. It is nil unless Props.Alarm was set and there are
// at least two archives.
func (infrastructure *Infrastructure) Alarm() awscloudwatch.Alarm {
	if infrastructure == nil {
		return nil
	}

	return infrastructure.alarm
}

// recovered turns a panic of CDK or scud into the error of New.
func recovered(made **Infrastructure, err *error) {
	if cause := recover(); cause != nil {
		*made, *err = nil, errSynthesis.With(asError(cause))
	}
}

func asError(cause any) error {
	if err, is := cause.(error); is {
		return err
	}

	return fmt.Errorf("%v", cause)
}

// check refuses what cannot be deployed, before any resource exists.
func check(schema unwatch.Schema, archives []unwatch.Archive, props Props) error {
	switch {
	case len(schema.Streams()) == 0:
		return errSchema.With(unwatch.ErrInvalidConfig)
	case !usableName(props.TableName):
		return errTableName.With(unwatch.ErrInvalidConfig)
	case !usablePolicy(props.RemovalPolicy):
		return errRemovalPolicy.With(unwatch.ErrInvalidConfig, string(props.RemovalPolicy))
	}

	return checkSettings(props.TableName, archives, schema)
}

func usableName(name string) bool {
	return name == "" || *awscdk.Token_IsUnresolved(name) ||
		regexp.MustCompile(`^[A-Za-z0-9_.-]{3,255}$`).MatchString(name)
}

func usablePolicy(policy awscdk.RemovalPolicy) bool {
	return slices.Contains([]awscdk.RemovalPolicy{
		"",
		awscdk.RemovalPolicy_DESTROY,
		awscdk.RemovalPolicy_RETAIN,
		awscdk.RemovalPolicy_RETAIN_ON_UPDATE_OR_DELETE,
	}, policy)
}

// deploy creates the resources. A single archive has no next one, so it needs
// the table only.
func deploy(scope constructs.Construct, schema unwatch.Schema, archives []unwatch.Archive, props Props) *Infrastructure {
	made := &Infrastructure{construct: scope, table: newTable(scope, props)}
	if len(archives) > 1 {
		environment := launch.Environment(*made.table.TableName(), archives, schema)
		made.alarm = connect(scope, made.table, environment, archives, props)
	}

	return made
}
