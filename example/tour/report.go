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
	"errors"
	"fmt"
	"time"

	"github.com/fogfish/unwatch"
)

// showStorage reads the store itself, below the Reader. A page holds one hour. It
// is stored as chunks, each of them one item of a DynamoDB table, and a flush
// adds one segment for each database and page that it has rows of. The direct
// sink starts the next chunk before an item exceeds 1 KB. How the samples divide
// into segments depends on which of them a parallel flush still takes, so only
// the first chunk of each page is printed.
func (t *tour) showStorage(ctx context.Context) error {
	resolved, err := t.config.Resolve()
	if err != nil {
		return err
	}

	fmt.Fprintln(t.out, "\n3. The store keeps each hour of acme as a page, here its first chunk")
	for chunk, err := range t.store.Range(ctx, acme, resolved.Archives[0].ID, opening, closing) {
		if err != nil {
			return err
		}
		if chunk.Number() == 0 {
			fmt.Fprintf(t.out, "   %s expires %s\n", chunk.SortKey(), chunk.Expiry().UTC().Format("01-02 15:04"))
		}
	}

	return nil
}

// showDashboard takes several charts from one read of the store.
func (t *tour) showDashboard(ctx context.Context) error {
	snapshot, err := t.reader.FetchAll(ctx, acme, opening, closing, 12)
	if err != nil {
		return err
	}

	sum, errSum := snapshot.Series(requests, unwatch.Sum)
	rate, errRate := snapshot.Series(requests, unwatch.Rate)
	failed, errFailed := snapshot.Series(failures, unwatch.Sum)
	median, errMedian := snapshot.Series(latency.By.Query, unwatch.P50)
	stored, errStored := snapshot.Series(storage, unwatch.Last)
	if err := errors.Join(errSum, errRate, errFailed, errMedian, errStored); err != nil {
		return err
	}

	fmt.Fprintf(t.out, "\n4. A dashboard of acme, a point for each %s\n", snapshot.Step())
	fmt.Fprintln(t.out, "   time  requests  per sec  failures  query p50  storage")
	for i := range sum {
		fmt.Fprintf(t.out, "   %s %9s %8s %9s %10s %8s\n", sum[i].Time.Format("15:04"),
			show(sum[i], 0), show(rate[i], 3), show(failed[i], 0), show(median[i], 0), show(stored[i], 0))
	}
	fmt.Fprintln(t.out, "   From 10:00 to 10:30 nobody called: the count is 0 and the latency is unknown.")
	fmt.Fprintln(t.out, "   The storage of 09:00 is carried for its heartbeat of 90 minutes.")

	return nil
}

// show prints a point. An unknown one is not zero, so it has a mark of its own.
func show(point unwatch.Point, decimals int) string {
	if !point.Known {
		return "-"
	}

	return fmt.Sprintf("%.*f", decimals, point.Value)
}

// showIncident asks one question of one label value.
func (t *tour) showIncident(ctx context.Context) error {
	series, err := t.reader.Fetch(ctx, acme, unwatch.Query{
		Stream: latency.By.Query,
		Func:   unwatch.P99,
		From:   incidentStart.Add(-2 * time.Minute),
		To:     incidentStart.Add(2 * time.Minute),
	})
	if err != nil {
		return err
	}

	fmt.Fprintln(t.out, "\n5. The p99 of queries when the incident starts")
	for _, point := range series {
		fmt.Fprintf(t.out, "   %s %4s ms of %d samples\n", point.Time.Format("15:04"), show(point, 0), point.Count)
	}

	return nil
}

// showTotals compares the tenants with the fleet, which has a history of its own.
func (t *tour) showTotals(ctx context.Context) error {
	fmt.Fprintln(t.out, "\n6. Each database has its own history, and the fleet is one of them")
	for _, db := range []unwatch.Database{acme, globex, fleet} {
		snapshot, err := t.reader.FetchAll(ctx, db, opening, closing, 12)
		if err != nil {
			return err
		}

		series, err := snapshot.Series(requests, unwatch.Sum)
		if err != nil {
			return err
		}

		total := 0.0
		for _, point := range series {
			total += point.Value
		}
		fmt.Fprintf(t.out, "   %-13s %4.0f requests\n", db, total)
	}

	return nil
}

// showZoom reads one range with fewer and fewer points. The Reader chooses the
// step, which the application never names.
func (t *tour) showZoom(ctx context.Context) error {
	fmt.Fprintln(t.out, "\n7. MaxPoints chooses the step of a series")
	for _, maxPoints := range []int{500, 100, 12, 2} {
		snapshot, err := t.reader.FetchAll(ctx, fleet, opening, closing, maxPoints)
		if err != nil {
			return err
		}

		series, err := snapshot.Series(requests, unwatch.Sum)
		if err != nil {
			return err
		}
		fmt.Fprintf(t.out, "   at most %3d: %3d points of %s\n", maxPoints, len(series), snapshot.Step())
	}

	return nil
}

// showDrops makes three mistakes. Record returns no error, so that a metric never
// breaks a request, and counts what it refuses.
func (t *tour) showDrops(ctx context.Context) error {
	bound := unwatch.WithDatabase(ctx, acme)
	t.rec.Record(bound, requests.Add(-1))
	t.rec.Record(bound, unknown.Add(1))
	t.rec.Record(ctx, requests.Add(1))

	drops := t.rec.Drops()
	fmt.Fprintln(t.out, "\n8. The Recorder counts what it drops")
	fmt.Fprintf(t.out, "   %d invalid: a counter does not decrease\n", drops.Invalid)
	fmt.Fprintf(t.out, "   %d undeclared: the schema does not have the stream\n", drops.Undeclared)
	fmt.Fprintf(t.out, "   %d unbound: the context names no database\n", drops.Unbound)
	fmt.Fprintf(t.out, "   %d late, %d beyond the memory cap\n", drops.Late, drops.Overflow)

	return nil
}
