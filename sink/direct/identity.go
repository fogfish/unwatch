//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package direct

import (
	"crypto/sha256"
	"encoding/binary"
	"strconv"
	"strings"
	"time"

	"github.com/fogfish/unwatch"
)

const (
	idLength = 8
	// idCount is the number of texts of idLength characters of base 36.
	idCount = 36 * 36 * 36 * 36 * 36 * 36 * 36 * 36
)

// firstFlush returns where the flush counter of a new sink starts: the Unix
// nanoseconds of the clock, where nil stands for time.Now.
func firstFlush(clock func() time.Time) uint64 {
	if clock == nil {
		clock = time.Now
	}

	return uint64(clock().UnixNano())
}

// segmentID returns the id of the new segments of one flush of an environment.
func segmentID(environment string, flush uint64) (unwatch.SegmentID, error) {
	seed := binary.BigEndian.AppendUint64(append([]byte(environment), 0), flush)
	hash := sha256.Sum256(seed)
	number := binary.BigEndian.Uint64(hash[:8]) % idCount
	text := strconv.FormatUint(number, 36)

	return unwatch.NewSegmentID(strings.Repeat("0", idLength-len(text)) + text)
}
