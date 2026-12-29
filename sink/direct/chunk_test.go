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
	"math/rand"
	"slices"
	"testing"
	"testing/quick"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/item"
	"github.com/fogfish/unwatch/internal/storetest"
)

const seed = 20261229

// chunksOf returns the chunk part of the sort key of every update, in order.
func chunksOf(updates []storetest.Update) []string {
	chunks := []string{}
	for _, update := range updates {
		chunks = append(chunks, update.Key.SortKey()[6:])
	}

	return chunks
}

// sendSizes sends one segment of each size in a call of its own.
func sendSizes(t *testing.T, f fixture, db unwatch.Database, at time.Time, sizes ...int) {
	t.Helper()

	for _, size := range sizes {
		delivery := unwatch.Delivery{Database: db, Slot: slotAt(t, at), Segment: make([]byte, size)}
		_, err := f.sink.Send(context.Background(), []unwatch.Delivery{delivery})
		it.Then(t).Must(it.Nil(err))
	}
}

func storedChunks(store unwatch.Store, db unwatch.Database) ([]unwatch.Chunk, error) {
	chunks := []unwatch.Chunk{}
	to := startedAt.Add(24 * time.Hour)

	for chunk, err := range store.Range(context.Background(), db, 0, startedAt, to) {
		if err != nil {
			return nil, err
		}
		chunks = append(chunks, chunk)
	}

	return chunks, nil
}

func sizesOf(t *testing.T, store unwatch.Store, db unwatch.Database) []int {
	t.Helper()

	chunks, err := storedChunks(store, db)
	it.Then(t).Must(it.Nil(err))

	sizes := []int{}
	for _, chunk := range chunks {
		sizes = append(sizes, item.Size(db, chunk))
	}

	return sizes
}

func nineAndThenOne() []string {
	return append(slices.Repeat([]string{"00"}, 9), "01")
}

// Scenario 5.1 from specs/006-recorder-and-direct-sink/spec.md
func TestSinkMovesToTheNextChunkBeforeOneKilobyte(t *testing.T) {
	t.Parallel()

	f := fixedSink(t)

	sendSizes(t, f, acme(), startedAt, slices.Repeat([]int{100}, 12)...)

	it.Then(t).Should(
		it.Seq(chunksOf(f.store.Updates())).Equal(append(nineAndThenOne(), "01", "01")...),
		it.Seq(sizesOf(t, f.memory, acme())).Equal(1010, 362),
	)
}

func TestSinkMovesOnWhenAnotherWriterFilledTheChunk(t *testing.T) {
	t.Parallel()

	f := fixedSink(t)
	sendSizes(t, f, acme(), startedAt, 100)

	other, errID := unwatch.NewSegmentID("zzzzzzzz")
	_, errOther := f.memory.Append(context.Background(), keyOf(t, acme(), 0), other, make([]byte, 900))
	sendSizes(t, f, acme(), startedAt, 100, 100)

	it.Then(t).Should(
		it.Nil(errID),
		it.Nil(errOther),
		it.Seq(chunksOf(f.store.Updates())).Equal("00", "00", "01"),
	)
}

// Scenario 5.2 from specs/006-recorder-and-direct-sink/spec.md
func TestSinkStartsAnotherPageAndDatabaseAtChunkZero(t *testing.T) {
	t.Parallel()

	f := fixedSink(t)
	sendSizes(t, f, acme(), startedAt, slices.Repeat([]int{100}, 10)...)

	sendSizes(t, f, acme(), startedAt.Add(time.Hour), 100)
	sendSizes(t, f, globex(), startedAt, 100)

	it.Then(t).Should(
		it.Seq(chunksOf(f.store.Updates())).Equal(append(nineAndThenOne(), "00", "00")...),
	)
}

// Scenario 5.3 from specs/006-recorder-and-direct-sink/spec.md
func TestSinkResendsToTheChunkOfTheFirstAttempt(t *testing.T) {
	t.Parallel()

	f := fixedSink(t)
	sendSizes(t, f, acme(), startedAt, slices.Repeat([]int{100}, 8)...)
	f.store.Script(failing(false))
	kept, errFailed := f.sink.Send(context.Background(), []unwatch.Delivery{
		deliveryOf(t, acme(), string(make([]byte, 100))),
	})
	f.store.Script(nil)

	sendSizes(t, f, acme(), startedAt, 100)
	_, errAgain := f.sink.Send(context.Background(), kept)

	it.Then(t).Should(
		it.True(stderrors.Is(errFailed, errFirstCause)),
		it.Nil(errAgain),
		it.Seq(chunksOf(f.store.Updates())).Equal(append(slices.Repeat([]string{"00"}, 9), "01", "00")...),
	)
}

