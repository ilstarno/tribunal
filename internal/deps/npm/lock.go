// Project: Tribunal contributors
// Author: Indrit Zeqiri

package npm

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/ilstarno/tribunal/internal/deps"
	"github.com/ilstarno/tribunal/internal/platform"
)

const (
	maxLockBytes     = 8 << 20
	maxPackages      = 50_000
	lockVersionTwo   = 2
	lockVersionThree = 3
	rootLocator      = ""
	modulesDirectory = "node_modules"
)

type lock struct {
	Version  int               `json:"lockfileVersion"`
	Packages map[string]*entry `json:"packages"`
}

func Read(in io.Reader) ([]deps.Dependency, error) {
	raw, err := io.ReadAll(io.LimitReader(in, maxLockBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read npm lock: %w", err)
	}
	if len(raw) > maxLockBytes {
		return nil, ErrLimit
	}
	var parsed lock
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, ErrInvalidLock
	}
	if parsed.Version != lockVersionTwo && parsed.Version != lockVersionThree {
		return nil, ErrUnsupportedVersion
	}
	if parsed.Packages == nil {
		return nil, ErrInvalidLock
	}
	if len(parsed.Packages) > maxPackages {
		return nil, ErrLimit
	}
	return parsed.inventory()
}

func (l lock) inventory() ([]deps.Dependency, error) {
	paths := make([]string, 0, len(l.Packages))
	for path := range l.Packages {
		paths = append(paths, path)
	}
	slices.Sort(paths)

	found := make([]deps.Dependency, 0, len(paths))
	for _, path := range paths {
		item := l.Packages[path]
		if item == nil {
			return nil, ErrInvalidLock
		}
		if item.Link || item.Workspaces != nil {
			return nil, ErrUnsupportedLayout
		}
		if path == rootLocator {
			continue
		}
		if !platform.ValidPath(path) {
			return nil, ErrInvalidLock
		}
		name, ok := installName(path)
		if !ok {
			return nil, ErrUnsupportedLayout
		}
		if item.Name != "" {
			name = item.Name
		}
		if !validName(name) || len(item.Version) > maxVersionBytes || !exactVersion.MatchString(item.Version) {
			return nil, ErrInvalidLock
		}
		found = append(found, deps.Dependency{Ecosystem: deps.NPM, Name: name, Version: item.Version, Locator: path, Evidence: deps.Resolved})
	}
	return found, nil
}

func installName(path string) (string, bool) {
	parts := strings.Split(path, "/")
	var name string
	for i := 0; i < len(parts); {
		if parts[i] != modulesDirectory || i+1 >= len(parts) {
			return "", false
		}
		i++
		name = parts[i]
		i++
		if strings.HasPrefix(name, "@") {
			if i == len(parts) {
				return "", false
			}
			name += "/" + parts[i]
			i++
		}
		if !validName(name) {
			return "", false
		}
	}
	return name, true
}
