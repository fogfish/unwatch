# Data Model: Configuration and Page Keys

The settings are defined by [config.overview], [config.freshness] and [config.retention], the key by [storage.page] and [example.key].

## Config

| Field | Type | Zero means | Refused when |
| --- | --- | --- | --- |
| `Sink` | `Sink` | `Direct` | `Queue` (`ErrNotImplemented`); any other value |
| `FlushInterval` | duration | 60 s | negative, except `EveryInvocation` |
| `FlushTimeout` | duration | 1 s | negative |
| `Window` | duration | 300 s | negative, or above 300 s |
| `LateLimit` | duration | 24 h | negative, or rule 4 |
| `Archives` | list of `Archive` | nil or empty: the default archives | see below |

## Archive

| Field | Type | Refused when |
| --- | --- | --- |
| `ID` | `int` | below 0, above 35, or used by an earlier archive |
| `Step` | duration | not a positive whole number of seconds; it does not divide `Page` (rule 1) |
| `Page` | duration | not a whole number of seconds, or below 1 minute |
| `Retention` | duration | not a positive whole number of seconds |

An archive is compared with the one before it in the list, the finer one:

| Check | Archive named |
| --- | --- |
| `Step` is a larger multiple of the finer `Step` | coarser |
| `Step` divides the finer `Page` (rule 2) | coarser |
| `Retention` is above the finer `Retention` (rule 3) | coarser |
| the finer `Retention` is above `Page` (rule 3) | finer |

## Order of the checks

The first failure decides the error; all but the first item give `ErrInvalidConfig`.

1. `Queue`.
2. The other sinks, then the four durations in the order of the fields.
3. Each archive by itself, in list order, the use of its id included.
4. Neighbours, in list order and in the order of the table above.
5. Rule 4, for the first archive.

## Slot

The place of a time in an archive, made by `Archive.At`. With all values in seconds and `t` rounded down:

| Value | Calculation | Range |
| --- | --- | --- |
| page number | `t / page` | 0 to 60466175 |
| row | `(t mod page) / step` | 0 to `page / step - 1` |
| expiry | `(page number + 1) × page + retention` | whole Unix seconds, UTC |
| sort key | id (1), page number (5), chunk (2), in base 36 padded with `0` | 8 characters |

`At` returns `ErrInvalidConfig` for an archive that fails the checks by itself, and `ErrOutOfRange` for a negative `t` or a page number above the range. `SortKey` returns `ErrOutOfRange` for a chunk outside 0 to 1295.

## Invariants

- `Config{}` resolves without an error, and resolving a result again gives an equal one.
- A resolved configuration shares no memory with its source.
- Two times of one archive have equal sort keys for a chunk exactly when they have the same page number, and otherwise the keys order as the times.
- Expiry depends on the page number only, not on the time within the page.
- The zero `Slot` is row 0 of page 0 of an archive 0 without retention. It does not panic.
