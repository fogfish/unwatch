//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"context"
	"encoding/binary"
	"hash/crc32"
	"slices"
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

// checkOf is the check of a payload with the given body.
func checkOf(body []byte) []byte {
	return binary.BigEndian.AppendUint32(nil, crc32.ChecksumIEEE(body))
}

// sealed returns a copy of the body with its check appended.
func sealed(body []byte) []byte {
	return append(slices.Clone(body), checkOf(body)...)
}

// validPayload holds one row at 09:05 with errors 1.
func validPayload() []byte {
	return sealed(bytesOf("01 3c 01 81 bd a5 0e 01 04 01"))
}

// refusing records an own sample, absorbs each bad payload and then a valid
// one, and asserts that only the bad ones were dropped.
func refusing(t *testing.T, config unwatch.Config, bad ...[]byte) {
	t.Helper()

	f := recording(t, config)
	f.recorder.Record(bound(acme()), requests.Add(1))
	for _, payload := range bad {
		f.recorder.Absorb(acme(), payload)
	}
	own := flushedInto(t, f, acme())
	f.recorder.Absorb(acme(), validPayload())

	it.Then(t).Should(
		it.Seq(own).Equal("tenant:acme 09:05 1 1 0 0"),
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:05 1 1 0 0", "tenant:acme 09:05 2 1 0 0"),
		it.Equal(f.recorder.Drops(), unwatch.Drops{Refused: uint64(len(bad))}),
	)
}

// Scenario 4.1 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbRefusesEveryCutAndChangedByte(t *testing.T) {
	t.Parallel()

	payload := sealed(exampleBody())

	refusing(t, unwatch.Config{}, slices.Concat(prefixes(payload)[1:], changes(payload))...)
}

// Scenario 4.2 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbRefusesAnUnknownVersion(t *testing.T) {
	t.Parallel()

	refusing(t, unwatch.Config{}, sealed(bytesOf("02 3c 01 81 bd a5 0e 01 02 01")))
}

// Scenario 4.3 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbRefusesAnUnknownStream(t *testing.T) {
	t.Parallel()

	schema, err := unwatch.NewSchema(requests, errors, latency, storage, calls, unlisted)
	it.Then(t).Must(it.Nil(err))
	source := carrying(t, schema, unwatch.Config{}, &testClock{at: exampleTime})
	source.Record(context.Background(), requests.Add(1), unlisted.Add(1))

	refusing(t, unwatch.Config{}, source.Drain())
}

// Scenario 4.4 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbRefusesAPayloadAboveItsLimit(t *testing.T) {
	t.Parallel()

	payload := validPayload()
	small := recording(t, unwatch.Config{PayloadLimit: len(payload) - 1})
	exact := recording(t, unwatch.Config{PayloadLimit: len(payload)})
	for _, f := range []fixture{small, exact} {
		f.recorder.Record(bound(acme()), requests.Add(1))
		f.recorder.Absorb(acme(), payload)
	}

	it.Then(t).Should(
		it.Equal(small.recorder.Drops(), unwatch.Drops{Refused: 1}),
		it.Seq(flushedInto(t, small, acme())).Equal("tenant:acme 09:05 1 1 0 0"),
		it.Equal(exact.recorder.Drops(), unwatch.Drops{}),
		it.Seq(flushedInto(t, exact, acme())).Equal("tenant:acme 09:05 1 1 0 0", "tenant:acme 09:05 2 1 0 0"),
	)
}

// Scenario 4.5 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbRefusesAnotherIntervalLength(t *testing.T) {
	t.Parallel()

	half := unwatch.Archive{ID: 0, Step: 30 * time.Second, Page: time.Hour, Retention: 2 * day}
	source := isolated(t, unwatch.Config{Archives: []unwatch.Archive{half}}, &testClock{at: exampleTime})
	source.Record(context.Background(), requests.Add(1))

	refusing(t, unwatch.Config{}, source.Drain())
}

