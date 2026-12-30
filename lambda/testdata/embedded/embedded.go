//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package embedded wraps a handler whose response embeds the carrier, which
// builds.
package embedded

import (
	"context"

	unwatchlambda "github.com/fogfish/unwatch/lambda"
)

// Response embeds the carrier.
type Response struct {
	unwatchlambda.Carrier
	Body string `json:"body"`
}

func handle(context.Context, string) (Response, error) {
	return Response{}, nil
}

// Handler is the wrapped handler.
var Handler = unwatchlambda.WrapCarrier(nil, handle)
