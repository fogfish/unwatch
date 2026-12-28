//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"cmp"
	stderrors "errors"
	"slices"
	"strings"
	"testing"
	"testing/quick"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

const (
	day   = 24 * time.Hour
	pages = 60466176
)

var exampleTime = time.Unix(1798448720, 0).UTC()

func finest() unwatch.Archive {
	return unwatch.Archive{ID: 0, Step: time.Minute, Page: time.Hour, Retention: 2 * day}
}

func defaultArchives() []unwatch.Archive {
	return []unwatch.Archive{
		finest(),
		{ID: 1, Step: 15 * time.Minute, Page: 4 * time.Hour, Retention: 32 * day},
		{ID: 2, Step: 4 * time.Hour, Page: day, Retention: 400 * day},
	}
}

func seconds(span time.Duration) int64 {
	return int64(span / time.Second)
}

func sortKeyAt(archive unwatch.Archive, at time.Time, chunk int) (string, error) {
	slot, err := archive.At(at)
	if err != nil {
		return "", err
	}

	return slot.SortKey(chunk)
}

func sortKeys(slot unwatch.Slot, chunks ...int) ([]string, error) {
	keys := make([]string, 0, len(chunks))
	for _, chunk := range chunks {
		key, err := slot.SortKey(chunk)
		if err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}

	return keys, nil
}

type published struct {
	page, row int64
	key       string
}

func publishedKeys() map[int]published {
	return map[int]published{
		0: {499569, 5, "00apgx00"},
		1: {124892, 4, "102od800"},
		2: {20815, 2, "200g2700"},
	}
}

// Scenario 1.1 from specs/004-configuration-and-page-keys/spec.md
func TestSlotPublishedKeys(t *testing.T) {
	t.Parallel()

	for _, archive := range defaultArchives() {
		want := publishedKeys()[archive.ID]
		slot, err := archive.At(exampleTime)
		key, errKey := slot.SortKey(0)

		it.Then(t).Should(
			it.Nil(err),
			it.Nil(errKey),
			it.Equal(slot.Page(), want.page),
			it.Equal(slot.Row(), want.row),
			it.Equal(key, want.key),
		)
	}
}

// Scenario 1.2 from specs/004-configuration-and-page-keys/spec.md
func TestSlotPublishedExpiry(t *testing.T) {
	t.Parallel()

	slot, err := finest().At(exampleTime)

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(slot.Expiry().Unix(), int64(1798624800)),
		it.Equal(slot.Expiry(), time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)),
		it.Equal(slot.Expiry().Location(), time.UTC),
	)
}

type drawn struct {
	first, second uint64
	nanos         uint32
	near          bool
}

func (d drawn) instants(span int64) (time.Time, time.Time) {
	limit := pages * span
	first := int64(d.first % uint64(limit))
	second := int64(d.second % uint64(limit))
	if d.near {
		offset := int64(d.second%uint64(4*span+1)) - 2*span
		second = min(max(first+offset, 0), limit-1)
	}
	nanos := int64(d.nanos % uint32(time.Second))

	return time.Unix(first, nanos), time.Unix(second, int64(time.Second)-1-nanos)
}

func keysOrderAsPages(archive unwatch.Archive, first, second time.Time) bool {
	span := seconds(archive.Page)
	left, errLeft := sortKeyAt(archive, first, 0)
	right, errRight := sortKeyAt(archive, second, 0)
	order := cmp.Compare(first.Unix()/span, second.Unix()/span)

	return errLeft == nil && errRight == nil &&
		strings.Compare(left, right) == order &&
		(left == right) == (order == 0)
}

// Scenario 1.3 from specs/004-configuration-and-page-keys/spec.md
func TestSlotKeysOrderAsPages(t *testing.T) {
	t.Parallel()

	for _, archive := range defaultArchives() {
		samePage := map[bool]int{}
		span := seconds(archive.Page)
		err := quick.Check(func(first, second uint64, nanos uint32, near bool) bool {
			left, right := drawn{first, second, nanos, near}.instants(span)
			samePage[left.Unix()/span == right.Unix()/span]++

			return keysOrderAsPages(archive, left, right)
		}, quickly())

		it.Then(t).Should(
			it.Nil(err),
			it.Greater(samePage[true], 0),
			it.Greater(samePage[false], 0),
		)
	}
}

// Scenario 1.4 from specs/004-configuration-and-page-keys/spec.md
func TestSlotKeysOrderAsChunks(t *testing.T) {
	t.Parallel()

	slot, errSlot := finest().At(exampleTime)
	keys, errKeys := sortKeys(slot, 0, 1, 35, 36, 1295)
	following, errNext := sortKeyAt(finest(), exampleTime.Add(time.Hour), 0)

	it.Then(t).Should(
		it.Nil(errSlot),
		it.Nil(errKeys),
		it.Nil(errNext),
		it.Seq(keys).Equal("00apgx00", "00apgx01", "00apgx0z", "00apgx10", "00apgxzz"),
		it.True(slices.IsSorted(keys)),
		it.Equal(following, "00apgy00"),
	)
	for _, key := range keys {
		it.Then(t).Should(
			it.Less(key, following),
		)
	}
}

