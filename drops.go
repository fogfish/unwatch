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
// are upper bounds of the loss.
type Drops struct {
	// Invalid counts samples whose value does not fit the stream type, that have
	// no stream, or that were recorded at a time that has no page.
	Invalid uint64
	// Undeclared counts samples of a stream that the schema does not have.
	Undeclared uint64
	// Unbound counts samples for which no database was found.
	Unbound uint64
	// Late counts rows that were older than LateLimit when they were to be sent.
	Late uint64
	// Overflow counts rows that were the oldest beyond the memory cap.
	Overflow uint64
}
