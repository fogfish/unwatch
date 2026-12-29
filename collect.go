//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"context"
	"time"
)

// trackID names the rows of one stream and label.
type trackID struct {
	number int
	label  int
	kind   StreamType
}

// tracks are the rows that were read: for each stream and label, the summary of
// each row by its number since the Unix epoch.
type tracks map[trackID]map[int64]summary

// hasRows tells whether any stream has a row of the range.
func (t tracks) hasRows(within bounds) bool {
	for _, track := range t {
		for row := range track {
			if within.holds(row) {
				return true
			}
		}
	}

	return false
}

// collect reads the archives, the last of which is the selected one, from the
// row since to the end of the range, and folds what they hold into tracks of
// rows of the step of the last one.
func (r *Reader) collect(ctx context.Context, db Database, archives []Archive, within bounds, since int64) (tracks, error) {
	held, err := r.chunksOf(ctx, db, archives, within.startOfRow(since), within.until())
	if err != nil {
		return nil, err
	}

	rows, err := r.schema.fold(archives, held)
	if err != nil {
		return nil, err
	}

	return tracksOf(rows, within.step), nil
}

// chunksOf reads the archives from the finest on, each to its end before the
// next, and returns the chunks of each one. The first error ends the read.
func (r *Reader) chunksOf(ctx context.Context, db Database, archives []Archive, from, to time.Time) ([][]Chunk, error) {
	held := make([][]Chunk, len(archives))
	for i, archive := range archives {
		for chunk, err := range r.store.Range(ctx, db, archive.ID, from, to) {
			if err != nil {
				return nil, err
			}
			held[i] = append(held[i], chunk)
		}
	}

	return held, nil
}

// sourceChunks returns the sort keys that the segments of all archives but the
// finest name. An id of 7 characters is the page and the number of the chunk of
// the next finer archive that the segment was folded from.
func sourceChunks(archives []Archive, held [][]Chunk) map[string]bool {
	named := map[string]bool{}
	for i := 1; i < len(archives); i++ {
		finer := base36(int64(archives[i-1].ID), 1)
		for _, chunk := range held[i] {
			for id := range chunk.Segments() {
				if len(id.text) == sortKeyLength-len(finer) {
					named[finer+id.text] = true
				}
			}
		}
	}

	return named
}

// pageSegment is a segment id within a page of one archive, where it counts
// once.
type pageSegment struct {
	page int64
	id   SegmentID
}

// countedBy returns the segments of the ignored chunks, which the coarser
// archive holds already.
func countedBy(chunks []Chunk, ignored map[string]bool) map[pageSegment]bool {
	counted := map[pageSegment]bool{}
	for _, chunk := range chunks {
		if !ignored[chunk.SortKey()] {
			continue
		}
		for id := range chunk.Segments() {
			counted[pageSegment{page: chunk.Page(), id: id}] = true
		}
	}

	return counted
}

// fold merges the chunks of each archive at its step, coarsens them once to the
// step of the last archive and merges the results. A chunk that a coarser
// segment names is ignored.
func (s Schema) fold(archives []Archive, held [][]Chunk) (*Rows, error) {
	step := archives[len(archives)-1].Step
	total := emptyRows(step)
	ignored := sourceChunks(archives, held)
	for i, archive := range archives {
		rows, err := s.decodeChunks(archive, held[i], ignored)
		if err != nil {
			return nil, err
		}
		coarse, err := rows.Coarsen(step)
		if err != nil {
			return nil, err
		}
		if err := total.Merge(coarse); err != nil {
			return nil, err
		}
	}

	return total, nil
}

// decodeChunks returns the rows of the chunks of one archive that are not
// ignored. An ignored chunk is never decoded.
func (s Schema) decodeChunks(archive Archive, chunks []Chunk, ignored map[string]bool) (*Rows, error) {
	rows := emptyRows(archive.Step)
	counted := countedBy(chunks, ignored)
	for _, chunk := range chunks {
		if ignored[chunk.SortKey()] {
			continue
		}
		if err := s.decodeChunk(rows, archive, chunk, counted); err != nil {
			return nil, err
		}
	}

	return rows, nil
}

// decodeChunk merges into the rows every segment of the chunk that is not yet
// counted, and counts it.
func (s Schema) decodeChunk(rows *Rows, archive Archive, chunk Chunk, counted map[pageSegment]bool) error {
	start := archive.pageStart(Slot{page: chunk.Page()})
	for id, segment := range chunk.Segments() {
		at := pageSegment{page: chunk.Page(), id: id}
		if counted[at] {
			continue
		}
		counted[at] = true

		decoded, err := s.Decode(segment, start, archive.Step)
		if err != nil {
			return errSegmentRead.With(err, chunk.SortKey(), id)
		}
		if err := rows.Merge(decoded); err != nil {
			return err
		}
	}

	return nil
}

// tracksOf groups the cells of the rows by stream and label.
func tracksOf(rows *Rows, step int64) tracks {
	found := tracks{}
	for k, s := range rows.cells {
		id := trackID{number: k.number, label: k.label, kind: k.kind}
		if found[id] == nil {
			found[id] = map[int64]summary{}
		}
		found[id][k.row.Unix()/step] = s
	}

	return found
}
