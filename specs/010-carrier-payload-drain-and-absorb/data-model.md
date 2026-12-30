# Data Model: Carrier Payload, Drain and Absorb

## Payload, version 1

```text
payload = version  step  rows  row+  check
row     = offset   cells  cell+         as in a segment
```

| Field | Encoding | Value |
| --- | --- | --- |
| version | varint | 1 |
| step | varint | length of the interval in seconds, that of the finest archive of the writer |
| rows | varint | number of rows, at least 1 |
| row | as in [example.segment] | the first offset is the start of the row divided by the step, counted from the Unix epoch; every other one is relative to the previous row and at least 1 |
| check | 4 bytes, big-endian | CRC-32 (IEEE) of all bytes before it |

The rows of the example segment, 09:05 and 09:06 on 2026-12-28, are:

```text
01                                      version 1
3c                                      step 60 s
02                                      2 rows
81bda50e 03                             row 29974145 (09:05), 3 cells
   02  03
   04  01
   07 01  03 f404 62 b802  03  34 01  03 01  0e 01
01 02                                   the next row (09:06), 2 cells
   02  01
   07 01  01 69 69 00  01  35 01
98 94 2b d3                             CRC-32 of the 40 bytes above
```

### Validation, in this order

| Check | Refused when |
| --- | --- |
| length | above `PayloadLimit`; nothing is read |
| version | not 1 |
| check | fewer than 4 bytes left, or not the CRC of the rest |
| step | not that of the finest archive of the reader |
| rows | 0, or more than follow |
| each row and cell | the rules of a segment, unknown stream included; an unknown label index is kept |
| end | bytes are left between the last row and the check |
| time | the latest row has no page in the finest archive |

An announced number only ends a loop. An empty payload is no payload: nothing is checked or counted.

## Settings added to `Config`

| Field | Zero means | Refused by `Resolve` |
| --- | --- | --- |
| `PayloadLimit int` | 262,144 bytes | a negative value: `ErrInvalidConfig`, naming the field |

## Self-metrics

| Field | Counts | Grows, in addition to today, in |
| --- | --- | --- |
| `Refused` (new) | payloads | `Absorb`, once for each refused payload |
| `Unbound` | samples; rows in `Absorb` | `Absorb`, all rows of an accepted payload without a database |
| `Late` | rows | `Drain` and `Absorb` |
| `Overflow` | rows | `Drain`, rows beyond the payload limit; `Absorb`, rows beyond the memory cap |
| `Invalid` | samples | `Record` in carrier mode at a time from the year 2262 on |

A payload that is refused changes `Refused` and nothing else.

## Recorder

| Part | Change |
| --- | --- |
| carries | new, set once by `NewRecorder`: the sender is the carrier sink |
| databases of a sample | in carrier mode always the zero `Database`, once; otherwise as before |
| layers | the first-sample time of a layer made by `Absorb` is the time of absorption |
| due | the first sample of any layer is older than `W` |

### Operations by mode

| Operation | Carrier sink | Any other sink |
| --- | --- | --- |
| `Record` | recorded once, no database needed | as before |
| `FlushIfDue`, `FlushIfEveryCall`, `Flush` | nothing, no error, also with a context that is done | as before |
| `Drain` | takes everything | nil, nothing changes |
| `Absorb(db, payload)` | merges; `db` is ignored | merges into `db` |

A nil `Recorder`: `Drain` returns nil and `Absorb` does nothing. The zero one: `Drain` returns nil, and `Absorb` counts a payload that is not empty as `Refused`, because it has no archive.

### Drain

```text
lock: drop late; take all layers; unlock
nothing taken                ─► nil
merge the layers ─► encode
longer than PayloadLimit     ─► leave out the fewest oldest rows that make it fit
                                lock: count them as Overflow; unlock
no row left                  ─► nil
```

Rows are left out in the order of time, stream number and label.

### Absorb

```text
empty                        ─► end
validate and decode          ─► on refusal, lock: Refused + 1; unlock; end
database: db, else the default, else none
lock
  no database                ─► Unbound + rows; end
  rows that started more than LateLimit ago ─► Late + rows, left out
  the others                 ─► merged into the layer of their interval
  drop the oldest beyond MemoryCap          ─► Overflow
unlock
```

"Else the default" applies to the zero `Database` only.

### States of a row

*recorded* → *held by the isolated recorder* → *in one payload*, or `Late` or `Overflow` → *held by the caller*, or lost with a refused payload, or `Unbound`, `Late` or `Overflow` → *flushed* as any other row.

## Carrier sink

`carrier.Sink` has no state, and its zero value is ready for use. The recorder never calls its `Send`. Called by somebody else, it returns a copy of all deliveries and an error, because none of them arrived. No deliveries give no error.
