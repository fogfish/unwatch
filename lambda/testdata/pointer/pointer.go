//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package pointer wraps a handler that returns a pointer to its response, which
// does not build.
package pointer

import (
	"context"

	unwatchlambda "github.com/fogfish/unwatch/lambda"
)

// Response embeds the carrier.
type Response struct {
	unwatchlambda.Carrier
	Body string `json:"body"`
}

func handle(context.Context, string) (*Response, error) {
	return nil, nil
}

// Handler is the wrapped handler.
var Handler = unwatchlambda.WrapCarrier(nil, handle)
