//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package direct_test

import (
	"context"
	stderrors "errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/fogfish/faults"
	"github.com/fogfish/gold"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/storetest"
	"github.com/fogfish/unwatch/sink/direct"
	"github.com/fogfish/unwatch/store/mem"
)

var _ unwatch.Sender = (*direct.Sink)(nil)

type (
	Tenant   struct{}
	Gateway  struct{}
	Requests struct{}
)

const (
	errFirstCause  = faults.Type("first cause")
	errSecondCause = faults.Type("second cause")
)

var gateway unwatch.Domain[Gateway]

const (
	numRequests = 1 + iota
)

var (
	startedAt = time.Unix(1798448720, 0).UTC()
	requests  = gateway.Counter[Requests](numRequests)
)

func tenant(name string) unwatch.Database {
	return unwatch.DB(gold.ToIRI[Tenant](name))
}

func acme() unwatch.Database {
	return tenant("acme")
}

func globex() unwatch.Database {
	return tenant("globex")
}

func fixedClock() time.Time {
	return startedAt
}

type fixture struct {
	memory *mem.Store
	store  *storetest.Observer
	sink   *direct.Sink
}

func sinkOver(t *testing.T, memory *mem.Store, environment string, config unwatch.Config) fixture {
	t.Helper()

	store := storetest.Observe(memory)
	sink, err := direct.New(store, environment, config)
	it.Then(t).Must(it.Nil(err))

	return fixture{memory: memory, store: store, sink: sink}
}

func sinkOf(t *testing.T, config unwatch.Config) fixture {
	t.Helper()

	memory, err := mem.New(config)
	it.Then(t).Must(it.Nil(err))

	return sinkOver(t, memory, "env-1", config)
}

func fixedSink(t *testing.T) fixture {
	t.Helper()

	return sinkOf(t, unwatch.Config{Clock: fixedClock})
}

func slotAt(t *testing.T, at time.Time) unwatch.Slot {
	t.Helper()

	config, errConfig := unwatch.Config{}.Resolve()
	it.Then(t).Must(it.Nil(errConfig))
	slot, errSlot := config.Archives[0].At(at)
	it.Then(t).Must(it.Nil(errSlot))

	return slot
}

func deliveryOf(t *testing.T, db unwatch.Database, segment string) unwatch.Delivery {
	t.Helper()

	return unwatch.Delivery{Database: db, Slot: slotAt(t, startedAt), Segment: []byte(segment)}
}

func deliveriesOf(t *testing.T, n int) []unwatch.Delivery {
	t.Helper()

	deliveries := make([]unwatch.Delivery, n)
	for i := range deliveries {
		deliveries[i] = deliveryOf(t, tenant(fmt.Sprintf("t-%02d", i)), "payload")
	}

	return deliveries
}

func keyOf(t *testing.T, db unwatch.Database, chunk int) unwatch.PageKey {
	t.Helper()

	key, err := slotAt(t, startedAt).Key(db, chunk)
	it.Then(t).Must(it.Nil(err))

	return key
}

func byDatabase(updates []storetest.Update) []storetest.Update {
	slices.SortStableFunc(updates, func(a, b storetest.Update) int {
		return strings.Compare(a.Key.Database().String(), b.Key.Database().String())
	})

	return updates
}

func failing(apply bool) storetest.Plan {
	return func(context.Context, storetest.Update) (bool, error) {
		return apply, errFirstCause
	}
}

func holding(release <-chan struct{}) storetest.Plan {
	return func(ctx context.Context, _ storetest.Update) (bool, error) {
		select {
		case <-release:
			return true, nil
		case <-ctx.Done():
			return false, ctx.Err()
		}
	}
}

type outcome struct {
	kept []unwatch.Delivery
	err  error
}

func sending(ctx context.Context, sink *direct.Sink, deliveries []unwatch.Delivery) <-chan outcome {
	done := make(chan outcome, 1)
	go func() {
		kept, err := sink.Send(ctx, deliveries)
		done <- outcome{kept: kept, err: err}
	}()

	return done
}

func TestSendAppendsEachDeliveryOnce(t *testing.T) {
	t.Parallel()

	f := fixedSink(t)
	kept, err := f.sink.Send(context.Background(), []unwatch.Delivery{
		deliveryOf(t, acme(), "one"), deliveryOf(t, globex(), "two"),
	})

	updates := byDatabase(f.store.Updates())
	it.Then(t).Must(it.Equal(len(updates), 2))
	it.Then(t).Should(
		it.Nil(err),
		it.Equal(len(kept), 0),
		it.Equal(updates[0].Key, keyOf(t, acme(), 0)),
		it.Equal(updates[1].Key, keyOf(t, globex(), 0)),
		it.True(updates[0].ID != unwatch.SegmentID{}),
		it.Equal(string(updates[0].Segment), "one"),
		it.Equal(string(updates[1].Segment), "two"),
	)
}

