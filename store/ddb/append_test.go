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
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/fogfish/gold"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/store/ddb"
)

type Tenant struct{}

func acme() unwatch.Database {
	return unwatch.DB(gold.ToIRI[Tenant]("acme"))
}

func exampleTime() time.Time {
	return time.Unix(1798448720, 0).UTC()
}

func finest() unwatch.Archive {
	return unwatch.Archive{ID: 0, Step: time.Minute, Page: time.Hour, Retention: 48 * time.Hour}
}

func keyAt(t *testing.T, hours, chunk int) unwatch.PageKey {
	t.Helper()

	slot, errSlot := finest().At(exampleTime().Add(time.Duration(hours) * time.Hour))
	key, errKey := slot.Key(acme(), chunk)
	it.Then(t).Should(it.Nil(errSlot), it.Nil(errKey))

	return key
}

func segmentID(t *testing.T, text string) unwatch.SegmentID {
	t.Helper()

	id, err := unwatch.NewSegmentID(text)
	it.Then(t).Should(it.Nil(err))

	return id
}

func opened(t *testing.T, client *stub) *ddb.Store {
	t.Helper()

	store, err := ddb.New(client, "unwatch", unwatch.Config{})
	it.Then(t).Must(it.Nil(err))

	return store
}

func appended(t *testing.T, store *ddb.Store, key unwatch.PageKey, id, segment string) int {
	t.Helper()

	size, err := store.Append(context.Background(), key, segmentID(t, id), []byte(segment))
	it.Then(t).Should(it.Nil(err))

	return size
}

func updates(t *testing.T, client *stub) []*dynamodb.UpdateItemInput {
	t.Helper()

	list := []*dynamodb.UpdateItemInput{}
	for _, request := range client.requests() {
		input, ok := request.(*dynamodb.UpdateItemInput)
		it.Then(t).Should(it.True(ok))
		if ok {
			list = append(list, input)
		}
	}

	return list
}

// Scenario 1.1 from specs/005-dynamodb-store/spec.md
func TestAppendSendsOneUpdate(t *testing.T) {
	t.Parallel()

	client := newStub()
	appended(t, opened(t, client), keyAt(t, 0, 0), "4k9x02ma", "ab")
	sent := updates(t, client)

	it.Then(t).Must(it.Equal(len(client.requests()), 1), it.Equal(len(sent), 1))
	for _, input := range sent {
		it.Then(t).Should(
			it.True(input.TableName != nil && *input.TableName == "unwatch"),
			it.True(input.ConditionExpression == nil),
			it.Equal(string(input.ReturnValues), "ALL_NEW"),
			it.Seq(showAll(input.Key)).Equal("prefix=S:tenant:acme", "suffix=S:00apgx00"),
			it.Seq(showAll(assigned(input))).Equal("4k9x02ma=B:6162", "t=N:1798624800"),
		)
	}
}

func TestAppendSizeOfTheReturnedItem(t *testing.T) {
	t.Parallel()

	client := newStub()
	client.put(attributes{
		"prefix":   attrS("tenant:acme"),
		"suffix":   attrS("00apgx00"),
		"t":        attrN("1798624800"),
		"b71qzz0e": attrB(strings.Repeat("b", 35)),
	})

	size := appended(t, opened(t, client), keyAt(t, 0, 0), "4k9x02ma", strings.Repeat("a", 35))

	it.Then(t).Should(it.Equal(size, 124))
}

func TestAppendTheSameSegmentTwice(t *testing.T) {
	t.Parallel()

	client := newStub()
	store := opened(t, client)
	first := appended(t, store, keyAt(t, 0, 0), "4k9x02ma", "ab")
	second := appended(t, store, keyAt(t, 0, 0), "4k9x02ma", "ab")

	it.Then(t).Should(
		it.Equal(first, second),
		it.Seq(showAll(client.item("tenant:acme", "00apgx00"))).Equal(
			"4k9x02ma=B:6162", "prefix=S:tenant:acme", "suffix=S:00apgx00", "t=N:1798624800",
		),
	)
}

// discloses reports whether the text of an error holds the bytes of the segment
// "secret" or the name of the database of acme.
func discloses(err error) bool {
	return strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "acme")
}

// Scenario 1.5 from specs/005-dynamodb-store/spec.md
func TestAppendWithAFailingClient(t *testing.T) {
	t.Parallel()

	cause := stderrors.New("service unavailable")
	client := newStub()
	client.fail(1, cause)

	size, err := opened(t, client).Append(context.Background(), keyAt(t, 0, 0), segmentID(t, "4k9x02ma"), []byte("secret"))

	it.Then(t).Must(it.True(stderrors.Is(err, cause)))
	it.Then(t).Should(
		it.Equal(size, 0),
		it.True(!discloses(err)),
	)
}

