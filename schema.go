//
// Copyright (C) 2026 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/fogfish/unwatch
//

package unwatch

import (
	"cmp"
	"slices"
	"time"
)

type declaration interface {
	stream() Stream
}

func (s CounterStream[N, S]) stream() Stream {
	return Stream{urn: string(s.URN()), kind: TypeCounter, desc: s.desc}
}

func (s GaugeStream[N, S]) stream() Stream {
	return Stream{urn: string(s.URN()), kind: TypeGauge, desc: s.desc}
}

func (s HistogramStream[N, S]) stream() Stream {
	return Stream{urn: string(s.URN()), kind: TypeHistogram, desc: s.desc}
}

func (s LabelledCounter[N, S, L]) stream() Stream {
	return Stream{urn: string(s.URN()), kind: TypeCounter, desc: s.desc}
}

func (s LabelledGauge[N, S, L]) stream() Stream {
	return Stream{urn: string(s.URN()), kind: TypeGauge, desc: s.desc}
}

func (s LabelledHistogram[N, S, L]) stream() Stream {
	return Stream{urn: string(s.URN()), kind: TypeHistogram, desc: s.desc}
}

// Stream describes one stream of a schema. It is immutable and safe for
// concurrent use.
type Stream struct {
	urn  string
	kind StreamType
	desc description
}

// URN identifies the stream, without a label.
func (s Stream) URN() string {
	return s.urn
}

// Number returns the number of the stream, which stands for the URN in stored
// data. It is positive, and no other stream of the schema has it.
func (s Stream) Number() int {
	return s.desc.number
}

// Type returns the type of the stream.
func (s Stream) Type() StreamType {
	return s.kind
}

// Unit returns the unit of the stream, which is Item when the declaration names
// none.
func (s Stream) Unit() Unit {
	return cmp.Or(s.desc.unit, Item)
}

// Labels returns the labels of the stream. The position of a label is its
// index: "other" is at position 0, and the declared labels follow in the order
// of declaration. A removed label, declared as a field _, is "" and keeps its
// index. The caller owns the returned slice.
func (s Stream) Labels() []string {
	return table(s.desc.labels)
}

// Heartbeat returns the heartbeat of the stream. It is zero when the stream
// carries no value forward.
func (s Stream) Heartbeat() time.Duration {
	return s.desc.heartbeat
}

// Schema is the checked set of the streams of an application. It does not
// change after NewSchema and is safe for concurrent use. The zero value has no
// streams.
type Schema struct{ streams []Stream }

// NewSchema checks the declarations and collects them into a schema. Each one
// is made by a Domain: a CounterStream, a GaugeStream, a HistogramStream or the
// labelled form of one. The given slice is not retained. It reads the names of the Go types, so names set with
// gold.Register must be set before.
//
// It returns an empty schema and an error that matches ErrInvalidSchema when a
// declaration is nil, a Go type gives no usable name, a number is not positive,
// a number or a URN is used twice, the labels are not a struct with exported
// fields of type Counter, Gauge or Histogram as the stream needs, a label is
// declared twice, a label contains ":" or is "other", or a heartbeat is
// negative.
func NewSchema(streams ...declaration) (Schema, error) {
	checked := make([]Stream, 0, len(streams))

	for i, declared := range streams {
		stream, err := checkStream(i+1, declared, checked)
		if err != nil {
			return Schema{}, err
		}
		checked = append(checked, stream)
	}

	return Schema{streams: checked}, nil
}

// Streams returns the streams in the order given to NewSchema. The caller owns
// the returned slice.
func (s Schema) Streams() []Stream {
	return slices.Clone(s.streams)
}

func checkStream(position int, declared declaration, earlier []Stream) (Stream, error) {
	stream, present := describe(declared)
	if !present {
		return Stream{}, errNilStream.With(ErrInvalidSchema, position)
	}

	return stream, cmp.Or(
		checkName(position, stream),
		checkNumber(stream),
		checkLabels(stream),
		checkHeartbeat(stream),
		checkUnusedNumber(stream, earlier),
		checkUnusedURN(stream, earlier),
	)
}

func describe(declared declaration) (stream Stream, present bool) {
	defer func() { present = recover() == nil }()

	return declared.stream(), true
}

func checkName(position int, stream Stream) error {
	if stream.urn == "" {
		return errNamelessStream.With(ErrInvalidSchema, position, stream.desc.number)
	}

	return nil
}

func checkNumber(stream Stream) error {
	if stream.desc.number <= 0 {
		return errNumberNotPositive.With(ErrInvalidSchema, stream.urn, stream.desc.number)
	}

	return nil
}

func checkLabels(stream Stream) error {
	if stream.desc.mistake != "" {
		return errLabelsType.With(ErrInvalidSchema, stream.urn, stream.desc.mistake)
	}

	for i, label := range stream.desc.labels {
		if label == "" {
			continue
		}
		if !valid(label) {
			return errLabelNotAllowed.With(ErrInvalidSchema, stream.urn, label)
		}
		if slices.Contains(stream.desc.labels[:i], label) {
			return errLabelTwice.With(ErrInvalidSchema, stream.urn, label)
		}
	}

	return nil
}

func checkHeartbeat(stream Stream) error {
	if stream.desc.heartbeat < 0 {
		return errNegativeHeartbeat.With(ErrInvalidSchema, stream.urn, stream.desc.heartbeat)
	}

	return nil
}

func checkUnusedNumber(stream Stream, earlier []Stream) error {
	i := slices.IndexFunc(earlier, func(x Stream) bool { return x.desc.number == stream.desc.number })
	if i >= 0 {
		return errNumberTwice.With(ErrInvalidSchema, stream.desc.number, earlier[i].urn, stream.urn)
	}

	return nil
}

func checkUnusedURN(stream Stream, earlier []Stream) error {
	i := slices.IndexFunc(earlier, func(x Stream) bool { return x.urn == stream.urn })
	if i >= 0 {
		return errURNTwice.With(ErrInvalidSchema, stream.urn, earlier[i].desc.number, stream.desc.number)
	}

	return nil
}
