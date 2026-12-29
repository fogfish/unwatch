//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package main

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/fogfish/unwatch"
)

// report reads the fleet once and takes every table from that snapshot.
func report(ctx context.Context, reader *unwatch.Reader, out io.Writer) error {
	snapshot, err := reader.FetchAll(ctx, fleet, opening, closing, 12)
	if err != nil {
		return err
	}

	for _, t := range []table{countersTable, histogramsTable, basketTable, gaugesTable} {
		if err := t.print(out, snapshot); err != nil {
			return err
		}
	}

	return printFailures(out, snapshot)
}

// table is a chart in text: a line for each point and a column for each query.
type table struct {
	title   string
	columns []column
	notes   []string
}

// column is one function of one stream. It uses only Stream and Func of a query,
// because the snapshot has the range already.
type column struct {
	title string
	unwatch.Query
}

// A counter has a sum and a rate. An interval without samples is zero.
var countersTable = table{
	title: "2. Counters: how many, how much",
	columns: []column{
		{"orders", unwatch.Query{Stream: orders, Func: unwatch.Sum}},
		{"per sec", unwatch.Query{Stream: orders, Func: unwatch.Rate}},
		{"cents", unwatch.Query{Stream: revenue, Func: unwatch.Sum}},
		{"timeouts", unwatch.Query{Stream: failures.By.Timeout, Func: unwatch.Sum}},
	},
	notes: []string{"Add(1) counts events, Add(cents) adds up an amount."},
}

// A histogram has percentiles, and also what a counter has: the rate of its
// samples needs no counter beside it.
var histogramsTable = table{
	title: "3. Histograms: how the time of a payment is spread, in ms",
	columns: []column{
		{"per sec", unwatch.Query{Stream: latency.By.Payment, Func: unwatch.Rate}},
		{"average", unwatch.Query{Stream: latency.By.Payment, Func: unwatch.Average}},
		{"p50", unwatch.Query{Stream: latency.By.Payment, Func: unwatch.P50}},
		{"p90", unwatch.Query{Stream: latency.By.Payment, Func: unwatch.Quantile(0.90)}},
		{"max", unwatch.Query{Stream: latency.By.Payment, Func: unwatch.Max}},
		{"cart p50", unwatch.Query{Stream: latency.By.Cart, Func: unwatch.P50}},
	},
	notes: []string{
		"Each label is a series of its own: the incident slows payments and not carts.",
		"Percentiles are within about 5 %; the average and the max are exact.",
	},
}

var basketTable = table{
	title: "4. A histogram of something other than time: items in a paid order",
	columns: []column{
		{"items", unwatch.Query{Stream: basket, Func: unwatch.Sum}},
		{"average", unwatch.Query{Stream: basket, Func: unwatch.Average}},
		{"p50", unwatch.Query{Stream: basket, Func: unwatch.P50}},
		{"max", unwatch.Query{Stream: basket, Func: unwatch.Max}},
	},
}

// A gauge has its last level, and for a level that only grows the difference to
// the interval before.
var gaugesTable = table{
	title: "5. Gauges: what the level is",
	columns: []column{
		{"mugs", unwatch.Query{Stream: stock.By.Mug, Func: unwatch.Last}},
		{"shirts", unwatch.Query{Stream: stock.By.Shirt, Func: unwatch.Last}},
		{"customers", unwatch.Query{Stream: customers, Func: unwatch.Last}},
		{"new", unwatch.Query{Stream: customers, Func: unwatch.Delta}},
	},
	notes: []string{
		"Levels are observed every 30 minutes and carried forward in between.",
		"The shirts were counted at 09:00 only: after the heartbeat of 1 hour they are unknown.",
	},
}

func (t table) print(out io.Writer, snapshot unwatch.Snapshot) error {
	header := "   time "
	series := make([][]unwatch.Point, len(t.columns))
	for i, c := range t.columns {
		points, err := snapshot.Series(c.Stream, c.Func)
		if err != nil {
			return err
		}
		series[i] = points
		header += fmt.Sprintf(" %9s", c.title)
	}

	fmt.Fprintf(out, "\n%s\n%s\n", t.title, header)
	printRows(out, series)
	for _, note := range t.notes {
		fmt.Fprintln(out, "   "+note)
	}

	return nil
}

// printRows prints a line for each point. All series of a snapshot have the same
// times.
func printRows(out io.Writer, series [][]unwatch.Point) {
	for row, point := range series[0] {
		line := "   " + point.Time.Format("15:04")
		for _, points := range series {
			line += fmt.Sprintf(" %9s", show(points[row]))
		}
		fmt.Fprintln(out, line)
	}
}

// show prints a point with at most three decimals. An unknown one is not zero, so
// it has a mark of its own.
func show(point unwatch.Point) string {
	if !point.Known {
		return "-"
	}

	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.3f", point.Value), "0"), ".")
}

// printFailures adds up each label of a counter. The stream without a label is
// one more series and not the total of the labels.
func printFailures(out io.Writer, snapshot unwatch.Snapshot) error {
	fmt.Fprintln(out, "\n6. Labels: the failures by reason")
	for _, c := range []column{
		{"timeout", unwatch.Query{Stream: failures.By.Timeout}},
		{"card", unwatch.Query{Stream: failures.By.Card}},
		{"other", unwatch.Query{Stream: failures.Match("other")}},
		{"(no label)", unwatch.Query{Stream: failures}},
	} {
		points, err := snapshot.Series(c.Stream, unwatch.Sum)
		if err != nil {
			return err
		}

		fmt.Fprintf(out, "   %-10s %2.0f\n", c.title, total(points))
	}
	fmt.Fprintln(out, "   The reason \"fraud-check\" is not declared, so it is counted as \"other\".")
	fmt.Fprintln(out, "   No label is not a total: to have one, record orders that failed without a label too.")

	return nil
}

func total(series []unwatch.Point) float64 {
	sum := 0.0
	for _, point := range series {
		sum += point.Value
	}

	return sum
}
