//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"time"

	"github.com/fogfish/faults"
)

// ErrInvalidSchema is the error of a schema with a wrong declaration. Every
// error of NewSchema matches it with errors.Is.
const ErrInvalidSchema = faults.Type("invalid schema")

const errUnusableName = faults.Type("Go type gives no usable name")

const (
	errNumberNotPositive = faults.Safe2[string, int]("stream %s: number %d is not positive")
	errNumberTwice       = faults.Safe3[int, string, string]("number %d is used twice, by %s and %s")
	errURNTwice          = faults.Safe3[string, int, int]("URN %s is used twice, by numbers %d and %d")
	errLabelTwice        = faults.Safe2[string, string]("stream %s: label %q is declared twice")
	errLabelNotAllowed   = faults.Safe2[string, string]("stream %s: label %q is not allowed")
	errNegativeHeartbeat = faults.Safe2[string, time.Duration]("stream %s: heartbeat %s is negative")
	errNamelessStream    = faults.Safe2[int, int]("position %d, number %d: Go type gives no usable name")
	errNilStream         = faults.Safe1[int]("position %d: stream is nil")
)
