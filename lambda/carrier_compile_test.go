//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package lambda_test

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/fogfish/it/v2"
)

// built compiles the package of testdata, which writes no file.
func built(name string) error {
	output, err := exec.Command("go", "build", "./testdata/"+name).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, output)
	}

	return nil
}

// refusal is what the compiler says about a package of testdata, or "".
func refusal(name string) string {
	if err := built(name); err != nil {
		return err.Error()
	}

	return ""
}

// Scenario 1.3 from specs/011-carrier-middleware-for-isolated-functions/spec.md
func TestWrapCarrierRejectsAResponseWithoutTheCarrier(t *testing.T) {
	t.Parallel()

	it.Then(t).Must(it.Nil(built("embedded")))

	for _, name := range []string{"missing", "pointer"} {
		t.Run(name, func(t *testing.T) {
			it.Then(t).Should(
				it.True(strings.Contains(refusal(name), "Attach")),
			)
		})
	}
}
