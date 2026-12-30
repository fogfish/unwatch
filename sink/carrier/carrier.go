//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package carrier

import (
	"context"
	"slices"

	"github.com/fogfish/faults"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/carry"
)

const errCarried = faults.Type("carrier sink delivers nothing: Recorder.Drain returns the metrics")

type marker = carry.Marker

// Sink puts a Recorder into carrier mode. It implements unwatch.Sender and
// sends nothing. The zero Sink is ready to use, and it is safe for concurrent
// use.
type Sink struct{ marker }

// New returns the sink. It needs no store, no credentials and no network.
func New() Sink {
	// The marker is set by name although it is empty: the Recorder asks for its
	// method through an interface, which static analysis does not see as a use.
	return Sink{marker: marker{}}
}

// Send delivers nothing: it returns a copy of all deliveries, which belongs to
// the caller, and an error. Without deliveries it returns nil and no error. A
// Recorder in carrier mode never calls it.
func (Sink) Send(ctx context.Context, deliveries []unwatch.Delivery) (kept []unwatch.Delivery, err error) {
	if len(deliveries) == 0 {
		return nil, nil
	}

	return slices.Clone(deliveries), errCarried
}
