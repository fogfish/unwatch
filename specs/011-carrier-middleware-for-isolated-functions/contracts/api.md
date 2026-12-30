# Contract: Public API of the Carrier Middleware

Only additions to the package `github.com/fogfish/unwatch/lambda`; no existing signature changes. The order of the steps is in [data-model.md](../data-model.md).

```go
// Carrier adds the metrics of an invocation to a response that embeds it, as
// the optional JSON field _metrics.
type Carrier struct {
	// Metrics is the payload for Recorder.Absorb of the caller. It is empty if
	// the response has no metrics.
	Metrics []byte `json:"_metrics,omitempty"`
}

// Attach replaces the metrics. WrapCarrier calls it.
func (*Carrier) Attach(metrics []byte)

// WrapCarrier returns the handler of an isolated function, whose response takes
// the metrics of its invocation to the caller.
func WrapCarrier[In, Out any, P interface {
	*Out
	Attach(metrics []byte)
}](
	rec *unwatch.Recorder,
	h func(context.Context, In) (Out, error),
) func(context.Context, In) (Out, error)
```

## Use

```go
// isolated function
type Response struct {
	unwatchlambda.Carrier
	Body string `json:"body"`
}

rec, err := unwatch.NewRecorder(config, schema, carrier.New())
lambda.Start(unwatchlambda.WrapCarrier(rec, handler))

// caller, after it has decoded the response
rec.Absorb(tenant, response.Metrics)
```

## Guarantees

- **Compile time**: a response type without `Carrier`, and a pointer to a response, are rejected.
- **Outcome**: the error, the panic value and all of the result except the metrics are those of the handler. The middleware adds no error and no panic.
- **Isolation**: a response has only samples that were recorded during its own invocation. The recorder is empty when the invocation ends.
- **Ownership of the field**: on success the middleware replaces what the handler left in `Metrics`.
- **Response limit**: a response that is longer than 6,291,456 bytes with its metrics is returned without them. The length is that of the default encoding of the runtime. `lambda.WithSetIndent` and `lambda.WithSetEscapeHTML` make it longer, and a function that uses them leaves the room itself.
- **Streams**: a response that is an `io.Reader` has no metrics.
- **Effects**: no I/O, no goroutine, no environment, no credentials. The response is encoded once more to measure it, if it has metrics.
- **Concurrency**: one invocation at a time for each recorder. Overlapping invocations are safe for memory, but their samples mix. The handler joins the goroutines that it starts.
- **Nil arguments**: a nil recorder and one with another sink attach nothing. A nil handler gives a handler whose every call returns an error that matches `unwatch.ErrInvalidConfig`. A nil context stands for `context.Background`.

## Limits that the GoDoc states

- A response type with its own `MarshalJSON`, also one promoted from another embedded type, decides itself whether `_metrics` is written.
- Discarded metrics do not count in `Drops`.

## Errors

None is added.
