//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"slices"
	"strings"
)

const other = "other"

func valid(label string) bool {
	return label != "" && label != other && !strings.Contains(label, ":")
}

func table(declared []string) []string {
	return slices.Concat([]string{other}, declared)
}

func resolve(declared []string, label string) string {
	if valid(label) && slices.Contains(declared, label) {
		return label
	}

	return other
}
