//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"cmp"
	"context"
	"errors"
	"slices"
)

// FlushIfDue starts a flush when the Recorder keeps a delivery that did not
// arrive, or when the first sample of any minute that it holds is older than the
// flush interval, and returns a function that waits for it. An absorbed minute
// takes the time of Absorb as that of its first sample. The flush sends what is
// kept, and everything else only if there is such a sample. Otherwise, and
// always with EveryInvocation or in carrier mode, it starts nothing. The function
// is never nil and may be called more than once. Call it before the handler
// returns.
//
// The flush runs on one goroutine, which ends with it, within FlushTimeout or an
// earlier deadline of ctx. A nil ctx stands for context.Background. No error is
// reported: what did not arrive is kept and sent again. It is safe for
// concurrent use.
func (r *Recorder) FlushIfDue(ctx context.Context) (wait func()) {
	if !r.due() {
		return func() {}
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = r.flush(ctx, r.takeDue)
	}()

	return func() { <-done }
}

// FlushIfEveryCall flushes everything and waits when the flush interval is
// EveryInvocation, and otherwise does nothing. The flush takes at most
// FlushTimeout, or ends at an earlier deadline of ctx, and a nil ctx stands for
// context.Background. No error is reported: what did not arrive is kept and sent
// again. In carrier mode it does nothing. It is safe for concurrent use.
func (r *Recorder) FlushIfEveryCall(ctx context.Context) {
	if r != nil && r.config.FlushInterval == EveryInvocation {
		_ = r.flush(ctx, r.takeAll)
	}
}

// Flush sends everything that the Recorder holds, what it kept first, and waits.
// Only what is older than LateLimit is not sent but dropped. It returns the
// error of the context or of the Sender, which keeps its cause for errors.Is.
// What did not arrive is kept and sent again, unchanged, by the next flush that
// sends.
//
// It takes at most FlushTimeout, or ends at an earlier deadline of ctx, and a nil
// ctx stands for context.Background. It waits for a flush that runs; if ctx is
// done before its turn, it takes nothing. It is safe for concurrent use.
//
// In carrier mode it does nothing and returns nil, whatever ctx is, and keeps
// the data for Drain.
func (r *Recorder) Flush(ctx context.Context) error {
	return r.flush(ctx, r.takeAll)
}

// due reports whether a flush is due now. With EveryInvocation and in carrier
// mode none ever is.
func (r *Recorder) due() bool {
	if r == nil || r.carries {
		return false
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	return r.config.FlushInterval != EveryInvocation && (len(r.kept) > 0 || r.overdue())
}

// overdue reports whether the first sample of any layer is older than the flush
// interval. The oldest layer need not have the oldest first sample, because
// Absorb adds layers of the past. The caller holds the mutex.
func (r *Recorder) overdue() bool {
	if len(r.layers) == 0 {
		return false
	}

	due := r.now().Add(-r.config.FlushInterval)

	return slices.ContainsFunc(r.layers, func(l layer) bool { return l.first.Before(due) })
}

// takeAll drops what is late, then removes all kept deliveries and all layers
// from the Recorder and returns them.
func (r *Recorder) takeAll() ([]Delivery, []layer) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.dropLate()

	return r.takeKept(), r.detach()
}

// takeDue drops what is late, then removes all kept deliveries, and all layers
// when one of them is overdue, and returns them.
func (r *Recorder) takeDue() ([]Delivery, []layer) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.dropLate()
	if !r.overdue() {
		return r.takeKept(), nil
	}

	return r.takeKept(), r.detach()
}

// takeKept removes all kept deliveries and returns them. The caller holds the
// mutex.
func (r *Recorder) takeKept() []Delivery {
	taken := r.kept
	r.kept = nil
	for _, delivery := range taken {
		r.held -= delivery.rows
	}

	return taken
}

// keep holds the deliveries that did not arrive for a later flush, the oldest
// first, and drops the oldest of what then exceeds MemoryCap.
func (r *Recorder) keep(deliveries []Delivery) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.kept = append(r.kept, deliveries...)
	slices.SortStableFunc(r.kept, Delivery.compareAge)
	for _, delivery := range deliveries {
		r.held += delivery.rows
	}
	r.trim()
}

// detach removes all layers and returns them. The caller holds the mutex.
func (r *Recorder) detach() []layer {
	taken := r.layers
	r.layers = nil
	for _, l := range taken {
		r.held -= l.size()
	}

	return taken
}

// flush takes data and sends it while no other flush runs, all within
// FlushTimeout or an earlier deadline of ctx. It takes nothing when the context
// is done before its turn. A nil ctx stands for context.Background. A nil or
// zero Recorder has nothing to flush, and one in carrier mode sends nothing: the
// context is then not looked at.
func (r *Recorder) flush(ctx context.Context, take func() ([]Delivery, []layer)) error {
	if r == nil || r.flushing == nil || r.carries {
		return nil
	}

	if ctx == nil {
		ctx = context.Background()
	}

	ctx, cancel := context.WithTimeout(ctx, r.config.FlushTimeout)
	defer cancel()

	if err := r.acquire(ctx); err != nil {
		return errFlushNotStarted.With(err)
	}
	defer func() { <-r.flushing }()

	kept, layers := take()

	return r.send(ctx, kept, layers)
}

// acquire waits until no other flush runs and takes its place. It returns the
// error of the context if that is done first.
func (r *Recorder) acquire(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	select {
	case r.flushing <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// send encodes one segment for each database and page of the layers, gives the
// kept deliveries and then the new ones to the Sender, and keeps what comes
// back.
func (r *Recorder) send(ctx context.Context, kept []Delivery, taken []layer) error {
	made, errEncode := r.encode(pagesOf(taken, r.finest.Step))
	deliveries := append(kept, made...)
	if len(deliveries) == 0 {
		return errEncode
	}

	undelivered, errSend := r.sender.Send(ctx, deliveries)
	r.keep(undelivered)

	return errors.Join(errSend, errEncode)
}

// encode returns a delivery for each page. The rows of a page that the schema
// refuses are dropped and counted as Undeclared, and the first refusal is
// returned.
func (r *Recorder) encode(pages []page) ([]Delivery, error) {
	var refused error

	deliveries := make([]Delivery, 0, len(pages))
	for _, p := range pages {
		segment, err := r.schema.Encode(p.rows, r.finest.pageStart(p.slot))
		if err != nil {
			r.undeclared(len(p.rows.cells))
			refused = cmp.Or(refused, err)
			continue
		}

		deliveries = append(deliveries, Delivery{
			Database: p.db,
			Slot:     p.slot,
			Segment:  segment,
			rows:     len(p.rows.cells),
			oldest:   p.start,
		})
	}

	return deliveries, refused
}

// undeclared counts rows that the schema refused.
func (r *Recorder) undeclared(rows int) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.drops.Undeclared += uint64(rows)
}
