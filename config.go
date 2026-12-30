//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"cmp"
	"slices"
	"time"
)

// Sink is where a flush goes. It is a plain value, safe for concurrent use,
// and its zero value is Direct. Config.Resolve refuses a value that is neither
// Direct nor Queue with ErrInvalidConfig.
type Sink int

const (
	// Direct is the sink that writes to the store itself. It is the default.
	Direct Sink = iota
	// Queue is the sink that sends to a queue. Queue mode is not implemented
	// yet, and Config.Resolve refuses it with ErrNotImplemented.
	Queue
)

// EveryInvocation, as Config.FlushInterval, flushes on every invocation. It is
// the only negative interval that Config.Resolve accepts.
const EveryInvocation time.Duration = -1

// Config is the configuration of a deployment: how fresh the data is, how late
// a sample may be, where a flush goes, and the archives. A field that is zero
// takes its default, so Config{} is the default configuration. Config has no
// serialised form yet, so it is built in Go code only.
//
// The owner of a Config can change its fields, and its copies share the list of
// archives. Goroutines may share a Config while nobody changes it.
type Config struct {
	// Sink is where a flush goes. The default is Direct.
	Sink Sink
	// FlushInterval is how old the oldest sample may grow before a flush, or
	// EveryInvocation. The default is 60 s.
	FlushInterval time.Duration
	// FlushTimeout is how long a flush may take to send its data before it keeps
	// it for the next invocation. The default is 1 s.
	FlushTimeout time.Duration
	// Window is how long a queue collects messages before they are aggregated,
	// in queue mode. It is at most 300 s, which is also the default.
	Window time.Duration
	// LateLimit is how late a sample may be. The default is 24 h.
	LateLimit time.Duration
	// Archives are listed from the finest to the coarsest. A nil or empty list
	// stands for the default archives: ID 0 with rows of 1 minute in pages of
	// 1 hour, kept 2 days; ID 1 with 15 minutes in 4 hours, kept 32 days; and
	// ID 2 with 4 hours in 1 day, kept 400 days.
	Archives []Archive
	// MemoryCap is how many rows may wait in a Recorder to be sent, those of
	// kept segments included. The rows that a running flush is sending do not
	// count. The default is 10,000.
	MemoryCap int
	// PayloadLimit is the greatest length in bytes of a carrier payload that
	// Drain returns and Absorb accepts. Drain leaves out the oldest rows to keep
	// to it, and Absorb refuses a longer payload, so give a caller at least the
	// limit of the functions whose payloads it absorbs. The default is 262144.
	PayloadLimit int
	// DefaultDatabase receives the samples of requests that are not bound to a
	// database. The zero Database, the default, means that there is none.
	DefaultDatabase Database
	// Clock tells the time. Nil, the default, stands for time.Now. It must be
	// safe for concurrent use. It serves the Recorder and the Reader, which
	// chooses the step of a series by it and judges by it what has begun and
	// what has passed retention.
	Clock func() time.Time
	// XFF is the largest share of unknown rows with which a point that combines
	// several rows of an archive is still known. It is above 0 and at most 1;
	// with 1, one known row is enough. The default, which 0 stands for, is 0.5.
	XFF float64
}

const (
	defaultFlushInterval = time.Minute
	defaultFlushTimeout  = time.Second
	defaultLateLimit     = 24 * time.Hour
	maxWindow            = 300 * time.Second
	defaultMemoryCap     = 10_000
	defaultXFF           = 0.5
	defaultPayloadLimit  = 262_144
)