func pageEdges(t *testing.T, archive unwatch.Archive) {
	t.Helper()

	span := seconds(archive.Page)
	start := time.Unix(exampleTime.Unix()/span*span, 0)
	first, errFirst := archive.At(start)
	last, errLast := archive.At(start.Add(archive.Page - 1))
	next, errNext := archive.At(start.Add(archive.Page))

	it.Then(t).Should(
		it.Nil(errFirst),
		it.Nil(errLast),
		it.Nil(errNext),
		it.Equal(first.Page(), start.Unix()/span),
		it.Equal(last.Page(), first.Page()),
		it.Equal(next.Page(), first.Page()+1),
		it.Equal(first.Row(), 0),
		it.Equal(last.Row(), int64(archive.Page/archive.Step)-1),
		it.Equal(next.Row(), 0),
		it.Equal(first.Expiry().Unix(), start.Unix()+span+seconds(archive.Retention)),
		it.Equal(last.Expiry(), first.Expiry()),
	)
}

// Scenario 1.5 from specs/004-configuration-and-page-keys/spec.md
func TestSlotPageEdges(t *testing.T) {
	t.Parallel()

	for _, archive := range defaultArchives() {
		pageEdges(t, archive)
	}
}

// Scenario 1.6 from specs/004-configuration-and-page-keys/spec.md
func TestSlotIgnoresTimeZone(t *testing.T) {
	t.Parallel()

	local := exampleTime.In(time.FixedZone("UTC+05:30", 19800))
	utc, errUTC := finest().At(exampleTime)
	zoned, errZoned := finest().At(local)
	key, errKey := zoned.SortKey(0)

	it.Then(t).Should(
		it.Nil(errUTC),
		it.Nil(errZoned),
		it.Nil(errKey),
		it.Equal(zoned, utc),
		it.Equal(key, "00apgx00"),
	)
}

func holdsFirstAndLastPage(t *testing.T) {
	t.Helper()

	first, errFirst := finest().At(time.Unix(0, 0))
	last, errLast := finest().At(time.Unix(pages*3600-1, 0))

	it.Then(t).Should(
		it.Nil(errFirst),
		it.Nil(errLast),
		it.Equal(first.Page(), 0),
		it.Equal(last.Page(), pages-1),
	)
}

func TestSlotTimeRange(t *testing.T) {
	t.Parallel()

	holdsFirstAndLastPage(t)
	for _, at := range []time.Time{
		time.Date(1969, 12, 31, 23, 59, 59, 999999999, time.UTC),
		{},
		time.Unix(pages*3600, 0),
	} {
		slot, err := finest().At(at)

		it.Then(t).Should(
			it.True(stderrors.Is(err, unwatch.ErrOutOfRange)),
			it.Equal(slot, unwatch.Slot{}),
		)
	}
}

func holdsZeroSlot(t *testing.T) {
	t.Helper()

	var zero unwatch.Slot
	key, err := zero.SortKey(0)

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(key, "00000000"),
		it.Equal(zero.Page(), 0),
		it.Equal(zero.Row(), 0),
	)
}

func TestSlotChunkRange(t *testing.T) {
	t.Parallel()

	holdsZeroSlot(t)
	slot, errSlot := finest().At(exampleTime)
	it.Then(t).Should(it.Nil(errSlot))

	for _, chunk := range []int{-1, 1296} {
		key, err := slot.SortKey(chunk)

		it.Then(t).Should(
			it.True(stderrors.Is(err, unwatch.ErrOutOfRange)),
			it.Equal(key, ""),
		)
	}
}

func unusableArchives() []unwatch.Archive {
	return []unwatch.Archive{
		{},
		{ID: -1, Step: time.Minute, Page: time.Hour, Retention: day},
		{ID: 36, Step: time.Minute, Page: time.Hour, Retention: day},
		{Step: 0, Page: time.Hour, Retention: day},
		{Step: 500 * time.Millisecond, Page: time.Hour, Retention: day},
		{Step: time.Second, Page: 30 * time.Second, Retention: day},
		{Step: time.Minute, Page: time.Hour, Retention: 0},
		{Step: 7 * time.Minute, Page: time.Hour, Retention: day},
	}
}

func TestSlotRefusesInvalidArchive(t *testing.T) {
	t.Parallel()

	for _, archive := range unusableArchives() {
		slot, err := archive.At(exampleTime)

		it.Then(t).Should(
			it.True(stderrors.Is(err, unwatch.ErrInvalidConfig)),
			it.Equal(slot, unwatch.Slot{}),
		)
	}

	highest := unwatch.Archive{ID: 35, Step: time.Minute, Page: time.Hour, Retention: day}
	key, err := sortKeyAt(highest, exampleTime, 0)

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(key, "z0apgx00"),
	)
}
