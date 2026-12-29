//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// FormatArchives returns the serialised form of archives: id:step:page:retention
// for each, the last three in seconds, joined by commas. It checks nothing, and
// it neither changes nor keeps the list. The form is read by ParseArchives of the
// same release and is no stored format. It is safe for concurrent use and does
// not panic.
func FormatArchives(archives []Archive) string {
	parts := make([]string, len(archives))
	for i, archive := range archives {
		parts[i] = fmt.Sprintf("%d:%d:%d:%d", archive.ID,
			int64(archive.Step/time.Second),
			int64(archive.Page/time.Second),
			int64(archive.Retention/time.Second))
	}

	return strings.Join(parts, ",")
}

// ParseArchives reads what FormatArchives wrote. The caller owns the result. It
// returns ErrInvalidConfig and no archives for a text that FormatArchives does
// not write, and for archives that break a rule of Config.Resolve that concerns
// archives. It does not check them against a late limit. It is safe for
// concurrent use and does not panic.
func ParseArchives(text string) ([]Archive, error) {
	archives := []Archive{}
	for _, part := range strings.Split(text, ",") {
		archive, ok := readArchive(part)
		if !ok {
			return nil, errArchivesText.With(ErrInvalidConfig)
		}
		archives = append(archives, archive)
	}

	if FormatArchives(archives) != text {
		return nil, errArchivesText.With(ErrInvalidConfig)
	}

	if err := checkArchives(archives); err != nil {
		return nil, err
	}

	return archives, nil
}

// readArchive reads the four numbers of one archive. It accepts more spellings
// than FormatArchives writes, so the caller compares the texts.
func readArchive(text string) (Archive, bool) {
	fields := strings.Split(text, ":")
	if len(fields) != 4 {
		return Archive{}, false
	}

	numbers := [4]int64{}
	for i, field := range fields {
		number, err := strconv.ParseInt(field, 10, 64)
		if err != nil {
			return Archive{}, false
		}
		numbers[i] = number
	}

	return Archive{
		ID:        int(numbers[0]),
		Step:      time.Duration(numbers[1]) * time.Second,
		Page:      time.Duration(numbers[2]) * time.Second,
		Retention: time.Duration(numbers[3]) * time.Second,
	}, true
}

// FormatSchema returns the serialised form of a schema: the number of each stream
// followed by c, g or h for a counter, a gauge or a histogram, joined by commas
// in the order of the schema. It is "" for a schema without streams. The form is
// read by ParseSchema of the same release and is no stored format. It is safe
// for concurrent use and does not panic.
func FormatSchema(schema Schema) string {
	parts := make([]string, len(schema.streams))
	for i, stream := range schema.streams {
		parts[i] = strconv.Itoa(stream.desc.number) + string(stream.kind[:1])
	}

	return strings.Join(parts, ",")
}

// ParseSchema reads what FormatSchema wrote, into a schema for Encode and Decode.
// Its streams have no URNs, units, labels or heartbeats, so it does not serve a
// Reader. It returns ErrInvalidSchema and the zero Schema for a text that
// FormatSchema does not write, "" included, and for a number that is not
// positive or is used twice. It is safe for concurrent use and does not panic.
func ParseSchema(text string) (Schema, error) {
	streams := []Stream{}
	used := map[int]bool{}
	for _, part := range strings.Split(text, ",") {
		stream, ok := readStream(part)
		if !ok {
			return Schema{}, errSchemaText.With(ErrInvalidSchema)
		}
		number := stream.desc.number
		if number <= 0 || used[number] {
			return Schema{}, errSchemaNumber.With(ErrInvalidSchema, number)
		}
		used[number] = true
		streams = append(streams, stream)
	}

	if schema := (Schema{streams: streams}); FormatSchema(schema) == text {
		return schema, nil
	}

	return Schema{}, errSchemaText.With(ErrInvalidSchema)
}

// readStream reads the number and the letter of one stream. It accepts more
// spellings than FormatSchema writes, so the caller compares the texts.
func readStream(text string) (Stream, bool) {
	for _, kind := range []StreamType{TypeCounter, TypeGauge, TypeHistogram} {
		digits, found := strings.CutSuffix(text, string(kind[:1]))
		if !found {
			continue
		}
		number, err := strconv.Atoi(digits)

		return Stream{kind: kind, desc: description{number: number}}, err == nil
	}

	return Stream{}, false
}
