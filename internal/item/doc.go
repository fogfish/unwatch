//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

// Package item holds what the stores of Unwatch share about a stored item: the
// names of its attributes, the checks of an append, the span of a range and the
// size of a chunk. A store uses it so that all stores refuse the same arguments
// and report the same sizes. The functions keep no state and are safe for
// concurrent use. The package does not depend on the AWS SDK.
//
//	if err := item.CheckAppend(ctx, key, id, segment); err != nil {
//		return 0, err
//	}
//
//	span, err := item.NewSpan(archives, db, archive, from, to)
//	if err != nil {
//		return 0, err
//	}
//
//	size := item.Size(db, chunk)
package item
