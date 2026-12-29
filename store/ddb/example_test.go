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
	"fmt"
	"os"
	"strings"

	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/store/ddb"
)

func exampleItem() (unwatch.PageKey, unwatch.SegmentID, error) {
	slot, err := finest().At(exampleTime())
	if err != nil {
		return unwatch.PageKey{}, unwatch.SegmentID{}, err
	}

	key, err := slot.Key(acme(), 0)
	if err != nil {
		return unwatch.PageKey{}, unwatch.SegmentID{}, err
	}

	id, err := unwatch.NewSegmentID("4k9x02ma")

	return key, id, err
}

func appendExample(store unwatch.Store) (unwatch.PageKey, int, error) {
	key, id, err := exampleItem()
	if err != nil {
		return key, 0, err
	}

	size, err := store.Append(context.Background(), key, id, []byte(strings.Repeat("a", 35)))

	return key, size, err
}

func ExampleStore_Append() {
	store, err := ddb.New(newStub(), "unwatch", unwatch.Config{})
	if err != nil {
		fmt.Println(err)
		return
	}

	key, size, err := appendExample(store)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(key.SortKey(), size)
	// Output:
	// 00apgx00 81
}

func ExampleStore_Range() {
	store, err := ddb.New(newStub(), "unwatch", unwatch.Config{})
	if err != nil {
		fmt.Println(err)
		return
	}

	if _, _, err := appendExample(store); err != nil {
		fmt.Println(err)
		return
	}

	for chunk, err := range store.Range(context.Background(), acme(), 0, exampleTime(), exampleTime()) {
		if err != nil {
			fmt.Println(err)
			return
		}
		for id, segment := range chunk.Segments() {
			fmt.Println(chunk.SortKey(), id, len(segment))
		}
	}
	// Output:
	// 00apgx00 4k9x02ma 35
}

// ExampleFromEnvironment sets the variable itself, which a grant of package iac
// does for a function that it deploys.
func ExampleFromEnvironment() {
	os.Setenv(ddb.TableVariable, "unwatch")
	defer os.Unsetenv(ddb.TableVariable)

	store, err := ddb.FromEnvironment(newStub(), unwatch.Config{})
	if err != nil {
		fmt.Println(err)
		return
	}

	_, size, err := appendExample(store)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(size)
	// Output:
	// 81
}

func ExampleNew() {
	var store unwatch.Store

	store, err := ddb.New(newStub(), "unwatch", unwatch.Config{})
	if err != nil {
		fmt.Println(err)
		return
	}

	_, size, err := appendExample(store)
	if err != nil {
		fmt.Println(err)
		return
	}

	chunks := 0
	for range store.Range(context.Background(), acme(), 0, exampleTime(), exampleTime()) {
		chunks++
	}

	fmt.Println(size, chunks)
	// Output:
	// 81 1
}
