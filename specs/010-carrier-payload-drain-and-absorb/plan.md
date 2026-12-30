# Implementation Plan: Carrier Payload, Drain and Absorb

**Branch**: `010-carrier-payload-drain-and-absorb` | **Date**: 2026-12-30 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/010-carrier-payload-drain-and-absorb/spec.md`

## Summary

A `Recorder` that is made with the new sink of `unwatch/sink/carrier` records without a database and sends nothing. `Drain` returns its rows as one payload: a header, the rows in the encoding of a segment with times counted from the Unix epoch, and a CRC-32. `Absorb` decodes a payload completely or refuses it, and merges the rows into the layers of the caller's `Recorder`, where the memory cap, the late limit and the next flush treat them as any other rows.

## Technical Context

**Language/Version**: Go, the version of `go.mod`

**Primary Dependencies**: `github.com/fogfish/faults`; the standard library, with `hash/crc32` and `sort` new. No new module. (Compliance step: `Drain` searches a range of indexes with `sort.Search`, for which `slices` has no function; a search written by hand would be worse)

**Storage**: none on the isolated side; any `unwatch.Store` on the caller's. The tests use `store/mem`

**Testing**: `task check` (race detector), with `github.com/fogfish/it/v2`; a native fuzz test; `Config.Clock` for the time of samples

**Target Platform**: any platform Go supports; no cgo

**Project Type**: library, a single module with a flat root package

**Performance Goals**: `Recorder.Record` stays free of allocations for a sample whose row and bucket exist. `Drain` and `Absorb` run once for each call and have no budget of their own. The encoding and decoding of rows that they share with segments are hot paths with benchmarks: `Schema.Encode` and `Schema.Decode` are measured before and after that sharing

**Constraints**: no I/O, error or panic; the length of a payload bounds the memory and time of `Absorb`; no untrusted bytes are read under the mutex; the root package imports neither a sink nor the SDK

**Scale/Scope**: payloads of a few hundred bytes for a normal call, 256 KiB at most by default; the exported surface is [contracts/api.md](contracts/api.md)

## Constitution Check

Checked before research and again after design. Binding ADRs: [ADR 001](../../adrs/001-system-architecture.md), [ADR 003](../../adrs/003-rows-aggregation.md), [ADR 004](../../adrs/004-segment-format.md), [ADR 005](../../adrs/005-configuration-and-page-keys.md) and [ADR 007](../../adrs/007-recorder-and-direct-sink.md).

| Principle | Result | How the design meets it |
| --- | --- | --- |
| I. Documentation, ADRs | Pass, with work | ADR 015 records the format and the API. The amendments are listed under "Order of work" |
| II. Glossary | Pass, with work | [arch.glossary] gains the payload, the carrier sink, the payload limit and the refused payload |
| III. Flat package | Pass | `sink/carrier` is a package of [arch.packages]. The codec and both operations are in the root package. See "Graduation" |
| IV. Functional style | Pass | Encoding and decoding are pure. Only the Recorder changes in place, behind its mutex |
| V. Simplicity | Pass | One codec of rows for segments and payloads. What was left out is in [research.md](research.md), R12 |
| VI. TDD | Pass | Tests first, failing on their assertions. `Absorb` reads untrusted bytes and has a fuzz test with a seed corpus. The changes of `Record` and of the reading of rows in `Schema.Decode` need a `benchstat` comparison in the pull request, with `Schema.Encode` beside them |
| VII. Dependencies | Pass | No new module, and nothing of AWS in the new package |
| VIII. Acceptance tests | Pass | One black-box test for each scenario, and an example for both sides |
| IX. Public API | Pass | Two methods, one `Config` field with a default for zero, one count, one small package. No functional option. The marker of carrier mode is internal and appears in no exported signature |
| X. Citizenship | Pass | Nothing is logged, and no environment variable is read |
| XI. Concurrency, bounds | Pass | No goroutine is started. The payload limit is documented and configurable |
| XII. Errors, docs | Pass, with work | `Absorb` reports through `Drops`. GoDoc, `doc.go` and README are updated |
| XIII, XIV. Release, security | Pass | Additions only. The length is checked first, and no number of the payload sizes an allocation |

**Graduation**: no criterion of [ADR 001](../../adrs/001-system-architecture.md#graduation) is newly met. Carrier mode is part of the write path and no process of its own. The public packages become nine, and ADR 013 already decided on a number above a handful: a function still imports three or four. No SDK is added, consumers implement no new interface, and `carrier.New()` is an ordinary argument of `NewRecorder`. ADR 015 records this.

## Design decisions

The reasons and alternatives are in [research.md](research.md); the rules and their order are in [data-model.md](data-model.md).

1. **The payload is `version step rows row+ check`** (R1). A row is that of a segment, and the first offset counts from the Unix epoch.
2. **A count of rows and a CRC-32 together detect damage** (R2): the count catches every cut, the CRC every changed byte.
3. **An internal marker tells the Recorder that its sink is the carrier sink** (R3). The public API does not show it.
4. **In carrier mode rows are held under the zero `Database`** (R4), so layers, cap and lateness do not change.
5. **`Drain` takes the data as a flush does** and leaves out the oldest rows beyond the limit, found by binary search (R5).
6. **`Absorb` decodes outside the mutex and merges inside it** (R6).
7. **A flush is due when the first sample of any layer is older than `W`** (R7). Today only the oldest layer is asked, and an absorbed older row could hide a sample that waits longer.
8. **`Config.PayloadLimit`, 262,144 bytes by default** (R8), and **`Drops.Refused`** (R9).

### Assumptions made in this step

- `Drain` takes no argument and returns `[]byte`, and `Absorb` takes the database and `[]byte`, as [write.carrier] and [write.middleware] use them. F0011 builds on both.
- In carrier mode a sample at a time from the year 2262 on is `Invalid` (R10), because the arithmetic of a segment ends there.
- `carrier.New` returns no error and takes no configuration, as [write.carrier] shows it. `Config.Sink` stays `Direct` and is not consulted.
- The CRC of the example payload is not in [data-model.md](data-model.md) yet, because this step could not run a tool that calculates it. The golden test appends the CRC to the bytes written there by hand, and the amendment takes the value from that test.
- The "Not yet" items get no function that returns `ErrNotImplemented`, because nothing in the contract asks for them.
- The block for the bytes of the payload is a new one, `example.payload`, after [example.segment]. This feature adds it.
- (Tasks step) The request for tasks asks that each "Not yet" item returns a typed "not implemented" error. Queue mode does so already, and a test covers it with the carrier sink. `WrapCarrier` and `Carrier` get no stub: nothing in [contracts/api.md](contracts/api.md) lets a caller ask for them, and Principle V of the constitution forbids an export that no current scenario requires. [tasks.md](tasks.md), "Not yet → task", documents and checks their absence.

## Project Structure

### Documentation (this feature)

```text
specs/010-carrier-payload-drain-and-absorb/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/api.md
├── checklists/requirements.md
├── amend.md             # amendments of the specification
└── tasks.md             # created by /speckit-tasks
```

### Source Code (repository root)

```text
carrier.go               # the codec of the payload
drain.go                 # Drain and the payload limit
absorb.go                # Absorb
segment.go               # reading and writing of rows is shared with the payload; bytes unchanged
layer.go                 # merging decoded rows into a layer
recorder.go              # carrier mode, the databases of a sample
flush.go                 # no flush in carrier mode; due by any layer
drops.go                 # Refused; wider GoDoc of Unbound, Late and Overflow
config.go, errors.go     # PayloadLimit; reasons of a refusal
doc.go, README.md        # both sides; the "not implemented" lists

