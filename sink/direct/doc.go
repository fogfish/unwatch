//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package direct is the sink of direct mode: it writes each segment of a
// Recorder to a store with one update. Make one sink and one Recorder in each
// environment, with the same configuration:
//
//	sink, err := direct.New(store, environment, config)
//	if err != nil {
//		return err
//	}
//
//	rec, err := unwatch.NewRecorder(config, schema, sink)
//	if err != nil {
//		return err
//	}
//
// The environment name, such as the log stream name of a Lambda function, tells
// the writers of one page apart, so two sinks that run at the same time must not
// share it. The sink reads no environment variable.
//
// The Recorder calls Send in its flushes. Send makes one Append for each
// delivery, at most 16 at the same time, and does not retry. It returns what may
// not have arrived, with key and id, and the Recorder sends that again
// unchanged, so the store holds it once. New segments go to the first chunk of
// their page with room as far as the sink knows, and a chunk is left before it
// exceeds 1 KB by the writes of this sink, unless one segment alone is larger.
//
// A Sink is safe for concurrent use. Send joins its goroutines before it
// returns, and it returns when its context is done if the store respects its
// context. Between two calls of Send the sink remembers the chunks of at most
// MemoryCap pages.
package direct
