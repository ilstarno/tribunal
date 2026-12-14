// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/ilstarno/tribunal/internal/deps/lockyaml"
)

const (
	yarnModernMetadataKey       = "__metadata"
	yarnModernVersionKey        = "version"
	yarnModernCacheKey          = "cacheKey"
	yarnModernResolutionKey     = "resolution"
	yarnModernLanguageKey       = "languageName"
	yarnModernLinkTypeKey       = "linkType"
	yarnModernChecksumKey       = "checksum"
	yarnModernDependenciesKey   = "dependencies"
	yarnModernPeersKey          = "peerDependencies"
	yarnModernDependencyMetaKey = "dependenciesMeta"
	yarnModernPeerMetaKey       = "peerDependenciesMeta"
	yarnModernBinKey            = "bin"
	yarnModernConditionsKey     = "conditions"
	yarnModernLockVersion       = "8"
	yarnModernHardLink          = "hard"
	yarnModernSoftLink          = "soft"
	yarnModernNPMLanguage       = "node"
	yarnModernWorkspaceLanguage = "unknown"
	yarnModernWorkspaceVersion  = "0.0.0-use.local"
	yarnModernMaxEntries        = 50_000
)

var (
	ErrYarnModernLock  = errors.New("invalid or unsupported Yarn modern lockfile")
	ErrYarnModernLimit = errors.New("Yarn modern lockfile exceeds inventory limits")
)

func ReadYarnModern(in io.Reader) ([]Dependency, error) {
	raw, err := io.ReadAll(io.LimitReader(in, lockyaml.MaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read Yarn modern lock: %w", err)
	}
	doc, err := lockyaml.Parse(raw)
	if errors.Is(err, lockyaml.ErrLimit) {
		return nil, ErrYarnModernLimit
	}
	if err != nil || doc.Kind() != lockyaml.Mapping || !yarnModernMetadata(doc.Field(yarnModernMetadataKey)) {
		return nil, ErrYarnModernLock
	}
	return yarnModernInventory(doc)
}

func yarnModernInventory(doc lockyaml.Value) ([]Dependency, error) {
	rows := make([]Dependency, 0)
	locators, descriptors := make(map[string]bool), make(map[string]bool)
	for key, record := range doc.Fields() {
		if key == yarnModernMetadataKey {
			continue
		}
		entry, workspace, ok := yarnModernRecord(record)
		if !ok || locators[entry.Locator] {
			return nil, ErrYarnModernLock
		}
		for token := range strings.SplitSeq(key, yarnModernDescriptorSeparator) {
			if descriptors[token] || !yarnModernDescriptor(token, entry.Name, workspace) {
				return nil, ErrYarnModernLock
			}
			if len(descriptors) >= yarnModernMaxEntries {
				return nil, ErrYarnModernLimit
			}
			descriptors[token] = true
		}
		locators[entry.Locator] = true
		if !workspace {
			rows = append(rows, entry)
		}
	}
	slices.SortFunc(rows, func(a, b Dependency) int {
		return strings.Compare(a.Locator, b.Locator)
	})
	return rows, nil
}

func yarnModernRecord(record lockyaml.Value) (Dependency, bool, bool) {
	if record.Kind() != lockyaml.Mapping || !yarnModernRecordFields(record) {
		return Dependency{}, false, false
	}
	locator := yarnModernText(record.Field(yarnModernResolutionKey))
	name, reference, ok := yarnModernSplitLocator(locator)
	if !ok {
		return Dependency{}, false, false
	}
	version := yarnModernText(record.Field(yarnModernVersionKey))
	linkType := yarnModernText(record.Field(yarnModernLinkTypeKey))
	language := yarnModernText(record.Field(yarnModernLanguageKey))
	checksum := record.Field(yarnModernChecksumKey)
	if selected, npm := strings.CutPrefix(reference, yarnModernNPMProtocol); npm {
		if linkType != yarnModernHardLink || language != yarnModernNPMLanguage || selected != version ||
			!yarnVersion(version) || version == yarnModernWorkspaceVersion ||
			checksum.Kind() != lockyaml.Missing && !yarnModernChecksum.MatchString(yarnModernText(checksum)) {
			return Dependency{}, false, false
		}
		return Dependency{Ecosystem: NPM, Name: name, Version: version, Locator: locator, Evidence: Resolved}, false, true
	}
	if workspacePath, workspace := strings.CutPrefix(reference, yarnModernWorkspaceProtocol); workspace {
		if linkType == yarnModernSoftLink && language == yarnModernWorkspaceLanguage && version == yarnModernWorkspaceVersion &&
			checksum.Kind() == lockyaml.Missing && yarnModernWorkspacePath(workspacePath) {
			return Dependency{Name: name, Locator: locator}, true, true
		}
	}
	return Dependency{}, false, false
}

func yarnModernText(value lockyaml.Value) string {
	text, _ := value.Text()
	return text
}
