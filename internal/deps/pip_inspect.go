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
	"unicode"
)

const (
	pipInspectMaxBytes = 8 << 20
	pipInspectMaxRows  = 8192
	pipInspectMaxText  = 256
	pipInspectVersion  = "1"
	pipInspectLocation = "installed/"
)

var (
	ErrPipInspectInvalid     = errors.New("invalid pip inspect inventory")
	ErrPipInspectUnsupported = errors.New("unsupported pip inspect inventory")
	ErrPipInspectLimit       = errors.New("pip inspect inventory exceeds limits")
)

func ReadPipInspect(in io.Reader) ([]Dependency, error) {
	data, err := io.ReadAll(io.LimitReader(in, pipInspectMaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read pip inspect report: %w", err)
	}
	if len(data) > pipInspectMaxBytes {
		return nil, ErrPipInspectLimit
	}
	var report pipInspectReport
	if err := json.Unmarshal(data, &report); err != nil || !validPipInspectText(report.Version) ||
		!validPipInspectText(report.PipVersion) || report.Installed.Kind() != jsontext.KindBeginArray ||
		!validPipInspectEnvironment(report.Environment) {
		return nil, ErrPipInspectInvalid
	}
	if report.Version != pipInspectVersion {
		return nil, ErrPipInspectUnsupported
	}
	return readPipInstalledRows(report.Installed)
}

type pipInspectReport struct {
	Version     string         `json:"version"`
	PipVersion  string         `json:"pip_version"`
	Installed   jsontext.Value `json:"installed"`
	Environment jsontext.Value `json:"environment"`
}

func validPipInspectEnvironment(raw jsontext.Value) bool {
	if raw.Kind() != jsontext.KindBeginObject {
		return false
	}
	decoder := jsontext.NewDecoder(bytes.NewReader(raw))
	if !pipInspectKind(decoder, jsontext.KindBeginObject) {
		return false
	}
	for decoder.PeekKind() != jsontext.KindEndObject {
		if !pipInspectKind(decoder, jsontext.KindString) || !pipInspectKind(decoder, jsontext.KindString) {
			return false
		}
	}
	return pipInspectKind(decoder, jsontext.KindEndObject)
}

func validPipInspectText(value string) bool {
	return len(value) > 0 && len(value) <= pipInspectMaxText &&
		strings.TrimSpace(value) == value && strings.IndexFunc(value, unicode.IsControl) < 0
}

func readPipInstalledRows(raw jsontext.Value) ([]Dependency, error) {
	decoder := jsontext.NewDecoder(bytes.NewReader(raw))
	if !pipInspectKind(decoder, jsontext.KindBeginArray) {
		return nil, ErrPipInspectInvalid
	}
	rows := make([]Dependency, 0)
	seen := make(map[string]struct{})
	for decoder.PeekKind() != jsontext.KindEndArray {
		if len(rows) == pipInspectMaxRows {
			return nil, ErrPipInspectLimit
		}
		var installed pipInstalled
		if err := json.UnmarshalDecode(decoder, &installed); err != nil {
			return nil, ErrPipInspectInvalid
		}
		row, err := installed.dependency()
		if err != nil {
			return nil, err
		}
		if _, duplicate := seen[row.Name]; duplicate {
			return nil, fmt.Errorf("%w: duplicate normalized package name", ErrPipInspectUnsupported)
		}
		seen[row.Name] = struct{}{}
		rows = append(rows, row)
	}
	if !pipInspectKind(decoder, jsontext.KindEndArray) {
		return nil, ErrPipInspectInvalid
	}
	slices.SortFunc(rows, func(a, b Dependency) int { return strings.Compare(a.Name, b.Name) })
	return rows, nil
}

func pipInspectKind(decoder *jsontext.Decoder, kind jsontext.Kind) bool {
	token, err := decoder.ReadToken()
	return err == nil && token.Kind() == kind
}