// Scenario 4.6 from specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbRefusesRandomBytes(t *testing.T) {
	t.Parallel()

	inputs := slices.DeleteFunc(noise(), func(data []byte) bool { return len(data) == 0 })

	refusing(t, unwatch.Config{}, inputs...)
}

func brokenPayloads() []refusedInput {
	return []refusedInput{
		{"header without rows", "01 3c 00"},
		{"more rows announced than follow", "01 3c 02 81 bd a5 0e 01 02 01"},
		{"byte before the check", "01 3c 01 81 bd a5 0e 01 02 01 00"},
		{"second row with offset zero", "01 3c 02 81 bd a5 0e 01 02 01 00 01 02 01"},
		{"row without cells", "01 3c 01 81 bd a5 0e 00"},
		{"version not in its shortest form", "81 00 3c 01 81 bd a5 0e 01 02 01"},
	}
}

// Edge case of a payload that no drain writes, from
// specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbRefusesWhatNoDrainWrites(t *testing.T) {
	t.Parallel()

	for _, input := range brokenPayloads() {
		t.Run(input.name, func(t *testing.T) {
			t.Parallel()

			refusing(t, unwatch.Config{}, sealed(bytesOf(input.segment)))
		})
	}
}

// Edge case of a payload without room for its check, from
// specs/010-carrier-payload-drain-and-absorb/data-model.md
func TestAbsorbRefusesAPayloadWithoutItsCheck(t *testing.T) {
	t.Parallel()

	refusing(t, unwatch.Config{}, bytesOf("01"), bytesOf("01 3c 01 81"))
}

// Edge case of a time without a page, from
// specs/010-carrier-payload-drain-and-absorb/spec.md
func TestAbsorbRefusesARowWithoutAPage(t *testing.T) {
	t.Parallel()

	short := unwatch.Archive{ID: 0, Step: time.Minute, Page: time.Minute, Retention: 2 * day}
	f := recording(t, unwatch.Config{Archives: []unwatch.Archive{short}})
	f.recorder.Record(bound(acme()), requests.Add(1))

	f.recorder.Absorb(acme(), sealed(bytesOf("01 3c 01 80 80 80 20 01 02 01")))
	own := f.recorder.Flush(context.Background())
	f.recorder.Absorb(acme(), validPayload())

	it.Then(t).Should(
		it.Nil(own),
		it.Nil(f.recorder.Flush(context.Background())),
		it.Equal(f.recorder.Drops(), unwatch.Drops{Refused: 1}),
		it.Equal(len(f.store.Updates()), 2),
	)
}

// Edge case of a bad payload without a database, from
// specs/010-carrier-payload-drain-and-absorb/spec.md
func TestRefusedPayloadWithoutADatabaseCountsOnce(t *testing.T) {
	t.Parallel()

	f := recording(t, unwatch.Config{})
	f.recorder.Record(bound(acme()), requests.Add(1))

	f.recorder.Absorb(unwatch.Database{}, bytesOf("02"))
	f.recorder.Absorb(acme(), validPayload())

	it.Then(t).Should(
		it.Equal(f.recorder.Drops(), unwatch.Drops{Refused: 1}),
		it.Seq(flushedInto(t, f, acme())).Equal("tenant:acme 09:05 1 1 0 0", "tenant:acme 09:05 2 1 0 0"),
	)
}

// Edge case of the zero Recorder, from
// specs/010-carrier-payload-drain-and-absorb/spec.md
func TestZeroRecorderRefusesAPayload(t *testing.T) {
	t.Parallel()

	var recorder unwatch.Recorder

	recorder.Absorb(acme(), nil)
	recorder.Absorb(acme(), []byte{})
	empty := recorder.Drops()
	recorder.Absorb(acme(), validPayload())

	it.Then(t).Should(
		it.Equal(empty, unwatch.Drops{}),
		it.Equal(recorder.Drops(), unwatch.Drops{Refused: 1}),
	)
}
