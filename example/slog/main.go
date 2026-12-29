//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// The program slog shows how to record each type of stream through log/slog. It
// needs no AWS account and no network:
//
//	go run github.com/fogfish/unwatch/example/slog
//
// It plays three hours of a shop on a simulated clock and prints the same text
// each time. Read the files in this order:
//
//   - streams.go declares the streams and says which type fits which question;
//   - shop.go is the application, which calls nothing but the logger;
//   - bootstrap.go connects the library to the logger, once;
//   - traffic.go plays the orders, in place of real customers;
//   - report.go reads each type of stream back.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run starts the library, plays the traffic, stops the library as at a shutdown
// and prints the report.
func run(ctx context.Context, out io.Writer) error {
	clock := newClock(opening)
	lib, err := bootstrap(out, clock.Now)
	if err != nil {
		return err
	}

	fmt.Fprintln(out, "1. The log holds warnings and errors only")
	play(ctx, lib, clock)
	if err := lib.stop(ctx); err != nil {
		return err
	}

	return report(ctx, lib.reader, out)
}
