//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package main_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fogfish/it/v2"
)

// TestMain runs the tests without any AWS access.
func TestMain(m *testing.M) {
	for _, name := range []string{"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_SESSION_TOKEN", "AWS_PROFILE"} {
		os.Unsetenv(name)
	}
	os.Setenv("AWS_CONFIG_FILE", "testdata/no-such-file")
	os.Setenv("AWS_SHARED_CREDENTIALS_FILE", "testdata/no-such-file")
	os.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	os.Exit(m.Run())
}

type resource struct {
	Type       string
	Properties map[string]any
}

// synthesised runs the app as its cdk.json does and returns the resources of the
// one stack.
func synthesised(t *testing.T) map[string]resource {
	t.Helper()

	out := t.TempDir()
	command := exec.Command("go", "run", ".")
	command.Env = append(os.Environ(), "CDK_OUTDIR="+out)
	output, errRun := command.CombinedOutput()
	if errRun != nil {
		errRun = fmt.Errorf("%w: %s", errRun, output)
	}
	it.Then(t).Must(it.Nil(errRun))

	templates, errGlob := filepath.Glob(filepath.Join(out, "*.template.json"))
	it.Then(t).Must(it.Nil(errGlob), it.Equal(len(templates), 1))
	text, errRead := os.ReadFile(templates[0])
	template := struct{ Resources map[string]resource }{}
	it.Then(t).Must(it.Nil(errRead), it.Nil(json.Unmarshal(text, &template)))

	return template.Resources
}

func jsonOf(value any) string {
	text, err := json.Marshal(value)
	if err != nil {
		return err.Error()
	}

	return string(text)
}

func variablesOf(function resource) map[string]any {
	environment, _ := function.Properties["Environment"].(map[string]any)
	variables, _ := environment["Variables"].(map[string]any)

	return variables
}

// found are the ids of the resources of the stack by what they are.
type found struct{ table, consolidator, mapping, example string }

func kindsOf(resources map[string]resource) found {
	made := found{}
	for id, held := range resources {
		switch {
		case held.Type == "AWS::DynamoDB::Table":
			made.table = id
		case held.Type == "AWS::Lambda::EventSourceMapping":
			made.mapping = id
		case held.Type == "AWS::Lambda::Function" && variablesOf(held)["UNWATCH_TABLE"] != nil:
			made.consolidator = id
		case held.Type == "AWS::Lambda::Function":
			made.example = id
		}
	}

	return made
}

// permits tells whether a policy of the role has the action on the table.
func permits(resources map[string]resource, roleID, action, tableID string) bool {
	table := jsonOf(map[string]any{"Fn::GetAtt": []string{tableID, "Arn"}})

	for _, held := range resources {
		if held.Type != "AWS::IAM::Policy" || !strings.Contains(jsonOf(held.Properties["Roles"]), jsonOf(roleID)) {
			continue
		}
		document, _ := held.Properties["PolicyDocument"].(map[string]any)
		statements, _ := document["Statement"].([]any)
		for _, statement := range statements {
			text := jsonOf(statement)
			if strings.Contains(text, jsonOf(action)) && strings.Contains(text, table) {
				return true
			}
		}
	}

	return false
}

func roleOf(function resource) string {
	role, _ := function.Properties["Role"].(map[string]any)
	attribute, _ := role["Fn::GetAtt"].([]any)
	if len(attribute) == 0 {
		return ""
	}
	id, _ := attribute[0].(string)

	return id
}

func TestCDKStartsTheExampleWithGoRun(t *testing.T) {
	text, errRead := os.ReadFile("cdk.json")
	it.Then(t).Must(it.Nil(errRead))
	settings := struct{ App string }{}
	errParse := json.Unmarshal(text, &settings)

	it.Then(t).Should(it.Nil(errParse), it.Equal(settings.App, "go run ."))
}

// Scenario 5.4 from specs/009-cdk-construct-and-consolidator/spec.md
func TestTheExampleAppDeploysTheFunctionAndTheConstruct(t *testing.T) {
	resources := synthesised(t)
	made := kindsOf(resources)
	it.Then(t).Must(
		it.True(made.table != ""),
		it.True(made.consolidator != ""),
		it.True(made.mapping != ""),
		it.True(made.example != ""),
	)
	example := resources[made.example]
	variables := map[string]any{"CONFIG_UNWATCH_DDB": map[string]any{"Ref": made.table}}

	it.Then(t).Should(
		it.Equal(jsonOf(variablesOf(example)), jsonOf(variables)),
		it.True(permits(resources, roleOf(example), "dynamodb:UpdateItem", made.table)),
	)
}
