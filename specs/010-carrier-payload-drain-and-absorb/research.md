# Research: Carrier Payload, Drain and Absorb

Each entry has the decision, the reason and what was rejected. Requirement numbers are those of [spec.md](spec.md).

## R1. Layout of the payload

**Decision**: a header, the rows as a segment encodes them, and a check.

```text
payload = version  step  rows  row+  check
step    = length of the interval in whole seconds
rows    = number of rows that follow
row     = as in a segment; the first offset counts from the Unix epoch, in steps
check   = CRC-32 (IEEE) of all bytes before it, 4 bytes, big-endian
```

Every field but the check is a varint in its shortest form. `version` is 1 and counts apart from the version of a segment.

**Rationale**: the cells of [example.segment] already keep every field, the label index included, and have one canonical encoding. Reusing their functions gives FR-001 and FR-004 without a second codec. Taking the epoch as the start makes the times absolute with one number of 4 bytes. `Archive.Step` is always a whole number of seconds.

**Alternatives considered**:

- *One segment for each page, in an envelope*: needs a length for each segment and depends on the page of the archive, which the two functions would have to share.
- *JSON*: several times larger, and a second representation of a histogram.
- *`Schema.Encode` with the epoch as the page start*: the same rows, but without step, count and check, so a cut between two rows or another step would pass.

## R2. Detecting damage

**Decision**: both the number of rows and a CRC-32.

**Rationale**: FR-003 asks for every cut and every change of one byte. A CRC-32 detects every error burst of up to 32 bits, so every change of one byte. It does not detect every cut: a shorter payload ends in four arbitrary bytes, which match by chance once in 2^32. With the count the decoder must read all rows before it reaches the check, so any cut runs out of bytes and is refused with certainty. The count costs one byte.

**Alternatives considered**:

- *CRC alone*: leaves the chance above.
- *Count alone*: does not detect a changed sum.
- *SHA-256 or an HMAC*: larger, and protection against forgery is out of scope. A caller already trusts the function that it invokes.

The CRC is judged after the version, because a later version may have another check (FR-005). `hash/crc32` is in the standard library.

## R3. How a recorder knows that it is in carrier mode

**Decision**: `carrier.Sink` embeds a marker of `internal/carry`. The marker has an unexported method, and the root package asks whether the sender has it. `NewRecorder` does this once.

**Rationale**: the root package cannot import `sink/carrier`, which imports it. Go promotes the unexported method of an embedded type, so the sink satisfies an interface of `internal/carry`, and no type outside this module can do so by accident. Nothing is added to the public API.

**Consequence**: a `Sender` of an application that wraps `carrier.Sink` in a field is another sink, so `Drain` returns nothing. GoDoc says so.

**Alternatives considered**:

- *An exported method such as `Carries()`*: public API that no consumer calls or implements.
- *A value `Carrier` of `Config.Sink`*: the mode would be named twice, once in the configuration and once by the sink, and the two could disagree. The configuration is that of the deployment, while the mode belongs to one function.
- *`NewRecorder` with a nil sender*: an application that forgets its sink would silently get carrier mode.

## R4. Rows without a database

**Decision**: in carrier mode all rows are held under the zero `Database`, which no caller can name otherwise, because bindings and defaults leave it out. Layers, memory cap and lateness stay as they are.

**Rationale**: the smallest change to `Record`, whose hot path must not allocate. A fixed list with the zero database is made once by `NewRecorder`.

## R5. `Drain`

**Decision**: take everything under the mutex, as a flush does, and encode outside it. A recorder that is not in carrier mode returns nil before it looks at its data.

If the encoding is longer than the limit, find the smallest number of oldest rows to leave out by binary search, encoding each candidate. Rows are in the order of time, stream number and label, so the result is the same for the same data.

**Rationale**: removing the first cell never makes the payload longer, so the search is valid. It needs about 14 encodings for 10,000 rows, and only for a payload above 256 KiB. The usual case encodes once.

**Alternatives considered**:

- *Return nothing beyond the limit*: loses everything for one row too many.
- *Sum the sizes of the cells*: one pass, but a second place that knows the format.
- *Keep the rest for the next drain*: forbidden by [write.carrier].

## R6. `Absorb`

**Decision**: check the length, decode completely outside the mutex, then merge under it. Decoding makes new `Rows` that nobody else holds, so a refusal cannot leave a part behind.

The steps under the mutex are in [data-model.md](data-model.md). The cap is applied once, after all rows are merged.

**Rationale**: the time under the mutex contains no work on untrusted bytes.

**Memory**: a cell takes at least 2 bytes of the payload, and about 200 bytes in memory. A payload of 256 KiB that is crafted for this can hold about 100,000 cells, so some tens of MB (estimated) until the cap is applied. A normal payload has far fewer. The limit of the payload is the bound, and an application can lower it.

## R7. When absorbed rows are due

**Decision**: a layer that `Absorb` makes takes the present time as that of its first sample. A layer that exists keeps its own. A flush is due when the first sample of *any* layer is older than `W`, and no longer only that of the oldest layer.

**Rationale**: layers are ordered by the time of measurement. An absorbed layer may be the oldest by that order and the youngest by arrival, and it would hide a sample that waits longer (FR-020). Without `Absorb` the result is as before while the clock goes forward. The check runs once for each invocation, over at most one layer for each minute that is held.

**Alternatives considered**: *the start of the row as the time of its first sample*: old rows would make a flush due at once and cost a write for each call, and the time of a row can lie in the future.

## R8. Payload limit

**Decision**: `Config.PayloadLimit int`, in bytes. Zero stands for 262,144, and a negative value is `ErrInvalidConfig`.

**Rationale**: Principle XI wants bounds on untrusted input to be configurable. A field beside `MemoryCap` follows the pattern of ADR 007. There is no upper bound, because the application chooses the transport.

**Alternatives considered**: *a constant*: contradicts Principle XI; *an argument of `Drain` and `Absorb`*: changes the signatures of [write.carrier].

## R9. Counting refused payloads

**Decision**: `Drops.Refused uint64` counts payloads. The reason is not reported.

**Rationale**: the spec settles it (FR-015). The decoder still returns an error with its reason inside the package, which the tests do not need and the public API does not show.

## R10. Times that a payload can hold

**Decision**: the payload uses the arithmetic of a segment, which reaches 292 years from its start, so rows until the year 2262. A sample that is recorded in carrier mode at a later time counts as `Invalid`, like one at a time without a page. `Absorb` refuses a payload whose latest row has no page in the finest archive.

**Rationale**: a saturated difference would write a wrong time. The first row needs no check, because an offset is never negative.

## R11. Fuzzing behind the check

**Decision**: `FuzzRecorderAbsorb` takes bytes and a flag. With the flag, the test appends a correct CRC first.

**Rationale**: random bytes almost never have a correct CRC, so without the flag the fuzzer would never reach the rows. The properties are: no panic; exactly one of "refused and nothing changed" and "accepted"; an accepted payload that loses nothing to the limits is drained again byte for byte (FR-004); memory within the allowance that the tests of `Decode` use.

## R12. Left out

- A list of refusals with reasons, conversion between steps, compression, an identity of a payload: no requirement asks for them.
- `Schema.EncodePayload` and the like as public functions: only `Drain` and `Absorb` need the format.
- `WrapCarrier`, `Carrier` and queue mode: "Not yet" in the issue. No stub is added, since nothing lets a caller ask for the first two, and `Queue` keeps its present error.
