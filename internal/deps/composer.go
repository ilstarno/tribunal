// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
)

const (
	composerMaxBytes   = 8 << 20
	composerMaxRows    = 8192
	composerMaxToken   = 256
	composerRuntime    = "packages"
	composerDev        = "packages-dev"
	composerPathSource = "path"
)

var (
	ErrComposerInvalid     = errors.New("invalid Composer lock inventory")
	ErrComposerUnsupported = errors.New("unsupported Composer lock inventory")
	ErrComposerLimit       = errors.New("Composer lock inventory exceeds limits")

	composerName = regexp.MustCompile(`^[a-z0-9]([_.-]?[a-z0-9]+)*/[a-z0-9](([_.]|-{1,2})?[a-z0-9]+)*$`)
)

func ReadComposer(in io.Reader) ([]Dependency, error) {
	data, err := io.ReadAll(io.LimitReader(in, composerMaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read Composer lock: %w", err)
	}
	if len(data) > composerMaxBytes {
		return nil, ErrComposerLimit
	}
	var lock composerLock
	if err := json.Unmarshal(data, &lock); err != nil || lock.Runtime.Kind() != jsontext.KindBeginArray {
		return nil, ErrComposerInvalid
	}
	if lock.Dev.Kind() != jsontext.KindBeginArray {
		if kind := lock.Dev.Kind(); kind == jsontext.KindInvalid || kind == jsontext.KindNull {
			return nil, fmt.Errorf("%w: no development dependency inventory", ErrComposerUnsupported)
		}
		return nil, ErrComposerInvalid
	}
	if err := composerValidateAliases(lock.Aliases); err != nil {
		return nil, err
	}
	rows := make([]Dependency, 0)
	seen := make(map[string]struct{})
	for _, group := range [...]struct {
		name string
		raw  jsontext.Value
	}{
		{composerRuntime, lock.Runtime},
		{composerDev, lock.Dev},
	} {
		rows, err = composerReadGroup(group.name, group.raw, rows, seen)
		if err != nil {
			return nil, err
		}
	}
	slices.SortFunc(rows, func(a, b Dependency) int { return strings.Compare(a.Locator, b.Locator) })
	return rows, nil
}

type composerLock struct {
	Runtime jsontext.Value `json:"packages"`
	Dev     jsontext.Value `json:"packages-dev"`
	Aliases jsontext.Value `json:"aliases"`
}

type composerPackage struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Dist    struct {
		Type string `json:"type"`
	} `json:"dist"`
}

func composerValidateAliases(raw jsontext.Value) error {
	if raw.Kind() == jsontext.KindInvalid {
		return nil
	}
	if raw.Kind() != jsontext.KindBeginArray {
		return ErrComposerInvalid
	}
	decoder := jsontext.NewDecoder(bytes.NewReader(raw))
	if _, err := decoder.ReadToken(); err != nil {
		return ErrComposerInvalid
	}
	if decoder.PeekKind() != jsontext.KindEndArray {
		return fmt.Errorf("%w: package version aliases", ErrComposerUnsupported)
	}
	return nil
}

func composerReadGroup(group string, raw jsontext.Value, rows []Dependency, seen map[string]struct{}) ([]Dependency, error) {
	decoder := jsontext.NewDecoder(bytes.NewReader(raw))
	if _, err := decoder.ReadToken(); err != nil {
		return nil, ErrComposerInvalid
	}
	for decoder.PeekKind() != jsontext.KindEndArray {
		if len(rows) >= composerMaxRows {
			return nil, ErrComposerLimit
		}
		var item composerPackage
		if err := json.UnmarshalDecode(decoder, &item); err != nil {
			return nil, ErrComposerInvalid
		}
		row, err := composerDependency(group, item, seen)
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	if _, err := decoder.ReadToken(); err != nil {
		return nil, ErrComposerInvalid
	}
	return rows, nil
}

func composerDependency(group string, item composerPackage, seen map[string]struct{}) (Dependency, error) {
	if len(item.Name) > composerMaxToken || !composerName.MatchString(item.Name) {
		return Dependency{}, ErrComposerInvalid
	}
	if _, duplicate := seen[item.Name]; duplicate {
		return Dependency{}, ErrComposerInvalid
	}
	if _, ok := ComposerVersion(item.Version); !ok || item.Dist.Type == composerPathSource {
		return Dependency{}, ErrComposerUnsupported
	}
	seen[item.Name] = struct{}{}
	return Dependency{Ecosystem: Packagist, Name: item.Name, Version: item.Version, Locator: group + "/" + item.Name, Evidence: Resolved}, nil
}
