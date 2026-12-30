//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

// Drops counts what a Recorder dropped since it was created. It is a plain value
// that belongs to its holder, so changing it does not change the Recorder, and
// goroutines may share it while nobody changes it. A dropped sample counts once,
// for the first of Invalid, Undeclared and Unbound that applies. A segment whose
// update failed after it was applied may already be stored, so Late and Overflow
// are upper bounds of the loss. A carrier payload holds no counts, so those of
// an isolated function stay with its own Recorder.
type Drops struct {
	// Invalid counts samples whose value does not fit the stream type, that have
	// no stream, or that were recorded at a time that has no page, or in carrier
	// mode at a time from the year 2262 on.
	Invalid uint64
	// Undeclared counts samples of a stream that the schema does not have.
	Undeclared uint64
	// Unbound counts samples for which no database was found, and the rows of
	// absorbed payloads for which there was none.
	Unbound uint64
	// Late counts rows that were older than LateLimit when they were to be sent,
	// drained or absorbed.
	Late uint64
	// Overflow counts rows that were the oldest beyond MemoryCap, or the oldest
	// that did not fit the PayloadLimit of Drain.
	Overflow uint64
	// Refused counts payloads that Absorb dropped whole, each one once, however
	// many samples it held.
	Refused uint64
}
