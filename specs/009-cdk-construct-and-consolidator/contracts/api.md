# Contract: exported Go API

Nothing else is exported for this feature. All additions are MINOR; the changed key names break the stored format and are announced with `[minor]`.

## Package `github.com/fogfish/unwatch`

```go
// NewDatabase returns the database that is stored under the name.
func NewDatabase(name string) (Database, error)

// FormatArchives returns the serialised form of archives.
func FormatArchives(archives []Archive) string

// ParseArchives reads what FormatArchives wrote.
func ParseArchives(text string) ([]Archive, error)

// FormatSchema returns the serialised form of a schema: the number and the type
// of each stream.
func FormatSchema(schema Schema) string

// ParseSchema reads what FormatSchema wrote, into a schema for Encode and Decode.
func ParseSchema(text string) (Schema, error)

// Between returns new Rows of the same step with the cells whose row starts at
// from or later and before to.
func (r *Rows) Between(from, to time.Time) *Rows
```

- **Errors**: `NewDatabase` returns `ErrInvalidKey`, `ParseArchives` `ErrInvalidConfig` and `ParseSchema` `ErrInvalidSchema`. With an error the value is zero. The error of `NewDatabase` does not hold the name.
- **Round trip**: `ParseArchives(FormatArchives(a))` equals `a` for archives that `Config.Resolve` returned. `FormatArchives` checks nothing. `FormatSchema` of a schema without streams is `""`, which `ParseSchema` refuses.
- **`Between`** changes nothing and shares no data that can change with `r`. `from` after `to`, or a nil or zero `Rows`, gives `Rows` without cells; those of a nil or zero `Rows` are zero.
- **Panics**: none, for any input. All functions are safe for concurrent use; `Between` as far as nobody changes `r`.

## Package `github.com/fogfish/unwatch/consolidator`

```go
// Config holds the optional settings of a Consolidator.
type Config struct {
	Archives []unwatch.Archive // default: the archives of unwatch.Config{}
	Logger   *slog.Logger      // default: nothing is logged
}

// New returns the Consolidator that writes to the store.
func New(config Config, schema unwatch.Schema, store unwatch.Store) (*Consolidator, error)

type Consolidator struct{ /* unexported */ }

// Handle is the handler of the stream of the table.
func (c *Consolidator) Handle(ctx context.Context, event events.DynamoDBEvent) (events.DynamoDBEventResponse, error)
```

- **Errors of `New`**: `unwatch.ErrInvalidConfig` for archives that `Config.Resolve` refuses for a reason other than `LateLimit`, for a schema without streams and for a nil store.
- **`Handle`** follows [data-model.md](../data-model.md), "What becomes of a record". A nil context stands for `context.Background`, as everywhere in the library. The response lists the sequence number of each failed record, in the order of the batch. The error is nil, except `unwatch.ErrInvalidConfig` for a `Consolidator` that `New` did not make.
- **It needs a mapping with `ReportBatchItemFailures`.** Without it Lambda takes every batch as successful, and failed records are lost. The GoDoc says so.
- **Logs**: one line for each failed record, with the sort key and the reason, never with the database or the content.
- **Concurrency**: safe for concurrent use if the store is. It starts no goroutine, keeps no state between calls and needs no `Close`.
- **Panics**: none, for any event.

## Package `github.com/fogfish/unwatch/iac`

```go
// New creates the infrastructure of one Unwatch deployment.
func New(scope constructs.Construct, id string, schema unwatch.Schema, props Props) (*Infrastructure, error)

type Props struct {
	Config        unwatch.Config
	TableName     string
	RemovalPolicy awscdk.RemovalPolicy
	Alarm         bool
}

type Infrastructure struct{ /* unexported */ }

func (*Infrastructure) Table() awsdynamodb.ITable
func (*Infrastructure) Alarm() awscloudwatch.Alarm
func (*Infrastructure) GrantWrite(grantee awsiam.IGrantable)
func (*Infrastructure) GrantRead(grantee awsiam.IGrantable)
```

- **Errors of `New`**: those of `Config.Resolve`; `unwatch.ErrInvalidConfig` for a schema without streams, for a `Props.TableName` or a `Props.RemovalPolicy` that cannot be used, and for settings above 4 KB; and an error with the cause when CDK or scud panics. All but the last are found before anything is created. Stop the synthesis on any error.
- **`Props.TableName`**, when it is given and is no CDK token, has 3 to 255 characters of `A-Z`, `a-z`, `0-9`, `_`, `-` and `.`, the naming rule of DynamoDB. The error names `TableName`.
- **`Props.RemovalPolicy`** is one that both a table and a bucket can have: none (zero), `DESTROY`, `RETAIN` or `RETAIN_ON_UPDATE_OR_DELETE`. `SNAPSHOT`, and any other value, is refused. The error names `RemovalPolicy`.
- **`Alarm`** returns nil unless `Props.Alarm` is set and the configuration has at least two archives. The interface is nil too, not a nil pointer inside it.
- **Grants** give one action each: `dynamodb:UpdateItem` and `dynamodb:Query`, on the table only. A nil grantee, or a failure of CDK, is an error annotation on the construct, which stops the CDK command line.
- **Grants also pass the table name** (BUG-001): they set `ddb.TableVariable` on a grantee that has `AddEnvironment`, and replace a value that the client gave it. Another `awslambda.IFunction` gets the permission and a warning annotation that names the variable. Any other grantee, such as a role, gets the permission only, and the client passes the name. A function that a grant of another `Infrastructure` has configured gets neither, and the construct an error annotation. [infrastructure.md](infrastructure.md#grants) has the table.
- **Concurrency**: not safe for concurrent use, like every CDK construct.
- **Synthesis** needs Node.js and the Go toolchain, and builds the consolidator in the working directory, which must be in the module of the client.

## Changes of `github.com/fogfish/unwatch/store/ddb`

No signature changes. The key attributes are `prefix` and `suffix`, and `Append` returns 6 bytes more for the same item.

Two exports are added (BUG-001):

```go
// TableVariable is the environment variable that holds the name of the table.
// The grants of package iac set it.
const TableVariable = "CONFIG_UNWATCH_DDB"

// FromEnvironment is New for the table that TableVariable names.
func FromEnvironment(client dynamo.DynamoDB, config unwatch.Config) (*Store, error)
```

- **Errors of `FromEnvironment`**: `unwatch.ErrInvalidConfig` when the variable is missing or empty, with a message that names the variable, `GrantWrite` and `GrantRead`; otherwise those of `New`.
- It reads this one variable, once, in the call, and nothing else of the environment. `New` reads none, and refuses an empty table name also when the variable is set.
- **Panics**: none. It is safe for concurrent use.

## Not in this release

Queue mode, with its queue and aggregator, stays refused by `Config.Resolve` with `unwatch.ErrNotImplemented`, and so by `iac.New`. The other items that the issue excludes have no export through which a caller could ask for them; README and `doc.go` list them as far as they belong to the library.