func TestSendResendsAKeptDeliveryUnchanged(t *testing.T) {
	t.Parallel()

	f := fixedSink(t)
	f.store.Script(failing(false))
	kept, err := f.sink.Send(context.Background(), []unwatch.Delivery{deliveryOf(t, acme(), "one")})
	it.Then(t).Must(it.True(stderrors.Is(err, errFirstCause)), it.Equal(len(kept), 1))

	f.store.Script(nil)
	again, errAgain := f.sink.Send(context.Background(), kept)

	updates := f.store.Updates()
	it.Then(t).Must(it.Equal(len(updates), 2))
	it.Then(t).Should(
		it.Nil(errAgain),
		it.Equal(len(again), 0),
		it.Equal(kept[0].Key, updates[0].Key),
		it.Equal(kept[0].ID, updates[0].ID),
		it.Equiv(updates[1], updates[0]),
	)
}

func failingTwoOfThree(_ context.Context, update storetest.Update) (bool, error) {
	switch update.Key.Database() {
	case acme():
		return false, errFirstCause
	case globex():
		return true, nil
	default:
		return false, errSecondCause
	}
}

func TestSendReturnsOnlyWhatWasNotDelivered(t *testing.T) {
	t.Parallel()

	f := fixedSink(t)
	f.store.Script(failingTwoOfThree)

	kept, err := f.sink.Send(context.Background(), []unwatch.Delivery{
		deliveryOf(t, acme(), "secret-payload"),
		deliveryOf(t, globex(), "secret-payload"),
		deliveryOf(t, tenant("initech"), "secret-payload"),
	})

	it.Then(t).Must(it.Equal(len(kept), 2), it.True(stderrors.Is(err, errFirstCause)))
	it.Then(t).Should(
		it.Equal(kept[0].Database, acme()),
		it.Equal(kept[1].Database, tenant("initech")),
		it.String(err.Error()).Contain("2 deliveries"),
		it.True(!strings.Contains(err.Error(), "secret-payload")),
		it.True(!strings.Contains(err.Error(), "tenant:")),
	)
}

func TestSendDoesNotChangeWhatItIsGiven(t *testing.T) {
	t.Parallel()

	f := fixedSink(t)
	f.store.Script(failing(true))
	given := []unwatch.Delivery{deliveryOf(t, acme(), "payload")}

	_, err := f.sink.Send(context.Background(), given)

	it.Then(t).Should(
		it.True(stderrors.Is(err, errFirstCause)),
		it.Equiv(given[0], deliveryOf(t, acme(), "payload")),
		it.Equal(len(f.store.Updates()), 1),
	)
}

func TestSendOfNothingKeepsNothing(t *testing.T) {
	t.Parallel()

	f := fixedSink(t)
	kept, err := f.sink.Send(context.Background(), nil)
	_, errOne := f.sink.Send(context.Background(), deliveriesOf(t, 1))

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(len(kept), 0),
		it.Nil(errOne),
		it.Equal(len(f.store.Updates()), 1),
	)
}

func TestSendRunsSixteenUpdatesAtOnce(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f, release := fixedSink(t), make(chan struct{})
		f.store.Script(holding(release))

		done := sending(context.Background(), f.sink, deliveriesOf(t, 40))
		synctest.Wait()
		peak := f.store.Peak()
		close(release)
		got := <-done

		it.Then(t).Should(
			it.Equal(peak, 16),
			it.Nil(got.err),
			it.Equal(len(got.kept), 0),
			it.Equal(len(f.store.Updates()), 40),
			it.Equal(f.store.Peak(), 16),
		)
	})
}

func TestSendKeepsEverythingWhenTheStoreHangs(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := fixedSink(t)
		f.store.Script(holding(nil))
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		start := time.Now()
		kept, err := f.sink.Send(ctx, deliveriesOf(t, 40))

		it.Then(t).Should(
			it.Equal(time.Since(start), time.Second),
			it.True(stderrors.Is(err, context.DeadlineExceeded)),
			it.Equal(len(kept), 40),
			it.Equal(f.store.Peak(), 16),
		)
	})
}

func TestSendAttemptsNothingWhenTheContextIsDone(t *testing.T) {
	t.Parallel()

	f := fixedSink(t)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	kept, err := f.sink.Send(cancelled, deliveriesOf(t, 2))

	it.Then(t).Must(it.True(stderrors.Is(err, context.Canceled)), it.Equal(len(kept), 2))
	it.Then(t).Should(
		it.Equal(len(f.store.Updates()), 0),
		it.True(kept[0].ID != unwatch.SegmentID{}),
		it.True(kept[1].Key != unwatch.PageKey{}),
	)
}

