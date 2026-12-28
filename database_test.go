//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	"testing"

	"github.com/fogfish/gold"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

// Scenario 5.1 from specs/001-schema-and-stream-identity/spec.md
func TestDatabaseOfOneIdentity(t *testing.T) {
	t.Parallel()

	first := unwatch.DB(gold.ToIRI[Tenant]("acme"))
	second := unwatch.DB(gold.ToIRI[Tenant]("acme"))

	it.Then(t).Should(
		it.Equal(first, second),
		it.True(first != unwatch.Database{}),
	)
}

// Scenario 5.2 from specs/001-schema-and-stream-identity/spec.md
func TestDatabasesOfTwoKinds(t *testing.T) {
	t.Parallel()

	tenant := unwatch.DB(gold.ToIRI[Tenant]("acme"))
	instance := unwatch.DB(gold.ToIRI[Instance]("acme"))

	it.Then(t).Should(
		it.True(tenant != instance),
	)
}

func TestDatabaseNormalisesTheIdentity(t *testing.T) {
	t.Parallel()

	cast := unwatch.DB(gold.IRI[Tenant]("acme"))

	it.Then(t).Should(
		it.Equal(cast, unwatch.DB(gold.ToIRI[Tenant]("acme"))),
		it.True(cast != unwatch.DB(gold.IRI[Instance]("acme"))),
	)
}

func TestNoDatabase(t *testing.T) {
	t.Parallel()

	it.Then(t).Should(
		it.True(unwatch.DB(gold.ToIRI[Tenant]("acme")) != unwatch.Database{}),
		it.Equal(unwatch.DB(gold.ToIRI[Tenant]("")), unwatch.Database{}),
		it.Equal(unwatch.DB(gold.IRI[Tenant]("")), unwatch.Database{}),
		it.Equal(unwatch.DB(gold.IRI[[]string]("acme")), unwatch.Database{}),
		it.Equal(unwatch.DB(gold.IRI[struct{}]("acme")), unwatch.Database{}),
		it.Equal(unwatch.DB(gold.IRI[Generic[int]]("acme")), unwatch.Database{}),
		it.Equal(unwatch.DB(gold.IRI[Blank]("acme")), unwatch.Database{}),
		it.Equal(unwatch.DB(gold.IRI[Colon]("acme")), unwatch.Database{}),
	)
}
