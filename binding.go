//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"context"
	"slices"
)

// bindingKey is the key of the bound databases in a context.
type bindingKey struct{}

// WithDatabase binds a context to databases. A Recorder records each sample of
// that context once in each of them. It replaces an outer binding. A database
// named twice counts once and a zero one is ignored, and a binding that names
// none leaves the context unbound, so that only the default of the Recorder
// applies. The given slice is not retained. A nil ctx stands for
// context.Background, and it does not fail or panic. It and the context that it
// returns are safe for concurrent use.
//
// A caller that names a database explicitly is served by a nested binding: it
// records the sample with a context that is bound to that database only.
func WithDatabase(ctx context.Context, databases ...Database) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}

	return context.WithValue(ctx, bindingKey{}, distinct(databases))
}

// distinct returns a new list of the databases without zero values and
// duplicates, in the given order.
func distinct(databases []Database) []Database {
	list := make([]Database, 0, len(databases))
	for _, db := range databases {
		if db != (Database{}) && !slices.Contains(list, db) {
			list = append(list, db)
		}
	}

	return list
}

// databasesOf returns the databases that the context is bound to, or the
// fallback if it is nil or bound to none. It does not allocate, and the caller
// must not change the returned list.
func databasesOf(ctx context.Context, fallback []Database) []Database {
	if ctx == nil {
		return fallback
	}

	if bound, ok := ctx.Value(bindingKey{}).([]Database); ok && len(bound) > 0 {
		return bound
	}

	return fallback
}