internal/carry/carry.go  # the marker of the carrier sink
sink/carrier/
├── doc.go
└── carrier.go           # Sink, New, Send

drain_test.go            # stories 2, 3 and 7, the limit of Drain, the bytes of version 1
absorb_test.go           # stories 1, 5 and 6
refused_payload_test.go  # story 4
fuzz_test.go, testdata/fuzz/FuzzRecorderAbsorb/
config_test.go, memory_test.go, bench_test.go, example_test.go
sink/carrier/carrier_test.go, example_test.go

adrs/015-carrier-payload.md
```

**Structure Decision**: the root package holds the format and both operations, because both work on the unexported state of the `Recorder`. `sink/carrier` only selects the mode. All tests are black-box, and every new source file starts with the license header.

## Order of work

1. ADR 015, Accepted. Amend [write.carrier] (limit, refusal, another sink, both examples as they are now), [write.recorder] (`Refused`, the wider counts, due by any layer), [write.binding] (the zero database of `Absorb`, one sentence), [config.source] (`PayloadLimit`), [arch.failure] (a refused payload), [arch.glossary] and [arch.nfr], and add the block `example.payload`. Each new block starts from the latest version that `tars spec show` prints.
2. Stubs of the contract, then the acceptance tests, which compile and fail on their assertions. The golden test gives the CRC for the amendment.
3. `Config.PayloadLimit` and `Drops.Refused`. `defaultConfig()` of `config_test.go` gains the new default in step 2, because tests of earlier features compare it whole with the result of `Resolve`.
4. The codec, sharing the functions of `segment.go`. The tests of segments must pass unchanged.
5. The marker, `sink/carrier`, carrier mode of `Record` and of the flushes, then `Drain` without and with the limit (stories 2, 3 and 7).
6. `Absorb`: accept and merge (story 1), refuse (story 4), lateness, cap and due time (story 5).
7. Concurrency tests (story 6) and the fuzz test with its corpus.
8. Benchmarks of `Record`, `Schema.Encode` and `Schema.Decode` against the baseline taken before any change, examples, GoDoc, `doc.go`, README, the checks of [quickstart.md](quickstart.md), `task check`, and the compliance checklist.

## Complexity Tracking

No violation to justify.
