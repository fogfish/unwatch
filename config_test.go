//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	stderrors "errors"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

func defaultConfig() unwatch.Config {
	return unwatch.Config{
		Sink:          unwatch.Direct,
		FlushInterval: time.Minute,
		FlushTimeout:  time.Second,
		Window:        300 * time.Second,
		LateLimit:     24 * time.Hour,
		Archives:      defaultArchives(),
		MemoryCap:     10_000,
		PayloadLimit:  262_144,
		XFF:           0.5,
	}
}

func TestConfigFillsPayloadLimit(t *testing.T) {
	t.Parallel()

	want := defaultConfig()
	acceptedConfig(t, unwatch.Config{}, want)

	for _, limit := range []int{1, 1 << 30} {
		want.PayloadLimit = limit
		acceptedConfig(t, unwatch.Config{PayloadLimit: limit}, want)
	}
}

func TestConfigRefusesNegativePayloadLimit(t *testing.T) {
	t.Parallel()

	refusedConfig(t, unwatch.Config{PayloadLimit: -1}, "PayloadLimit")
}

func TestConfigFillsXFF(t *testing.T) {
	t.Parallel()

	want := defaultConfig()
	acceptedConfig(t, unwatch.Config{}, want)

	for _, xff := range []float64{0.001, 0.75, 1} {
		want.XFF = xff
		acceptedConfig(t, unwatch.Config{XFF: xff}, want)
	}
}

func TestConfigRefusesXFFOutsideItsRange(t *testing.T) {
	t.Parallel()

	for _, xff := range []float64{-0.1, 1.5, math.NaN()} {
		refusedConfig(t, unwatch.Config{XFF: xff}, "XFF")
	}
}

func TestConfigFillsMemoryCap(t *testing.T) {
	t.Parallel()

	want := defaultConfig()
	acceptedConfig(t, unwatch.Config{}, want)

	want.MemoryCap = 3
	acceptedConfig(t, unwatch.Config{MemoryCap: 3}, want)
}

func TestConfigRefusesNegativeMemoryCap(t *testing.T) {
	t.Parallel()

	refusedConfig(t, unwatch.Config{MemoryCap: -1}, "MemoryCap")
}

func TestConfigKeepsDefaultDatabaseAndClock(t *testing.T) {
	t.Parallel()

	config := unwatch.Config{
		DefaultDatabase: acme(),
		Clock:           func() time.Time { return exampleTime },
	}
	effective, err := config.Resolve()

	it.Then(t).Must(
		it.Nil(err),
		it.True(effective.Clock != nil),
	)
	it.Then(t).Should(
		it.Equal(effective.DefaultDatabase, acme()),
		it.Equal(effective.Clock(), exampleTime),
	)
}

func TestConfigLeavesClockUnset(t *testing.T) {
	t.Parallel()

	effective, err := unwatch.Config{}.Resolve()
	again, errAgain := effective.Resolve()

	it.Then(t).Should(
		it.Nil(err),
		it.Nil(errAgain),
		it.True(effective.Clock == nil),
		it.Equal(effective.MemoryCap, 10_000),
		it.Equiv(again, effective),
	)
}

func changed(id int, change func(*unwatch.Archive)) []unwatch.Archive {
	archives := defaultArchives()
	for i := range archives {
		if archives[i].ID == id {
			change(&archives[i])
		}
	}

	return archives
}

func alone(change func(*unwatch.Archive)) unwatch.Config {
	archive := finest()
	change(&archive)

	return unwatch.Config{Archives: []unwatch.Archive{archive}}
}

func refusedConfig(t *testing.T, config unwatch.Config, named string) {
	t.Helper()

	effective, err := config.Resolve()

	it.Then(t).Must(
		it.True(stderrors.Is(err, unwatch.ErrInvalidConfig)),
	)
	it.Then(t).Should(
		it.String(err.Error()).Contain(named),
		it.Equiv(effective, unwatch.Config{}),
	)
}

func acceptedConfig(t *testing.T, config, want unwatch.Config) {
	t.Helper()

	effective, err := config.Resolve()

	it.Then(t).Should(
		it.Nil(err),
		it.Equiv(effective, want),
	)
}

// Scenario 2.1 from specs/004-configuration-and-page-keys/spec.md
func TestConfigAcceptsDefaultArchives(t *testing.T) {
	t.Parallel()

	empty, errEmpty := unwatch.Config{}.Resolve()
	written, errWritten := unwatch.Config{Archives: defaultArchives()}.Resolve()

	it.Then(t).Should(
		it.Nil(errEmpty),
		it.Nil(errWritten),
		it.Seq(empty.Archives).Equal(defaultArchives()...),
		it.Seq(written.Archives).Equal(defaultArchives()...),
	)
}

