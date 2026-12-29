//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package consolidator

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/fogfish/unwatch/internal/attribute"
)

const (
	// answerTime is kept before the deadline of the invocation to answer it.
	answerTime = time.Second

	// quotedSortKey bounds what the log quotes of a sort key.
	quotedSortKey = 16
)

// bounded returns the context that ends before the deadline of ctx, so that the
// records that are left can still be answered as failed. Without a deadline it
// ends with ctx. A nil ctx stands for context.Background.
func bounded(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}

	deadline, has := ctx.Deadline()
	if !has {
		return context.WithCancel(ctx)
	}

	return context.WithDeadline(ctx, deadline.Add(-answerTime))
}

// refused is an error of Store.Append. Its text is the error code of the cause,
// if it has one, and nothing else of it: the text of a store of the client may
// name the database or quote the content.
type refused struct{ cause error }

func (err refused) Error() string {
	var coded interface{ ErrorCode() string }
	if errors.As(err.cause, &coded) {
		return coded.ErrorCode()
	}

	return "request failed"
}

// report writes the line of a failed record.
func (c *Consolidator) report(ctx context.Context, record events.DynamoDBEventRecord, reason error) {
	sortKey := attribute.Of(attributesOf(record.Change.Keys)).SortKey()

	c.logger.LogAttrs(ctx, slog.LevelError, "record not consolidated",
		slog.String("sortKey", sortKey[:min(len(sortKey), quotedSortKey)]),
		slog.String("reason", reason.Error()),
	)
}
