//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import "time"

const maxArchiveID = 35

// Archive is one resolution of the history: rows of Step, stored in pages of
// Page, each kept for Retention after it ends. Its fields have no defaults.
// Archive.At checks one archive and Config.Resolve a list of them. It is a
// plain value, and its methods only read it, so it is safe for concurrent use.
//
// A change of Step or Page needs a new ID, and the old archive cannot yet be
// kept as read-only. A change of Retention applies to pages written afterwards.
type Archive struct {
	// ID names the archive in its sort keys. It is from 0 to 35 and unique in a
	// configuration.
	ID int
	// Step is the length of a row, a positive whole number of seconds that
	// divides Page.
	Step time.Duration
	// Page is the span of one page, a whole number of seconds of at least
	// 1 minute.
	Page time.Duration
	// Retention is how long a page is kept after its end, a positive whole
	// number of seconds.
	Retention time.Duration
}

func (archive Archive) check() error {
	switch {
	case archive.ID < 0 || archive.ID > maxArchiveID:
		return errArchiveID.With(ErrInvalidConfig, archive.ID)
	case !wholeSeconds(archive.Step):
		return errArchiveStep.With(ErrInvalidConfig, archive.ID, archive.Step)
	case !wholeSeconds(archive.Page) || archive.Page < time.Minute:
		return errArchivePage.With(ErrInvalidConfig, archive.ID, archive.Page)
	case !wholeSeconds(archive.Retention):
		return errArchiveRetention.With(ErrInvalidConfig, archive.ID, archive.Retention)
	case archive.Page%archive.Step != 0:
		return errArchiveStepOfPage.With(ErrInvalidConfig, archive.ID, archive.Step, archive.Page)
	}

	return nil
}

func checkArchives(archives []Archive) error {
	if err := checkEachArchive(archives); err != nil {
		return err
	}

	return checkNeighbours(archives)
}

func checkEachArchive(archives []Archive) error {
	used := map[int]bool{}
	for _, archive := range archives {
		if err := archive.check(); err != nil {
			return err
		}
		if used[archive.ID] {
			return errArchiveTwice.With(ErrInvalidConfig, archive.ID)
		}
		used[archive.ID] = true
	}

	return nil
}

func checkNeighbours(archives []Archive) error {
	for i := 1; i < len(archives); i++ {
		if err := archives[i].checkAfter(archives[i-1]); err != nil {
			return err
		}
	}

	return nil
}

func (archive Archive) checkAfter(finer Archive) error {
	switch {
	case archive.Step <= finer.Step || archive.Step%finer.Step != 0:
		return errStepNotCoarser.With(ErrInvalidConfig, archive.ID, archive.Step, finer.Step)
	case finer.Page%archive.Step != 0:
		return errStepOfFinerPage.With(ErrInvalidConfig, archive.ID, archive.Step, finer.Page)
	case archive.Retention <= finer.Retention:
		return errRetentionNotLonger.With(ErrInvalidConfig, archive.ID, archive.Retention, finer.Retention)
	case finer.Retention <= archive.Page:
		return errRetentionOfPage.With(ErrInvalidConfig, finer.ID, finer.Retention, archive.Page)
	}

	return nil
}

func wholeSeconds(span time.Duration) bool {
	return span > 0 && span%time.Second == 0
}
