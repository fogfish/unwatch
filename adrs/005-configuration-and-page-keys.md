# ADR 005 - Configuration and page keys

**Status**: Accepted
**Date**: 2026-12-28

## Context

Writers and readers agree on one configuration ([ARCHITECTURE.md](../.tars/spec/ARCHITECTURE.md), section 9), and both derive the storage key of a sample from its timestamp alone (section 6.1). A key is stored with the data, so its text cannot change for data that is already recorded. A mistake in an archive destroys history silently, and is noticed only weeks later.

The blocks leave open what the specification does not spell out: how a field that was left out differs from a flush on every invocation, how the settings are read and checked, what an archive that was not checked does, and in which base the chunk is written. The rejected alternatives are in [research.md](../specs/004-configuration-and-page-keys/research.md).

## Decision

1. **The zero value of every field of `Config` is its default.** `EveryInvocation`, which is −1 ns, flushes on every invocation and is the only negative interval that is accepted.
2. **`Config.Resolve` fills in the defaults and validates in one step**, so settings that were not checked cannot be used. The constructors of later features call it.
3. **The conditions on a single archive and on its neighbours are those of [config.retention]**, in the amended form of the specification.
4. **`Archive.At` returns a `Slot`**, which gives the page number, the row, the expiry and the sort key of a chunk. `At` checks its archive first, because the fields of an archive are public.
5. **Times are whole Unix seconds in `int64`, rounded down.** There is no key for a time before 1970 or after page number 60466175.
6. **The sort key is the archive id in 1 character, the page number in 5 and the chunk in 2**, each in lower-case base 36 padded with `0`.
7. **The errors are `ErrInvalidConfig`, `ErrNotImplemented` and `ErrOutOfRange`.**

## Consequences

- The text of a sort key is permanent once stored. Another format needs new keys and a way to read the old ones.
- A configuration has at most 36 archives, and a page at most 1,296 chunks.
- A change of the `Step` or the `Page` of an archive needs a new id.
- A `Window` of 0 means the default, so queue mode needs a named constant if it offers a window of 0.
- A `Config` is a struct that its owner can change, so it is safe to share only while nobody changes it.
