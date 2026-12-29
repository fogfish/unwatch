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
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

// minutes holds one record in each of the rows from 09:04 to 09:07.
func minutes() []record {
	return []record{
		{requests.Add(1), clock(9, 4, 59)},
		{latency.Observe(98), clock(9, 5, 0)},
		{requests.Add(2), clock(9, 6, 30)},
		{storage.Observe(7), clock(9, 7, 0)},
	}
}

func inSpan(from, to time.Time) *unwatch.Rows {
	return rowsOf(time.Minute, minutes()...).Between(from, to)
}

func TestBetweenTakesTheRowsThatStartInTheSpan(t *testing.T) {
	t.Parallel()

	rows := rowsOf(time.Minute, minutes()...)
	whole := render(snapshot(rows))
	for _, span := range []struct {
		from, to time.Time
		want     []record
	}{
		{clock(9, 5, 0), clock(9, 7, 0), minutes()[1:3]},
		{clock(9, 5, 30), clock(9, 6, 1), minutes()[2:3]},
		{clock(9, 0, 0), clock(10, 0, 0), minutes()},
		{clock(9, 7, 0), clock(9, 7, 1), minutes()[3:]},
	} {
		part := rows.Between(span.from, span.to)

		it.Then(t).Should(
			it.Equal(render(snapshot(part)), render(snapshot(rowsOf(time.Minute, span.want...)))),
			it.Equal(render(snapshot(rows)), whole),
		)
	}
}

func TestBetweenSharesNoBucketsWithTheRows(t *testing.T) {
	t.Parallel()

	observed := record{latency.Observe(98), clock(9, 5, 0)}
	rows := rowsOf(time.Minute, observed)
	part := rows.Between(clock(9, 0, 0), clock(10, 0, 0))

	rows.Add(observed.sample, observed.at)
	it.Then(t).Should(it.Equal(render(snapshot(part)), render(snapshot(rowsOf(time.Minute, observed)))))

	part.Add(observed.sample, observed.at)
	part.Add(observed.sample, observed.at)

	it.Then(t).Should(
		it.Equal(render(snapshot(rows)), render(snapshot(rowsOf(time.Minute, observed, observed)))),
		it.Equal(render(snapshot(part)), render(snapshot(rowsOf(time.Minute, observed, observed, observed)))),
	)
}

func TestBetweenOfAnEmptySpanHasNoCellsAndTheSameStep(t *testing.T) {
	t.Parallel()

	for _, part := range []*unwatch.Rows{
		inSpan(clock(9, 7, 0), clock(9, 5, 0)),
		inSpan(clock(9, 5, 0), clock(9, 5, 0)),
		inSpan(clock(11, 0, 0), clock(12, 0, 0)),
	} {
		it.Then(t).Should(
			it.Equal(len(snapshot(part)), 0),
			it.Nil(part.Merge(rowsOf(time.Minute))),
		)
	}
}

func TestBetweenOfNoRowsGivesZeroRows(t *testing.T) {
	t.Parallel()

	var missing *unwatch.Rows
	for _, rows := range []*unwatch.Rows{missing, {}} {
		part := rows.Between(clock(9, 0, 0), clock(10, 0, 0))
		err := part.Merge(rowsOf(time.Minute))

		it.Then(t).Should(
			it.Equal(len(snapshot(part)), 0),
			it.True(stderrors.Is(err, unwatch.ErrInvalidStep)),
		)
	}

	it.Then(t).Should(it.Equal(len(snapshot(inSpan(clock(9, 0, 0), clock(10, 0, 0)))), 4))
}
