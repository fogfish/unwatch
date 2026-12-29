//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package ddb keeps the segments of Unwatch in one DynamoDB table. Its Store
// implements unwatch.Store: each append is one update of the item of a chunk,
// without a condition and without a read before it, and a range is one query
// for each result page of at most 100 chunks, with eventually consistent reads.
//
//	store, err := ddb.New(dynamodb.NewFromConfig(cfg), "unwatch", unwatch.Config{})
//	if err != nil {
//		return err
//	}
//
//	key, err := slot.Key(unwatch.DB(gold.ToIRI[Tenant]("acme")), 0)
//	if err != nil {
//		return err
//	}
//
//	id, err := unwatch.NewSegmentID("4k9x02ma")
//	if err != nil {
//		return err
//	}
//
//	size, err := store.Append(ctx, key, id, segment)
//	if err != nil {
//		return err
//	}
//
//	for chunk, err := range store.Range(ctx, key.Database(), 0, at, at) {
//		if err != nil {
//			return err
//		}
//		for id, segment := range chunk.Segments() {
//			fmt.Println(chunk.SortKey(), id, len(segment))
//		}
//	}
//
// A Store is safe for concurrent use. It does not keep the bytes given to
// Append, and the bytes of a chunk that it yields belong to the caller. It reads
// no credentials, starts no goroutine and needs no Close. Retries and timeouts
// are those of the client that the caller supplies.
//
// New takes the name of the table as an argument and reads no environment.
// FromEnvironment reads one variable, TableVariable, which the grants of the CDK
// construct set on a function, and makes the store of the table that it names:
//
//	store, err := ddb.FromEnvironment(dynamodb.NewFromConfig(cfg), unwatch.Config{})
//
// The table has the hash key prefix and the sort key suffix, both text, and its
// TTL attribute is t. The package neither creates the table nor switches on its
// TTL; the CDK construct of package github.com/fogfish/unwatch/iac does both. A
// table with the keys db and page, of an earlier release, cannot be read and is
// not migrated.
package ddb
