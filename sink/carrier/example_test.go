//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package carrier_test

import (
	"context"
	"fmt"

	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/sink/carrier"
)

func ExampleNew() {
	schema, errSchema := unwatch.NewSchema(requests)
	recorder, errRecorder := unwatch.NewRecorder(unwatch.Config{}, schema, carrier.New())
	if errSchema != nil || errRecorder != nil {
		fmt.Println(errSchema, errRecorder)
		return
	}

	recorder.Record(context.Background(), requests.Add(1))
	metrics := recorder.Drain()

	fmt.Println(len(metrics) > 0, recorder.Drops() == unwatch.Drops{})
	// Output:
	// true true
}
