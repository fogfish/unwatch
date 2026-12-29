//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package direct_test

import (
	"context"
	stderrors "errors"
	"fmt"
	"time"

	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/storetest"
	"github.com/fogfish/unwatch/sink/direct"
	"github.com/fogfish/unwatch/store/mem"
)

// Repeated writes of one page move to the next chunk before an item of the
// store would exceed 1 KB.
func ExampleNew() {
	config := unwatch.Config{}
	memory, errMemory := mem.New(config)
	store := storetest.Observe(memory)
	sink, errSink := direct.New(store, "2026/12/28/[$LATEST]4f1a", config)
	archive := unwatch.Archive{ID: 0, Step: time.Minute, Page: time.Hour, Retention: 48 * time.Hour}
	slot, errSlot := archive.At(startedAt)
	if err := stderrors.Join(errMemory, errSink, errSlot); err != nil {
		fmt.Println(err)
		return
	}

	delivery := unwatch.Delivery{Database: acme(), Slot: slot, Segment: make([]byte, 400)}
	for range 4 {
		if _, err := sink.Send(context.Background(), []unwatch.Delivery{delivery}); err != nil {
			fmt.Println(err)
		}
	}

	for _, update := range store.Updates() {
		fmt.Println(update.Key.SortKey())
	}
	// Output:
	// 00apgx00
	// 00apgx00
	// 00apgx01
	// 00apgx01
}
