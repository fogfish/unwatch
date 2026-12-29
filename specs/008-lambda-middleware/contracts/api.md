# Contract: package `github.com/fogfish/unwatch/lambda`

These four functions are the whole exported surface. The package name is `lambda`; applications import it as `unwatchlambda` beside the runtime library.

```go
// Start runs the function: Wrap, plus the shutdown flush. It does not return.
func Start[In, Out any](
	rec *unwatch.Recorder,
	h func(context.Context, In) (Out, error),
)

// Wrap returns the handler with the flushes of the Recorder around it.
func Wrap[In, Out any](
	rec *unwatch.Recorder,
	h func(context.Context, In) (Out, error),
) func(context.Context, In) (Out, error)

// WrapFor is Wrap, and binds the databases of the event before the handler runs.
func WrapFor[In, Out any](
	rec *unwatch.Recorder,
	databases func(context.Context, In) []unwatch.Database,
	h func(context.Context, In) (Out, error),
) func(context.Context, In) (Out, error)

// OnShutdown returns the callback for lambda.WithEnableSIGTERM.
func OnShutdown(rec *unwatch.Recorder) func()
```

## Guarantees

- **Outcome**: result, error and panic value are those of the handler. A failed flush is never visible.
- **Join**: when the wrapped handler returns or panics, no flush that it started still runs.
- **Time**: a flush ends within `FlushTimeout` and at least 100 ms before the deadline of the context, if the sender returns when its context is done. When 100 ms or less are left, nothing is taken or sent, and the samples stay for a later flush. The shutdown flush has no reserve.
- **Context**: the handler sees the values and the deadline of the given context. `WrapFor` adds only the binding.
- **Concurrency**: a wrapped handler and a shutdown callback are safe for concurrent use, if the handler and the rule are.
- **Nil**: a nil `rec` flushes nothing; a nil `databases` names none; a nil context is the background; a nil `h` gives an error that matches `unwatch.ErrInvalidConfig` at each call.
- **Shutdown callback**: it sends everything, reports nothing and returns within `FlushTimeout`, if the sender returns when its context is done. It can be called again.
- **`Start`** hands the process to `aws-lambda-go`, which reads the environment of the function, handles SIGTERM and may end the process.

## Not in this release

`WrapCarrier` and the `Carrier` type. No export lets a caller ask for them, so there is nothing to refuse; `doc.go` and README name them as not implemented.

## Changes elsewhere

None in the API of the root package. `go.mod` gains the direct requirements `github.com/aws/aws-lambda-go` v1.55.1 and `github.com/aws/aws-sdk-go-v2/config` v1.28.5, which was indirect. The release is MINOR.