func recovered(call func() (int, error)) (size int, err error) {
	defer func() {
		if reason := recover(); reason != nil {
			size, err = -1, fmt.Errorf("panic: %v", reason)
		}
	}()

	return call()
}

func TestAppendWithAFailedCondition(t *testing.T) {
	t.Parallel()

	cause := &types.ConditionalCheckFailedException{}
	client := newStub()
	client.fail(1, cause)
	store := opened(t, client)

	size, err := recovered(func() (int, error) {
		return store.Append(context.Background(), keyAt(t, 0, 0), segmentID(t, "4k9x02ma"), []byte("secret"))
	})

	failed := &types.ConditionalCheckFailedException{}
	it.Then(t).Must(it.True(stderrors.Is(err, cause)))
	it.Then(t).Should(
		it.Equal(size, 0),
		it.True(!discloses(err)),
		it.True(stderrors.As(err, &failed) && failed == cause),
		it.Equal(len(client.requests()), 1),
	)
}

func TestAppendToAForeignItem(t *testing.T) {
	t.Parallel()

	client := newStub()
	client.put(attributes{"prefix": attrS("tenant:acme"), "suffix": attrS("00apgx00"), "note": attrS("foreign")})

	_, err := opened(t, client).Append(context.Background(), keyAt(t, 0, 0), segmentID(t, "4k9x02ma"), []byte("secret"))

	it.Then(t).Must(it.True(stderrors.Is(err, unwatch.ErrMalformedChunk)))
	it.Then(t).Should(
		it.String(err.Error()).Contain("00apgx00"),
		it.True(!strings.Contains(err.Error(), "acme")),
		it.True(!strings.Contains(err.Error(), "secret")),
		it.Equal(show(client.item("tenant:acme", "00apgx00")["4k9x02ma"]), "B:736563726574"),
	)
}

type refusedAppend struct {
	ctx     context.Context
	key     unwatch.PageKey
	id      unwatch.SegmentID
	segment []byte
	want    error
}

func refusedAppends(t *testing.T) []refusedAppend {
	t.Helper()

	live := context.Background()
	done, cancel := context.WithCancel(live)
	cancel()

	key, id, segment := keyAt(t, 0, 0), segmentID(t, "4k9x02ma"), []byte("ab")

	return []refusedAppend{
		{live, unwatch.PageKey{}, id, segment, unwatch.ErrInvalidKey},
		{live, key, unwatch.SegmentID{}, segment, unwatch.ErrInvalidKey},
		{live, key, id, []byte{}, unwatch.ErrMalformedSegment},
		{done, key, id, segment, context.Canceled},
	}
}

func TestAppendRefusedSendsNoRequest(t *testing.T) {
	t.Parallel()

	client := newStub()
	store := opened(t, client)

	for _, c := range refusedAppends(t) {
		size, err := store.Append(c.ctx, c.key, c.id, c.segment)

		it.Then(t).Should(it.Equal(size, 0), it.True(stderrors.Is(err, c.want)))
	}

	it.Then(t).Should(it.Equal(len(client.requests()), 0))
}

func TestAppendToAStoreNotMadeByNew(t *testing.T) {
	t.Parallel()

	var store ddb.Store

	size, err := store.Append(context.Background(), keyAt(t, 0, 0), segmentID(t, "4k9x02ma"), []byte("ab"))

	it.Then(t).Should(
		it.Equal(size, 0),
		it.True(stderrors.Is(err, unwatch.ErrInvalidConfig)),
	)
}

type refusedStore struct {
	nilClient bool
	table     string
	config    unwatch.Config
	want      error
}

func refusedStores() map[string]refusedStore {
	archives := []unwatch.Archive{{ID: 99, Step: time.Minute, Page: time.Hour, Retention: 48 * time.Hour}}

	return map[string]refusedStore{
		"nil client":      {true, "unwatch", unwatch.Config{}, unwatch.ErrInvalidConfig},
		"empty table":     {false, "", unwatch.Config{}, unwatch.ErrInvalidConfig},
		"invalid archive": {false, "unwatch", unwatch.Config{Archives: archives}, unwatch.ErrInvalidConfig},
		"queue":           {false, "unwatch", unwatch.Config{Sink: unwatch.Queue}, unwatch.ErrNotImplemented},
	}
}

func TestNewRefused(t *testing.T) {
	t.Parallel()

	for name, c := range refusedStores() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			store, err := newWith(c.nilClient, c.table, c.config)

			it.Then(t).Should(
				it.True(stderrors.Is(err, c.want)),
				it.True(store == nil),
			)
		})
	}
}

func newWith(nilClient bool, table string, config unwatch.Config) (*ddb.Store, error) {
	if nilClient {
		return ddb.New(nil, table, config)
	}

	return ddb.New(newStub(), table, config)
}
