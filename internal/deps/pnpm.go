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
	pnpmVersionField      = "lockfileVersion"
	pnpmSettingsField     = "settings"
	pnpmImportersField    = "importers"
	pnpmPackagesField     = "packages"
	pnpmSnapshotsField    = "snapshots"
	pnpmAutoPeersField    = "autoInstallPeers"
	pnpmExcludeLinksField = "excludeLinksFromLockfile"
	pnpmVersion           = "9.0"
)

var (
	ErrPNPMLock  = errors.New("invalid or unsupported pnpm 9.0 lockfile")
	ErrPNPMLimit = errors.New("pnpm lockfile exceeds inventory limits")
)

func ReadPNPM(in io.Reader) ([]Dependency, error) {
	raw, err := io.ReadAll(io.LimitReader(in, lockyaml.MaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read pnpm lock: %w", err)
	}
	doc, err := lockyaml.Parse(raw)
	if errors.Is(err, lockyaml.ErrLimit) {
		return nil, ErrPNPMLimit
	}
	if err != nil {
		return nil, ErrPNPMLock
	}
	return pnpmInventory(doc)
}

func pnpmInventory(doc lockyaml.Value) ([]Dependency, error) {
	if doc.Kind() != lockyaml.Mapping || !pnpmKeys(doc, pnpmVersionField, pnpmSettingsField, pnpmImportersField, pnpmPackagesField, pnpmSnapshotsField) {
		return nil, ErrPNPMLock
	}
	if pnpmText(doc.Field(pnpmVersionField)) != pnpmVersion || !pnpmSettings(doc.Field(pnpmSettingsField)) {
		return nil, ErrPNPMLock
	}
	inventory := pnpmRecords{
		packages:  make(map[string]Dependency),
		snapshots: doc.Field(pnpmSnapshotsField),
	}
	if !inventory.readPackages(doc.Field(pnpmPackagesField)) ||
		!inventory.readSnapshots(doc.Field(pnpmSnapshotsField)) ||
		!inventory.readImporters(doc.Field(pnpmImportersField)) {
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

func pnpmKeys(value lockyaml.Value, names ...string) bool {
	for key := range value.Fields() {
		if !slices.Contains(names, key) {
			return false
		}
	}
	return true
}

func pnpmSettings(value lockyaml.Value) bool {
	if value.Kind() == lockyaml.Missing {
		return true
	}
	if value.Kind() != lockyaml.Mapping || !pnpmKeys(value, pnpmAutoPeersField, pnpmExcludeLinksField) {
		return false
	}
	for _, setting := range value.Fields() {
		if !pnpmBool(setting) {
			return false
		}
	}
	return true
}

func pnpmText(value lockyaml.Value) string {
	text, _ := value.Text()
	return text
}
