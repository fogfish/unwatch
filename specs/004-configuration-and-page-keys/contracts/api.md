# Contract: Public API of Configuration and Page Keys

Package `github.com/fogfish/unwatch`. All of it is new; nothing existing changes. The checks and their order are in [data-model.md](../data-model.md).

```go
// Sink is where a flush goes. The zero value is Direct.
type Sink int

const (
	Direct Sink = iota // the Recorder writes to the store itself
	Queue              // not implemented yet; Resolve refuses it
)

// EveryInvocation, as FlushInterval, flushes on every invocation.
const EveryInvocation time.Duration = -1

// Config is the configuration of a deployment. The zero value of each field
// means its default.
type Config struct {
	Sink          Sink
	FlushInterval time.Duration // 60 s
	FlushTimeout  time.Duration // 1 s
	Window        time.Duration // 300 s
	LateLimit     time.Duration // 24 h
	Archives      []Archive     // the three archives of section 6.3
}

// Resolve returns a checked copy with every default filled in.
func (Config) Resolve() (Config, error)

// Archive is one resolution of the history. Its fields have no defaults.
type Archive struct {
	ID        int
	Step      time.Duration
	Page      time.Duration
	Retention time.Duration
}

// At returns the slot that holds the time.
func (Archive) At(t time.Time) (Slot, error)

// Slot is the place of a time in an archive.
type Slot struct{ /* unexported */ }

func (Slot) Page() int64
func (Slot) Row() int64
func (Slot) Expiry() time.Time
func (Slot) SortKey(chunk int) (string, error)

const ErrInvalidConfig  = faults.Type("invalid config")
const ErrNotImplemented = faults.Type("not implemented")
const ErrOutOfRange     = faults.Type("out of range")
```

## Guarantees

- **Errors**: matched with `errors.Is`. `Resolve` returns `ErrInvalidConfig` or `ErrNotImplemented`, `At` returns `ErrInvalidConfig` or `ErrOutOfRange`, and `SortKey` returns `ErrOutOfRange`. With an error the other result is the zero value. A zero `Config` stands for the defaults, so the error must be checked.
- **Error texts**: an error about an archive contains `archive N`, with its id. Any other error of `Resolve` contains the name of the field.
- **No panic** on any input, the zero `Archive` and the zero `Slot` included.
- **Ownership**: `Resolve` neither changes nor keeps the list of archives, and the caller owns the returned one.
- **Concurrency**: all methods only read their receiver. `Sink`, `Archive` and `Slot` are plain values; the owner of a `Config` can change its fields and its copies share the list of archives, so goroutines may share a `Config` while nobody changes it.
- **Purity**: no clock, no environment, no time zone. `Expiry` is in UTC and has whole seconds, so `Expiry().Unix()` is the stored value.
- **Permanence**: the text of a sort key is a stored format. It does not change within a major version.
