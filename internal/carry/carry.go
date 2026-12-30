//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package carry marks the sink of carrier mode. The package of the Recorder
// cannot import that of the sink, which imports it, so both use the marker of
// this one.
package carry

// Marker marks the sink that embeds it as the sink of carrier mode. Its method
// is unexported, so no type outside this module has it by accident.
type Marker struct{}

func (Marker) carries() {}

// Carries reports whether the sink has the method of a Marker. A sink that
// holds a marked one in a named field does not have it.
func Carries(sink any) bool {
	_, has := sink.(interface{ carries() })

	return has
}
