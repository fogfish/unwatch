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
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/fogfish/it/v2"
)

// dependenciesOf are the packages that the package depends on.
func dependenciesOf(t *testing.T, name string) []string {
	t.Helper()

	output, err := exec.Command("go", "list", "-deps", name).CombinedOutput()
	if err != nil {
		err = fmt.Errorf("%w: %s", err, output)
	}
	it.Then(t).Must(it.Nil(err))

	return strings.Fields(string(output))
}

// ofPrefix is the first dependency that starts with the prefix, or "".
func ofPrefix(dependencies []string, prefix string) string {
	at := slices.IndexFunc(dependencies, func(name string) bool { return strings.HasPrefix(name, prefix) })
	if at < 0 {
		return ""
	}

	return dependencies[at]
}

// Scenario 5.3 from specs/009-cdk-construct-and-consolidator/spec.md
func TestTheFunctionsDoNotDependOnCDK(t *testing.T) {
	const module = "github.com/fogfish/unwatch"
	infrastructure := []string{
		"github.com/aws/aws-cdk-go", "github.com/aws/constructs-go",
		"github.com/aws/jsii-runtime-go", "github.com/fogfish/scud",
	}

	for _, name := range []string{"", "/lambda", "/slog", "/sink/direct", "/store/ddb", "/store/mem", "/internal/cmd/consolidator"} {
		dependencies := dependenciesOf(t, module+name)
		for _, prefix := range infrastructure {
			it.Then(t).Should(it.Equal(ofPrefix(dependencies, prefix), ""))
		}
	}

	of := dependenciesOf(t, module+"/iac")
	it.Then(t).Should(
		it.True(ofPrefix(of, "github.com/aws/aws-cdk-go") != ""),
		it.True(ofPrefix(of, "github.com/fogfish/scud") != ""),
	)
}
