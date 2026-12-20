// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"encoding/json/jsontext"
	"strings"
)

const (
	spdxPackageManager = "PACKAGE-MANAGER"
	spdxPURLRef        = "purl"
	spdxNPMURLPrefix   = packageURLPrefix + packageURLNPM + packageURLSlash
	spdxPyPIURLPrefix  = packageURLPrefix + packageURLPyPI + packageURLSlash
)

type spdxPackage struct {
	ID      string         `json:"SPDXID"`
	Name    string         `json:"name"`
	Version jsontext.Value `json:"versionInfo"`
	Refs    []spdxRef      `json:"externalRefs"`
}

type spdxRef struct {
	Category string `json:"referenceCategory"`
	Type     string `json:"referenceType"`
	Locator  string `json:"referenceLocator"`
}

type spdxCoordinate struct {
	ecosystem Ecosystem
	name      string
	version   string
}

func (p spdxPackage) dependency() (Dependency, spdxCoordinate, bool, error) {
	if strings.TrimSpace(p.Name) == "" {
		return Dependency{}, spdxCoordinate{}, false, ErrSPDXInvalid
	}
	var chosen packageURL
	for _, ref := range p.Refs {
		if ref.Category == "" || ref.Type == "" || ref.Locator == "" {
			return Dependency{}, spdxCoordinate{}, false, ErrSPDXInvalid
		}
		if ref.Category != spdxPackageManager || ref.Type != spdxPURLRef {
			continue
		}
		if !strings.HasPrefix(ref.Locator, spdxNPMURLPrefix) && !strings.HasPrefix(ref.Locator, spdxPyPIURLPrefix) {
			continue
		}
		parsed, ok := parsePackageURL(ref.Locator)
		if !ok || (chosen != (packageURL{}) && parsed != chosen) {
			return Dependency{}, spdxCoordinate{}, false, ErrSPDXUnsupported
		}
		chosen = parsed
	}
	if chosen == (packageURL{}) {
		return Dependency{}, spdxCoordinate{}, false, nil
	}
	version := chosen.version
	if p.Version.Kind() != jsontext.KindInvalid {
		var ok bool
		version, ok = inventoryText(p.Version)
		if !ok {
			return Dependency{}, spdxCoordinate{}, false, ErrSPDXInvalid
		}
	}
	name, key, ok := chosen.match(chosen.group, chosen.name, version)
	if !ok {
		return Dependency{}, spdxCoordinate{}, false, ErrSPDXUnsupported
	}
	row := Dependency{
		Ecosystem: chosen.ecosystem, Name: name, Version: key, Evidence: SBOM,
		Locator: spdxPackageLocator + string(chosen.ecosystem) + packageURLSlash + name + packageURLAt + key,
	}
	return row, spdxCoordinate{ecosystem: row.Ecosystem, name: row.Name, version: row.Version}, true, nil
}
