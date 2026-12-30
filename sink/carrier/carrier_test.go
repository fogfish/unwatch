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
	"errors"
	"testing"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/sink/carrier"
)

type (
	Gateway  struct{}
	Requests struct{}
)

const (
	numRequests = iota + 1
)

var (
	gateway  unwatch.Domain[Gateway]
	requests = gateway.Counter[Requests](numRequests)
)

// The carrier sink delivers nothing, from
// specs/010-carrier-payload-drain-and-absorb/contracts/api.md
func TestSendReturnsEveryDelivery(t *testing.T) {
	t.Parallel()

	for _, sender := range []unwatch.Sender{carrier.New(), carrier.Sink{}} {
		deliveries := []unwatch.Delivery{{Segment: []byte("first")}, {Segment: []byte("second")}}

		kept, err := sender.Send(context.Background(), deliveries)

		it.Then(t).Must(it.Equal(len(kept), 2))
		it.Then(t).Should(
			it.True(err != nil),
			it.True(&kept[0] != &deliveries[0]),
			it.Equal(string(kept[0].Segment), "first"),
			it.Equal(string(kept[1].Segment), "second"),
		)
	}
}

// Nothing to deliver is no error, from
// specs/010-carrier-payload-drain-and-absorb/contracts/api.md
func TestSendOfNothingReturnsNoError(t *testing.T) {
	t.Parallel()

	kept, err := carrier.New().Send(context.Background(), nil)
	all, errAll := carrier.New().Send(context.Background(), []unwatch.Delivery{{}})

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(len(kept), 0),
		it.True(errAll != nil),
		it.Equal(len(all), 1),
	)
}

// Scenario 2.1 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestRecorderWithTheCarrierSinkNeedsNoStore(t *testing.T) {
	t.Parallel()

	schema, errSchema := unwatch.NewSchema(requests)
	recorder, errRecorder := unwatch.NewRecorder(unwatch.Config{}, schema, carrier.New())
	it.Then(t).Must(it.Nil(errSchema), it.Nil(errRecorder))
	recorder.Record(context.Background(), requests.Add(1))

	queued, errQueued := unwatch.NewRecorder(unwatch.Config{Sink: unwatch.Queue}, schema, carrier.New())

	it.Then(t).Must(it.True(errors.Is(errQueued, unwatch.ErrNotImplemented)))
	it.Then(t).Should(
		it.True(len(recorder.Drain()) > 0),
		it.True(queued == nil),
		it.String(errQueued.Error()).Contain("queue mode"),
	)
}
