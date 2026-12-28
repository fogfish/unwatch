//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"testing"
	"testing/quick"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

func coarseSteps() []time.Duration {
	return []time.Duration{time.Minute, 15 * time.Minute, 4 * time.Hour, 7 * 24 * time.Hour}
}

func coarsened(rows *unwatch.Rows, steps ...time.Duration) *unwatch.Rows {
	for _, step := range steps {
		next, err := rows.Coarsen(step)
		if err != nil {
			return nil
		}
		rows = next
	}

	return rows
}

func addedToOneOnly(t *testing.T, changed, kept *unwatch.Rows) {
	t.Helper()

	before := render(snapshot(kept))
	changed.Add(latency.With("query").Observe(98), clock(9, 5, 0))

	it.Then(t).Should(
		it.Equal(render(snapshot(kept)), before),
	)
}

// Scenario 4.1 from specs/002-rows-aggregation/spec.md
func TestCoarsenReproducesTheExample(t *testing.T) {
	t.Parallel()

	got := coarsened(exampleRows(), 15*time.Minute)
	histogram := observed(clock(9, 0, 0), 1, 4, 733, 98, 410)
	histogram.buckets = []pair{{52, 1}, {53, 1}, {55, 1}, {69, 1}}

	holds(t, got,
		sumCell(clock(9, 0, 0), numRequests, 4),
		sumCell(clock(9, 0, 0), numErrors, 1),
		histogram,
	)
}

// Scenario 4.2 from specs/002-rows-aggregation/spec.md
func TestCoarsenCommutesWithMerge(t *testing.T) {
	t.Parallel()

	property := func(a, b batch, choice uint8) bool {
		step := coarseSteps()[int(choice)%len(coarseSteps())]
		after := coarsened(fold(folded(a), folded(b)), step)
		before := fold(coarsened(folded(a), step), coarsened(folded(b), step))

		return after != nil && before != nil && render(snapshot(after)) == render(snapshot(before))
	}

	it.Then(t).Should(
		it.Nil(quick.Check(property, quickly())),
		it.Equal(len(snapshot(coarsened(fold(exampleRows(), exampleRows()), 15*time.Minute))), 3),
	)
}

// Scenario 4.3 from specs/002-rows-aggregation/spec.md
func TestCoarsenInTwoStepsEqualsOne(t *testing.T) {
	t.Parallel()

	property := func(a batch) bool {
		twice := coarsened(folded(a), 15*time.Minute, 4*time.Hour)
		once := coarsened(folded(a), 4*time.Hour)
		direct := rowsOf(4*time.Hour, a...)

		return twice != nil && once != nil &&
			render(snapshot(twice)) == render(snapshot(once)) &&
			render(snapshot(once)) == render(snapshot(direct))
	}

	it.Then(t).Should(
		it.Nil(quick.Check(property, quickly())),
		it.Equal(len(snapshot(coarsened(exampleRows(), 15*time.Minute, 4*time.Hour))), 3),
	)
}

// Scenario 4.4 from specs/002-rows-aggregation/spec.md
func TestCoarsenKeepsTheTimeOfLast(t *testing.T) {
	t.Parallel()

	rows := rowsOf(time.Minute,
		record{storage.Observe(7), clock(9, 5, 10)},
		record{storage.Observe(20), clock(9, 12, 0)},
		record{storage.Observe(-3), clock(9, 7, 0)},
	)

	holds(t, coarsened(rows, 15*time.Minute),
		level(clock(9, 0, 0), 3, 24, -3, 20, 20, clock(9, 12, 0)),
	)
}

// Scenario 4.5 from specs/002-rows-aggregation/spec.md
func TestCoarsenRefusesStepThatDoesNotFit(t *testing.T) {
	t.Parallel()

	for _, step := range []time.Duration{20 * time.Minute, time.Minute, 0, -15 * time.Minute} {
		rows := rowsOf(15*time.Minute, record{requests.Add(1), clock(9, 5, 0)})

		got, err := rows.Coarsen(step)

		invalidStep(t, err, "15m0s", step.String())
		it.Then(t).Should(it.True(got == nil))
		holds(t, rows, sumCell(clock(9, 0, 0), numRequests, 1))
	}
}

// Scenario 4.6 from specs/002-rows-aggregation/spec.md
func TestCoarsenedRowsShareNothing(t *testing.T) {
	t.Parallel()

	for _, step := range []time.Duration{time.Minute, 15 * time.Minute} {
		rows := exampleRows()
		before := render(snapshot(rows))

		got, err := rows.Coarsen(step)

		it.Then(t).Must(it.Nil(err))
		it.Then(t).Should(
			it.Equal(render(snapshot(rows)), before),
			it.True(len(snapshot(got)) > 0),
		)
		addedToOneOnly(t, rows, got)
		addedToOneOnly(t, got, rows)
	}
}

func TestCoarsenKeepsGaps(t *testing.T) {
	t.Parallel()

	rows := rowsOf(time.Minute,
		record{requests.Add(1), clock(9, 5, 0)},
		record{requests.Add(1), clock(9, 50, 0)},
	)

	holds(t, coarsened(rows, 15*time.Minute),
		sumCell(clock(9, 0, 0), numRequests, 1),
		sumCell(clock(9, 45, 0), numRequests, 1),
	)
}
