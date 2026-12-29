//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Command consolidator is the function that the construct of package iac deploys:
// it folds the chunks that TTL deleted into the next archive. It reads its table,
// archives and schema from its environment.
package main

import (
	"log/slog"
	"os"

	"github.com/fogfish/unwatch/internal/launch"
)

func main() {
	err := launch.Start(os.Getenv, slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err != nil {
		panic(err)
	}
}
