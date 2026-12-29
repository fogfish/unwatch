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
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/fogfish/it/v2"
)

const clientModule = "testdata/client"

func moduleFiles(t *testing.T) string {
	t.Helper()

	text := ""
	for _, name := range []string{"go.mod", "go.sum"} {
		content, err := os.ReadFile(filepath.Join(clientModule, name))
		it.Then(t).Must(it.Nil(err))
		text += string(content)
	}

	return text
}

// synthesisedBy runs the program of the directory and returns how many resources
// of each type the template of the stack holds.
func synthesisedBy(t *testing.T, dir, stack string) map[string]int {
	t.Helper()

	out := t.TempDir()
	command := exec.Command("go", "run", ".")
	command.Dir = dir
	command.Env = append(os.Environ(), "CDK_OUTDIR="+out)
	output, errRun := command.CombinedOutput()
	if errRun != nil {
		errRun = fmt.Errorf("%w: %s", errRun, output)
	}
	it.Then(t).Must(it.Nil(errRun))

	template := object{}
	text, errRead := os.ReadFile(filepath.Join(out, stack+".template.json"))
	it.Then(t).Must(it.Nil(errRead), it.Nil(json.Unmarshal(text, &template)))

	found := map[string]int{}
	held, _ := template["Resources"].(object)
	for _, resource := range held {
		found[textOf(at(resource, "Type"))]++
	}

	return found
}

// Scenario 5.1 from specs/009-cdk-construct-and-consolidator/spec.md
func TestAClientModuleSynthesisesTheConstruct(t *testing.T) {
	before := moduleFiles(t)

	found := synthesisedBy(t, clientModule, "client")

	it.Then(t).Should(
		it.Equal(found["AWS::DynamoDB::Table"], 1),
		it.Equal(found["AWS::Lambda::Function"], 1),
		it.Equal(found["AWS::Lambda::EventSourceMapping"], 1),
		it.Equal(moduleFiles(t), before),
	)
}
