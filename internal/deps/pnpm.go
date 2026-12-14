// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	gts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/yaml"
)

const (
	pnpmVersionField      = "lockfileVersion"
	pnpmSettingsField     = "settings"
	pnpmImportersField    = "importers"
	pnpmPackagesField     = "packages"
	pnpmSnapshotsField    = "snapshots"
	pnpmAutoPeersField    = "autoInstallPeers"
	pnpmExcludeLinksField = "excludeLinksFromLockfile"
	pnpmMaxInputBytes     = 8 << 20
	pnpmMaxParserBytes    = 32 << 20
	pnpmMaxParserMicros   = 5_000_000
	pnpmMaxNodes          = 100_000
	pnpmMaxDepth          = 64
	pnpmMaxScalarBytes    = 4 << 10
	pnpmVersion           = "9.0"
)

var (
	ErrPNPMLock  = errors.New("invalid or unsupported pnpm 9.0 lockfile")
	ErrPNPMLimit = errors.New("pnpm lockfile exceeds inventory limits")
)

func ReadPNPM(in io.Reader) ([]Dependency, error) {
	raw, err := io.ReadAll(io.LimitReader(in, pnpmMaxInputBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read pnpm lock: %w", err)
	}
	if len(raw) > pnpmMaxInputBytes {
		return nil, ErrPNPMLimit
	}
	if !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
		return nil, ErrPNPMLock
	}
	doc, err := parsePNPM(raw)
	if err != nil {
		return nil, err
	}
	return pnpmInventory(doc)
}

func parsePNPM(raw []byte) (pnpmValue, error) {
	parser := gts.NewParser(yaml.Language())
	parser.SetMemoryBudgetBytes(pnpmMaxParserBytes)
	parser.SetTimeoutMicros(pnpmMaxParserMicros)
	tree, err := parser.Parse(raw)
	if tree != nil {
		defer tree.Release()
	}
	if err != nil || tree == nil {
		return pnpmValue{}, ErrPNPMLock
	}
	if tree.ParseStoppedEarly() {
		return pnpmValue{}, ErrPNPMLimit
	}
	root := tree.RootNode()
	if root == nil || root.HasErrorOrMissing() || int(root.EndByte()) != len(raw) {
		return pnpmValue{}, ErrPNPMLock
	}
	reader := pnpmYAML{raw: raw}
	return reader.read(root, 0)
}

func pnpmInventory(doc pnpmValue) ([]Dependency, error) {
	if doc.fields == nil || !pnpmKeys(doc, pnpmVersionField, pnpmSettingsField, pnpmImportersField, pnpmPackagesField, pnpmSnapshotsField) {
		return nil, ErrPNPMLock
	}
	if doc.fields[pnpmVersionField].text != pnpmVersion || !pnpmSettings(doc.fields[pnpmSettingsField]) {
		return nil, ErrPNPMLock
	}
	inventory := pnpmRecords{
		packages:  make(map[string]Dependency),
		snapshots: doc.fields[pnpmSnapshotsField].fields,
	}
	if !inventory.readPackages(doc.fields[pnpmPackagesField]) ||
		!inventory.readSnapshots(doc.fields[pnpmSnapshotsField]) ||
		!inventory.readImporters(doc.fields[pnpmImportersField]) {
		return nil, ErrPNPMLock
	}
	rows := make([]Dependency, 0, len(inventory.packages))
	for _, item := range inventory.packages {
		rows = append(rows, item)
	}
	slices.SortFunc(rows, func(a, b Dependency) int {
		return strings.Compare(a.Locator, b.Locator)
	})
	return rows, nil
}

func pnpmKeys(value pnpmValue, names ...string) bool {
	for key := range value.fields {
		if !slices.Contains(names, key) {
			return false
		}
	}
	return true
}

func pnpmSettings(value pnpmValue) bool {
	if !value.present {
		return true
	}
	if value.fields == nil || !pnpmKeys(value, pnpmAutoPeersField, pnpmExcludeLinksField) {
		return false
	}
	for _, setting := range value.fields {
		if !pnpmBool(setting) {
			return false
		}
	}
	return true
}
