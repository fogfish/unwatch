//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch_test

import (
	stderrors "errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fogfish/gold"
	"github.com/fogfish/it/v2"
	"github.com/fogfish/unwatch"
)

type (
	Generic[T any] struct{}
	Blank          struct{}
	Colon          struct{}
)

func init() {
	gold.Register[Blank]("")
	gold.Register[Colon]("a:b")
}

func streamsOf(t *testing.T, schema unwatch.Schema, err error, size int) []unwatch.Stream {
	t.Helper()

	it.Then(t).Must(it.Nil(err))
	streams := schema.Streams()
	it.Then(t).Must(it.Equal(len(streams), size))

	return streams
}

func refused(t *testing.T, schema unwatch.Schema, err error, texts ...string) {
	t.Helper()

	it.Then(t).Must(
		it.True(stderrors.Is(err, unwatch.ErrInvalidSchema)),
	)
	it.Then(t).Should(
		it.Equal(len(schema.Streams()), 0),
	)
	for _, text := range texts {
		it.Then(t).Should(
			it.String(err.Error()).Contain(text),
		)
	}
}

func argumentsFor[D any](_ func(...D) (unwatch.Schema, error), size int) []D {
	return make([]D, size)
}

type expectedStream struct {
	urn       string
	number    int
	kind      unwatch.StreamType
	unit      unwatch.Unit
	labels    []string
	heartbeat time.Duration
}

func described(t *testing.T, stream unwatch.Stream, expected expectedStream) {
	t.Helper()

	it.Then(t).Should(
		it.Equal(stream.URN(), expected.urn),
		it.Equal(stream.Number(), expected.number),
		it.Equal(stream.Type(), expected.kind),
		it.Equal(stream.Unit(), expected.unit),
		it.Seq(stream.Labels()).Equal(expected.labels...),
		it.Equal(stream.Heartbeat(), expected.heartbeat),
	)
}

// Scenario 2.1 from specs/001-schema-and-stream-identity/spec.md
func TestSchemaHoldsStreamsInOrder(t *testing.T) {
	t.Parallel()

	schema, err := gatewaySchema()
	streams := streamsOf(t, schema, err, 4)

	for i, expected := range []expectedStream{
		{"urn:gateway:requests", 1, unwatch.TypeCounter, unwatch.Item, []string{"other"}, 0},
		{"urn:gateway:errors", 2, unwatch.TypeCounter, unwatch.Item, []string{"other"}, 0},
		{"urn:gateway:latency", 3, unwatch.TypeHistogram, unwatch.Millisecond, []string{"other", "query", "mutate"}, 0},
		{"urn:gateway:storage", 4, unwatch.TypeGauge, unwatch.Byte, []string{"other"}, 24 * time.Hour},
	} {
		described(t, streams[i], expected)
	}
}

// Scenario 2.2 from specs/001-schema-and-stream-identity/spec.md
func TestSchemaRefusesDuplicateNumber(t *testing.T) {
	t.Parallel()

	schema, err := unwatch.NewSchema(
		gateway.Counter[Requests](7001),
		gateway.Counter[Errors](7001),
	)

	refused(t, schema, err, "urn:gateway:requests", "urn:gateway:errors", "7001")
}

// Scenario 2.3 from specs/001-schema-and-stream-identity/spec.md
func TestSchemaRefusesNumberNotPositive(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		number int
		text   string
	}{
		"zero":     {0, "0"},
		"negative": {-7002, "-7002"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			schema, err := unwatch.NewSchema(gateway.Counter[Requests](c.number))

			refused(t, schema, err, "urn:gateway:requests", c.text)
		})
	}
}

// Scenario 2.4 from specs/001-schema-and-stream-identity/spec.md
func TestSchemaRefusesDuplicateLabel(t *testing.T) {
	t.Parallel()

	t.Run("by name", func(t *testing.T) {
		t.Parallel()

		schema, err := unwatch.NewSchema(gateway.CounterBy[Requests, struct {
			Query unwatch.Counter
			QUERY unwatch.Counter
		}](1))

		refused(t, schema, err, "urn:gateway:requests", `"query"`)
	})

	t.Run("by tag", func(t *testing.T) {
		t.Parallel()

		schema, err := unwatch.NewSchema(gateway.CounterBy[Requests, struct {
			Query  unwatch.Counter
			Mutate unwatch.Counter `unwatch:"query"`
		}](1))

		refused(t, schema, err, "urn:gateway:requests", `"query"`)
	})
}

