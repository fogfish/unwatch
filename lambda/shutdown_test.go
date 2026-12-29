//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package lambda_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	unwatchlambda "github.com/fogfish/unwatch/lambda"
)

// holding returns a fixture whose recorder holds one sample of acme that is
// younger than the flush interval.
func holding(t *testing.T) fixture {
	t.Helper()

	f := assembling(t, unwatch.Config{})
	f.recorder.Record(bound(acme()), requests.Add(1))

	return f
}

// Scenario 6.2 from specs/008-lambda-middleware/spec.md
func TestOnShutdownSendsEverything(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := holding(t)
		f.recorder.Record(bound(acme(), globex()), requests.Add(2))
		f.sender.Hook(func(context.Context) { time.Sleep(100 * time.Millisecond) })

		unwatchlambda.OnShutdown(f.recorder)()

		it.Then(t).Should(
			it.True(f.flushed()),
			it.Equal(f.total(t, acme()), 3.0),
			it.Equal(f.total(t, globex()), 2.0),
		)
	})
}

// Scenario 6.3 from specs/008-lambda-middleware/spec.md
func TestOnShutdownHoldsNothing(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := assembling(t, unwatch.Config{})
		callback := unwatchlambda.OnShutdown(f.recorder)
		began := time.Now()

		callback()
		took, sends := time.Since(began), len(f.sender.Sends())
		f.recorder.Record(bound(acme()), requests.Add(1))
		callback()

		it.Then(t).Should(
			it.Equal(took, 0),
			it.Equal(sends, 0),
			it.Equal(f.total(t, acme()), 1.0),
		)
	})
}

// Scenario 6.3 from specs/008-lambda-middleware/spec.md
func TestOnShutdownOverFailingStore(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := holding(t)
		callback := unwatchlambda.OnShutdown(f.recorder)
		f.store.Script(failing)

		callback()
		attempts := len(f.store.Updates())
		f.store.Script(nil)
		callback()

		it.Then(t).Should(
			it.Equal(attempts, 1),
			it.Equal(f.total(t, acme()), 1.0),
		)
	})
}

// Scenario 6.3 from specs/008-lambda-middleware/spec.md
func TestOnShutdownOverHangingStore(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := holding(t)
		callback := unwatchlambda.OnShutdown(f.recorder)
		f.store.Script(hanging)
		began := time.Now()

		callback()
		took := time.Since(began)
		f.store.Script(nil)
		callback()

		it.Then(t).Should(
			it.Equal(took, time.Second),
			it.Equal(f.total(t, acme()), 1.0),
		)
	})
}

func TestOnShutdownCanBeCalledAgain(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := holding(t)
		callback := unwatchlambda.OnShutdown(f.recorder)

		callback()
		f.recorder.Record(bound(globex()), requests.Add(1))
		callback()
		sends := f.sender.Sends()

		it.Then(t).Must(it.Equal(len(sends), 2))
		it.Then(t).Should(
			it.Seq(sends[1].databases).Equal(globex()),
			it.Equal(f.total(t, acme()), 1.0),
			it.Equal(f.total(t, globex()), 1.0),
		)
	})
}

func TestOnShutdownNilRecorder(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := holding(t)

		unwatchlambda.OnShutdown(nil)()
		unwatchlambda.OnShutdown(f.recorder)()

		it.Then(t).Should(it.Equal(f.total(t, acme()), 1.0))
	})
}
