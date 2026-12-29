//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

//go:build 386 || arm || mips || mipsle || wasm

package unwatch_test

import (
	"context"
	stderrors "errors"
	"math"
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

func TestReaderRefusesASeriesThatThePlatformCannotAddress(t *testing.T) {
	t.Parallel()

	setup := recent(t)
	until := time.Date(2199, time.January, 1, 0, 0, 0, 0, time.UTC)
	query := between(unwatch.Query{Stream: requests, Func: unwatch.Sum}, exampleTime.Add(-time.Hour), until)
	query.MaxPoints = math.MaxInt

	refuses(t, setup, query, unwatch.ErrInvalidQuery)
	snapshot, err := setup.reader.FetchAll(context.Background(), acme(), query.From, query.To, query.MaxPoints)

	it.Then(t).Should(
		it.True(stderrors.Is(err, unwatch.ErrInvalidQuery)),
		it.Equal(snapshot.Step(), time.Duration(0)),
		it.Equal(len(setup.store.noted()), 0),
	)
	it.Then(t).Should(it.Equal(len(fetched(t, setup, lastHour())), 61))
}