// Scenario 2.5 from specs/001-schema-and-stream-identity/spec.md
func TestSchemaRefusesLabelNotAllowed(t *testing.T) {
	t.Parallel()

	check := func(name, quoted string, schema unwatch.Schema, err error) {
		t.Run(name, func(t *testing.T) {
			refused(t, schema, err, "urn:gateway:requests", quoted)
		})
	}

	colon, errColon := unwatch.NewSchema(gateway.CounterBy[Requests, struct {
		A unwatch.Counter `unwatch:"a:b"`
	}](1))
	check("colon", `"a:b"`, colon, errColon)

	reserved, errReserved := unwatch.NewSchema(gateway.CounterBy[Requests, struct {
		Other unwatch.Counter
	}](1))
	check("reserved", `"other"`, reserved, errReserved)
}

func TestSchemaRefusesLabelsThatAreNoSelections(t *testing.T) {
	t.Parallel()

	check := func(name, text string, schema unwatch.Schema, err error) {
		t.Run(name, func(t *testing.T) {
			refused(t, schema, err, "urn:gateway:requests", text)
		})
	}

	text, errText := unwatch.NewSchema(gateway.CounterBy[Requests, string](1))
	check("no struct", "string is not a struct", text, errText)

	open, errOpen := unwatch.NewSchema(gateway.CounterBy[Requests, any](1))
	check("interface", "is not a struct", open, errOpen)

	pointer, errPointer := unwatch.NewSchema(gateway.CounterBy[Requests, *Access](1))
	check("pointer", "is not a struct", pointer, errPointer)

	kind, errKind := unwatch.NewSchema(gateway.CounterBy[Requests, Operations](1))
	check("another type", "field Query of ", kind, errKind)

	blank, errBlank := unwatch.NewSchema(gateway.CounterBy[Requests, struct{ _ int }](1))
	check("blank of another type", "field _ of ", blank, errBlank)

	hidden, errHidden := unwatch.NewSchema(gateway.CounterBy[Requests, struct {
		query unwatch.Counter
	}](1))
	check("not exported", "field query of ", hidden, errHidden)
}

// Scenario 2.6 from specs/001-schema-and-stream-identity/spec.md
func TestSchemaRefusesDuplicateURN(t *testing.T) {
	t.Parallel()

	schema, err := unwatch.NewSchema(
		gateway.Counter[Requests](7001),
		gateway.Gauge[Requests](7002, unwatch.Item),
	)

	refused(t, schema, err, "urn:gateway:requests", "7001", "7002")
}

// Scenario 2.7 from specs/001-schema-and-stream-identity/spec.md
func TestSchemaRefusesNegativeHeartbeat(t *testing.T) {
	t.Parallel()

	schema, err := unwatch.NewSchema(storage.Heartbeat(-90 * time.Second))

	refused(t, schema, err, "urn:gateway:storage", "-1m30s")
}

// Scenario 2.8 from specs/001-schema-and-stream-identity/spec.md
func TestSchemaRefusesTypeWithoutName(t *testing.T) {
	t.Parallel()

	check := func(name string, schema unwatch.Schema, err error) {
		t.Run(name, func(t *testing.T) {
			refused(t, schema, err, "position 3", "7003")
		})
	}

	slice, errSlice := unwatch.NewSchema(requests, errors, gateway.Counter[[]string](7003))
	check("slice", slice, errSlice)

	generic, errGeneric := unwatch.NewSchema(requests, errors, gateway.Counter[Generic[int]](7003))
	check("generic", generic, errGeneric)

	blank, errBlank := unwatch.NewSchema(requests, errors, gateway.Counter[Blank](7003))
	check("registered empty", blank, errBlank)

	colon, errColon := unwatch.NewSchema(requests, errors, gateway.Counter[Colon](7003))
	check("registered with colon", colon, errColon)

	space, errSpace := unwatch.NewSchema(requests, errors, unwatch.Domain[[]string]{}.Counter[Requests](7003))
	check("namespace", space, errSpace)
}

