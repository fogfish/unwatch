//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package direct

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"sync"

	"github.com/fogfish/faults"
	"github.com/fogfish/unwatch"
)

const (
	errStoreNil         = faults.Type("new direct sink: store is nil")
	errEnvironmentEmpty = faults.Type("new direct sink: environment name is empty")
	errNotMade          = faults.Type("send: the sink has no store, make it with New")
	errUndelivered      = faults.Safe1[int]("send: %d deliveries not delivered")
)

// workers is how many updates of one Send run at the same time.
const workers = 16

// Sink writes each segment to a store with one update. It implements
// unwatch.Sender and is safe for concurrent use. Make it with New: the zero
// Sink has no store and keeps every delivery, and so does a nil *Sink, which New
// returns with an error.
type Sink struct {
	store       unwatch.Store
	environment string
	memoryCap   int
	mutex       sync.Mutex
	flush       uint64
	pages       pages
}

// New returns the sink of an environment. The name of the environment, such as
// its log stream name, tells the writers of one page apart, so two sinks that
// run at the same time must not share it. The sink uses Clock and MemoryCap of
// the configuration and reads no environment variable. It keeps the store.
// MemoryCap bounds how many pages the sink remembers the chunk of: above it,
// the sink forgets them all and starts again at chunk 0.
//
// It returns unwatch.ErrInvalidConfig for a nil store or an empty environment
// name, and the errors of unwatch.Config.Resolve.
func New(store unwatch.Store, environment string, config unwatch.Config) (*Sink, error) {
	switch {
	case store == nil:
		return nil, errStoreNil.With(unwatch.ErrInvalidConfig)
	case environment == "":
		return nil, errEnvironmentEmpty.With(unwatch.ErrInvalidConfig)
	}

	effective, err := config.Resolve()
	if err != nil {
		return nil, err
	}

	return &Sink{
		store:       store,
		environment: environment,
		memoryCap:   effective.MemoryCap,
		flush:       firstFlush(effective.Clock),
		pages:       pages{},
	}, nil
}

// Send delivers segments and returns those that were not delivered, as
// unwatch.Sender says. It makes one Append for each delivery, at most 16 at the
// same time, and does not retry. A delivery whose Append returns
// unwatch.ErrMalformedChunk counts as delivered, because the segment was
// written. A delivery without a database or a slot cannot be given a key and is
// kept with unwatch.ErrInvalidKey.
//
// A new delivery goes to the current chunk of its page, and to the next one
// when its segment would bring the stored item above 1 KB or the chunk was
// reported as malformed. The size is what the sink has sent and what the store
// has reported. A delivery that has a key keeps its chunk.
//
// The error matches the cause of the first kept delivery and holds the number of
// them. An error of the store is passed on as it is. A nil Sink, or one that New
// did not make, returns unwatch.ErrInvalidConfig when it is given deliveries, and
// nothing when it is given none.
//
// It is safe for concurrent use. It changes neither the given slice nor the
// bytes of a segment, which the kept deliveries share with the given ones. It
// returns after every update has ended, so it leaves no goroutine behind, and it
// returns when ctx is done if the store respects its context. A nil ctx stands
// for context.Background.
func (sink *Sink) Send(ctx context.Context, deliveries []unwatch.Delivery) ([]unwatch.Delivery, error) {
	if sink == nil || sink.store == nil {
		return refused(deliveries)
	}

	if ctx == nil {
		ctx = context.Background()
	}

	batch := slices.Clone(deliveries)
	failed := sink.fix(batch)
	sink.deliver(ctx, batch, failed)
	sink.forget()

	return undelivered(batch, failed)
}

// refused keeps every delivery of a sink that has no store.
func refused(deliveries []unwatch.Delivery) ([]unwatch.Delivery, error) {
	if len(deliveries) == 0 {
		return nil, nil
	}

	return slices.Clone(deliveries), errNotMade.With(unwatch.ErrInvalidConfig)
}

// fix starts a flush and gives each delivery without a key the key and the id
// that it keeps. It returns why a delivery could not get them, by its position.
func (sink *Sink) fix(batch []unwatch.Delivery) []error {
	sink.mutex.Lock()
	defer sink.mutex.Unlock()

	sink.flush++
	id, errID := segmentID(sink.environment, sink.flush)

	failed := make([]error, len(batch))
	for i, delivery := range batch {
		if delivery.Key != (unwatch.PageKey{}) {
			continue
		}

		key, errKey := sink.pages.choose(delivery)
		if failed[i] = errors.Join(errID, errKey); failed[i] == nil {
			batch[i].Key, batch[i].ID = key, id
		}
	}

	return failed
}

// deliver appends the deliveries in their order and sets for each one why it did
// not arrive. It returns when every update has ended.
func (sink *Sink) deliver(ctx context.Context, batch []unwatch.Delivery, failed []error) {
	queue := make(chan int, len(batch))
	for i := range batch {
		queue <- i
	}
	close(queue)

	var group sync.WaitGroup
	for range min(workers, len(batch)) {
		group.Go(func() {
			for i := range queue {
				if failed[i] == nil {
					failed[i] = sink.append(ctx, batch[i])
				}
			}
		})
	}
	group.Wait()
}

func (sink *Sink) append(ctx context.Context, delivery unwatch.Delivery) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	size, err := sink.store.Append(ctx, delivery.Key, delivery.ID, delivery.Segment)
	if errors.Is(err, unwatch.ErrMalformedChunk) {
		size, err = itemLimit, nil
	}
	if err == nil {
		sink.raise(delivery, size)
	}

	return err
}

func (sink *Sink) raise(delivery unwatch.Delivery, size int) {
	sink.mutex.Lock()
	defer sink.mutex.Unlock()

	sink.pages.raise(delivery, size)
}

// forget drops what is remembered of every page when there are more of them than
// the memory cap. A forgotten page starts again at chunk 0.
func (sink *Sink) forget() {
	sink.mutex.Lock()
	defer sink.mutex.Unlock()

	if len(sink.pages) > sink.memoryCap {
		clear(sink.pages)
	}
}

// undelivered returns the deliveries that have a cause, with the first cause.
func undelivered(batch []unwatch.Delivery, failed []error) ([]unwatch.Delivery, error) {
	var (
		kept  []unwatch.Delivery
		cause error
	)

	for i, err := range failed {
		if err != nil {
			kept = append(kept, batch[i])
			cause = cmp.Or(cause, err)
		}
	}

	if len(kept) == 0 {
		return nil, nil
	}

	return kept, errUndelivered.With(cause, len(kept))
}
