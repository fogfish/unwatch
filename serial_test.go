//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	stderrors "errors"
	"testing"
	"time"

	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

const defaultArchivesText = "0:60:3600:172800,1:900:14400:2764800,2:14400:86400:34560000"

// readsBack reads the text and compares the archives with those that are given.
func readsBack(t *testing.T, text string, archives []unwatch.Archive) {
	t.Helper()

	read, err := unwatch.ParseArchives(text)

	it.Then(t).Should(it.Nil(err), it.Seq(read).Equal(archives...))
}

func TestFormOfTheDefaultArchives(t *testing.T) {
	t.Parallel()

	it.Then(t).Should(it.Equal(unwatch.FormatArchives(defaultArchives()), defaultArchivesText))
	readsBack(t, defaultArchivesText, defaultArchives())
}

func TestFormOfArchivesIsNotCheckedAgainstALateLimit(t *testing.T) {
	t.Parallel()

	short := []unwatch.Archive{
		{ID: 7, Step: time.Minute, Page: time.Hour, Retention: 2 * time.Hour},
		{ID: 3, Step: 15 * time.Minute, Page: time.Hour, Retention: 32 * day},
	}
	_, errResolve := unwatch.Config{Archives: short}.Resolve()
	text := unwatch.FormatArchives(short)

	it.Then(t).Should(
		it.True(stderrors.Is(errResolve, unwatch.ErrInvalidConfig)),
		it.Equal(text, "7:60:3600:7200,3:900:3600:2764800"),
	)
	readsBack(t, text, short)
}

func TestFormOfASchema(t *testing.T) {
	t.Parallel()

	text := unwatch.FormatSchema(declared(t))
	schema, err := unwatch.ParseSchema(text)
	rows, errDecode := schema.Decode(exampleSegment(), clock(9, 0, 0), time.Minute)
	again, errEncode := schema.Encode(rows, clock(9, 0, 0))

	it.Then(t).Should(
		it.Equal(text, "1c,2c,3h,4g"),
		it.Nil(err),
		it.Nil(errDecode),
		it.Nil(errEncode),
		it.Equal(hexOf(again), hexOf(exampleSegment())),
		it.Equal(unwatch.FormatSchema(schema), text),
		it.Equal(unwatch.FormatSchema(unwatch.Schema{}), ""),
	)
}

func TestParseArchivesRefusesWhatFormatArchivesDoesNotWrite(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		"", ",", "0:60:3600", "0:60:3600:172800:1", "0:60:3600:172800,", ",0:60:3600:172800",
		"0:60::172800", "x:60:3600:172800", "+0:60:3600:172800", "0:+60:3600:172800",
		"-0:60:3600:172800", " 0:60:3600:172800", "0:60:3600:172800 ", "0: 60:3600:172800",
		"00:60:3600:172800", "0:060:3600:172800", "0:60:3600:99999999999999999999",
		"0:60:3600:9223372036854775807", "0:60:3600:172800,0:900:14400:2764800",
		"36:60:3600:172800", "0:900:3600:172800,1:60:14400:2764800",
	} {
		archives, err := unwatch.ParseArchives(text)

		it.Then(t).Should(
			it.True(stderrors.Is(err, unwatch.ErrInvalidConfig)),
			it.Equal(len(archives), 0),
		)
	}
}

func TestParseSchemaRefusesWhatFormatSchemaDoesNotWrite(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		"", ",", "1c,", ",1c", "1c,,2c", "1", "c", "1x", "1C", "+1c", "-1c", " 1c", "1c ",
		"01c", "0c", "99999999999999999999c", "1c,1c", "1c,1g",
	} {
		schema, err := unwatch.ParseSchema(text)

		it.Then(t).Should(
			it.True(stderrors.Is(err, unwatch.ErrInvalidSchema)),
			it.Equal(len(schema.Streams()), 0),
		)
	}
}
