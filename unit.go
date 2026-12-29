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
	// Cent measures money in hundredths of a currency such as the euro or the
	// dollar. It does not name the currency, so do not add amounts of different
	// currencies to one stream. A currency without hundredths, such as the yen,
	// needs a Unit of its own.
	Cent Unit = "cent"
)
