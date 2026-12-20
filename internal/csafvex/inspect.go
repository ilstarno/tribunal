// Project: Tribunal contributors
// Author: Indrit Zeqiri

package csafvex

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"

	"github.com/ilstarno/tribunal/internal/snapshotjson"
)

const (
	documentKey        = "document"
	categoryKey        = "category"
	versionKey         = "csaf_version"
	vulnerabilitiesKey = "vulnerabilities"
	documentCategory   = "csaf_vex"
	documentVersion    = "2.0"
	maxInputBytes      = 2 << 20
	maxInputDepth      = 64
	maxVulnerabilities = 1024
)

var errSnapshot = errors.New("invalid or unsupported CSAF VEX 2.0 snapshot")

func Inspect(ctx context.Context, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, ok := snapshotjson.Read(in, maxInputBytes, maxInputDepth)
	if !ok {
		return errSnapshot
	}
	result, err := inspectDocument(ctx, raw)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, result)
}

func inspectDocument(ctx context.Context, raw jsontext.Value) (report, error) {
	fields, ok := snapshotjson.Object(raw, documentKey, vulnerabilitiesKey)
	if !ok || !validDocument(fields[documentKey]) {
		return report{}, errSnapshot
	}
	result := report{Version: reportVersion, Format: reportFormat, Verification: unverified}
	cves := make(map[string]struct{})
	count, err := visitArray(ctx, fields[vulnerabilitiesKey], maxVulnerabilities, func(row jsontext.Value) bool {
		id, status, ok := parseVulnerability(ctx, row)
		if !ok {
			return false
		}
		if _, exists := cves[id]; exists {
			return false
		}
		cves[id] = struct{}{}
		result.Counts.add(status)
		return true
	})
	if err != nil {
		return report{}, err
	}
	result.VulnerabilityCount = count
	return result, nil
}

func validDocument(raw jsontext.Value) bool {
	fields, ok := snapshotjson.Object(raw, categoryKey, versionKey)
	if !ok {
		return false
	}
	category, _ := snapshotjson.String(fields[categoryKey])
	version, _ := snapshotjson.String(fields[versionKey])
	return category == documentCategory && version == documentVersion
}

func visitArray(ctx context.Context, raw jsontext.Value, limit int, visit func(jsontext.Value) bool) (int, error) {
	if raw.Kind() != jsontext.KindBeginArray {
		return 0, errSnapshot
	}
	decoder := jsontext.NewDecoder(bytes.NewReader(raw))
	if _, err := decoder.ReadToken(); err != nil {
		return 0, errSnapshot
	}
	count := 0
	for decoder.PeekKind() != jsontext.KindEndArray {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if count >= limit {
			return 0, errSnapshot
		}
		item, err := decoder.ReadValue()
		if err != nil || !visit(item) {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
			return 0, errSnapshot
		}
		count++
	}
	if count == 0 {
		return 0, errSnapshot
	}
	return count, nil
}
