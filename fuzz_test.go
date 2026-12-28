//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

func checkDecoding(t *testing.T, schema unwatch.Schema, segment []byte, page time.Time, step time.Duration) {
	t.Helper()

	growth, rows, err := measured(schema, segment, page, step)

	it.Then(t).Must(it.True(answered(rows, err)))
	it.Then(t).Should(it.LessOrEqual(growth, allowance(segment)))
	if err != nil {
		return
	}

	again, errAgain := schema.Encode(rows, page)
	it.Then(t).Should(
		it.Nil(errAgain),
		it.Equal(hexOf(again), hexOf(segment)),
	)
}

func FuzzSchemaDecode(f *testing.F) {
	schema, err := gatewaySchema()
	if err != nil {
		f.Fatal(err)
	}

	f.Fuzz(func(t *testing.T, segment []byte) {
		checkDecoding(t, schema, segment, clock(9, 0, 0), time.Minute)
		checkDecoding(t, schema, segment, clock(8, 0, 0), 15*time.Minute)
	})
}
