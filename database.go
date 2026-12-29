//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"strings"

	"github.com/fogfish/gold"
)

// Database is the opaque name of the place where samples belong. It is
// immutable, safe for concurrent use and comparable with ==. The zero value
// means no database.
type Database struct{ iri string }

// DB names a database after an identity of the application, such as a tenant.
// Two names are equal when the identities and their kinds are equal. An
// identity without the prefix of its kind receives it. An identity that is
// empty, or whose Go type gives no usable name, gives the zero Database; DB
// does not fail or panic.
func DB[T any](id gold.IRI[T]) Database {
	kind, err := kindOf[T]()
	if err != nil {
		return Database{}
	}

	prefix := kind + ":"
	name := strings.TrimPrefix(string(id), prefix)
	if name == "" {
		return Database{}
	}

	return Database{iri: prefix + name}
}

// String returns the name under which the data of the database is stored, or ""
// for the zero Database. The name is a stored format and does not change within
// a major version.
func (db Database) String() string {
	return db.iri
}
