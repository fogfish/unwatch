# Research: Configuration and Page Keys

No question was left open in the technical context. Each entry records a design choice that the specification leaves to the plan.

## R1. Defaults and validation in one method

- **Decision**: `func (Config) Resolve() (Config, error)` returns a copy with every default filled in, or an error.
- **Rationale**: FR-004 and FR-005 ask for the effective settings and for validation. One method makes it impossible to use settings that were not checked. The constructors of later features (Recorder, Reader) call it on the `Config` they receive, as Principle IX requires of a constructor. Resolving a resolved configuration changes nothing.
- **Alternatives considered**:
  - `Validate() error` beside a method for the defaults: two exported names, and a caller can forget one.
  - A constructor that returns a new checked type: a second type for one concept, while the blocks pass `Config` itself.

## R2. The sentinel of `FlushInterval`

- **Decision**: `const EveryInvocation time.Duration = -1`. Every other negative value is refused.
- **Rationale**: Principle IX prescribes an explicit sentinel and forbids pointers. [config.freshness] is amended accordingly. `Resolve` keeps the sentinel, so later code compares with the constant.
- **Alternatives considered**: Any negative value hides mistakes of arithmetic. A boolean field beside the interval allows contradictory settings.

## R3. From a timestamp to a key

- **Decision**: `func (Archive) At(t time.Time) (Slot, error)`. `Slot` has the methods `Page`, `Row`, `Expiry` and `SortKey(chunk)`.
- **Rationale**: Page, row and expiry follow from the same two values, so one call with one error gives them all. A method `Archive.Page` is impossible, because `Page` is a field that [config.overview] fixes. [storage.port] reserves the name `PageKey` for a key that includes the database. [storage.page] already calls the interval of a write a time slot.
- **Alternatives considered**: One method for each result repeats the argument and the error four times. A method that returns only the text loses the row and the expiry.

## R4. Arithmetic

- **Decision**: Calculate in whole Unix seconds with `int64`. `Time.Unix` rounds down, so a fraction of a second needs no care, and a time before 1970 is negative and refused.
- **Rationale**: Step, page and retention are whole seconds by [config.retention]. The number of a page is at most 60466175 and a page at most about 9.2 × 10^9 s, so the end of a page is below 5.6 × 10^17 and never overflows. `time.Duration` since 1970 would end in 2262. The row is an `int64`, because it can exceed 32 bits for extreme pages.
- **Alternatives considered**: `Time.Truncate` counts from year 1 and not from 1970, so it gives other pages for most spans.

## R5. Text of the key

- **Decision**: Each part through `strconv.FormatInt(value, 36)`, padded on the left with `0` to 1, 5 and 2 characters.
- **Rationale**: Digits come before lower-case letters in ASCII, so text of a fixed width orders as numbers do. The chunk uses the same base: 1,296 chunks instead of 100 for the same bytes, and only `0-9a-z`, which [storage.dynamodb] requires for the segment ids that the Consolidator makes from page number and chunk.
- **Follow-up**: [example.key] gives the width of the chunk but not its base. The implementation amends it, because stored keys are permanent.

## R6. Errors

- **Decision**: `ErrInvalidConfig` for a configuration or an archive, `ErrNotImplemented` for `Sink: Queue`, and `ErrOutOfRange` for a time or chunk without a key. Each is wrapped with an unexported reason, as in `errors.go`.
- **Rationale**: The first is a mistake to correct at start-up, the second a feature to wait for, and the third concerns one sample, which a writer drops and counts.
- **Alternatives considered**: An error for each rule exports details that no scenario needs. The text names the rule's subject and the archive.

## R7. An archive that was not validated

- **Decision**: `At` checks the conditions on a single archive first, with the same function as `Resolve`, and returns `ErrInvalidConfig`.
- **Rationale**: `Archive` has public fields, so a zero page would otherwise divide by zero. The check is a few integer comparisons, and `At` is called once per page of a flush or a query, not once per sample.
- **Alternatives considered**: Unexported fields contradict [config.overview].

## R8. Rule 4 without overflow

- **Decision**: Refuse when `LateLimit >= Retention - 1 hour`.
- **Rationale**: Adding an hour to a limit close to the largest duration would wrap around and pass the check. The subtraction cannot overflow for a positive retention.
