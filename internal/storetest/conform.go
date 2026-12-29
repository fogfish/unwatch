//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package storetest

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/quick"
	"time"

	"github.com/fogfish/gold"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

// Tenant is the kind of the databases of the suite.
type Tenant struct{}

const (
	exampleExpiry = 1798624800
	writers       = 32
	propertySeed  = 20261229
)

// Conform runs the conformance suite of unwatch.Store. Each case is a subtest
// that opens an empty store, which has the default archives. The subtests run in
// parallel, so open must be safe for concurrent use.
func Conform(t *testing.T, open func(t *testing.T) unwatch.Store) {
	t.Helper()

	for name, check := range cases() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			check(t, open(t))
		})
	}

	t.Run("any appends and any range", func(t *testing.T) {
		t.Parallel()
		matchesModel(t, open)
	})
}

func cases() map[string]func(*testing.T, unwatch.Store) {
	return map[string]func(*testing.T, unwatch.Store){
		"sizes of the example item": keepsTheExampleItem,
		"same segment twice":        keepsOneSegment,
		"later expiry":              setsTheExpiry,
		"pages in key order":        yieldsInKeyOrder,
		"both ends included":        includesBothEnds,
		"nothing in range":          yieldsNothing,
		"one archive one database":  keepsApart,
		"caller stops early":        stopsAndReadsAnew,
		"bytes are not shared":      sharesNoBytes,
		"concurrent appends":        appendsConcurrently,
		"refused appends":           refusesAppends,
		"refused ranges":            refusesRanges,
		"cancelled context":         honoursCancellation,
	}
}

func exampleTime() time.Time {
	return time.Unix(1798448720, 0).UTC()
}

func tenant(name string) unwatch.Database {
	return unwatch.DB(gold.ToIRI[Tenant](name))
}

func archiveOf(id int) unwatch.Archive {
	config, err := unwatch.Config{}.Resolve()
	if err != nil {
		return unwatch.Archive{}
	}

	for _, archive := range config.Archives {
		if archive.ID == id {
			return archive
		}
	}

	return unwatch.Archive{}
}

func keyOf(t *testing.T, db unwatch.Database, archive unwatch.Archive, at time.Time, chunk int) unwatch.PageKey {
	t.Helper()

	slot, errSlot := archive.At(at)
	key, errKey := slot.Key(db, chunk)
	it.Then(t).Should(it.Nil(errSlot), it.Nil(errKey))

	return key
}

func exampleKey(t *testing.T) unwatch.PageKey {
	t.Helper()

	return keyOf(t, tenant("acme"), archiveOf(0), exampleTime(), 0)
}

func appendTo(t *testing.T, store unwatch.Store, key unwatch.PageKey, writer string, segment []byte) int {
	t.Helper()

	id, errID := unwatch.NewSegmentID(writer)
	size, err := store.Append(context.Background(), key, id, segment)
	it.Then(t).Should(it.Nil(errID), it.Nil(err))

	return size
}

func describe(chunk unwatch.Chunk) string {
	parts := []string{chunk.SortKey(), strconv.FormatInt(chunk.Expiry().Unix(), 10)}
	for id, segment := range chunk.Segments() {
		parts = append(parts, fmt.Sprintf("%s=%x", id, segment))
	}

	return strings.Join(parts, " ")
}

func stored(sortKey string, expiry int64, segments ...string) string {
	parts := []string{sortKey, strconv.FormatInt(expiry, 10)}
	for _, segment := range segments {
		id, content, _ := strings.Cut(segment, "=")
		parts = append(parts, fmt.Sprintf("%s=%x", id, content))
	}

	return strings.Join(parts, " ")
}

func drain(seq iter.Seq2[unwatch.Chunk, error]) (chunks []string, failures []error) {
	chunks, failures = []string{}, []error{}
	for chunk, err := range seq {
		if err != nil {
			failures = append(failures, err)
		}
		if err == nil || chunk.SortKey() != "" {
			chunks = append(chunks, describe(chunk))
		}
	}

	return chunks, failures
}

func read(store unwatch.Store, db unwatch.Database, archive int, from, to time.Time) ([]string, []error) {
	return drain(store.Range(context.Background(), db, archive, from, to))
}

func holds(t *testing.T, store unwatch.Store, from, to time.Time, want ...string) {
	t.Helper()

	chunks, failures := read(store, tenant("acme"), 0, from, to)
	it.Then(t).Should(
		it.Seq(failures).BeEmpty(),
		it.Seq(chunks).Equal(want...),
	)
}

