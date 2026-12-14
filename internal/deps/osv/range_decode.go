// Project: Tribunal contributors
// Author: Indrit Zeqiri

package osv

import (
	"bytes"
	"encoding/json/jsontext"
)

const (
	introducedEvent   = "introduced"
	fixedEvent        = "fixed"
	lastAffectedEvent = "last_affected"
	limitEvent        = "limit"
)

func decodeSemverEvents(raw jsontext.Value) ([]semverEvent, error) {
	decoder := jsontext.NewDecoder(bytes.NewReader(raw))
	if !readRangeKind(decoder, jsontext.KindBeginArray) {
		return nil, errSemverMalformed
	}
	var events []semverEvent
	for decoder.PeekKind() != jsontext.KindEndArray {
		if len(events) == maxSemverEvents {
			return nil, errSemverUnsupported
		}
		event, err := decodeSemverEvent(decoder)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	if !readRangeKind(decoder, jsontext.KindEndArray) {
		return nil, errSemverMalformed
	}
	return events, nil
}

func decodeSemverEvent(decoder *jsontext.Decoder) (semverEvent, error) {
	if !readRangeKind(decoder, jsontext.KindBeginObject) {
		return semverEvent{}, errSemverMalformed
	}
	key, err := decoder.ReadToken()
	if err != nil || key.Kind() != jsontext.KindString {
		return semverEvent{}, errSemverMalformed
	}
	name := key.String()
	value, err := decoder.ReadToken()
	if err != nil || value.Kind() != jsontext.KindString {
		return semverEvent{}, errSemverMalformed
	}
	version := value.String()
	if version == "" || !readRangeKind(decoder, jsontext.KindEndObject) {
		return semverEvent{}, errSemverMalformed
	}
	switch name {
	case introducedEvent:
		return semverEvent{Introduced: &version}, nil
	case fixedEvent:
		return semverEvent{Fixed: &version}, nil
	case lastAffectedEvent:
		return semverEvent{LastAffected: &version}, nil
	case limitEvent:
		return semverEvent{Limit: &version}, nil
	default:
		return semverEvent{}, errSemverMalformed
	}
}

func readRangeKind(decoder *jsontext.Decoder, kind jsontext.Kind) bool {
	token, err := decoder.ReadToken()
	return err == nil && token.Kind() == kind
}
