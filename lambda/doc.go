//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package lambda connects a Recorder of unwatch to the life cycle of a Go
// Lambda function, so that the application does not manage flushing itself.
// Applications import it as unwatchlambda beside the runtime library
// github.com/aws/aws-lambda-go/lambda.
//
// Start is the one line in the main of a function. It runs the handler with the
// flushes of the Recorder around it, and flushes at shutdown:
//
//	unwatchlambda.Start(rec, handler)
//
// The parts of Start work with lambda.StartWithOptions, for a function that
// needs further options:
//
//	lambda.StartWithOptions(unwatchlambda.Wrap(rec, handler),
//		lambda.WithEnableSIGTERM(unwatchlambda.OnShutdown(rec)))
//
// WrapFor is Wrap for a function that serves several databases, such as one for
// each tenant. A rule names the databases of each event, and each sample that the
// handler records with its context goes to each of them:
//
//	databases := func(_ context.Context, in Event) []unwatch.Database {
//		if in.Tenant == "" {
//			return nil
//		}
//
//		return []unwatch.Database{
//			unwatch.DB(gold.ToIRI[Tenant](in.Tenant)),
//			unwatch.DB(gold.ToIRI[Fleet]("all")),
//		}
//	}
//
//	lambda.StartWithOptions(unwatchlambda.WrapFor(rec, databases, handler),
//		lambda.WithEnableSIGTERM(unwatchlambda.OnShutdown(rec)))
//
// When a flush happens depends on the FlushInterval of the configuration of the
// Recorder:
//
//   - A duration above 0, which is 60 s for a FlushInterval of 0: an invocation
//     that finds a flush due, because the oldest sample is older than the
//     interval or a segment did not arrive, runs it beside the handler and waits
//     for it before it returns. The samples of that invocation leave with a later
//     flush.
//   - unwatch.EveryInvocation: each invocation sends everything, its own samples
//     included, after the handler and before it returns.
//
// No flush runs into the last 100 ms of an invocation, which are kept for the
// response. A flush ends within FlushTimeout and at least 100 ms before the
// deadline of the context, if the sink returns when its context is done, and
// with 100 ms or less left nothing is sent.
//
// The flush at shutdown is a best effort. An environment may end without the
// signal, or before the flush is done, and samples that were not sent are then
// lost.
//
// A flush changes neither the result nor the error nor the panic of the
// handler. The guarantees of each function are with it. The program
// lambda/example is a complete function in direct mode, which the CDK app
// iac/example deploys.
//
// WrapCarrier is for carrier mode, in a function that has no route to AWS or to
// a database. Nothing is flushed: the response of the handler embeds Carrier,
// and takes the metrics of the invocation to the caller:
//
//	lambda.Start(unwatchlambda.WrapCarrier(rec, handler))
//
// Every caller must absorb them with Recorder.Absorb of its own Recorder,
// otherwise the metrics of that call are lost. The program
// lambda/example/isolated is a complete function in carrier mode, and the
// program lambda/example/caller invokes it and absorbs its metrics.
//
// Not implemented yet:
//
//   - A CDK app that deploys the example of carrier mode in a VPC.
//   - Metrics in a Go error: a response with an error carries none.
//   - Flushing after the response through a Lambda extension: every flush is
//     joined before the return of the wrapped handler.
package lambda