// keepsTheExampleItem proves
// Scenario 1.2 from specs/005-dynamodb-store/spec.md and
// Scenario 1.3 from specs/005-dynamodb-store/spec.md
func keepsTheExampleItem(t *testing.T, store unwatch.Store) {
	a, b := strings.Repeat("a", 35), strings.Repeat("b", 35)

	first := appendTo(t, store, exampleKey(t), "4k9x02ma", []byte(a))
	second := appendTo(t, store, exampleKey(t), "b71qzz0e", []byte(b))

	it.Then(t).Should(it.Equal(first, 75), it.Equal(second, 118))
	holds(t, store, exampleTime(), exampleTime(),
		stored("00apgx00", exampleExpiry, "4k9x02ma="+a, "b71qzz0e="+b),
	)
}

// keepsOneSegment proves
// Scenario 1.4 from specs/005-dynamodb-store/spec.md
func keepsOneSegment(t *testing.T, store unwatch.Store) {
	segment := strings.Repeat("a", 35)

	first := appendTo(t, store, exampleKey(t), "4k9x02ma", []byte(segment))
	second := appendTo(t, store, exampleKey(t), "4k9x02ma", []byte(segment))

	it.Then(t).Should(it.Equal(first, 75), it.Equal(second, 75))
	holds(t, store, exampleTime(), exampleTime(),
		stored("00apgx00", exampleExpiry, "4k9x02ma="+segment),
	)
}

func setsTheExpiry(t *testing.T, store unwatch.Store) {
	longer := archiveOf(0)
	longer.Retention += 24 * time.Hour
	key := keyOf(t, tenant("acme"), longer, exampleTime(), 0)

	appendTo(t, store, exampleKey(t), "4k9x02ma", []byte("first"))
	appendTo(t, store, key, "b71qzz0e", []byte("second"))

	holds(t, store, exampleTime(), exampleTime(),
		stored("00apgx00", exampleExpiry+86400, "4k9x02ma=first", "b71qzz0e=second"),
	)
}

func appendAt(t *testing.T, store unwatch.Store, hours, chunk int, segment string) {
	t.Helper()

	at := exampleTime().Add(time.Duration(hours) * time.Hour)
	key := keyOf(t, tenant("acme"), archiveOf(0), at, chunk)
	appendTo(t, store, key, "4k9x02ma", []byte(segment))
}

// yieldsInKeyOrder proves
// Scenario 2.1 from specs/005-dynamodb-store/spec.md
func yieldsInKeyOrder(t *testing.T, store unwatch.Store) {
	appendAt(t, store, 2, 0, "e")
	appendAt(t, store, 0, 1295, "c")
	appendAt(t, store, 0, 0, "a")
	appendAt(t, store, 1, 0, "d")
	appendAt(t, store, 0, 1, "b\x00\xff")

	holds(t, store, exampleTime(), exampleTime().Add(2*time.Hour),
		stored("00apgx00", exampleExpiry, "4k9x02ma=a"),
		stored("00apgx01", exampleExpiry, "4k9x02ma=b\x00\xff"),
		stored("00apgxzz", exampleExpiry, "4k9x02ma=c"),
		stored("00apgy00", exampleExpiry+3600, "4k9x02ma=d"),
		stored("00apgz00", exampleExpiry+7200, "4k9x02ma=e"),
	)
}

// includesBothEnds proves
// Scenario 2.2 from specs/005-dynamodb-store/spec.md
func includesBothEnds(t *testing.T, store unwatch.Store) {
	for hours := -1; hours <= 3; hours++ {
		appendAt(t, store, hours, 0, "x")
	}

	startOfPage := time.Date(2026, time.December, 28, 11, 0, 0, 0, time.UTC)

	holds(t, store, exampleTime(), startOfPage,
		stored("00apgx00", exampleExpiry, "4k9x02ma=x"),
		stored("00apgy00", exampleExpiry+3600, "4k9x02ma=x"),
		stored("00apgz00", exampleExpiry+7200, "4k9x02ma=x"),
	)
}

// yieldsNothing proves
// Scenario 2.4 from specs/005-dynamodb-store/spec.md
func yieldsNothing(t *testing.T, store unwatch.Store) {
	appendAt(t, store, 0, 0, "x")
	later := exampleTime().Add(2 * time.Hour)

	holds(t, store, later, later.Add(time.Hour))
	holds(t, store, exampleTime().Add(time.Second), exampleTime())
	holds(t, store, later, exampleTime())
	holds(t, store, exampleTime(), exampleTime(), stored("00apgx00", exampleExpiry, "4k9x02ma=x"))
}

