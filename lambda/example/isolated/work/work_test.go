//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package work_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/lambda/example/isolated/work"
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

// Scenario 6.1 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestTheIsolatedSideReturnsMetrics(t *testing.T) {
	t.Parallel()

	rec, err := work.Recorder(unwatch.Config{})
	it.Then(t).Must(it.Nil(err), it.True(rec != nil))

	handler := lambda.NewHandler(work.Handler(rec))
	encoded, err := handler.Invoke(context.Background(), []byte(`{"tenant":"acme","latency":40}`))
	it.Then(t).Must(it.Nil(err))

	var out work.Response
	it.Then(t).Must(it.Nil(json.Unmarshal(encoded, &out)))
	it.Then(t).Should(
		it.Equal(out.Tenant, "acme"),
		it.True(len(out.Metrics) > 0),
	)
}

// Scenario 6.1 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestTheIsolatedFunctionNeedsNoAWSSDK(t *testing.T) {
	t.Parallel()

	of := dependenciesOf(t, "github.com/fogfish/unwatch/lambda/example/isolated")

	it.Then(t).Should(
		it.Equal(ofPrefix(of, "github.com/aws/aws-sdk-go-v2"), ""),
		it.Equal(ofPrefix(of, "github.com/fogfish/dynamo"), ""),
		it.True(slices.Contains(of, "github.com/fogfish/unwatch/sink/carrier")),
		it.True(slices.Contains(of, "github.com/aws/aws-lambda-go/lambda")),
	)
}
