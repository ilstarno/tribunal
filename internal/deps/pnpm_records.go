// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"path"

	"github.com/ilstarno/tribunal/internal/deps/lockyaml"
)

const (
	pnpmSpecifierField       = "specifier"
	pnpmResolvedVersionField = "version"
	pnpmResolutionField      = "resolution"
	pnpmIntegrityField       = "integrity"
	pnpmBundledField         = "bundledDependencies"
	pnpmOSField              = "os"
	pnpmCPUField             = "cpu"
	pnpmLibcField            = "libc"
	pnpmDeprecatedField      = "deprecated"
	pnpmHasBinField          = "hasBin"
	pnpmEnginesField         = "engines"
	pnpmPeersField           = "peerDependencies"
	pnpmPeerMetaField        = "peerDependenciesMeta"
	pnpmTrue                 = "true"
	pnpmFalse                = "false"
	pnpmParentDirectory      = ".."
	pnpmDependencies         = "dependencies"
	pnpmDevDependencies      = "devDependencies"
	pnpmOptionalDependencies = "optionalDependencies"
	pnpmTransitivePeers      = "transitivePeerDependencies"
	pnpmOptional             = "optional"
)

type pnpmRecords struct {
	packages  map[string]Dependency
	snapshots lockyaml.Value
}

func (r *pnpmRecords) readPackages(value lockyaml.Value) bool {
	if value.Kind() == lockyaml.Missing {
		return true
	}
	if value.Kind() != lockyaml.Mapping {
		return false
	}
	for coordinate, info := range value.Fields() {
		name, version, ok := pnpmPackageID(coordinate)
		if !ok || !pnpmPackageInfo(info) {
			return false
		}
		r.packages[coordinate] = Dependency{
			Ecosystem: NPM, Name: name, Version: version, Locator: coordinate, Evidence: Resolved,
		}
	}
	return true
}

func (r *pnpmRecords) readSnapshots(value lockyaml.Value) bool {
	if value.Kind() == lockyaml.Missing {
		return len(r.packages) == 0
	}
	if value.Kind() != lockyaml.Mapping {
		return false
	}
	matched := make(map[string]bool)
	for key, info := range r.snapshots.Fields() {
		base, ok := pnpmSnapshotID(key)
		if !ok || info.Kind() != lockyaml.Mapping ||
			!pnpmKeys(info, pnpmDependencies, pnpmOptionalDependencies, pnpmTransitivePeers, pnpmOptional) {
			return false
		}
		if _, exists := r.packages[base]; !exists {
			return false
		}
		if peers := info.Field(pnpmTransitivePeers); peers.Kind() != lockyaml.Missing && !pnpmList(peers, pnpmNameValid) {
			return false
		}
		if optional := info.Field(pnpmOptional); optional.Kind() != lockyaml.Missing && !pnpmBool(optional) {
			return false
		}
		if !r.references(info.Field(pnpmDependencies), false) || !r.references(info.Field(pnpmOptionalDependencies), false) {
			return false
		}
		matched[base] = true
	}
	return len(matched) == len(r.packages)
}

func (r *pnpmRecords) readImporters(value lockyaml.Value) bool {
	if value.FieldCount() == 0 {
		return false
	}
	for relative, importer := range value.Fields() {
		if !pnpmImporterPath(relative) || importer.Kind() != lockyaml.Mapping ||
			!pnpmKeys(importer, pnpmDependencies, pnpmDevDependencies, pnpmOptionalDependencies) {
			return false
		}
		for _, dependencies := range importer.Fields() {
			if !r.references(dependencies, true) {
				return false
			}
		}
	}
	return true
}

func (r *pnpmRecords) references(value lockyaml.Value, importer bool) bool {
	if value.Kind() == lockyaml.Missing {
		return true
	}
	if value.Kind() != lockyaml.Mapping {
		return false
	}
	for name, entry := range value.Fields() {
		if !pnpmNameValid(name) {
			return false
		}
		version := pnpmText(entry)
		if importer {
			if entry.Kind() != lockyaml.Mapping || !pnpmKeys(entry, pnpmSpecifierField, pnpmResolvedVersionField) ||
				!pnpmConstraint(pnpmText(entry.Field(pnpmSpecifierField))) {
				return false
			}
			version = pnpmText(entry.Field(pnpmResolvedVersionField))
		}
		if version == "" {
			return false
		}
		if r.snapshots.Field(name+"@"+version).Kind() == lockyaml.Missing {
			return false
		}
	}
	return true
}

func pnpmPackageInfo(info lockyaml.Value) bool {
	if info.Kind() != lockyaml.Mapping {
		return false
	}
	resolution := info.Field(pnpmResolutionField)
	if resolution.FieldCount() != 1 || !pnpmIntegrity(pnpmText(resolution.Field(pnpmIntegrityField))) {
		return false
	}
	for key, value := range info.Fields() {
		switch key {
		case pnpmResolutionField:
		case pnpmBundledField:
			if !pnpmList(value, pnpmNameValid) {
				return false
			}
		case pnpmOSField, pnpmCPUField, pnpmLibcField:
			if !pnpmList(value, pnpmPlatform) {
				return false
			}
		case pnpmDeprecatedField:
			if value.Kind() != lockyaml.Scalar {
				return false
			}
		case pnpmHasBinField:
			if !pnpmBool(value) {
				return false
			}
		case pnpmEnginesField, pnpmPeersField:
			if !pnpmConstraints(value) {
				return false
			}
		case pnpmPeerMetaField:
			if !pnpmPeerMetadata(value) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func pnpmPeerMetadata(value lockyaml.Value) bool {
	if value.Kind() != lockyaml.Mapping {
		return false
	}
	for name, meta := range value.Fields() {
		if !pnpmNameValid(name) || meta.FieldCount() != 1 || !pnpmBool(meta.Field(pnpmOptional)) {
			return false
		}
	}
	return true
}

func pnpmConstraints(value lockyaml.Value) bool {
	if value.Kind() != lockyaml.Mapping {
		return false
	}
	for name, requirement := range value.Fields() {
		if !pnpmNameValid(name) || !pnpmConstraint(pnpmText(requirement)) {
			return false
		}
	}
	return true
}

func pnpmList(value lockyaml.Value, allowed func(string) bool) bool {
	if value.Kind() != lockyaml.Sequence {
		return false
	}
	for item := range value.Items() {
		if !allowed(pnpmText(item)) {
			return false
		}
	}
	return true
}

func pnpmBool(value lockyaml.Value) bool {
	return pnpmText(value) == pnpmTrue || pnpmText(value) == pnpmFalse
}

func pnpmImporterPath(value string) bool {
	return value != "" && value != pnpmParentDirectory && !path.IsAbs(value) &&
		path.Clean(value) == value && pnpmSafePath(value)
}