// Scenario 2.2 from specs/004-configuration-and-page-keys/spec.md
func TestConfigRefusesStepThatDoesNotDivideItsPage(t *testing.T) {
	t.Parallel()

	refusedConfig(t, alone(func(a *unwatch.Archive) { a.Step = 7 * time.Minute }), "archive 0")
}

// Scenario 2.3 from specs/004-configuration-and-page-keys/spec.md
func TestConfigRefusesStepThatDoesNotDivideFinerPage(t *testing.T) {
	t.Parallel()

	archives := changed(1, func(a *unwatch.Archive) { a.Step = 2 * time.Hour })

	refusedConfig(t, unwatch.Config{Archives: archives}, "archive 1")
}

// Scenario 2.4 from specs/004-configuration-and-page-keys/spec.md
func TestConfigRefusesRetentionThatDoesNotGrow(t *testing.T) {
	t.Parallel()

	archives := changed(2, func(a *unwatch.Archive) { a.Retention = 32 * day })

	refusedConfig(t, unwatch.Config{Archives: archives}, "archive 2")
}

// Scenario 2.5 from specs/004-configuration-and-page-keys/spec.md
func TestConfigRefusesRetentionWithinNextPage(t *testing.T) {
	t.Parallel()

	archives := changed(1, func(a *unwatch.Archive) { a.Page = 2 * day })

	refusedConfig(t, unwatch.Config{Archives: archives}, "archive 0")
}

// Scenario 2.6 from specs/004-configuration-and-page-keys/spec.md
func TestConfigRefusesLateLimitNearRetention(t *testing.T) {
	t.Parallel()

	limit := defaultConfig()
	limit.LateLimit = 46 * time.Hour

	acceptedConfig(t, unwatch.Config{LateLimit: 46 * time.Hour}, limit)
	refusedConfig(t, unwatch.Config{LateLimit: 47 * time.Hour}, "archive 0")
}

// Scenario 2.7 from specs/004-configuration-and-page-keys/spec.md
func TestConfigRefusesQueue(t *testing.T) {
	t.Parallel()

	for _, config := range []unwatch.Config{
		{Sink: unwatch.Queue},
		{Sink: unwatch.Queue, Window: -1, Archives: []unwatch.Archive{{}}},
	} {
		effective, err := config.Resolve()

		it.Then(t).Must(
			it.True(stderrors.Is(err, unwatch.ErrNotImplemented)),
		)
		it.Then(t).Should(
			it.True(!stderrors.Is(err, unwatch.ErrInvalidConfig)),
			it.Equiv(effective, unwatch.Config{}),
			it.String(err.Error()).Contain("Sink"),
			it.String(err.Error()).Contain("Queue"),
			it.String(err.Error()).Contain("SQS"),
		)
	}
}

func TestConfigRefusesInvalidSettings(t *testing.T) {
	t.Parallel()

	for _, invalid := range []struct {
		config unwatch.Config
		named  string
	}{
		{unwatch.Config{FlushTimeout: -time.Second}, "FlushTimeout"},
		{unwatch.Config{Window: -time.Second}, "Window"},
		{unwatch.Config{Window: 301 * time.Second}, "Window"},
		{unwatch.Config{LateLimit: -time.Second}, "LateLimit"},
		{unwatch.Config{LateLimit: math.MaxInt64}, "archive 0"},
		{unwatch.Config{Sink: unwatch.Sink(2)}, "Sink"},
		{unwatch.Config{Sink: unwatch.Sink(-1)}, "Sink"},
	} {
		refusedConfig(t, invalid.config, invalid.named)
	}

	acceptedConfig(t, unwatch.Config{Window: 300 * time.Second}, defaultConfig())
}

func unusableSettings() []unwatch.Config {
	return []unwatch.Config{
		alone(func(a *unwatch.Archive) { a.Step = 0 }),
		alone(func(a *unwatch.Archive) { a.Step = 1500 * time.Millisecond }),
		alone(func(a *unwatch.Archive) { a.Page = 0 }),
		alone(func(a *unwatch.Archive) { a.Step, a.Page = time.Second, 30*time.Second }),
		alone(func(a *unwatch.Archive) { a.Retention = 0 }),
		alone(func(a *unwatch.Archive) { a.Retention = 1500 * time.Millisecond }),
		alone(func(a *unwatch.Archive) { a.Retention = 2*day + 500*time.Millisecond }),
	}
}

