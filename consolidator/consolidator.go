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
	"log/slog"

	"github.com/aws/aws-lambda-go/events"
	"github.com/fogfish/faults"
	"github.com/fogfish/unwatch"
)

const (
	errSchema  = faults.Type("new consolidator: schema has no streams")
	errStore   = faults.Type("new consolidator: store is nil")
	errNotMade = faults.Type("consolidate: consolidator is not made by New")
)

// Config holds the optional settings of a Consolidator.
type Config struct {
	// Archives are those of the deployment, listed as in unwatch.Config. A nil or
	// empty list, the default, stands for the archives of unwatch.Config{}.
	Archives []unwatch.Archive
	// Logger receives one line for each record that fails. Nil, the default,
	// logs nothing.
	Logger *slog.Logger
}

// Consolidator folds the chunks that TTL deleted into the next archive. It keeps
// no state between calls, starts no goroutine and is safe for concurrent use if
// its store is.
type Consolidator struct {
	archives []unwatch.Archive
	schema   unwatch.Schema
	store    unwatch.Store
	logger   *slog.Logger
}

// New returns the Consolidator that writes to the store. It keeps a copy of the
// archives and keeps the schema and the store. It returns
// unwatch.ErrInvalidConfig for archives that unwatch.Config.Resolve refuses for a
// reason other than the late limit, for a schema without streams and for a nil
// store.
func New(config Config, schema unwatch.Schema, store unwatch.Store) (*Consolidator, error) {
	resolved, err := unwatch.Config{Archives: config.Archives, LateLimit: 1}.Resolve()
	switch {
	case err != nil:
		return nil, err
	case len(schema.Streams()) == 0:
		return nil, errSchema.With(unwatch.ErrInvalidConfig)
	case store == nil:
		return nil, errStore.With(unwatch.ErrInvalidConfig)
	}

	return &Consolidator{
		archives: resolved.Archives,
		schema:   schema,
		store:    store,
		logger:   cmp.Or(config.Logger, slog.New(slog.DiscardHandler)),
	}, nil
}

// Handle is the handler of the stream of the table. It needs an event source
// mapping with ReportBatchItemFailures: without it Lambda takes every batch as
// successful, and failed records are lost. The response lists the sequence number
// of each failed record, in the order of the batch; a record without one gives an
// empty identifier, which fails the whole batch. The error is nil, except
// unwatch.ErrInvalidConfig for a Consolidator that New did not make. No event
// makes it panic.
//
// A nil ctx stands for context.Background. Every record is tried. Handling ends
// 1 s before the deadline of ctx, and the records that are left then fail. The log gets one line for each failed record,
// with its sort key and the reason, never with the database or the content. Of an
// error of the store only the error code is logged, when it has one.
func (c *Consolidator) Handle(ctx context.Context, event events.DynamoDBEvent) (events.DynamoDBEventResponse, error) {
	response := events.DynamoDBEventResponse{}
	if c == nil || c.store == nil {
		return response, errNotMade.With(unwatch.ErrInvalidConfig)
	}

	ctx, cancel := bounded(ctx)
	defer cancel()

	for _, record := range event.Records {
		if err := c.consolidate(ctx, record); err != nil {
			c.report(ctx, record, err)
			response.BatchItemFailures = append(response.BatchItemFailures,
				events.DynamoDBBatchItemFailure{ItemIdentifier: record.Change.SequenceNumber})
		}
	}

	return response, nil
}
