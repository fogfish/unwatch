# Data Model: Carrier Middleware for Isolated Functions

## Carrier

| Field | JSON | Meaning |
| --- | --- | --- |
| `Metrics []byte` | `_metrics`, base64 text, left out when empty | The payload of one invocation, as `Drain` returned it |

- A response embeds it by value. Its field is then at the top level of the JSON.
- `Attach` replaces `Metrics`, also with nil. On a nil `*Carrier` it does nothing.
- The middleware owns the field: what a handler puts there is overwritten when the invocation succeeds.
- A `Carrier` is a plain value without a lock. The bytes belong to whoever holds the response.

Example, with the payload shortened:

```json
{"body": "done", "_metrics": "AXg..."}
```

## Response limit

6,291,456 bytes, an unexported constant of `unwatch/lambda`. It is compared with the length of the whole JSON, metrics included. A length equal to the limit is accepted.

## One invocation

The order of the steps is part of the contract.

1. Drain the recorder and throw the result away.
2. Call the handler with the given context, or the background context if it is nil, and the event.
3. If the handler returned an error, return its result and error unchanged. Continue with step 7.
4. Drain the recorder and attach the payload to the copy of the response, also when it is nil.
5. If there is a payload and the response is an `io.Reader`, attach nil.
6. If there is a payload and the response is longer than the response limit, attach nil.
7. On every way out, also a panic: drain the recorder and throw the result away.

| Way out | Response | Metrics |
| --- | --- | --- |
| Success, samples recorded | that of the handler with the payload | returned |
| Success, nothing recorded | that of the handler, field empty | none |
| Success, a stream or too long | that of the handler, field empty | discarded |
| Error | result and error of the handler, unchanged | discarded |
| Panic | none; the panic continues | discarded |

## State of the recorder

Empty before the handler runs and empty after the invocation. The middleware keeps no state of its own. A recorder with another sink is never changed, because `Drain` does nothing on it.