func TestSendTakesANilContextAsTheBackground(t *testing.T) {
	t.Parallel()

	f := fixedSink(t)
	var none context.Context

	kept, err := f.sink.Send(none, deliveriesOf(t, 2))

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(len(kept), 0),
		it.Equal(len(f.store.Updates()), 2),
	)
}

func TestSendKeepsADeliveryThatHasNoKey(t *testing.T) {
	t.Parallel()

	f := fixedSink(t)
	nowhere := deliveryOf(t, unwatch.Database{}, "payload")
	whenever := unwatch.Delivery{Database: globex(), Segment: []byte("payload")}

	kept, err := f.sink.Send(context.Background(), []unwatch.Delivery{
		nowhere, deliveryOf(t, acme(), "payload"), whenever,
	})

	it.Then(t).Must(it.True(stderrors.Is(err, unwatch.ErrInvalidKey)), it.Equal(len(kept), 2))
	it.Then(t).Should(
		it.Equiv(kept[0], nowhere),
		it.Equiv(kept[1], whenever),
		it.Equal(len(f.store.Updates()), 1),
	)
}

func distinctIDs(updates []storetest.Update) int {
	ids := map[unwatch.SegmentID]bool{}
	for _, update := range updates {
		ids[update.ID] = true
	}

	return len(ids)
}

func TestSendIsSafeForConcurrentUse(t *testing.T) {
	t.Parallel()

	f := fixedSink(t)
	deliveries := deliveriesOf(t, 10)
	failed := make([]error, 8)

	var group sync.WaitGroup
	for i := range failed {
		group.Go(func() { _, failed[i] = f.sink.Send(context.Background(), deliveries) })
	}
	group.Wait()

	it.Then(t).Should(
		it.Seq(failed).Equal(make([]error, 8)...),
		it.Equal(len(f.store.Updates()), 80),
		it.Equal(distinctIDs(f.store.Updates()), 8),
	)
}

// keepsEveryDelivery checks a sink that has no store.
func keepsEveryDelivery(t *testing.T, sink *direct.Sink) {
	t.Helper()

	kept, err := sink.Send(context.Background(), deliveriesOf(t, 2))
	none, errNone := sink.Send(context.Background(), nil)

	it.Then(t).Must(it.True(stderrors.Is(err, unwatch.ErrInvalidConfig)))
	it.Then(t).Should(
		it.Equiv(kept, deliveriesOf(t, 2)),
		it.Nil(errNone),
		it.Equal(len(none), 0),
	)
}

func TestZeroSinkKeepsEveryDelivery(t *testing.T) {
	t.Parallel()

	keepsEveryDelivery(t, &direct.Sink{})
}

func TestNilSinkKeepsEveryDelivery(t *testing.T) {
	t.Parallel()

	keepsEveryDelivery(t, nil)
}

func TestRecorderWithANilSinkDoesNotPanic(t *testing.T) {
	t.Parallel()

	var sink *direct.Sink
	now := startedAt
	config := unwatch.Config{Clock: func() time.Time { return now }}
	schema, errSchema := unwatch.NewSchema(requests)
	recorder, errMade := unwatch.NewRecorder(config, schema, sink)
	it.Then(t).Must(it.Nil(errSchema), it.Nil(errMade))

	recorder.Record(unwatch.WithDatabase(context.Background(), acme()), requests.Add(1))
	now = now.Add(2 * time.Minute)
	recorder.FlushIfDue(context.Background())()
	err := recorder.Flush(context.Background())

	it.Then(t).Should(it.True(stderrors.Is(err, unwatch.ErrInvalidConfig)))
}

func TestNewRefusesWhatIsNotValid(t *testing.T) {
	t.Parallel()

	memory, errMemory := mem.New(unwatch.Config{})
	it.Then(t).Must(it.Nil(errMemory))

	for _, c := range []struct {
		store       unwatch.Store
		environment string
		config      unwatch.Config
		named       string
	}{
		{nil, "env-1", unwatch.Config{}, "store"},
		{memory, "", unwatch.Config{}, "environment"},
		{memory, "env-1", unwatch.Config{MemoryCap: -1}, "MemoryCap"},
	} {
		sink, err := direct.New(c.store, c.environment, c.config)

		it.Then(t).Must(it.True(stderrors.Is(err, unwatch.ErrInvalidConfig)))
		it.Then(t).Should(it.String(err.Error()).Contain(c.named), it.True(sink == nil))
	}
}

func TestNewRefusesQueueMode(t *testing.T) {
	t.Parallel()

	memory, errMemory := mem.New(unwatch.Config{})
	sink, err := direct.New(memory, "env-1", unwatch.Config{Sink: unwatch.Queue})

	it.Then(t).Must(it.Nil(errMemory), it.True(stderrors.Is(err, unwatch.ErrNotImplemented)))
	it.Then(t).Should(
		it.String(err.Error()).Contain("queue mode"),
		it.True(sink == nil),
	)
}