func TestConfigRefusesInvalidArchive(t *testing.T) {
	t.Parallel()

	for _, config := range unusableSettings() {
		refusedConfig(t, config, "archive 0")
	}

	refusedConfig(t, alone(func(a *unwatch.Archive) { a.ID = -1 }), "archive -1")
	refusedConfig(t, alone(func(a *unwatch.Archive) { a.ID = 36 }), "archive 36")

	twice := changed(1, func(a *unwatch.Archive) { a.ID = 0 })
	refusedConfig(t, unwatch.Config{Archives: twice}, "archive 0")
}

func TestConfigRefusesArchivesOutOfOrder(t *testing.T) {
	t.Parallel()

	reversed := defaultArchives()
	slices.Reverse(reversed)
	refusedConfig(t, unwatch.Config{Archives: reversed}, "archive 1")

	uneven := []unwatch.Archive{
		{ID: 0, Step: 4 * time.Minute, Page: time.Hour, Retention: 2 * day},
		{ID: 1, Step: 6 * time.Minute, Page: time.Hour, Retention: 32 * day},
	}
	refusedConfig(t, unwatch.Config{Archives: uneven}, "archive 1")
}

func TestConfigAcceptsShortLists(t *testing.T) {
	t.Parallel()

	acceptedConfig(t, unwatch.Config{Archives: []unwatch.Archive{}}, defaultConfig())

	single := alone(func(a *unwatch.Archive) { a.ID = 7 })
	want := defaultConfig()
	want.Archives = []unwatch.Archive{{ID: 7, Step: time.Minute, Page: time.Hour, Retention: 2 * day}}
	acceptedConfig(t, single, want)
}

// Scenario 3.1 from specs/004-configuration-and-page-keys/spec.md
func TestConfigDefaults(t *testing.T) {
	t.Parallel()

	effective, err := unwatch.Config{}.Resolve()
	again, errAgain := effective.Resolve()

	it.Then(t).Should(
		it.Nil(err),
		it.Nil(errAgain),
		it.Equiv(effective, defaultConfig()),
		it.Equiv(again, effective),
	)
}

// Scenario 3.2 from specs/004-configuration-and-page-keys/spec.md
func TestConfigKeepsTheFieldThatIsSet(t *testing.T) {
	t.Parallel()

	want := defaultConfig()
	want.FlushInterval = 5 * time.Minute

	acceptedConfig(t, unwatch.Config{FlushInterval: 5 * time.Minute}, want)
}

// Scenario 3.3 from specs/004-configuration-and-page-keys/spec.md
func TestConfigFlushesOnEveryInvocation(t *testing.T) {
	t.Parallel()

	effective, err := unwatch.Config{FlushInterval: unwatch.EveryInvocation}.Resolve()

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(effective.FlushInterval, unwatch.EveryInvocation),
		it.Less(effective.FlushInterval, 0),
	)
}

// Scenario 3.4 from specs/004-configuration-and-page-keys/spec.md
func TestConfigRefusesNegativeFlushInterval(t *testing.T) {
	t.Parallel()

	refusedConfig(t, unwatch.Config{FlushInterval: -time.Minute}, "FlushInterval")
}

// Scenario 3.5 from specs/004-configuration-and-page-keys/spec.md
func TestConfigResultSharesNoArchives(t *testing.T) {
	t.Parallel()

	source := unwatch.Config{Archives: defaultArchives()}
	effective, err := source.Resolve()

	it.Then(t).Must(
		it.Nil(err),
		it.Equal(len(effective.Archives), 3),
		it.Equal(len(source.Archives), 3),
	)

	effective.Archives[0].ID = 7
	it.Then(t).Should(it.Seq(source.Archives).Equal(defaultArchives()...))

	source.Archives[1].ID = 9
	it.Then(t).Should(it.Equal(effective.Archives[1].ID, 1))
}

type derived struct {
	interval time.Duration
	archives int
	key      string
	err      error
}

func derive(config unwatch.Config, archive unwatch.Archive) derived {
	effective, errConfig := config.Resolve()
	key, errKey := sortKeyAt(archive, exampleTime, 0)

	return derived{
		effective.FlushInterval, len(effective.Archives),
		key, stderrors.Join(errConfig, errKey),
	}
}

func TestConfigConcurrentUse(t *testing.T) {
	t.Parallel()

	var config unwatch.Config
	archive := finest()
	results := make(chan derived, 16)
	for range cap(results) {
		go func() { results <- derive(config, archive) }()
	}

	for range cap(results) {
		it.Then(t).Should(
			it.Equal(<-results, derived{time.Minute, 3, "00apgx00", nil}),
		)
	}
}
