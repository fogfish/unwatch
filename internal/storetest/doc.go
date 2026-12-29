//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package storetest holds an observer of a store, the conformance suite of
// unwatch.Store and the deletions of TTL, for the tests of this module. A store
// passes the suite when it behaves as the port promises. An Observer records the
// updates of a store and, by a Plan, fails them before or after they are applied
// or lets them hang. An Expiring store deletes chunks as TTL does and returns the
// records of the stream, which Removed makes.
//
//	func TestConform(t *testing.T) {
//		storetest.Conform(t, func(t *testing.T) unwatch.Store {
//			store, err := mem.New(unwatch.Config{})
//			it.Then(t).Must(it.Nil(err))
//
//			return store
//		})
//	}
package storetest
