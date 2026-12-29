# Data Model: Lambda Middleware

The feature stores nothing and declares no exported type. This file fixes the values and the order of events.

## Values

| Value | Type | Rule |
| --- | --- | --- |
| reserve | constant `time.Duration` | 100 ms, unexported |
| flush context | `context.Context` | the context of the invocation; if that has a deadline, with the deadline minus the reserve |
| handler | `func(context.Context, In) (Out, error)` | nil is replaced by one that returns an error matching `unwatch.ErrInvalidConfig` |
| rule | `func(context.Context, In) []unwatch.Database` | nil, or an empty result, names no database |
| shutdown callback | `func()` | one `Flush` of everything, without an invocation deadline |

**End of a flush**: the earlier of its start plus `FlushTimeout` and the deadline of the flush context.

## One invocation

| Step | `W` above 0 | `W` of 0 |
| --- | --- | --- |
| 1. A nil context becomes the background | same | same |
| 2. The flush context is derived | same | same |
| 3. `FlushIfDue` | starts a flush if one is due | nothing |
| 4. The rule, then the binding (`WrapFor` only) | same | same |
| 5. The handler, with the original deadline | same | same |
| 6. Wait for the flush of step 3 | waits if there is one | nothing |
| 7. `FlushIfEveryCall` | nothing | flushes everything and waits |
| 8. The flush context is released, and the outcome leaves | same | same |

Steps 6 to 8 also run after an error and during a panic of step 4 or 5.

## Time left to the invocation

`left` is the time until the deadline when a flush starts.

| `left` | Effect |
| --- | --- |
| no deadline | the flush has `FlushTimeout` |
| above `FlushTimeout` + 100 ms | the flush has `FlushTimeout` |
| above 100 ms, up to `FlushTimeout` + 100 ms | the flush has `left` − 100 ms |
| 100 ms or less | nothing is taken or sent; the samples stay in the Recorder |

## Where a sample ends up

| Situation | Database |
| --- | --- |
| the handler binds the context itself | those of the handler |
| the rule names databases | each of them, once |
| the rule names none, the Recorder has a default | the default |
| the rule names none, no default | none; counted in `Drops.Unbound` |
