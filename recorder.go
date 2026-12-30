//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/fogfish/unwatch/internal/carry"
)

// carried is the one list of databases of carrier mode, whose rows are held
// under the zero Database. Nobody changes it.
var carried = []Database{{}}

// Recorder holds the samples of one environment in memory and sends them to a
// sink. It changes in place and is safe for concurrent use. Make it with
// NewRecorder: the zero Recorder drops every sample as Invalid and sends
// nothing. A nil Recorder, which NewRecorder returns with an error, does nothing
// and counts nothing: the function of its FlushIfDue does nothing, Flush returns
// nil and Drops the zero Drops.
//
// At most MemoryCap rows wait in it to be sent, those of kept segments
// included, and a running flush holds at most as many again. It sends none that
// is older than LateLimit. Drops tells what it dropped.
//
// The application calls FlushIfDue, FlushIfEveryCall and Flush itself. The
// Recorder starts no flush on its own. One flush runs at a time, and it ends
// within FlushTimeout, or at an earlier deadline of its context, if the Sender
// returns when its context is done. Only FlushIfDue starts a goroutine, one for
// each due flush, which ends with that flush. Nothing needs to be closed.
//
// A Recorder whose Sender is the sink of package
// github.com/fogfish/unwatch/sink/carrier is in carrier mode, for a function
// that has no route to the store. It sends nothing and its flush methods do
// nothing. Drain returns what it holds as one payload, which the Recorder of the
// caller takes with Absorb. It records each sample once, for no database: it
// ignores the context binding and the DefaultDatabase.
type Recorder struct {
	config   Config
	finest   Archive
	schema   Schema
	sender   Sender
	carries  bool
	defaults []Database
	flushing chan struct{}

	mutex  sync.Mutex
	layers []layer
	kept   []Delivery
	held   int
	drops  Drops
}

// NewRecorder returns a Recorder that encodes with the schema and sends through
// the sender. It takes the configuration as Config.Resolve returns it and
// records at the step of the first, finest archive. It keeps the schema and the
// sender, and calls Send of the sender in one flush at a time. With a carrier
// sink, or a type that embeds one, the Recorder is in carrier mode and never
// calls Send. A Sender that holds a carrier sink in a named field is any other
// sink.
//
// It returns the errors of Config.Resolve, and ErrInvalidConfig for a schema
// without streams or a nil sender. With an error the Recorder is nil.
func NewRecorder(config Config, schema Schema, sender Sender) (*Recorder, error) {
	effective, err := config.Resolve()
	switch {
	case err != nil:
		return nil, err
	case len(schema.streams) == 0:
		return nil, errRecorderSchema.With(ErrInvalidConfig)
	case sender == nil:
		return nil, errRecorderSender.With(ErrInvalidConfig)
	}

	if effective.Clock == nil {
		effective.Clock = time.Now
	}

	return &Recorder{
		config:   effective,
		finest:   effective.Archives[0],
		schema:   schema,
		sender:   sender,
		carries:  carry.Carries(sender),
		defaults: distinct([]Database{effective.DefaultDatabase}),
		flushing: make(chan struct{}, 1),
	}, nil
}

// now returns the time of the clock without its monotonic reading, so that the
// time for which an environment was frozen counts.
func (r *Recorder) now() time.Time {
	return r.config.Clock().Round(0)
}

// layerAt returns the layer of the interval of the slot, which holds the time,
// and makes it if there is none. The caller holds the mutex.
func (r *Recorder) layerAt(slot Slot, at time.Time) layer {
	start := r.finest.startOf(slot)
	i, found := slices.BinarySearchFunc(r.layers, start, layer.compare)
	if !found {
		made := layer{start: start, slot: slot, first: at, rows: map[Database]*Rows{}}
		r.layers = slices.Insert(r.layers, i, made)
	}

	return r.layers[i]
}

// Record folds the samples into the rows of the databases of the context, all
// at the one time that the clock shows. A nil ctx stands for
// context.Background, and a done one does not stop it. It does no I/O, does not
// wait for a flush and allocates no memory when the rows of the samples and
// their buckets exist. It does not fail or panic. It is safe for concurrent use
// and does not keep the given slice.
//
// A sample that it does not record counts once in Drops, for the first of these
// that applies: Invalid for a sample that is not valid or a time that has no
// page, Undeclared for a stream number and type that the schema does not have,
// and Unbound for a sample without a database. While more than MemoryCap rows
// wait to be sent, the oldest are dropped and counted as Overflow.
//
// In carrier mode it records each sample once and looks at neither ctx nor
// Config.DefaultDatabase, and a sample at a time from the year 2262 on counts as
// Invalid.
func (r *Recorder) Record(ctx context.Context, samples ...Sample) {
	if r == nil {
		return
	}
	if r.finest.Step == 0 {
		r.refuse(len(samples))
		return
	}

	at := r.now()
	slot, placed := r.place(at)
	databases := r.databasesFor(ctx)

	r.mutex.Lock()
	defer r.mutex.Unlock()

	for _, sample := range samples {
		r.add(databases, slot, placed, sample, at)
	}
}

// place returns the slot of the time, and whether a sample of that time has a
// place: a page, and in carrier mode an interval that a payload reaches from the
// Unix epoch.
func (r *Recorder) place(at time.Time) (Slot, bool) {
	slot, err := r.finest.At(at)
	if err != nil {
		return slot, false
	}

	return slot, !r.carries || checkReach(time.Unix(0, 0).UTC(), r.finest.startOf(slot)) == nil
}

// databasesFor returns the databases of a sample that is recorded with the
// context. It does not allocate.
func (r *Recorder) databasesFor(ctx context.Context) []Database {
	if r.carries {
		return carried
	}

	return databasesOf(ctx, r.defaults)
}

// refuse counts samples that a Recorder without an archive cannot record.
func (r *Recorder) refuse(samples int) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.drops.Invalid += uint64(samples)
}

// add folds the sample into the layer of its time, once for each database, and
// then drops what exceeds MemoryCap. A sample that it cannot record counts once
// in the drops; placed is false for a time that has no place. The caller holds
// the mutex.
func (r *Recorder) add(databases []Database, slot Slot, placed bool, sample Sample, at time.Time) {
	switch {
	case !sample.Valid() || !placed:
		r.drops.Invalid++
	case !r.schema.declares(sample.of.desc.number, sample.of.kind):
		r.drops.Undeclared++
	case len(databases) == 0:
		r.drops.Unbound++
	default:
		current := r.layerAt(slot, at)
		for _, db := range databases {
			r.held += current.add(db, r.finest.Step, sample, at)
		}
		r.trim()
	}
}

// Drops returns a copy of the counts of what the Recorder dropped, which belongs
// to the caller. The counts never go down, reading them does not reset them, and
// they are written nowhere. It is safe for concurrent use.
func (r *Recorder) Drops() Drops {
	if r == nil {
		return Drops{}
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	return r.drops
}
