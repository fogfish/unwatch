//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"reflect"
	"strings"
	"time"

	"github.com/fogfish/gold"
)

const labelTag = "unwatch"

// labelled fills the struct L with one handle for each label, and returns the
// selection of the stream that has these labels. A field that cannot be a label
// is a mistake, which NewSchema reports.
func labelled[L, H any](of selection, handle func(selection) H) (by L, stream selection) {
	fields := reflect.ValueOf(&by).Elem()
	of.desc.labels, of.desc.mistake = labelsOf(fields.Type(), reflect.TypeFor[H]())
	if of.desc.mistake != "" {
		return by, of
	}

	for i, label := range of.desc.labels {
		if label != "" {
			fields.Field(i).Set(reflect.ValueOf(handle(of.with(label))))
		}
	}

	return by, of
}

// labelsOf returns the label of each field, "" for a blank one, or what is wrong
// with the struct.
func labelsOf(from, handle reflect.Type) (labels []string, mistake string) {
	if from.Kind() != reflect.Struct {
		return nil, from.String() + " is not a struct"
	}

	for i := range from.NumField() {
		field := from.Field(i)
		switch {
		case field.Type != handle:
			return nil, "field " + field.Name + " of " + from.String() + " is not a " + handle.String()
		case field.Name == "_":
			labels = append(labels, "")
		case !field.IsExported():
			return nil, "field " + field.Name + " of " + from.String() + " is not exported"
		default:
			labels = append(labels, labelOf(field))
		}
	}

	return labels, ""
}

func labelOf(field reflect.StructField) string {
	if name := field.Tag.Get(labelTag); name != "" {
		return name
	}

	return strings.ToLower(field.Name)
}

// LabelledCounter is the declaration of a counter in the namespace N, named by
// the type S, that has labels. Each label is a stream of its own. The labels are
// the fields of the struct L, each of type Counter:
//
//	type Reasons struct {
//		Timeout unwatch.Counter
//		Card    unwatch.Counter
//	}
//
//	failures.By.Card.Add(1)
//
// A label is the name of its field in lower case, or the tag of the field, such
// as `unwatch:"gift-card"`. Stored data holds the position of the field and not
// the label. Add a new field only at the end, and replace a removed one by a
// field of the same type with the name _, which keeps its position. NewSchema
// cannot detect a changed order. It refuses an L that is not a struct, and a
// field that has another type or is not exported.
//
// Do not assign to By. The declaration is otherwise immutable and safe for
// concurrent use, and its methods do not fail or panic. The zero value has the
// number zero, which NewSchema refuses.
type LabelledCounter[N, S, L any] struct {
	// By has the stream of each label.
	By L

	desc description
}

func labelledCounter[N, S, L any](desc description) LabelledCounter[N, S, L] {
	by, of := labelled[L](
		selection{desc: desc, name: nameOf[N, S], kind: TypeCounter},
		func(of selection) Counter { return Counter{of: of} },
	)

	return LabelledCounter[N, S, L]{By: by, desc: of.desc}
}

// Unit returns a copy of the declaration that counts in the given unit. An
// empty unit means Item.
func (s LabelledCounter[N, S, L]) Unit(unit Unit) LabelledCounter[N, S, L] {
	desc := s.desc
	desc.unit = unit
	return labelledCounter[N, S, L](desc)
}

func (s LabelledCounter[N, S, L]) unlabelled() selection {
	return selection{desc: s.desc, name: nameOf[N, S], kind: TypeCounter}
}

// Match selects the stream of the label with the given name, for a name that is
// known only at run time. Any other name selects the stream of the label
// "other".
func (s LabelledCounter[N, S, L]) Match(name string) Counter {
	return Counter{of: s.unlabelled().with(name)}
}

// Add makes a sample that adds the value to the counter, without a label. A
// negative value makes an invalid sample.
func (s LabelledCounter[N, S, L]) Add(value int64) Sample {
	return s.unlabelled().sample(value)
}

// URN identifies the stream, without a label. It is empty when N or S gives no
// usable name.
func (s LabelledCounter[N, S, L]) URN() gold.URN[N, S] {
	return gold.URN[N, S](nameOf[N, S]())
}

