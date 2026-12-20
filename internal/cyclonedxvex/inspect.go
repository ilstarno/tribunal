// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cyclonedxvex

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
	formatKey          = "bomFormat"
	specVersionKey     = "specVersion"
	vulnerabilitiesKey = "vulnerabilities"
	format             = "CycloneDX"
	specVersion        = "1.6"
	maxInputBytes      = 2 << 20
	maxInputDepth      = 64
	maxVulnerabilities = 1024
)

var errSnapshot = errors.New("invalid or unsupported CycloneDX VEX 1.6 snapshot")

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
	doc, ok := snapshotjson.Object(raw, formatKey, specVersionKey, vulnerabilitiesKey)
	if !ok {
		return report{}, errSnapshot
	}
	bomFormat, _ := snapshotjson.String(doc[formatKey])
	bomVersion, _ := snapshotjson.String(doc[specVersionKey])
	vulnerabilities := doc[vulnerabilitiesKey]
	if bomFormat != format || bomVersion != specVersion || vulnerabilities.Kind() != jsontext.KindBeginArray {
		return report{}, errSnapshot
	}
	return countVulnerabilities(ctx, vulnerabilities)
}

func countVulnerabilities(ctx context.Context, raw jsontext.Value) (report, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(raw))
	if _, err := dec.ReadToken(); err != nil {
		return report{}, errSnapshot
	}
	result := report{Version: reportVersion, Profile: reportProfile, Assessment: unverified}
	for dec.PeekKind() != jsontext.KindEndArray {
		if err := ctx.Err(); err != nil {
			return report{}, err
		}
		if result.VulnerabilityCount >= maxVulnerabilities {
			return report{}, errSnapshot
		}
		row, err := dec.ReadValue()
		if err != nil || !result.Counts.add(analysisState(row)) {
			return report{}, errSnapshot
		}
		result.VulnerabilityCount++
	}
	return result, nil
}
