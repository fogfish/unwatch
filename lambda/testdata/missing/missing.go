//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package missing wraps a handler whose response does not embed the carrier,
// which does not build.
package missing

import (
	"context"

	unwatchlambda "github.com/fogfish/unwatch/lambda"
)

// Response has no carrier.
type Response struct {
	Body string `json:"body"`
}

func handle(context.Context, string) (Response, error) {
	return Response{}, nil
}

// Handler is the wrapped handler.
var Handler = unwatchlambda.WrapCarrier(nil, handle)
