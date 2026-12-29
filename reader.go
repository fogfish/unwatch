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

// Reader reads the series of a database. It is immutable and safe for
// concurrent use, starts no goroutine and never writes. It holds nothing that
// has to be closed. Make it with NewReader.
type Reader struct {
	config Config
	schema Schema
	store  Store
}

// NewReader returns the reader of the streams of the schema, over the store. It
// takes the configuration as Config.Resolve returns it, and keeps the schema,
// the store and the clock.
//
// It returns the errors of Config.Resolve, and ErrInvalidConfig for a schema
// without streams or a nil store. With an error the Reader is nil.
func NewReader(config Config, schema Schema, store Store) (*Reader, error) {
	effective, err := config.Resolve()
	switch {
	case err != nil:
		return nil, err
	case len(schema.streams) == 0:
		return nil, errReaderSchema.With(ErrInvalidConfig)
	case store == nil:
		return nil, errReaderStore.With(ErrInvalidConfig)
	}

	if effective.Clock == nil {
		effective.Clock = time.Now
	}

	return &Reader{config: effective, schema: schema, store: store}, nil
}

// Fetch reads one series: a point for each interval that overlaps the range of
// the query, in ascending order and without a hole, at most MaxPoints of them.
// The step comes from the finest archive whose retention covers From and that
// stays within MaxPoints, or else from the smallest multiple of the step of the
// coarsest one that does. Fetch reads that archive and every finer one with
// Store.Range, from the finest on, each to its end. The series is empty, with no
// error, for an empty range, which reads nothing, and when no stream has a row
// in the range and the stream carries no value into it.
//
// It returns ErrInvalidConfig for a Reader that NewReader did not make;
// ErrInvalidQuery for no stream, no function, a function that the type of the
// stream does not have, a percentile outside 0 to 1, a negative MaxPoints or a
// series of more points than a 32-bit platform can address;
// ErrUnknownStream for a stream that the schema does not have; ErrOutOfRange for
// a time before 1970, from 2200 on or without a page; ErrUnknownStream,
// ErrUnknownVersion or ErrMalformedSegment for a stored segment that cannot be
// read, with its sort key and segment id in the text; and the errors of
// Store.Range. With an error the series is nil.
//
// The caller owns the returned slice. A nil ctx stands for context.Background.
// Fetch is safe for concurrent use.
func (r *Reader) Fetch(ctx context.Context, db Database, query Query) ([]Point, error) {
	if err := r.made(); err != nil {
		return nil, err
	}

	of, maxPoints, err := r.checked(query)
	if err != nil {
		return nil, err
	}

	back := r.schema.reachOf(of.desc.number, of.kind)
	read, err := r.read(ctx, db, query.From, query.To, maxPoints, back)
	if err != nil {
		return nil, err
	}

	return read.series(of, query.Func), nil
}

// FetchAll reads a database once, for the series of every stream over the range
// from from, which is included, to to, which is excluded, with at most
// maxPoints points; 0 stands for 500. It chooses the step and reads the archives
// as Fetch does, and reaches back before the range as far as the longest
// heartbeat of the gauges. Snapshot.Series then gives each series without
// another read. An empty range reads nothing.
//
// It returns ErrInvalidConfig for a Reader that NewReader did not make;
// ErrInvalidQuery for a negative maxPoints or a series of more points than a
// 32-bit platform can address; ErrOutOfRange for a time before
// 1970, from 2200 on or without a page; ErrUnknownStream, ErrUnknownVersion or
// ErrMalformedSegment for a stored segment that cannot be read, with its sort
// key and segment id in the text; and the errors of Store.Range. With an error
// the Snapshot is zero.
//
// The Snapshot belongs to the caller and shares nothing that changes. A nil ctx
// stands for context.Background. FetchAll is safe for concurrent use.
func (r *Reader) FetchAll(ctx context.Context, db Database, from, to time.Time, maxPoints int) (Snapshot, error) {
	if err := r.made(); err != nil {
		return Snapshot{}, err
	}

	limit, err := checkMaxPoints(maxPoints)
	if err != nil {
		return Snapshot{}, err
	}

	return r.read(ctx, db, from, to, limit, r.schema.longestReach())
}

// made refuses a nil Reader and one that NewReader did not make.
func (r *Reader) made() error {
	if r == nil || r.store == nil {
		return errReaderNotMade.With(ErrInvalidConfig)
	}

	return nil
}

// checked returns what the query selects and the largest number of points that
// it allows.
func (r *Reader) checked(query Query) (selection, int, error) {
	of, err := selectionOf(query.Stream, r.schema)
	if err != nil {
		return selection{}, 0, err
	}

	if err := checkFunction(query.Func, of.kind); err != nil {
		return selection{}, 0, err
	}

	maxPoints, err := checkMaxPoints(query.MaxPoints)

	return of, maxPoints, err
}

// read reads the database once for the range and what it reaches back. It reads
// nothing for an empty range, whose step is that of the finest archive. With an
// error the Snapshot is zero.
func (r *Reader) read(ctx context.Context, db Database, from, to time.Time, maxPoints int, back reach) (Snapshot, error) {
	if !to.After(from) {
		finest := int64(r.config.Archives[0].Step / time.Second)

		return Snapshot{schema: r.schema, xff: r.config.XFF, bounds: bounds{step: finest, rows: 1}}, nil
	}

	if err := checkTimes(from, to); err != nil {
		return Snapshot{}, err
	}

	if ctx == nil {
		ctx = context.Background()
	}

	return r.readRange(ctx, db, from, to, maxPoints, back)
}

// readRange reads a range that is not empty, at the time that the clock shows.
func (r *Reader) readRange(ctx context.Context, db Database, from, to time.Time, maxPoints int, back reach) (Snapshot, error) {
	now := r.config.Clock().Round(0)
	archives, within, err := r.resolve(now, from, to, maxPoints)
	if err != nil {
		return Snapshot{}, err
	}

	retained := now.Add(-archives[len(archives)-1].Retention)
	found, err := r.collect(ctx, db, archives, within, within.firstRow(back, retained))
	if err != nil {
		return Snapshot{}, err
	}

	return Snapshot{
		schema:   r.schema,
		xff:      r.config.XFF,
		retained: retained,
		bounds:   within,
		tracks:   found,
		filled:   found.hasRows(within),
	}, nil
}

// resolve returns the archives to read for a range that is not empty, at the
// time now, and the rows of the range. It reads nothing, and refuses a series
// that the platform cannot address.
func (r *Reader) resolve(now, from, to time.Time, maxPoints int) ([]Archive, bounds, error) {
	archives, within := resolutionOf(r.config.Archives, now, from, to, int64(maxPoints))
	coarsest := r.config.Archives[len(r.config.Archives)-1]
	within.kept, within.clock = within.rowAt(now.Add(-coarsest.Retention)), within.rowAt(now)

	return archives, within, checkPoints(within.points())
}
