//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package consolidator folds each chunk that TTL deleted from a table of Unwatch
// into the next archive, so that history outlives the finest one. It is the
// handler of the stream of the table, which the construct of
// github.com/fogfish/unwatch/iac deploys and connects:
//
//	handler, err := consolidator.New(consolidator.Config{}, schema, store)
//	if err != nil {
//		return err
//	}
//	lambda.Start(handler.Handle)
//
// The mapping of the stream must have ReportBatchItemFailures, which the one of
// package iac has: without it Lambda takes every batch as successful, and failed
// records are lost.
//
// Only a deletion by TTL of a chunk of an archive that has a next one is folded;
// every other record is ignored. The segments of the chunk are decoded, merged,
// coarsened to the step of the next archive and written to each page of it that
// holds one of the rows. A repeated record writes the same bytes to the same
// places. A record that cannot be consolidated fails, on every attempt, and the
// mapping decides where it goes then.
//
// The archives and the schema are those of the functions that record. A stream
// stays declared in the schema until its last segment has expired from every
// archive, because consolidation, like a read, decodes a segment with the schema
// and refuses one that holds a stream that the schema does not have.
//
// New keeps a copy of the archives, and keeps the schema and the store. A
// Consolidator keeps no state between calls, starts no goroutine, needs no Close
// and is safe for concurrent use if its store is. No function of this package
// panics.
//
// Not implemented yet: a tool that replays records from the failure bucket. The
// bucket keeps the records that the consolidator gave up.
package consolidator
