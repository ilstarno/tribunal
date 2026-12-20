// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"strings"
	"unicode"

	"github.com/ilstarno/tribunal/internal/platform"
)

const (
	maxDXDirectories = 128
	maxDXAliases     = 256
	maxDXText        = 512
	maxDXVersion     = 64
	dxAPIParts       = 2
	dxVersionParts   = 4
	dxNextBuild      = "NEXT"
	dxVersionDot     = "."
	dxLocalPrefix    = "./"
	trueKind         = 't'
	falseKind        = 'f'
)

var errSalesforceDX = errors.New("invalid or unsupported Salesforce DX project manifest")

type salesforceDXManifest struct {
	Directories []salesforceDXDirectory `json:"packageDirectories"`
	Name        jsontext.Value          `json:"name"`
	Namespace   jsontext.Value          `json:"namespace"`
	LoginURL    jsontext.Value          `json:"sfdcLoginUrl"`
	Schema      jsontext.Value          `json:"$schema"`
	APIVersion  jsontext.Value          `json:"sourceApiVersion"`
	Aliases     jsontext.Value          `json:"packageAliases"`
}

type salesforceDXDirectory struct {
	Path        string         `json:"path"`
	Default     jsontext.Value `json:"default"`
	Package     jsontext.Value `json:"package"`
	Version     jsontext.Value `json:"versionNumber"`
	VersionName jsontext.Value `json:"versionName"`
}

type salesforceDXReport struct {
	Version      int                           `json:"version"`
	APIVersion   string                        `json:"declared_source_api_version,omitempty"`
	Declarations []salesforceDXDirectoryReport `json:"package_directories"`
}

type salesforceDXDirectoryReport struct {
	Path    string `json:"path"`
	Default *bool  `json:"declared_default,omitzero"`
	Named   bool   `json:"named_package,omitzero"`
	Version string `json:"declared_version,omitempty"`
}

func WriteSalesforceDX(ctx context.Context, in io.Reader, out io.Writer) error {
	data, err := readManifest(ctx, in, errSalesforceDX)
	if err != nil {
		return err
	}
	report, err := readSalesforceDX(data)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, report)
}

func readSalesforceDX(body []byte) (salesforceDXReport, error) {
	var manifest salesforceDXManifest
	if json.Unmarshal(body, &manifest, json.RejectUnknownMembers(true)) != nil || !manifest.validMetadata() {
		return salesforceDXReport{}, errSalesforceDX
	}
	count := len(manifest.Directories)
	if count == 0 || count > maxDXDirectories {
		return salesforceDXReport{}, errSalesforceDX
	}
	apiVersion, _ := manifestString(manifest.APIVersion)
	report := salesforceDXReport{Version: reportVersion, APIVersion: apiVersion, Declarations: make([]salesforceDXDirectoryReport, 0, count)}
	seen := make(map[string]struct{}, count)
	defaults := 0
	for _, item := range manifest.Directories {
		decl, key, ok := item.declaration()
		if _, duplicate := seen[key]; !ok || duplicate {
			return salesforceDXReport{}, errSalesforceDX
		}
		seen[key] = struct{}{}
		if decl.Default != nil && *decl.Default {
			defaults++
		}
		report.Declarations = append(report.Declarations, decl)
	}
	if count > 1 && defaults != 1 {
		return salesforceDXReport{}, errSalesforceDX
	}
	return report, nil
}

func (m salesforceDXManifest) validMetadata() bool {
	for _, value := range [...]jsontext.Value{m.Name, m.Namespace, m.LoginURL, m.Schema} {
		if !validOptionalDXText(value) {
			return false
		}
	}
	if m.APIVersion != nil {
		api, ok := manifestString(m.APIVersion)
		if !ok || !validDXVersion(api, dxAPIParts, false) {
			return false
		}
	}
	return validDXAliases(m.Aliases)
}

func (d salesforceDXDirectory) declaration() (salesforceDXDirectoryReport, string, bool) {
	key := strings.TrimPrefix(d.Path, dxLocalPrefix)
	if !platform.ValidCoordinatePath(key) || !validOptionalDXText(d.VersionName) {
		return salesforceDXDirectoryReport{}, "", false
	}
	report := salesforceDXDirectoryReport{Path: d.Path}
	if d.Default != nil {
		switch d.Default.Kind() {
		case trueKind, falseKind:
			value := d.Default.Kind() == trueKind
			report.Default = &value
		default:
			return salesforceDXDirectoryReport{}, "", false
		}
	}
	if !d.populatePackage(&report) {
		return salesforceDXDirectoryReport{}, "", false
	}
	return report, key, true
}

func (d salesforceDXDirectory) populatePackage(report *salesforceDXDirectoryReport) bool {
	if d.Package == nil && d.Version == nil {
		return d.VersionName == nil
	}
	pkg, packageOK := manifestString(d.Package)
	ver, versionOK := manifestString(d.Version)
	if !packageOK || !versionOK || !validDXText(pkg) || strings.TrimSpace(pkg) == "" ||
		!validDXVersion(ver, dxVersionParts, true) {
		return false
	}
	report.Named, report.Version = true, ver
	return true
}

func validDXAliases(raw jsontext.Value) bool {
	if raw == nil {
		return true
	}
	var aliases map[string]jsontext.Value
	if raw.Kind() != objectKind || json.Unmarshal(raw, &aliases) != nil || len(aliases) > maxDXAliases {
		return false
	}
	for alias, item := range aliases {
		id, ok := manifestString(item)
		if !ok || !validDXText(alias) || !validDXText(id) || strings.TrimSpace(alias) == "" || strings.TrimSpace(id) == "" {
			return false
		}
	}
	return true
}

func validOptionalDXText(raw jsontext.Value) bool {
	if raw == nil {
		return true
	}
	value, ok := manifestString(raw)
	return ok && validDXText(value)
}

func validDXText(value string) bool {
	return len(value) <= maxDXText && !strings.ContainsFunc(value, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Cf, r)
	})
}

func validDXVersion(value string, parts int, allowNext bool) bool {
	if len(value) > maxDXVersion {
		return false
	}
	pieces := strings.Split(value, dxVersionDot)
	if len(pieces) != parts {
		return false
	}
	for i, piece := range pieces {
		if allowNext && i == parts-1 && piece == dxNextBuild {
			continue
		}
		if piece == "" || strings.ContainsFunc(piece, func(r rune) bool { return r < '0' || r > '9' }) {
			return false
		}
	}
	return true
}
