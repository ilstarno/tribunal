// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

const (
	cycloneMaxBytes = 8 << 20
	cycloneMaxRows  = 8192
	cycloneFormat   = "CycloneDX"
	cycloneSpec     = "1.6"
)

var (
	ErrCycloneDXInvalid     = errors.New("invalid CycloneDX inventory")
	ErrCycloneDXUnsupported = errors.New("unsupported CycloneDX inventory")
	ErrCycloneDXLimit       = errors.New("CycloneDX inventory exceeds limits")
)

func ReadCycloneDX(in io.Reader) ([]Dependency, error) {
	raw, err := io.ReadAll(io.LimitReader(in, cycloneMaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read CycloneDX inventory: %w", err)
	}
	if len(raw) > cycloneMaxBytes {
		return nil, ErrCycloneDXLimit
	}
	var inventory cycloneInventory
	if err := json.Unmarshal(raw, &inventory); err != nil ||
		inventory.Format == "" || inventory.Spec == "" || inventory.Components.Kind() != jsontext.KindBeginArray {
		return nil, ErrCycloneDXInvalid
	}
	if inventory.Format != cycloneFormat || inventory.Spec != cycloneSpec {
		return nil, ErrCycloneDXUnsupported
	}
	if cyclonePresent(inventory.Services) || cyclonePresent(inventory.Formulation) {
		return nil, ErrCycloneDXUnsupported
	}
	if err := cycloneSubject(inventory.Metadata); err != nil {
		return nil, err
	}
	return cycloneRows(inventory.Components)
}

type cycloneInventory struct {
	Format      string         `json:"bomFormat"`
	Spec        string         `json:"specVersion"`
	Components  jsontext.Value `json:"components"`
	Services    jsontext.Value `json:"services"`
	Metadata    jsontext.Value `json:"metadata"`
	Formulation jsontext.Value `json:"formulation"`
}

func cycloneSubject(metadata jsontext.Value) error {
	if !cyclonePresent(metadata) {
		return nil
	}
	if metadata.Kind() != jsontext.KindBeginObject {
		return ErrCycloneDXInvalid
	}
	var doc struct {
		Component jsontext.Value `json:"component"`
	}
	if err := json.Unmarshal(metadata, &doc); err != nil {
		return ErrCycloneDXInvalid
	}
	if !cyclonePresent(doc.Component) {
		return nil
	}
	if doc.Component.Kind() != jsontext.KindBeginObject {
		return ErrCycloneDXInvalid
	}
	var subject cycloneComponent
	if err := json.Unmarshal(doc.Component, &subject); err != nil {
		return ErrCycloneDXInvalid
	}
	if cyclonePresent(subject.Components) || cyclonePresent(subject.Services) {
		return ErrCycloneDXUnsupported
	}
	return nil
}

func cycloneRows(components jsontext.Value) ([]Dependency, error) {
	decoder := jsontext.NewDecoder(bytes.NewReader(components))
	if _, err := decoder.ReadToken(); err != nil {
		return nil, ErrCycloneDXInvalid
	}
	rows := make([]Dependency, 0)
	seen := make(map[cycloneIdentity]struct{})
	for decoder.PeekKind() != jsontext.KindEndArray {
		if len(rows) == cycloneMaxRows {
			return nil, ErrCycloneDXLimit
		}
		if decoder.PeekKind() != jsontext.KindBeginObject {
			return nil, ErrCycloneDXInvalid
		}
		var component cycloneComponent
		if err := json.UnmarshalDecode(decoder, &component); err != nil {
			return nil, ErrCycloneDXInvalid
		}
		row, key, err := component.dependency()
		if err != nil {
			return nil, err
		}
		if _, duplicate := seen[key]; duplicate {
			return nil, fmt.Errorf("%w: duplicate component identity", ErrCycloneDXUnsupported)
		}
		seen[key] = struct{}{}
		rows = append(rows, row)
	}
	if _, err := decoder.ReadToken(); err != nil {
		return nil, ErrCycloneDXInvalid
	}
	slices.SortFunc(rows, func(a, b Dependency) int { return strings.Compare(a.Locator, b.Locator) })
	return rows, nil
}

func cyclonePresent(value jsontext.Value) bool {
	return value.Kind() != jsontext.KindInvalid
}
