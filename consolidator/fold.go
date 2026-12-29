//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package consolidator

import (
	"cmp"
	"context"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/fogfish/unwatch"
)

// consolidate folds the chunk of the record, when the record has one.
func (c *Consolidator) consolidate(ctx context.Context, record events.DynamoDBEventRecord) error {
	deleted, counts, err := c.judge(record)
	if !counts {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	return c.fold(ctx, deleted)
}

// fold writes the chunk into each page of the next archive that holds one of its
// rows. It reads no store and uses no clock or random number, so a repeated
// record writes the same bytes to the same places.
func (c *Consolidator) fold(ctx context.Context, deleted expired) error {
	rows, err := c.rowsOf(deleted)
	if err != nil {
		return err
	}

	coarse, err := rows.Coarsen(deleted.target.Step)
	if err != nil {
		return err
	}

	slots, err := pagesOf(coarse, deleted.target)
	if err != nil {
		return err
	}

	for _, slot := range slots {
		if err := c.write(ctx, deleted, coarse, slot); err != nil {
			return err
		}
	}

	return nil
}

// rowsOf decodes and merges all segments of the chunk.
func (c *Consolidator) rowsOf(deleted expired) (*unwatch.Rows, error) {
	rows, err := unwatch.NewRows(deleted.source.Step)
	if err != nil {
		return nil, err
	}

	start := startOf(deleted.source, deleted.chunk.Page())
	for _, segment := range deleted.chunk.Segments() {
		decoded, err := c.schema.Decode(segment, start, deleted.source.Step)
		if err != nil {
			return nil, err
		}

		if err := rows.Merge(decoded); err != nil {
			return nil, err
		}
	}

	return rows, nil
}

func startOf(archive unwatch.Archive, page int64) time.Time {
	return time.Unix(page*int64(archive.Page/time.Second), 0).UTC()
}

// pagesOf returns one slot for each page of the archive that holds a row, in
// ascending order.
func pagesOf(rows *unwatch.Rows, archive unwatch.Archive) ([]unwatch.Slot, error) {
	slots := []unwatch.Slot{}
	for cell := range rows.Cells() {
		slot, err := archive.At(cell.Row())
		if err != nil {
			return nil, err
		}

		if len(slots) == 0 || slots[len(slots)-1].Page() != slot.Page() {
			slots = append(slots, slot)
		}
	}

	return slots, nil
}

// write appends the rows of the page of the slot. The chunk keeps the number of
// the source chunk, and the segment is named after the source page and chunk.
func (c *Consolidator) write(ctx context.Context, deleted expired, rows *unwatch.Rows, slot unwatch.Slot) error {
	start := startOf(deleted.target, slot.Page())
	segment, errEncode := c.schema.Encode(rows.Between(start, start.Add(deleted.target.Page)), start)
	key, errKey := slot.Key(deleted.db, deleted.chunk.Number())
	id, errID := unwatch.NewSegmentID(deleted.chunk.SortKey()[1:])
	if err := cmp.Or(errEncode, errKey, errID); err != nil {
		return err
	}

	if _, err := c.store.Append(ctx, key, id, segment); err != nil {
		return refused{cause: err}
	}

	return nil
}
