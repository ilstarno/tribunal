// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"encoding/json/jsontext"
	"fmt"
)

type pipInstalled struct {
	Metadata *struct {
		MetadataVersion string `json:"metadata_version"`
		Name            string `json:"name"`
		Version         string `json:"version"`
	} `json:"metadata"`
	DirectURL jsontext.Value `json:"direct_url"`
}

func (p pipInstalled) dependency() (Dependency, error) {
	if p.DirectURL.Kind() != jsontext.KindInvalid {
		return Dependency{}, fmt.Errorf("%w: direct URL installation", ErrPipInspectUnsupported)
	}
	if p.Metadata == nil || !validPipInspectText(p.Metadata.MetadataVersion) {
		return Dependency{}, ErrPipInspectInvalid
	}
	name, ok := PyPIName(p.Metadata.Name)
	if !ok || !validPipInspectText(p.Metadata.Version) {
		return Dependency{}, ErrPipInspectInvalid
	}
	if _, ok := PyPIVersion(p.Metadata.Version); !ok {
		return Dependency{}, fmt.Errorf("%w: package version", ErrPipInspectUnsupported)
	}
	return Dependency{
		Ecosystem: PyPI,
		Name:      name,
		Version:   p.Metadata.Version,
		Locator:   pipInspectLocation + name,
		Evidence:  Observed,
	}, nil
}