// LabelledGauge is the declaration of a gauge in the namespace N, named by the
// type S, that has labels. Each label is a stream of its own. The labels are the
// fields of the struct L, each of type Gauge:
//
//	type Goods struct {
//		Mug   unwatch.Gauge
//		Shirt unwatch.Gauge
//	}
//
//	stock.By.Shirt.Observe(1)
//
// LabelledCounter describes the names and the order of the fields.
//
// Do not assign to By. The declaration is otherwise immutable and safe for
// concurrent use, and its methods do not fail or panic. The zero value has the
// number zero, which NewSchema refuses.
type LabelledGauge[N, S, L any] struct {
	// By has the stream of each label.
	By L

	desc description
}

func labelledGauge[N, S, L any](desc description) LabelledGauge[N, S, L] {
	by, of := labelled[L](
		selection{desc: desc, name: nameOf[N, S], kind: TypeGauge},
		func(of selection) Gauge { return Gauge{of: of} },
	)

	return LabelledGauge[N, S, L]{By: by, desc: of.desc}
}

// Heartbeat returns a copy of the declaration with the given heartbeat, as
// GaugeStream.Heartbeat describes.
func (s LabelledGauge[N, S, L]) Heartbeat(d time.Duration) LabelledGauge[N, S, L] {
	desc := s.desc
	desc.heartbeat = d
	return labelledGauge[N, S, L](desc)
}

func (s LabelledGauge[N, S, L]) unlabelled() selection {
	return selection{desc: s.desc, name: nameOf[N, S], kind: TypeGauge}
}

// Match selects the stream of the label with the given name, for a name that is
// known only at run time. Any other name selects the stream of the label
// "other".
func (s LabelledGauge[N, S, L]) Match(name string) Gauge {
	return Gauge{of: s.unlabelled().with(name)}
}

// Observe makes a sample of the level of the gauge, without a label. Any value
// is valid.
func (s LabelledGauge[N, S, L]) Observe(value int64) Sample {
	return s.unlabelled().sample(value)
}

// URN identifies the stream, without a label. It is empty when N or S gives no
// usable name.
func (s LabelledGauge[N, S, L]) URN() gold.URN[N, S] {
	return gold.URN[N, S](nameOf[N, S]())
}

// LabelledHistogram is the declaration of a histogram in the namespace N, named
// by the type S, that has labels. Each label is a stream of its own. The labels
// are the fields of the struct L, each of type Histogram:
//
//	type Steps struct {
//		Cart    unwatch.Histogram
//		Payment unwatch.Histogram
//	}
//
//	latency.By.Payment.Observe(1)
//
// LabelledCounter describes the names and the order of the fields.
//
// Do not assign to By. The declaration is otherwise immutable and safe for
// concurrent use, and its methods do not fail or panic. The zero value has the
// number zero, which NewSchema refuses.
type LabelledHistogram[N, S, L any] struct {
	// By has the stream of each label.
	By L

	desc description
}

func labelledHistogram[N, S, L any](desc description) LabelledHistogram[N, S, L] {
	by, of := labelled[L](
		selection{desc: desc, name: nameOf[N, S], kind: TypeHistogram},
		func(of selection) Histogram { return Histogram{of: of} },
	)

	return LabelledHistogram[N, S, L]{By: by, desc: of.desc}
}

func (s LabelledHistogram[N, S, L]) unlabelled() selection {
	return selection{desc: s.desc, name: nameOf[N, S], kind: TypeHistogram}
}

// Match selects the stream of the label with the given name, for a name that is
// known only at run time. Any other name selects the stream of the label
// "other".
func (s LabelledHistogram[N, S, L]) Match(name string) Histogram {
	return Histogram{of: s.unlabelled().with(name)}
}

// Observe makes a sample of one observation, without a label. A negative value
// makes an invalid sample.
func (s LabelledHistogram[N, S, L]) Observe(value int64) Sample {
	return s.unlabelled().sample(value)
}

// URN identifies the stream, without a label. It is empty when N or S gives no
// usable name.
func (s LabelledHistogram[N, S, L]) URN() gold.URN[N, S] {
	return gold.URN[N, S](nameOf[N, S]())
}
