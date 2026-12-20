// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"encoding/json/jsontext"
	"fmt"
	"strings"
)

const (
	cycloneLibrary  = "library"
	cycloneRequired = "required"
	cycloneLocator  = "components/"
)

type cycloneComponent struct {
	Type       string         `json:"type"`
	Group      jsontext.Value `json:"group"`
	Name       string         `json:"name"`
	Version    string         `json:"version"`
	PURL       string         `json:"purl"`
	Scope      jsontext.Value `json:"scope"`
	Components jsontext.Value `json:"components"`
	Services   jsontext.Value `json:"services"`
}

type cycloneIdentity struct {
	ecosystem Ecosystem
	name      string
	version   string
}

func (c cycloneComponent) dependency() (Dependency, cycloneIdentity, error) {
	if c.Type == "" || c.Name == "" || c.Version == "" || c.PURL == "" {
		return Dependency{}, cycloneIdentity{}, ErrCycloneDXInvalid
	}
	if c.Type != cycloneLibrary || cyclonePresent(c.Components) || cyclonePresent(c.Services) {
		return Dependency{}, cycloneIdentity{}, ErrCycloneDXUnsupported
	}
	if cyclonePresent(c.Scope) {
		scope, ok := inventoryText(c.Scope)
		if !ok {
			return Dependency{}, cycloneIdentity{}, ErrCycloneDXInvalid
		}
		if scope != cycloneRequired {
			return Dependency{}, cycloneIdentity{}, ErrCycloneDXUnsupported
		}
	}
	group := ""
	if cyclonePresent(c.Group) {
		var ok bool
		group, ok = inventoryText(c.Group)
		if !ok {
			return Dependency{}, cycloneIdentity{}, ErrCycloneDXInvalid
		}
	}
	if strings.TrimSpace(c.Version) != c.Version {
		return Dependency{}, cycloneIdentity{}, ErrCycloneDXInvalid
	}
	purl, ok := parsePackageURL(c.PURL)
	if !ok {
		return Dependency{}, cycloneIdentity{}, fmt.Errorf("%w: component package URL", ErrCycloneDXUnsupported)
	}
	name, key, ok := purl.match(group, c.Name, c.Version)
	if !ok {
		return Dependency{}, cycloneIdentity{}, fmt.Errorf("%w: component and package URL identity disagree", ErrCycloneDXUnsupported)
	}
	return Dependency{
		Ecosystem: purl.ecosystem, Name: name, Version: c.Version, Evidence: SBOM,
		Locator: cycloneLocator + string(purl.ecosystem) + packageURLSlash + name + packageURLAt + c.Version,
	}, cycloneIdentity{ecosystem: purl.ecosystem, name: name, version: key}, nil
}
