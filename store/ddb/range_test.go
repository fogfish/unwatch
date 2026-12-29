//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package ddb_test

import (
	"context"
	stderrors "errors"
	"fmt"
	"iter"
	"math/rand"
	"slices"
	"strings"
	"testing"
	"testing/quick"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/store/ddb"
)

const rangeSeed = 20261229

func describe(chunk unwatch.Chunk) string {
	parts := []string{chunk.SortKey()}
	for id, segment := range chunk.Segments() {
		parts = append(parts, fmt.Sprintf("%s=%s", id, segment))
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

func ranged(store *ddb.Store, from, to time.Time) iter.Seq2[unwatch.Chunk, error] {
	return store.Range(context.Background(), acme(), 0, from, to)
}

func queries(client *stub) []*dynamodb.QueryInput {
	list := []*dynamodb.QueryInput{}
	for _, request := range client.requests() {
		if input, ok := request.(*dynamodb.QueryInput); ok {
			list = append(list, input)
		}
	}

	return list
}

func filled(t *testing.T, client *stub, places ...[2]int) *ddb.Store {
	t.Helper()

	store := opened(t, client)
	for _, place := range places {
		appended(t, store, keyAt(t, place[0], place[1]), "4k9x02ma", fmt.Sprintf("%d.%d", place[0], place[1]))
	}
	client.reset()

	return store
}

// Scenario 2.1 from specs/005-dynamodb-store/spec.md
func TestRangeOverResultPages(t *testing.T) {
	t.Parallel()

	client := newStub()
	client.cut = 2
	store := filled(t, client, [2]int{1, 0}, [2]int{0, 2}, [2]int{0, 0}, [2]int{2, 0}, [2]int{0, 1})

	chunks, failures := drain(ranged(store, exampleTime(), exampleTime().Add(2*time.Hour)))

	it.Then(t).Should(
		it.Seq(failures).BeEmpty(),
		it.Seq(chunks).Equal(
			"00apgx00 4k9x02ma=0.0",
			"00apgx01 4k9x02ma=0.1",
			"00apgx02 4k9x02ma=0.2",
			"00apgy00 4k9x02ma=1.0",
			"00apgz00 4k9x02ma=2.0",
		),
		it.Equal(len(queries(client)), 3),
	)
}

// Scenario 2.3 from specs/005-dynamodb-store/spec.md
func TestRangeEndsAfterTo(t *testing.T) {
	t.Parallel()

	client := newStub()
	client.cut = 2
	store := filled(t, client, [2]int{0, 0}, [2]int{1, 0}, [2]int{2, 0})

	chunks, failures := drain(ranged(store, exampleTime(), exampleTime()))

	it.Then(t).Should(
		it.Seq(failures).BeEmpty(),
		it.Seq(chunks).Equal("00apgx00 4k9x02ma=0.0"),
		it.Equal(len(queries(client)), 1),
	)
}

// Scenario 2.6 from specs/005-dynamodb-store/spec.md
func TestRangeWithAFailingClient(t *testing.T) {
	t.Parallel()

	cause := stderrors.New("service unavailable")
	client := newStub()
	client.cut = 1
	store := filled(t, client, [2]int{0, 0}, [2]int{0, 1}, [2]int{0, 2})
	appended(t, store, keyAt(t, 0, 0), "4k9x02ma", "secret")
	client.reset()
	client.fail(2, cause)

	chunks, failures := drain(ranged(store, exampleTime(), exampleTime()))

	it.Then(t).Must(it.True(len(failures) == 1 && stderrors.Is(failures[0], cause)))
	it.Then(t).Should(
		it.Seq(chunks).Equal("00apgx00 4k9x02ma=secret"),
		it.True(!discloses(failures[0])),
		it.Equal(len(queries(client)), 2),
	)
}

// Scenario 2.7 from specs/005-dynamodb-store/spec.md
func TestRangeStopsWithTheCaller(t *testing.T) {
	t.Parallel()

	client := newStub()
	client.cut = 1
	store := filled(t, client, [2]int{0, 0}, [2]int{0, 1}, [2]int{0, 2})

	seen := 0
	for range ranged(store, exampleTime(), exampleTime()) {
		seen++
		break
	}

	it.Then(t).Should(
		it.Equal(seen, 1),
		it.Equal(len(queries(client)), 1),
	)
}

func TestRangeFirstQuery(t *testing.T) {
	t.Parallel()

	client := newStub()
	drain(ranged(opened(t, client), exampleTime(), exampleTime()))
	sent := queries(client)

	it.Then(t).Must(it.Equal(len(sent), 1))
	for _, input := range sent {
		it.Then(t).Should(
			it.Seq(showAll(input.ExpressionAttributeValues)).Equal(":__prefix__=S:tenant:acme", ":__suffix__=S:0"),
			it.Seq(showAll(input.ExclusiveStartKey)).Equal("prefix=S:tenant:acme", "suffix=S:00apgx"),
			it.True(input.Limit != nil && *input.Limit == 100),
			it.True(input.ConsistentRead == nil || !*input.ConsistentRead),
		)
	}
}

func TestRangeSendsNoRequest(t *testing.T) {
	t.Parallel()

	done, cancel := context.WithCancel(context.Background())
	cancel()

	client := newStub()
	store := opened(t, client)
	empty := ranged(store, exampleTime().Add(time.Hour), exampleTime())
	unknown := store.Range(context.Background(), acme(), 7, exampleTime(), exampleTime())
	cancelled := store.Range(done, acme(), 0, exampleTime(), exampleTime())

	_, noFailure := drain(empty)
	_, wrongArchive := drain(unknown)
	_, stopped := drain(cancelled)

	it.Then(t).Should(
		it.Seq(noFailure).BeEmpty(),
		it.True(len(wrongArchive) == 1 && stderrors.Is(wrongArchive[0], unwatch.ErrInvalidConfig)),
		it.True(len(stopped) == 1 && stderrors.Is(stopped[0], context.Canceled)),
		it.Equal(len(client.requests()), 0),
	)
}

func TestRangeOfAStoreThatNewDidNotMake(t *testing.T) {
	t.Parallel()

	for _, archive := range []int{0, 35} {
		store := &ddb.Store{}
		chunks, failures := drain(store.Range(context.Background(), acme(), archive, exampleTime(), exampleTime()))

		it.Then(t).Should(
			it.Seq(chunks).BeEmpty(),
			it.True(len(failures) == 1 && stderrors.Is(failures[0], unwatch.ErrInvalidConfig)),
		)
	}
}

type answering struct {
	*stub
	items []attributes
}

func (client answering) Query(context.Context, *dynamodb.QueryInput, ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
	return &dynamodb.QueryOutput{Items: client.items, Count: int32(len(client.items))}, nil
}

func TestRangeOfAnItemOfAnotherDatabase(t *testing.T) {
	t.Parallel()

	client := answering{stub: newStub(), items: []attributes{
		foreignItem("00apgx00", attributes{"prefix": attrS("tenant:globex")}),
	}}
	store, errNew := ddb.New(client, "unwatch", unwatch.Config{})
	it.Then(t).Must(it.Nil(errNew))

	chunks, failures := drain(ranged(store, exampleTime(), exampleTime()))

	it.Then(t).Should(it.Seq(chunks).BeEmpty())
	it.Then(t).Must(it.True(len(failures) == 1 && stderrors.Is(failures[0], unwatch.ErrMalformedChunk)))
	for _, err := range failures {
		it.Then(t).Should(
			it.String(err.Error()).Contain("00apgx00"),
			it.True(!strings.Contains(err.Error(), "globex")),
			it.True(!strings.Contains(err.Error(), "acme")),
			it.True(!strings.Contains(err.Error(), "secret")),
		)
	}
}

func TestRangeForAnySplitIntoResultPages(t *testing.T) {
	t.Parallel()

	property := func(picks []uint8, cut uint8) bool {
		client := newStub()
		places := [][2]int{}
		for _, pick := range picks {
			places = append(places, [2]int{int(pick) % 3, int(pick/3) % 5})
		}
		store := filled(t, client, places...)

		whole, errWhole := drain(ranged(store, exampleTime(), exampleTime().Add(2*time.Hour)))
		client.cut = 1 + int(cut)%5
		split, errSplit := drain(ranged(store, exampleTime(), exampleTime().Add(2*time.Hour)))
		slices.SortFunc(places, func(a, b [2]int) int { return slices.Compare(a[:], b[:]) })

		return len(errWhole)+len(errSplit) == 0 &&
			len(whole) == len(slices.Compact(places)) && slices.Equal(whole, split)
	}

	config := &quick.Config{MaxCount: 100, Rand: rand.New(rand.NewSource(rangeSeed))}

	it.Then(t).Should(it.Nil(quick.Check(property, config)))
}

func foreignItem(sortKey string, change attributes, without ...string) attributes {
	item := attributes{
		"prefix":   attrS("tenant:acme"),
		"suffix":   attrS(sortKey),
		"t":        attrN("1798624800"),
		"4k9x02ma": attrB("secret"),
	}
	for name, value := range change {
		item[name] = value
	}
	for _, name := range without {
		delete(item, name)
	}

	return item
}

func foreignItems() map[string]attributes {
	return map[string]attributes{
		"damaged sort key":   foreignItem("00apgx0~", nil),
		"no expiry":          foreignItem("00apgx01", nil, "t"),
		"expiry as text":     foreignItem("00apgx01", attributes{"t": attrS("1798624800")}),
		"expiry not whole":   foreignItem("00apgx01", attributes{"t": attrN("1.5")}),
		"expiry too large":   foreignItem("00apgx01", attributes{"t": attrN("9223372036854775808")}),
		"text attribute":     foreignItem("00apgx01", attributes{"b71qzz0e": attrS("secret")}),
		"name that is no id": foreignItem("00apgx01", attributes{"Note": attrB("secret")}),
		"empty segment":      foreignItem("00apgx01", attributes{"b71qzz0e": attrB("")}),
		"no segment":         foreignItem("00apgx01", nil, "4k9x02ma"),
	}
}

func refusesForeignItem(t *testing.T, item attributes) {
	t.Helper()

	client := newStub()
	client.put(foreignItem("00apgx00", nil))
	client.put(item)
	client.put(foreignItem("00apgxzz", nil))

	chunks, failures := drain(ranged(opened(t, client), exampleTime(), exampleTime()))

	it.Then(t).Should(it.Seq(chunks).Equal("00apgx00 4k9x02ma=secret"))
	it.Then(t).Must(it.True(len(failures) == 1 && stderrors.Is(failures[0], unwatch.ErrMalformedChunk)))
	for _, err := range failures {
		it.Then(t).Should(
			it.String(err.Error()).Contain(textOf(item["suffix"])),
			it.True(!strings.Contains(err.Error(), "acme")),
			it.True(!strings.Contains(err.Error(), "secret")),
		)
	}
}

func TestRangeOfAForeignItem(t *testing.T) {
	t.Parallel()

	for name, item := range foreignItems() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			refusesForeignItem(t, item)
		})
	}
}

func TestRangeIgnoresAForeignItemAfterTo(t *testing.T) {
	t.Parallel()

	client := newStub()
	client.put(foreignItem("00apgx00", nil))
	client.put(foreignItem("00apgy00", nil, "t"))

	chunks, failures := drain(ranged(opened(t, client), exampleTime(), exampleTime()))

	it.Then(t).Should(
		it.Seq(failures).BeEmpty(),
		it.Seq(chunks).Equal("00apgx00 4k9x02ma=secret"),
	)
}
