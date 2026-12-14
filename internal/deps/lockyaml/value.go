// Project: Tribunal contributors
// Author: Indrit Zeqiri

package lockyaml

import (
	"iter"
	"maps"
	"slices"
)

type Value struct {
	text   string
	fields map[string]Value
	items  []Value
	kind   Kind
}

func (v Value) Kind() Kind { return v.kind }

func (v Value) Text() (string, bool) { return v.text, v.kind == Scalar }

func (v Value) Field(key string) Value { return v.fields[key] }

func (v Value) FieldCount() int { return len(v.fields) }

func (v Value) Fields() iter.Seq2[string, Value] { return maps.All(v.fields) }

func (v Value) Items() iter.Seq[Value] { return slices.Values(v.items) }
