// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import "path"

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
	snapshots map[string]pnpmValue
}

func (r *pnpmRecords) readPackages(value pnpmValue) bool {
	if !value.present {
		return true
	}
	if value.fields == nil {
		return false
	}
	for coordinate, info := range value.fields {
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

func (r *pnpmRecords) readSnapshots(value pnpmValue) bool {
	if !value.present {
		return len(r.packages) == 0
	}
	if value.fields == nil {
		return false
	}
	matched := make(map[string]bool)
	for key, info := range r.snapshots {
		base, ok := pnpmSnapshotID(key)
		if !ok || info.fields == nil ||
			!pnpmKeys(info, pnpmDependencies, pnpmOptionalDependencies, pnpmTransitivePeers, pnpmOptional) {
			return false
		}
		if _, exists := r.packages[base]; !exists {
			return false
		}
		if peers := info.fields[pnpmTransitivePeers]; peers.present && !pnpmList(peers, pnpmNameValid) {
			return false
		}
		if optional := info.fields[pnpmOptional]; optional.present && !pnpmBool(optional) {
			return false
		}
		if !r.references(info.fields[pnpmDependencies], false) || !r.references(info.fields[pnpmOptionalDependencies], false) {
			return false
		}
		matched[base] = true
	}
	return len(matched) == len(r.packages)
}

func (r *pnpmRecords) readImporters(value pnpmValue) bool {
	if len(value.fields) == 0 {
		return false
	}
	for relative, importer := range value.fields {
		if !pnpmImporterPath(relative) || importer.fields == nil ||
			!pnpmKeys(importer, pnpmDependencies, pnpmDevDependencies, pnpmOptionalDependencies) {
			return false
		}
		for _, dependencies := range importer.fields {
			if !r.references(dependencies, true) {
				return false
			}
		}
	}
	return true
}

func (r *pnpmRecords) references(value pnpmValue, importer bool) bool {
	if !value.present {
		return true
	}
	if value.fields == nil {
		return false
	}
	for name, entry := range value.fields {
		if !pnpmNameValid(name) {
			return false
		}
		version := entry.text
		if importer {
			if entry.fields == nil || !pnpmKeys(entry, pnpmSpecifierField, pnpmResolvedVersionField) ||
				!pnpmConstraint(entry.fields[pnpmSpecifierField].text) {
				return false
			}
			version = entry.fields[pnpmResolvedVersionField].text
		}
		if version == "" {
			return false
		}
		if _, exists := r.snapshots[name+"@"+version]; !exists {
			return false
		}
	}
	return true
}

func pnpmPackageInfo(info pnpmValue) bool {
	if info.fields == nil {
		return false
	}
	resolution := info.fields[pnpmResolutionField]
	if len(resolution.fields) != 1 || !pnpmIntegrity(resolution.fields[pnpmIntegrityField].text) {
		return false
	}
	for key, value := range info.fields {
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
			if value.fields != nil || value.items != nil {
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

func pnpmPeerMetadata(value pnpmValue) bool {
	if value.fields == nil {
		return false
	}
	for name, meta := range value.fields {
		if !pnpmNameValid(name) || len(meta.fields) != 1 || !pnpmBool(meta.fields[pnpmOptional]) {
			return false
		}
	}
	return true
}

func pnpmConstraints(value pnpmValue) bool {
	if value.fields == nil {
		return false
	}
	for name, requirement := range value.fields {
		if !pnpmNameValid(name) || !pnpmConstraint(requirement.text) {
			return false
		}
	}
	return true
}

func pnpmList(value pnpmValue, allowed func(string) bool) bool {
	if value.items == nil {
		return false
	}
	for _, item := range value.items {
		if !allowed(item.text) {
			return false
		}
	}
	return true
}

func pnpmBool(value pnpmValue) bool {
	return value.text == pnpmTrue || value.text == pnpmFalse
}

func pnpmImporterPath(value string) bool {
	return value != "" && value != pnpmParentDirectory && !path.IsAbs(value) &&
		path.Clean(value) == value && pnpmSafePath(value)
}
