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
	spdxMaxBytes        = 8 << 20
	spdxMaxPackages     = 8192
	spdxSpec            = "SPDX-2.3"
	spdxDocumentID      = "SPDXRef-DOCUMENT"
	spdxPackageIDPrefix = "SPDXRef-"
	spdxMaxIDBytes      = 1024
	spdxPackageLocator  = "packages/"
)

var (
	ErrSPDXInvalid     = errors.New("invalid SPDX inventory")
	ErrSPDXUnsupported = errors.New("unsupported SPDX inventory")
	ErrSPDXLimit       = errors.New("SPDX inventory exceeds limits")
)

type spdxInventory struct {
	Version  string         `json:"spdxVersion"`
	ID       string         `json:"SPDXID"`
	Packages jsontext.Value `json:"packages"`
}

func ReadSPDX(in io.Reader) ([]Dependency, error) {
	raw, err := io.ReadAll(io.LimitReader(in, spdxMaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read SPDX inventory: %w", err)
	}
	if len(raw) > spdxMaxBytes {
		return nil, ErrSPDXLimit
	}
	var inventory spdxInventory
	if err := json.Unmarshal(raw, &inventory); err != nil ||
		inventory.ID != spdxDocumentID || inventory.Packages.Kind() != jsontext.KindBeginArray {
		return nil, ErrSPDXInvalid
	}
	if inventory.Version != spdxSpec {
		return nil, ErrSPDXUnsupported
	}
	return spdxRows(inventory.Packages)
}

func spdxRows(packages jsontext.Value) ([]Dependency, error) {
	decoder := jsontext.NewDecoder(bytes.NewReader(packages))
	if _, err := decoder.ReadToken(); err != nil {
		return nil, ErrSPDXInvalid
	}
	rows := make([]Dependency, 0)
	seenIDs := make(map[string]struct{})
	seenCoordinates := make(map[spdxCoordinate]struct{})
	for decoder.PeekKind() != jsontext.KindEndArray {
		if len(seenIDs) == spdxMaxPackages {
			return nil, ErrSPDXLimit
		}
		if decoder.PeekKind() != jsontext.KindBeginObject {
			return nil, ErrSPDXInvalid
		}
		var item spdxPackage
		if err := json.UnmarshalDecode(decoder, &item); err != nil || !validSPDXPackageID(item.ID) {
			return nil, ErrSPDXInvalid
		}
		if _, duplicate := seenIDs[item.ID]; duplicate {
			return nil, ErrSPDXInvalid
		}
		seenIDs[item.ID] = struct{}{}
		row, coordinate, eligible, err := item.dependency()
		if err != nil {
			return nil, err
		}
		if !eligible {
			continue
		}
		if _, duplicate := seenCoordinates[coordinate]; duplicate {
			continue
		}
		seenCoordinates[coordinate] = struct{}{}
		rows = append(rows, row)
	}
	if _, err := decoder.ReadToken(); err != nil {
		return nil, ErrSPDXInvalid
	}
	slices.SortFunc(rows, func(a, b Dependency) int { return strings.Compare(a.Locator, b.Locator) })
	return rows, nil
}

func validSPDXPackageID(id string) bool {
	suffix, ok := strings.CutPrefix(id, spdxPackageIDPrefix)
	if !ok || id == spdxDocumentID || len(suffix) == 0 || len(id) > spdxMaxIDBytes {
		return false
	}
	for _, c := range suffix {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == '.' || c == '-' {
			continue
		}
		return false
	}
	return true
}
