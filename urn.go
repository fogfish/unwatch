//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"strings"

	"github.com/fogfish/gold"
)

func urnOf[N, S any](label ...string) (urn gold.URN[N, S], err error) {
	defer rescue(&err)

	if err := usable(gold.Schema[N](), gold.Schema[S]()); err != nil {
		return "", err
	}

	return gold.ToURN[N, S](label...), nil
}

func nameOf[N, S any](label ...string) string {
	urn, err := urnOf[N, S](label...)
	if err != nil {
		return ""
	}

	return string(urn)
}

func kindOf[T any]() (kind string, err error) {
	defer rescue(&err)

	name := gold.Schema[T]()
	if err := usable(name); err != nil {
		return "", err
	}

	return name, nil
}

func usable(names ...string) error {
	for _, name := range names {
		if name == "" || strings.Contains(name, ":") {
			return errUnusableName
		}
	}

	return nil
}

func rescue(err *error) {
	if recover() != nil {
		*err = errUnusableName
	}
}
