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

// ErrInvalidStep is the error of a step that does not fit. NewRows returns it
// for a step that is not positive, Rows.Merge for two steps that differ and
// Rows.Coarsen for a step that is not a positive multiple of the present one.
// Match it with errors.Is.
const ErrInvalidStep = faults.Type("invalid step")

const errUnusableName = faults.Type("Go type gives no usable name")

const (
	errStepNotPositive = faults.Safe1[time.Duration]("step %s is not positive")
	errStepsDiffer     = faults.Safe2[time.Duration, time.Duration]("steps %s and %s do not match")
	errStepNotMultiple = faults.Safe2[time.Duration, time.Duration]("step %s is not a positive multiple of %s")
)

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
