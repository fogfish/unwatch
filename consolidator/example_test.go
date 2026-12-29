//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package consolidator_test

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/consolidator"
	"github.com/fogfish/unwatch/internal/storetest"
	"github.com/fogfish/unwatch/store/mem"
)

type example struct {
	schema  unwatch.Schema
	memory  *mem.Store
	store   *storetest.Observer
	handler *consolidator.Consolidator
}

func exampleDeployment() (example, error) {
	schema, errSchema := declared()
	memory, errMemory := mem.New(unwatch.Config{})
	store := storetest.Observe(memory)
	handler, errHandler := consolidator.New(consolidator.Config{}, schema, store)

	made := example{schema: schema, memory: memory, store: store, handler: handler}

	return made, errors.Join(errSchema, errMemory, errHandler)
}

// expired appends the segment to the chunk of 09:00 and deletes it as TTL does.
func (e example) expired(segment []byte) ([]events.DynamoDBEventRecord, error) {
	slot, errSlot := standard()[0].At(clock(9, 5))
	key, errKey := slot.Key(acme(), 0)
	id, errID := unwatch.NewSegmentID("4k9x02ma")
	_, errAppend := e.memory.Append(context.Background(), key, id, segment)
	if err := errors.Join(errSlot, errKey, errID, errAppend); err != nil {
		return nil, err
	}

	return storetest.Expire(e.memory).Delete(acme(), 0, clock(9, 0), clock(9, 0))
}

func ExampleNew() {
	deployment, errDeploy := exampleDeployment()
	records, errRecords := deployment.expired(exampleSegment())
	if err := errors.Join(errDeploy, errRecords); err != nil {
		fmt.Println(err)
		return
	}

	response, err := deployment.handler.Handle(context.Background(), events.DynamoDBEvent{Records: records})
	fmt.Println(len(response.BatchItemFailures), err)
	for _, made := range deployment.store.Updates() {
		fmt.Println(made.Key.SortKey(), made.ID, len(made.Segment))
	}
	// Output:
	// 0 <nil>
	// 102od800 0apgx00 24
}

func ExampleConsolidator_Handle() {
	deployment, errDeploy := exampleDeployment()
	records, errRecords := deployment.expired([]byte{1, 2})
	if err := errors.Join(errDeploy, errRecords); err != nil {
		fmt.Println(err)
		return
	}

	response, err := deployment.handler.Handle(context.Background(), events.DynamoDBEvent{Records: records})
	fmt.Println(err)
	for _, failure := range response.BatchItemFailures {
		fmt.Println("failed", failure.ItemIdentifier)
	}
	// Output:
	// <nil>
	// failed 1
}

// sumOfNine is the number of requests from 09:00 to 10:00, read at noon.
func (e example) sumOfNine(store unwatch.Store) (float64, error) {
	config := unwatch.Config{Clock: func() time.Time { return clock(12, 0) }}
	reader, errReader := unwatch.NewReader(config, e.schema, store)
	if errReader != nil {
		return 0, errReader
	}
	points, err := reader.Fetch(context.Background(), acme(), unwatch.Query{
		Stream: requests, Func: unwatch.Sum, From: clock(9, 0), To: clock(10, 0), MaxPoints: 4,
	})

	total := 0.0
	for _, p := range points {
		total += p.Value
	}

	return total, err
}

func ExampleConsolidator_Handle_history() {
	deployment, errDeploy := exampleDeployment()
	errPut := appendRecords(deployment.memory, deployment.schema, standard()[0], 0, "aaaaaaaa",
		sampled{requests.Add(2), clock(9, 5)}, sampled{requests.Add(4), clock(9, 6)})
	store := storetest.Expire(deployment.memory)
	before, errBefore := deployment.sumOfNine(store)
	records, errDelete := store.Delete(acme(), 0, clock(9, 0), clock(9, 0))
	_, errHandle := deployment.handler.Handle(context.Background(), events.DynamoDBEvent{Records: records})
	after, errAfter := deployment.sumOfNine(store)

	fmt.Println(errors.Join(errDeploy, errPut, errBefore, errDelete, errHandle, errAfter))
	fmt.Println(before, after)
	// Output:
	// <nil>
	// 6 6
}
