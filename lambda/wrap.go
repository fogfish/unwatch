//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package lambda

import (
	"context"
	"time"

	"github.com/fogfish/faults"
	"github.com/fogfish/unwatch"
)

// reserve is the end of an invocation that no flush runs into: the time for a
// Sender to return and for the runtime to encode and send the response.
const reserve = 100 * time.Millisecond

const errNoHandler = faults.Type("wrap: handler is nil")

// Wrap returns the handler with the flushes of the Recorder around it, for
// lambda.Start and its variants. Each call of the returned handler starts a due
// flush with Recorder.FlushIfDue beside h, waits for it when h returns and then
// calls Recorder.FlushIfEveryCall, which sends everything if the FlushInterval
// is unwatch.EveryInvocation. Wrap records no sample: h does, with its context.
//
// Outcome: the result, the error and the panic value are those of h. A failed
// flush is never visible; what did not arrive is kept and sent again by a later
// flush.
//
// Join: when the returned handler returns or panics, no flush that it started
// still runs.
//
// Time: a flush ends within FlushTimeout and at least 100 ms before the deadline
// of the context, if the sender of rec returns when its context is done. When
// 100 ms or less are left, nothing is taken or sent, and the samples stay for a
// later flush. Without a deadline only FlushTimeout bounds a flush.
//
// Context: h sees the values and the deadline of the given context; only the
// flushes have the earlier deadline. A nil context stands for
// context.Background.
//
// Concurrency: the returned handler is safe for concurrent use if h is.
//
// Ownership: the returned handler keeps rec and h.
//
// Nil arguments and errors: a nil rec flushes nothing. A nil h gives a handler
// whose every call returns an error that matches unwatch.ErrInvalidConfig. Wrap
// does not fail or panic.
func Wrap[In, Out any](
	rec *unwatch.Recorder,
	h func(context.Context, In) (Out, error),
) func(context.Context, In) (Out, error) {
	if h == nil {
		h = missing[In, Out]
	}

	return func(ctx context.Context, in In) (Out, error) {
		if ctx == nil {
			ctx = context.Background()
		}

		flushing, cancel := flushContext(ctx)
		defer cancel()

		wait := rec.FlushIfDue(flushing)
		defer func() {
			wait()
			rec.FlushIfEveryCall(flushing)
		}()

		return h(ctx, in)
	}
}

// flushContext returns the context of the flushes of an invocation, and the
// function that releases it. It is done reserve before ctx, and it is ctx itself
// when that has no deadline.
func flushContext(ctx context.Context) (context.Context, context.CancelFunc) {
	deadline, bounded := ctx.Deadline()
	if !bounded {
		return ctx, func() {}
	}

	return context.WithDeadline(ctx, deadline.Add(-reserve))
}

// missing stands for a nil handler: each call returns the error of it.
func missing[In, Out any](context.Context, In) (Out, error) {
	var out Out
	return out, errNoHandler.With(unwatch.ErrInvalidConfig)
}

// WrapFor is Wrap, and binds the databases of the event before the handler runs.
// The returned handler calls databases with its context and the event, and h
// with a context that unwatch.WithDatabase binds to what databases names, so
// each sample that h records with it goes to each of them. The binding replaces
// an outer one. When databases names none, or is nil, the context is bound to
// none, and only the DefaultDatabase of the configuration of rec receives the
// samples.
//
// The guarantees are those of Wrap for outcome, join, time and errors, with
// these additions. Context: WrapFor adds only the binding, and databases sees
// the given context. A panic of databases passes through like one of h.
// Concurrency: the returned handler is safe for concurrent use if databases and
// h are. Nil arguments: with a nil h, databases is not called, and every call
// returns the error of the nil handler. WrapFor does not fail or panic.
//
// Ownership: the returned handler keeps rec, databases and h. It does not retain
// the slice that databases returns: the binding holds a copy of it.
func WrapFor[In, Out any](
	rec *unwatch.Recorder,
	databases func(context.Context, In) []unwatch.Database,
	h func(context.Context, In) (Out, error),
) func(context.Context, In) (Out, error) {
	if h == nil {
		return Wrap(rec, h)
	}

	return Wrap(rec, func(ctx context.Context, in In) (Out, error) {
		var named []unwatch.Database
		if databases != nil {
			named = databases(ctx, in)
		}

		return h(unwatch.WithDatabase(ctx, named...), in)
	})
}
