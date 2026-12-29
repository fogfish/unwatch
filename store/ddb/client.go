//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package ddb

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	dynamo "github.com/fogfish/dynamo/v4/service/ddb"
)

const conditionFailed = "ConditionalCheckFailedException"

// unconditional is the client that the store hands to dynamo/v4. The store
// sends no condition, and Update of dynamo/v4 v4.0.0 panics when a client
// reports that a condition failed, because it reads the condition of the
// request. So this client hides such a report from the library, and causeOf
// reveals it again.
type unconditional struct{ dynamo.DynamoDB }

// UpdateItem sends the request with the client of the caller.
func (client unconditional) UpdateItem(ctx context.Context, input *dynamodb.UpdateItemInput, options ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error) {
	output, err := client.DynamoDB.UpdateItem(ctx, input, options...)

	var coded interface{ ErrorCode() string }
	if errors.As(err, &coded) && coded.ErrorCode() == conditionFailed {
		return output, hidden{cause: err}
	}

	return output, err
}

// hidden is an error that dynamo/v4 cannot look into: it unwraps to nothing.
type hidden struct{ cause error }

// Error returns the text of the cause.
func (err hidden) Error() string {
	return err.cause.Error()
}

// causeOf returns the error that the client of the caller returned, when it is
// hidden in err, and err otherwise.
func causeOf(err error) error {
	var failure hidden
	if errors.As(err, &failure) {
		return failure.cause
	}

	return err
}
