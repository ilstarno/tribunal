// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reviewmeta

import (
	"strings"
	"unicode/utf8"
)

type fieldState string
type valueSource string

const (
	observed      fieldState  = "observed"
	notCollected  fieldState  = "not-collected"
	notApplicable fieldState  = "not-applicable"
	journal       valueSource = "journal"
	derived       valueSource = "derived"
	catalog       valueSource = "catalog"
)

type recordField struct {
	ID     string      `xml:"id,attr"`
	Kind   Kind        `xml:"kind,attr"`
	State  fieldState  `xml:"state,attr"`
	Source valueSource `xml:"source,attr,omitempty"`
	Value  string      `xml:"value,omitempty"`
}

func withValue(field Field, value knownValue) (recordField, bool) {
	if field.Kind != value.kind || value.value == "" || !utf8.ValidString(value.value) || strings.ContainsFunc(value.value, outsideXMLText) {
		return recordField{}, false
	}
	return recordField{ID: field.ID, Kind: field.Kind, State: observed, Source: value.source, Value: value.value}, true
}

type knownValue struct {
	kind   Kind
	source valueSource
	value  string
}

func outsideXMLText(r rune) bool {
	return (r < ' ' && r != '\t' && r != '\n' && r != '\r') || r == '\uFFFE' || r == '\uFFFF'
}
