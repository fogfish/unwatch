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
	"strconv"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

func typed(kind uint8, content []byte) types.AttributeValue {
	switch kind % 4 {
	case 0:
		return &types.AttributeValueMemberB{Value: content}
	case 1:
		return attrS(string(content))
	case 2:
		return attrN(string(content))
	default:
		return &types.AttributeValueMemberBOOL{Value: true}
	}
}

func fuzzed(sortKey, expiry, name string, value []byte, kind uint8) attributes {
	stamp := [4]uint8{2, 1, 0, 3}[kind%4]

	item := attributes{
		"prefix": attrS("tenant:acme"),
		"suffix": attrS(sortKey),
		"t":      typed(stamp, []byte(expiry)),
	}
	item[name] = typed(kind/4, value)

	return item
}

func checkRead(t *testing.T, item attributes, chunk unwatch.Chunk) {
	t.Helper()

	stamp, ok := item["t"].(*types.AttributeValueMemberN)
	it.Then(t).Must(it.True(ok))
	expiry, err := strconv.ParseInt(stamp.Value, 10, 64)

	count := 0
	for id, segment := range chunk.Segments() {
		count++
		it.Then(t).Should(it.Equal(show(item[id.String()]), show(attrB(string(segment)))))
	}

	it.Then(t).Should(
		it.Nil(err),
		it.Equal(chunk.Expiry().Unix(), expiry),
		it.Equal(chunk.SortKey(), textOf(item["suffix"])),
		it.Equal(count, len(item)-3),
	)
}

func readArchive(t *testing.T, item attributes) (chunks, failures int) {
	t.Helper()

	client := newStub()
	client.put(item)
	seq := opened(t, client).Range(context.Background(), acme(), 0, time.Unix(0, 0), time.Unix(60466175*3600, 0))

	for chunk, err := range seq {
		if err != nil {
			failures++
			it.Then(t).Should(it.True(stderrors.Is(err, unwatch.ErrMalformedChunk)))
			continue
		}
		chunks++
		checkRead(t, item, chunk)
	}

	return chunks, failures
}

func FuzzRange(f *testing.F) {
	f.Fuzz(func(t *testing.T, sortKey, expiry, name string, value []byte, kind uint8) {
		chunks, failures := readArchive(t, fuzzed(sortKey, expiry, name, value, kind))

		valid := sortKey == "00apgx00" && expiry == "1798624800" && name == "4k9x02ma" && kind == 0 && len(value) > 0
		it.Then(t).Should(
			it.True(chunks+failures <= 1),
			it.True(!valid || chunks == 1),
		)
	})
}