func TestSinkFillsAChunkUpToExactlyOneKilobyte(t *testing.T) {
	t.Parallel()

	fits, moves := fixedSink(t), fixedSink(t)

	sendSizes(t, fits, acme(), startedAt, 100, 870)
	sendSizes(t, moves, acme(), startedAt, 100, 871)

	it.Then(t).Should(
		it.Seq(chunksOf(fits.store.Updates())).Equal("00", "00"),
		it.Seq(sizesOf(t, fits.memory, acme())).Equal(1024),
		it.Seq(chunksOf(moves.store.Updates())).Equal("00", "01"),
	)
}

func TestSinkGivesALargeSegmentAChunkOfItsOwn(t *testing.T) {
	t.Parallel()

	first, later := fixedSink(t), fixedSink(t)

	sendSizes(t, first, acme(), startedAt, 2000, 10)
	sendSizes(t, later, acme(), startedAt, 10, 2000, 10)

	it.Then(t).Should(
		it.Seq(chunksOf(first.store.Updates())).Equal("00", "01"),
		it.Seq(chunksOf(later.store.Updates())).Equal("00", "01", "02"),
	)
}

func TestSinkStaysInTheLastChunk(t *testing.T) {
	t.Parallel()

	f := fixedSink(t)

	sendSizes(t, f, acme(), startedAt, slices.Repeat([]int{1000}, 1300)...)

	chunks := chunksOf(f.store.Updates())
	it.Then(t).Must(it.Equal(len(chunks), 1300))
	it.Then(t).Should(
		it.Equal(chunks[0], "00"),
		it.Seq(chunks[1294:]).Equal("zy", "zz", "zz", "zz", "zz", "zz"),
	)
}

func TestSinkLeavesAPageWithAMalformedChunk(t *testing.T) {
	t.Parallel()

	f := fixedSink(t)
	f.store.Script(func(context.Context, storetest.Update) (bool, error) {
		return true, unwatch.ErrMalformedChunk
	})

	kept, err := f.sink.Send(context.Background(), []unwatch.Delivery{deliveryOf(t, acme(), "one")})
	f.store.Script(nil)
	sendSizes(t, f, acme(), startedAt, 10)

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(len(kept), 0),
		it.Seq(chunksOf(f.store.Updates())).Equal("00", "01"),
	)
}

func TestSinkForgetsPagesBeyondTheMemoryCap(t *testing.T) {
	t.Parallel()

	f := sinkOf(t, unwatch.Config{Clock: fixedClock, MemoryCap: 2})
	sendSizes(t, f, acme(), startedAt, slices.Repeat([]int{100}, 10)...)

	sendSizes(t, f, globex(), startedAt, 100)
	sendSizes(t, f, tenant("initech"), startedAt, 100)
	sendSizes(t, f, acme(), startedAt, 100)

	it.Then(t).Should(
		it.Seq(chunksOf(f.store.Updates())).Equal(append(nineAndThenOne(), "00", "00", "00")...),
	)
}

// write is one drawn segment of a single writer.
type write struct {
	Tenant, Page uint8
	Size         uint16
	Fails        bool
}

func drawnDatabases() []unwatch.Database {
	return []unwatch.Database{acme(), globex(), tenant("initech")}
}

// written sends every write once and then resends what failed.
func written(t *testing.T, f fixture, writes []write) error {
	pending := []unwatch.Delivery{}
	for _, w := range writes {
		at := startedAt.Add(time.Duration(w.Page%3) * time.Hour)
		segment := make([]byte, 1+int(w.Size)%1200)
		delivery := unwatch.Delivery{Database: drawnDatabases()[w.Tenant%3], Slot: slotAt(t, at), Segment: segment}

		f.store.Script(nil)
		if w.Fails {
			f.store.Script(failing(w.Size%2 == 0))
		}
		kept, _ := f.sink.Send(context.Background(), []unwatch.Delivery{delivery})
		pending = append(pending, kept...)
	}

	f.store.Script(nil)
	_, err := f.sink.Send(context.Background(), pending)

	return err
}

func chunksStaySmall(store unwatch.Store, segments int) bool {
	found := 0
	for _, db := range drawnDatabases() {
		chunks, err := storedChunks(store, db)
		if err != nil {
			return false
		}
		for _, chunk := range chunks {
			held := 0
			for range chunk.Segments() {
				held++
			}
			if held > 1 && item.Size(db, chunk) > 1024 {
				return false
			}
			found += held
		}
	}

	return found == segments
}

func TestSinkKeepsEveryChunkOfOneWriterSmall(t *testing.T) {
	t.Parallel()

	property := func(writes []write) bool {
		f := fixedSink(t)

		return written(t, f, writes) == nil && chunksStaySmall(f.memory, len(writes))
	}
	drawn := &quick.Config{MaxCount: 200, Rand: rand.New(rand.NewSource(seed))}

	it.Then(t).Should(it.Nil(quick.Check(property, drawn)))
}