// keepsApart proves
// Scenario 2.5 from specs/005-dynamodb-store/spec.md
func keepsApart(t *testing.T, store unwatch.Store) {
	coarser := keyOf(t, tenant("acme"), archiveOf(1), exampleTime(), 0)
	other := keyOf(t, tenant("globex"), archiveOf(0), exampleTime(), 0)

	appendTo(t, store, exampleKey(t), "4k9x02ma", []byte("mine"))
	appendTo(t, store, coarser, "4k9x02ma", []byte("coarser"))
	appendTo(t, store, other, "4k9x02ma", []byte("other"))

	holds(t, store, exampleTime(), exampleTime(), stored("00apgx00", exampleExpiry, "4k9x02ma=mine"))
}

// stopsAndReadsAnew proves
// Scenario 2.7 from specs/005-dynamodb-store/spec.md
func stopsAndReadsAnew(t *testing.T, store unwatch.Store) {
	for chunk := range 3 {
		appendAt(t, store, 0, chunk, "x")
	}

	seq := store.Range(context.Background(), tenant("acme"), 0, exampleTime(), exampleTime())
	seen := 0
	for range seq {
		seen++
		break
	}

	before, errBefore := drain(seq)
	appendAt(t, store, 0, 3, "x")
	after, errAfter := drain(seq)

	it.Then(t).Should(it.Equal(seen, 1), it.Equal(len(before), 3), it.Equal(len(after), 4))
	it.Then(t).Should(it.Seq(errBefore).BeEmpty(), it.Seq(errAfter).BeEmpty())
}

func overwrite(seq iter.Seq2[unwatch.Chunk, error]) {
	for chunk := range seq {
		for _, segment := range chunk.Segments() {
			copy(segment, "overwritten")
		}
	}
}

// sharesNoBytes proves
// Scenario 3.4 from specs/005-dynamodb-store/spec.md
func sharesNoBytes(t *testing.T, store unwatch.Store) {
	segment := []byte("payload")
	appendTo(t, store, exampleKey(t), "4k9x02ma", segment)
	copy(segment, "changed")

	overwrite(store.Range(context.Background(), tenant("acme"), 0, exampleTime(), exampleTime()))

	holds(t, store, exampleTime(), exampleTime(),
		stored("00apgx00", exampleExpiry, "4k9x02ma=payload"),
	)
}

// appendsConcurrently proves
// Scenario 3.3 from specs/005-dynamodb-store/spec.md
func appendsConcurrently(t *testing.T, store unwatch.Store) {
	key := exampleKey(t)
	segments := make([]string, writers)

	var group sync.WaitGroup
	for writer := range writers {
		name := fmt.Sprintf("seg%05d", writer)
		segments[writer] = name + "=" + name
		group.Go(func() { appendTo(t, store, key, name, []byte(name)) })
	}
	group.Wait()

	holds(t, store, exampleTime(), exampleTime(), stored("00apgx00", exampleExpiry, segments...))
}

func refusesAppends(t *testing.T, store unwatch.Store) {
	key := exampleKey(t)
	id, errID := unwatch.NewSegmentID("4k9x02ma")
	it.Then(t).Should(it.Nil(errID))

	for _, c := range []struct {
		key     unwatch.PageKey
		id      unwatch.SegmentID
		segment []byte
		want    error
	}{
		{unwatch.PageKey{}, id, []byte("x"), unwatch.ErrInvalidKey},
		{key, unwatch.SegmentID{}, []byte("x"), unwatch.ErrInvalidKey},
		{key, id, nil, unwatch.ErrMalformedSegment},
	} {
		size, err := store.Append(context.Background(), c.key, c.id, c.segment)
		it.Then(t).Should(it.True(errors.Is(err, c.want)), it.Equal(size, 0))
	}

	holds(t, store, exampleTime(), exampleTime())
}

func failsOnce(t *testing.T, seq iter.Seq2[unwatch.Chunk, error], want error) {
	t.Helper()

	chunks, failures := drain(seq)
	it.Then(t).Should(
		it.Seq(chunks).BeEmpty(),
		it.True(len(failures) == 1 && errors.Is(failures[0], want)),
	)
}