func TestStreamHasUnitOfMoney(t *testing.T) {
	t.Parallel()

	schema, err := unwatch.NewSchema(requests.Unit(unwatch.Cent))

	it.Then(t).Should(
		it.Equal(streamsOf(t, schema, err, 1)[0].Unit(), "cent"),
	)
}

func TestSchemaRefusesMissingStream(t *testing.T) {
	t.Parallel()

	t.Run("nil interface", func(t *testing.T) {
		t.Parallel()

		schema, err := unwatch.NewSchema(requests, nil)

		refused(t, schema, err, "position 2")
	})

	t.Run("nil pointer", func(t *testing.T) {
		t.Parallel()

		schema, err := unwatch.NewSchema(requests, (*unwatch.CounterStream[Gateway, Errors])(nil))

		refused(t, schema, err, "position 2")
	})
}

func TestSchemaRefusesZeroDeclaration(t *testing.T) {
	t.Parallel()

	check := func(name string, schema unwatch.Schema, err error) {
		t.Run(name, func(t *testing.T) {
			refused(t, schema, err, "urn:gateway:requests", "0")
		})
	}

	counter, errCounter := unwatch.NewSchema(unwatch.CounterStream[Gateway, Requests]{})
	check("counter", counter, errCounter)

	gauge, errGauge := unwatch.NewSchema(unwatch.GaugeStream[Gateway, Requests]{})
	check("gauge", gauge, errGauge)

	histogram, errHistogram := unwatch.NewSchema(unwatch.HistogramStream[Gateway, Requests]{})
	check("histogram", histogram, errHistogram)

	labelled, errLabelled := unwatch.NewSchema(unwatch.LabelledCounter[Gateway, Requests, Access]{})
	check("labelled", labelled, errLabelled)
}

func TestSchemaReportsFirstMistake(t *testing.T) {
	t.Parallel()

	schema, err := unwatch.NewSchema(
		gateway.Counter[Requests](0),
		gateway.Counter[Errors](-1),
	)

	refused(t, schema, err, "urn:gateway:requests")
	it.Then(t).Should(
		it.True(!strings.Contains(err.Error(), "urn:gateway:errors")),
	)
}

func TestSchemaHoldsOnlyWhatIsGiven(t *testing.T) {
	t.Parallel()

	empty, errEmpty := unwatch.NewSchema()
	single, errSingle := unwatch.NewSchema(requests)

	streamsOf(t, empty, errEmpty, 0)
	streamsOf(t, single, errSingle, 1)
}

func TestSchemaDoesNotChange(t *testing.T) {
	t.Parallel()

	arguments := argumentsFor(unwatch.NewSchema, 2)
	arguments[0], arguments[1] = requests, errors

	schema, err := unwatch.NewSchema(arguments...)
	arguments[0], arguments[1] = storage, nil

	streams := streamsOf(t, schema, err, 2)
	streams[0] = unwatch.Stream{}

	it.Then(t).Should(
		it.Equal(schema.Streams()[0].URN(), "urn:gateway:requests"),
		it.Equal(schema.Streams()[1].URN(), "urn:gateway:errors"),
	)
}

func TestSchemaIsSharedByGoroutines(t *testing.T) {
	t.Parallel()

	schema, err := gatewaySchema()
	streamsOf(t, schema, err, 4)

	var group sync.WaitGroup
	for range 8 {
		group.Go(func() { deriveFrom(t, schema) })
	}
	group.Wait()
}

func deriveFrom(t *testing.T, schema unwatch.Schema) {
	t.Helper()

	latencies := schema.Streams()[2]
	labelled := gateway.HistogramBy[Latency, WiderOperations](numLatency, unwatch.Millisecond)
	written := requests.Unit(unwatch.Byte)
	beating := storage.Heartbeat(time.Hour)
	derived, errDerived := unwatch.NewSchema(written, labelled, beating)

	it.Then(t).Should(
		it.Nil(errDerived),
		it.Equal(len(derived.Streams()), 3),
		it.Seq(latencies.Labels()).Equal("other", "query", "mutate"),
		it.Equal(labelled.By.Delete.Observe(1).URN(), "urn:gateway:latency:delete"),
		it.Equal(latency.By.Query.Observe(1).URN(), "urn:gateway:latency:query"),
	)
}
