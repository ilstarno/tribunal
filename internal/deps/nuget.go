// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"cmp"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
)

const (
	nugetLocator        = "packages.lock.json"
	nugetMaxBytes       = 4 << 20
	nugetMaxTargets     = 256
	nugetMaxRows        = 8192
	nugetMaxPackageID   = 100
	nugetMaxVersion     = 256
	nugetMaxTarget      = 256
	nugetBaseVersion    = 1
	nugetCentralVersion = 2
)

var (
	ErrNuGetInvalid     = errors.New("invalid NuGet lock inventory")
	ErrNuGetUnsupported = errors.New("unsupported NuGet lock inventory")
	ErrNuGetLimit       = errors.New("NuGet lock inventory exceeds limits")

	nugetPackageID = regexp.MustCompile(`^[A-Za-z0-9_]+([.-][A-Za-z0-9_]+)*$`)
)

func ReadNuGet(in io.Reader) ([]Dependency, error) {
	data, err := io.ReadAll(io.LimitReader(in, nugetMaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read NuGet lock inventory: %w", err)
	}
	if len(data) > nugetMaxBytes {
		return nil, ErrNuGetLimit
	}
	var header struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(data, &header); err != nil || header.Version <= 0 {
		return nil, ErrNuGetInvalid
	}
	if header.Version != nugetBaseVersion && header.Version != nugetCentralVersion {
		return nil, ErrNuGetUnsupported
	}
	var file nugetLock
	if err := json.Unmarshal(data, &file, json.RejectUnknownMembers(true)); err != nil || file.Targets == nil {
		return nil, ErrNuGetInvalid
	}
	return nugetInventory(file)
}

type nugetLock struct {
	Version int                                 `json:"version"`
	Targets map[string]map[string]*nugetPackage `json:"dependencies"`
}

func nugetInventory(file nugetLock) ([]Dependency, error) {
	if len(file.Targets) > nugetMaxTargets {
		return nil, ErrNuGetLimit
	}
	unique := make(map[nugetIdentity]Dependency)
	rows := 0
	for target, packages := range file.Targets {
		if packages == nil || target == "" || len(target) > nugetMaxTarget || !printableNuGetText(target) {
			return nil, ErrNuGetInvalid
		}
		seen := make(map[string]bool, len(packages))
		for name, pkg := range packages {
			rows++
			if rows > nugetMaxRows {
				return nil, ErrNuGetLimit
			}
			key := strings.ToLower(name)
			if seen[key] || pkg == nil || name == "" || len(name) > nugetMaxTarget || !printableNuGetText(name) {
				return nil, ErrNuGetInvalid
			}
			seen[key] = true
			item, emit, err := pkg.inventory(name)
			if err != nil {
				return nil, err
			}
			if !emit {
				continue
			}
			version, _ := NuGetVersion(item.Version)
			identity := nugetIdentity{name: key, version: version}
			if existing, ok := unique[identity]; !ok || compareNuGetDependencies(item, existing) < 0 {
				unique[identity] = item
			}
		}
	}
	result := make([]Dependency, 0, len(unique))
	for _, item := range unique {
		result = append(result, item)
	}
	slices.SortFunc(result, compareNuGetDependencies)
	return result, nil
}

func compareNuGetDependencies(a, b Dependency) int {
	if n := cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); n != 0 {
		return n
	}
	if n := cmp.Compare(strings.ToLower(a.Version), strings.ToLower(b.Version)); n != 0 {
		return n
	}
	if n := cmp.Compare(a.Name, b.Name); n != 0 {
		return n
	}
	return cmp.Compare(a.Version, b.Version)
}

type nugetIdentity struct {
	name    string
	version string
}
