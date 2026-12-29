# Data Model: Recorder and Direct Sink

## Settings added to `Config`

| Field | Zero means | Refused by `Resolve` | Kept by `Resolve` as |
| --- | --- | --- | --- |
| `MemoryCap int` | 10,000 | a negative value: `ErrInvalidConfig`, naming the field | the effective value |
| `DefaultDatabase Database` | no default | nothing | it is |
| `Clock func() time.Time` | `time.Now` | nothing | it is, also when nil |

## Binding

`WithDatabase` stores a list in the context, under an unexported key type. The list is a copy without zero databases and duplicates, in the given order. A nested call shadows the outer list, also with an empty one.

Databases of a sample: the list of the context if it is not empty, else the default if it is not zero, else none.

## Recorder

| Part | Content |
| --- | --- |
| layers | by start of the interval: slot, time of the first sample, `*Rows` by database |
| kept | deliveries that were not delivered, oldest first |
| held | the number of waiting rows: those in layers and kept deliveries, not those being sent |
| drops | `Drops` |
| mutex | guards all of the above |
| flushing | a channel of capacity 1, held by the running flush |

`Drops` is a plain value with five `uint64` counts:

| Field | Counts | Grows in |
| --- | --- | --- |
| `Invalid` | samples | `Record`: `Sample.Valid` is false, or the clock shows a time that has no page |
| `Undeclared` | samples | `Record`: the schema has no stream with this number and type |
| `Unbound` | samples | `Record`: no database |
| `Late` | rows | a flush, when it takes data |
| `Overflow` | rows | `Record` |

The checks of `Record` run in the order of the table, and the first that applies counts. The clock is read once for each call, so all samples of a call have one time.

### Delivery

| Field | Set by | Meaning |
| --- | --- | --- |
| `Database`, `Slot`, `Segment` | Recorder | what is sent, and to which page |
| `Key`, `ID` | sink, once, before the first attempt | where exactly; zero until then |
| rows, start of the oldest row (unexported) | Recorder | for the memory cap and lateness |

States: *new* (no key) → *fixed* → *delivered*, or back to the Recorder as *kept* → sent again unchanged. A kept delivery ends as delivered, as `Late` or as `Overflow`.

### Rules

- **Due**: the first sample of the oldest layer is older than `W`: `now - first > W`. Exactly `W` is not due.
- **Late**: `now - start of the row > LateLimit`. For a kept delivery the oldest row decides. The check runs on everything held whenever a flush takes data.
- **Overflow**: after each new row, and after kept deliveries are put back, while `held` is above the cap, drop the older of the oldest layer's rows (one at a time) and the oldest kept delivery (as a whole). If both are equally old, a row goes. Deliveries being sent are neither counted nor touched.
- **Order**: a flush sends kept deliveries first, then new ones by page and database name.

### Flush

```text
Flush / FlushIfDue / FlushIfEveryCall
  ctx with FlushTimeout
  ─► wait for flushing, or end with the error of ctx; nothing was taken
  ─► lock: drop late; take kept, and the layers if all or due;
           lower held by the rows taken; unlock
  ─► nothing taken: end
  ─► merge layers by (database, page) ─► Schema.Encode ─► deliveries
  ─► Sender.Send(ctx, deliveries) ─► kept
  ─► lock: put kept back, add their rows to held, apply the cap; unlock
  ─► release flushing
```

`FlushIfDue` first checks under the mutex whether anything is due. If not, it starts no goroutine and returns a function that does nothing. Otherwise the steps above run in one goroutine, and the returned function waits for it. It may be called more than once.

`Encode` cannot fail here: rows are not empty, start at the step, and hold declared streams only. If it did, the rows would be dropped and counted as `Undeclared`, and the flush would return the error.

### Construction

`NewRecorder(config, schema, sender)`: `Config.Resolve`, then the schema has at least one stream, then the sender is not nil. Each failure of the last two is `ErrInvalidConfig` and names the argument.

The zero `Recorder` has no archive, so it drops every sample as `Invalid` and sends nothing.

## Direct sink

| Part | Content |
| --- | --- |
| store, environment | as given to `New` |
| counter | starts at the clock's Unix nanoseconds, plus one for each `Send` |
| pages | by `Slot.Key(db, 0)`: chunk number, expected size |
| mutex | guards counter and pages |

`New(store, environment, config)`: store not nil, environment not empty, both `ErrInvalidConfig` with the name of the argument; then `Config.Resolve`. It uses `Clock` and `MemoryCap`.

**Send**

```text
lock: counter + 1 ─► id
      each delivery without a key: choose the chunk ─► Key, ID
unlock
at most 16 goroutines, in order:
      ctx done          ─► kept
      Append succeeds   ─► delivered; raise the expected size
      ErrMalformedChunk ─► delivered; the page is full
      other error       ─► kept
return the kept ones in order, and the first error with their number
```

A delivery whose database or slot is zero cannot be given a key. It is returned as kept, with `ErrInvalidKey`. The Recorder never makes one.

**Choosing the chunk**, with `need` = 8 + length of the segment:

| Situation | Chunk |
| --- | --- |
| page not known | 0 |
| expected size + need ≤ 1,024 | the current one |
| the current chunk has no segment | the current one |
| the current chunk is 1295 | 1295 |
| otherwise | the next one, at the size of an item without segments |

The size without segments comes from `internal/item`, which already calculates the size of an item: the names and values of `db`, `page` and `t`.