func refusesRanges(t *testing.T, store unwatch.Store) {
	before := time.Unix(-1, 0)

	for _, c := range []struct {
		db      unwatch.Database
		archive int
		from    time.Time
		want    error
	}{
		{unwatch.Database{}, 0, exampleTime(), unwatch.ErrInvalidKey},
		{tenant("acme"), 7, exampleTime(), unwatch.ErrInvalidConfig},
		{tenant("acme"), 0, before, unwatch.ErrOutOfRange},
	} {
		failsOnce(t, store.Range(context.Background(), c.db, c.archive, c.from, exampleTime()), c.want)
	}
}

func honoursCancellation(t *testing.T, store unwatch.Store) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	id, errID := unwatch.NewSegmentID("4k9x02ma")
	size, err := store.Append(ctx, exampleKey(t), id, []byte("x"))

	it.Then(t).Should(
		it.Nil(errID),
		it.True(errors.Is(err, context.Canceled)),
		it.Equal(size, 0),
	)
	failsOnce(t, store.Range(ctx, tenant("acme"), 0, exampleTime(), exampleTime()), context.Canceled)
}

type attempt struct{ Tenant, Archive, Offset, Chunk, Writer, Fill uint8 }

type query struct{ Tenant, Archive, From, To uint8 }

type row struct {
	db       unwatch.Database
	archive  int
	page     int64
	sortKey  string
	expiry   int64
	segments map[string]string
}

type place struct {
	db      unwatch.Database
	sortKey string
}

type model map[place]row

func tenantOf(pick uint8) unwatch.Database {
	return tenant([]string{"acme", "globex"}[int(pick)%2])
}

func momentOf(offset uint8) time.Time {
	return exampleTime().Add(time.Duration(offset) * 23 * time.Minute)
}

func (m model) append(t *testing.T, store unwatch.Store, a attempt) {
	t.Helper()

	db, archive := tenantOf(a.Tenant), archiveOf(int(a.Archive)%3)
	chunk, writer := int(a.Chunk)%4, fmt.Sprintf("writer%02d", a.Writer%3)
	segment := []byte{a.Fill, a.Writer}
	appendTo(t, store, keyOf(t, db, archive, momentOf(a.Offset), chunk), writer, segment)

	slot, errSlot := archive.At(momentOf(a.Offset))
	sortKey, errKey := slot.SortKey(chunk)
	it.Then(t).Should(it.Nil(errSlot), it.Nil(errKey))

	at := place{db: db, sortKey: sortKey}
	entry, exists := m[at]
	if !exists {
		entry = row{db: db, archive: archive.ID, page: slot.Page(), sortKey: sortKey, segments: map[string]string{}}
	}
	entry.expiry, entry.segments[writer] = slot.Expiry().Unix(), string(segment)
	m[at] = entry
}

func (r row) describe() string {
	segments := make([]string, 0, len(r.segments))
	for writer, segment := range r.segments {
		segments = append(segments, writer+"="+segment)
	}
	slices.Sort(segments)

	return stored(r.sortKey, r.expiry, segments...)
}

func (m model) expected(t *testing.T, q query) []string {
	t.Helper()

	db, archive := tenantOf(q.Tenant), archiveOf(int(q.Archive)%3)
	first, errFirst := archive.At(momentOf(q.From))
	last, errLast := archive.At(momentOf(q.To))
	it.Then(t).Should(it.Nil(errFirst), it.Nil(errLast))

	list := []string{}
	for _, r := range m {
		inPages := first.Page() <= r.page && r.page <= last.Page()
		if q.From <= q.To && r.db == db && r.archive == archive.ID && inPages {
			list = append(list, r.describe())
		}
	}
	slices.Sort(list)

	return list
}

// matchesModel checks that any appends and any range give the chunks of a simple
// model.
func matchesModel(t *testing.T, open func(t *testing.T) unwatch.Store) {
	property := func(attempts []attempt, q query) bool {
		store, m := open(t), model{}
		for _, a := range attempts {
			m.append(t, store, a)
		}

		chunks, failures := read(store, tenantOf(q.Tenant), int(q.Archive)%3, momentOf(q.From), momentOf(q.To))

		return len(failures) == 0 && slices.Equal(chunks, m.expected(t, q))
	}

	config := &quick.Config{MaxCount: 100, Rand: rand.New(rand.NewSource(propertySeed))}
	it.Then(t).Should(it.Nil(quick.Check(property, config)))
}
