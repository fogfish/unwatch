//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package mem keeps the segments of Unwatch in the memory of the process. Its
// Store implements unwatch.Store and takes the place of the DynamoDB store of
// package github.com/fogfish/unwatch/store/ddb where there is no table: in the
// tests of an application, in local development and to study the library. The
// direct sink and the Reader use it as they use any other store:
//
//	config := unwatch.Config{}
//
//	store, err := mem.New(config)
//	if err != nil {
//		return err
//	}
//
//	sink, err := direct.New(store, "laptop", config)
//	if err != nil {
//		return err
//	}
//
//	rec, err := unwatch.NewRecorder(config, schema, sink)
//	if err != nil {
//		return err
//	}
//
//	reader, err := unwatch.NewReader(config, schema, store)
//	if err != nil {
//		return err
//	}
//
// The Store passes the conformance suite that the DynamoDB store passes, and it
// reports the same item sizes, so the direct sink divides a page into the same
// chunks. It behaves as the port unwatch.Store promises and does not emulate
// DynamoDB itself: it has no throttling, no eventually consistent reads and no
// limit of the size of an item.
//
// It is not for production. The segments are lost when the process ends, no
// other process sees them, and an expired chunk is never deleted, so the memory
// grows with what is written.
//
// The program github.com/fogfish/unwatch/example/tour shows the library on this
// Store.
package mem
