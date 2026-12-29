//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package direct

import (
	"errors"

	"github.com/fogfish/unwatch"
	"github.com/fogfish/unwatch/internal/item"
)

const (
	// itemLimit is the size above which an update of a stored chunk costs more
	// than one unit.
	itemLimit = 1024
	// lastChunk is the highest number of a chunk, which a page never leaves.
	lastChunk = 36*36 - 1
)

// page is the current chunk of a page and the bytes expected in its item.
type page struct {
	chunk int
	size  int
}

// pages holds what is expected of each page, by the key of its chunk 0. Every
// remembered chunk was chosen for a segment. It is not safe for concurrent use.
type pages map[unwatch.PageKey]page

// choose returns the key of the chunk that takes the new segment of a delivery
// and adds the segment to the expected size of that chunk. A segment that would
// bring a chunk above itemLimit goes to the next one, unless the chunk has no
// segment yet or is the last one.
func (pages pages) choose(delivery unwatch.Delivery) (unwatch.PageKey, error) {
	home, err := delivery.Slot.Key(delivery.Database, 0)
	if err != nil {
		return unwatch.PageKey{}, err
	}

	need := idLength + len(delivery.Segment)
	empty := item.Base(home.Database(), home.Expiry())

	current, known := pages[home]
	switch {
	case !known:
		current.size = empty
	case current.size+need > itemLimit && current.chunk < lastChunk:
		current = page{chunk: current.chunk + 1, size: empty}
	}

	current.size += need
	pages[home] = current

	return delivery.Slot.Key(delivery.Database, current.chunk)
}

// raise expects at least size bytes in the chunk of a delivery, if that chunk is
// still the current one of its page.
func (pages pages) raise(delivery unwatch.Delivery, size int) {
	home, errHome := delivery.Slot.Key(delivery.Database, 0)
	current, known := pages[home]
	key, errKey := delivery.Slot.Key(delivery.Database, current.chunk)
	if errors.Join(errHome, errKey) != nil || !known || key != delivery.Key {
		return
	}

	current.size = max(current.size, size)
	pages[home] = current
}
