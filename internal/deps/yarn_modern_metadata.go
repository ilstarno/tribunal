// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"strings"

	"github.com/ilstarno/tribunal/internal/deps/lockyaml"
)

const (
	yarnModernOptional  = "optional"
	yarnModernBuilt     = "built"
	yarnModernUnplugged = "unplugged"
	yarnModernTrue      = "true"
	yarnModernFalse     = "false"
)

func yarnModernMetadata(value lockyaml.Value) bool {
	if value.Kind() != lockyaml.Mapping || yarnModernText(value.Field(yarnModernVersionKey)) != yarnModernLockVersion {
		return false
	}
	for key, entry := range value.Fields() {
		switch key {
		case yarnModernVersionKey:
		case yarnModernCacheKey:
			if !yarnModernCacheKeyShape.MatchString(yarnModernText(entry)) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func yarnModernRecordFields(record lockyaml.Value) bool {
	for key, value := range record.Fields() {
		switch key {
		case yarnModernVersionKey, yarnModernResolutionKey, yarnModernLanguageKey, yarnModernLinkTypeKey,
			yarnModernChecksumKey, yarnModernConditionsKey:
			if text, ok := value.Text(); !ok || text == "" {
				return false
			}
		case yarnModernDependenciesKey, yarnModernPeersKey:
			if !yarnModernDependencies(value) {
				return false
			}
		case yarnModernDependencyMetaKey, yarnModernPeerMetaKey:
			if !yarnModernMetaValues(value, key == yarnModernPeerMetaKey) {
				return false
			}
		case yarnModernBinKey:
			if !yarnModernBins(value) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func yarnModernDependencies(value lockyaml.Value) bool {
	if value.Kind() != lockyaml.Mapping {
		return false
	}
	for name, entry := range value.Fields() {
		if !yarnPackageName(name) || !yarnModernDependencyRange(yarnModernText(entry)) {
			return false
		}
	}
	return true
}

func yarnModernDependencyRange(value string) bool {
	if npm, ok := strings.CutPrefix(value, yarnModernNPMProtocol); ok {
		return yarnModernRegistryConstraint(npm)
	}
	if workspace, ok := strings.CutPrefix(value, yarnModernWorkspaceProtocol); ok {
		return yarnModernWorkspaceRange(workspace)
	}
	return yarnModernRegistryConstraint(value)
}

func yarnModernMetaValues(value lockyaml.Value, peers bool) bool {
	if value.Kind() != lockyaml.Mapping {
		return false
	}
	for key, mapping := range value.Fields() {
		if !yarnModernMetaKey(key, peers) || mapping.Kind() != lockyaml.Mapping {
			return false
		}
		for flag, raw := range mapping.Fields() {
			if flag != yarnModernOptional && (peers || flag != yarnModernBuilt && flag != yarnModernUnplugged) {
				return false
			}
			if text := yarnModernText(raw); text != yarnModernTrue && text != yarnModernFalse {
				return false
			}
		}
	}
	return true
}

func yarnModernMetaKey(key string, peers bool) bool {
	if yarnPackageName(key) {
		return true
	}
	name, version, ok := yarnModernSplitLocator(key)
	return !peers && ok && yarnPackageName(name) && yarnVersion(version)
}

func yarnModernBins(value lockyaml.Value) bool {
	if value.Kind() != lockyaml.Mapping {
		return false
	}
	for _, raw := range value.Fields() {
		if text, ok := raw.Text(); !ok || text == "" {
			return false
		}
	}
	return true
}