// Resolve returns a checked copy of the configuration with every default filled
// in. It neither changes nor keeps the list of archives, and the caller owns
// the returned one. EveryInvocation is returned as it is, and resolving a
// result again gives an equal one.
//
// It returns ErrNotImplemented for the sink Queue, before every other check. It
// returns ErrInvalidConfig for any other sink but Direct, a FlushInterval that
// is negative and not EveryInvocation, a negative FlushTimeout, LateLimit,
// MemoryCap or PayloadLimit, a Window that is negative or above 300 s, an XFF
// that is neither 0 nor above 0 and at most 1, NaN included, and for archives
// that break a rule:
//
//   - each archive is one that Archive.At accepts, and no two share an ID;
//   - the Step of the next coarser archive is a larger multiple of the finer
//     Step and divides the finer Page;
//   - its Retention is longer than the finer one, and the finer Retention is
//     longer than its Page;
//   - LateLimit plus 1 hour is shorter than the Retention of the finest one.
//
// The error names the field, or holds "archive N" with the ID. With an error
// the returned Config is zero, which stands for the defaults, so check the
// error. Resolve only reads the configuration, uses no clock, environment or
// time zone, and does not panic.
//
// NewRecorder, NewReader, the stores, direct.New and iac.New apply Resolve and
// return its errors. consolidator.New and ParseArchives judge archives by the
// same rules, without the one on LateLimit, which needs the whole
// configuration.
func (config Config) Resolve() (Config, error) {
	if config.Sink == Queue {
		return Config{}, errQueueMode.With(ErrNotImplemented)
	}

	effective := config.withDefaults()
	if err := effective.check(); err != nil {
		return Config{}, err
	}

	return effective, nil
}

func (config Config) withDefaults() Config {
	archives := slices.Clone(config.Archives)
	if len(archives) == 0 {
		archives = defaultArchives()
	}

	effective := config
	effective.FlushInterval = cmp.Or(config.FlushInterval, defaultFlushInterval)
	effective.FlushTimeout = cmp.Or(config.FlushTimeout, defaultFlushTimeout)
	effective.Window = cmp.Or(config.Window, maxWindow)
	effective.LateLimit = cmp.Or(config.LateLimit, defaultLateLimit)
	effective.MemoryCap = cmp.Or(config.MemoryCap, defaultMemoryCap)
	effective.XFF = cmp.Or(config.XFF, defaultXFF)
	effective.PayloadLimit = cmp.Or(config.PayloadLimit, defaultPayloadLimit)
	effective.Archives = archives

	return effective
}

func defaultArchives() []Archive {
	const day = 24 * time.Hour

	return []Archive{
		{ID: 0, Step: time.Minute, Page: time.Hour, Retention: 2 * day},
		{ID: 1, Step: 15 * time.Minute, Page: 4 * time.Hour, Retention: 32 * day},
		{ID: 2, Step: 4 * time.Hour, Page: day, Retention: 400 * day},
	}
}

func (config Config) check() error {
	if err := config.checkSettings(); err != nil {
		return err
	}

	if err := checkArchives(config.Archives); err != nil {
		return err
	}

	return config.checkLateLimit()
}

func (config Config) checkSettings() error {
	switch {
	case config.Sink != Direct:
		return errSinkUnknown.With(ErrInvalidConfig, config.Sink)
	case config.FlushInterval < 0 && config.FlushInterval != EveryInvocation:
		return errFlushInterval.With(ErrInvalidConfig, config.FlushInterval)
	case config.FlushTimeout < 0:
		return errFlushTimeout.With(ErrInvalidConfig, config.FlushTimeout)
	case config.Window < 0 || config.Window > maxWindow:
		return errWindow.With(ErrInvalidConfig, config.Window)
	case config.LateLimit < 0:
		return errLateLimitNegative.With(ErrInvalidConfig, config.LateLimit)
	case config.MemoryCap < 0:
		return errMemoryCap.With(ErrInvalidConfig, config.MemoryCap)
	case config.PayloadLimit < 0:
		return errPayloadLimit.With(ErrInvalidConfig, config.PayloadLimit)
	case !(config.XFF > 0 && config.XFF <= 1):
		return errXFF.With(ErrInvalidConfig, config.XFF)
	}

	return nil
}

func (config Config) checkLateLimit() error {
	finest := config.Archives[0]
	if config.LateLimit >= finest.Retention-time.Hour {
		return errLateLimitRetention.With(ErrInvalidConfig, finest.ID, config.LateLimit, finest.Retention)
	}

	return nil
}
