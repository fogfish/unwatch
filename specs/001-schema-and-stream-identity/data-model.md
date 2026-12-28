# Data Model: Schema and Stream Identity

Signatures are in [contracts/api.md](contracts/api.md). All values are immutable once made and safe for concurrent use.

## Declaration

`CounterStream`, `GaugeStream`, `HistogramStream`. All three hold the same unexported description:

| Field | Meaning | Rule, checked by `NewSchema` |
| --- | --- | --- |
| number | encoding inside a segment | greater than zero, unique in the schema |
| unit | unit of the values | none; empty means `Item` |
| labels | declared label values, in order | each valid, no duplicates |
| heartbeat | how long a gauge's last value is carried forward | zero or more; zero means not at all |

The name (the function that computes the URN from the Go types, which must give a name that is not empty and contains no `:`) and the stream type are not stored by the constructors. The methods of each generic stream type supply them.

A step copies the description, including the label slice, so two declarations derived from one never share memory.

**Zero value**: a declaration written without its constructor has the number zero and keeps the URN and the stream type of its Go types. A schema refuses it, and nothing it is asked for panics.

**Valid label**: not empty, contains no `:`, is not `other`.

## Resolution of a label value

| Value | Label | Index |
| --- | --- | --- |
| a declared, valid label | itself | its position, from 1 |
| anything else, including an empty text or several values | `other` | 0 |
| no value given | none | none |

An invalid declared label counts as undeclared, so it never reaches `gold`, which could panic on it.

## Stream

The untyped view of one declaration in a schema: URN as text, number, type, unit (never empty; `Item` when none was declared), labels with `other` first, heartbeat.

## Schema

An ordered list of `Stream`. The zero value is a valid, empty schema.

Checks run stream by stream in the given order, and the first failure is returned:

1. the stream is present (not nil) and has a usable name;
2. its number is positive;
3. its labels are valid and unique;
4. its heartbeat is not negative;
5. no earlier stream has its number;
6. no earlier stream has its URN.

## Selection and sample

A selection is a declaration's description, with its name and stream type, plus a resolved label. The zero selection has no stream. A sample adds the value:

| Field | Meaning |
| --- | --- |
| description | the stream |
| label | resolved label, or none |
| value | 64-bit integer, always as given |

A sample is valid when the stream is a gauge or the value is zero or more. The zero sample has no stream; it is invalid and its URN is empty.

A sample can be made from a declaration that no schema has checked. Recording it is the concern of a later issue.

## Database

One text, the normalised IRI, such as `tenant:acme`. The zero value means no database. Equality is equality of the text. An empty identity, or a kind without a usable name (empty, or containing `:`), gives the zero value.
