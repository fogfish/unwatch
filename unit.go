//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

// Unit is the unit of the values of a stream. An empty Unit means Item. A
// schema keeps any other text as it is, without checking it.
type Unit string

const (
	// Item counts things. It is the unit of a stream that names no other.
	Item Unit = "item"
	// Byte measures a size in bytes.
	Byte Unit = "byte"
	// Millisecond measures a duration in milliseconds.
	Millisecond Unit = "ms"
	// Microsecond measures a duration in microseconds.
	Microsecond Unit = "us"
	// PerMille measures a ratio in thousandths.
	PerMille Unit = "permille"
)
