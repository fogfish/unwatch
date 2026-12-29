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

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/fogfish/unwatch"
)

// Start runs the function: Wrap, plus the shutdown flush. It does not return.
// It is the one line in the main of a function:
//
//	unwatchlambda.Start(rec, handler)
//
// Start hands the process to aws-lambda-go, as
// lambda.StartWithOptions(Wrap(rec, h), lambda.WithEnableSIGTERM(OnShutdown(rec)))
// does. That library reads the environment of the function, handles SIGTERM and
// may end the process. It gives each invocation its context, so Start takes
// none. Start binds no database: a sample goes to what h binds with
// unwatch.WithDatabase, or else to the DefaultDatabase of the configuration of
// rec.
//
// Each invocation has the outcome, join, time, context and concurrency
// guarantees of Wrap, and SIGTERM runs the callback of OnShutdown. A nil rec
// flushes nothing, and with a nil h every invocation fails with an error of
// unwatch.ErrInvalidConfig.
//
// Ownership: the running function keeps rec and h.
//
// After a panic of h, aws-lambda-go reports the panic value to Lambda as the
// failure of the invocation and ends the process. The shutdown flush does not
// run then, so samples that no flush has sent are lost, as in a crash.
func Start[In, Out any](
	rec *unwatch.Recorder,
	h func(context.Context, In) (Out, error),
) {
	lambda.StartWithOptions(Wrap(rec, h), lambda.WithEnableSIGTERM(OnShutdown(rec)))
}

// OnShutdown returns the callback for lambda.WithEnableSIGTERM, for a function
// that is not started with Start:
//
//	lambda.StartWithOptions(unwatchlambda.Wrap(rec, handler),
//		lambda.WithEnableSIGTERM(unwatchlambda.OnShutdown(rec)))
//
// The callback sends everything that rec holds with Recorder.Flush and reports
// no error. It is a best effort: an environment may end without the signal, or
// before the flush is done, and what was not sent is then lost.
//
// Time: the callback keeps no reserve and returns within FlushTimeout, if the
// sender of rec returns when its context is done. It can be called again.
// Concurrency: it is safe for concurrent use. Nil arguments: a nil rec flushes
// nothing. Neither OnShutdown nor the callback starts a signal handler or
// touches anything else of the process.
//
// Ownership: the returned callback keeps rec.
func OnShutdown(rec *unwatch.Recorder) func() {
	return func() {
		_ = rec.Flush(context.Background())
	}
}
