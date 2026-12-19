// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reviewmeta

import (
	"embed"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"strings"
)

const (
	Version           = 1
	minimumFields     = 100
	maximumAssetBytes = 16 << 10
	fieldAssets       = "fields/*.xml"
	packageAssets     = "packages/*.xml"
	xmlSuffix         = ".xml"
	reportIndent      = "  "
)

var ErrInvalidCatalog = errors.New("invalid review metadata")
var catalogID = regexp.MustCompile("^[a-z][a-z0-9_-]{0,63}$")

//go:embed fields/*.xml packages/*.xml
var assets embed.FS

type Catalog struct {
	XMLName  xml.Name     `xml:"review-catalog"`
	Version  int          `xml:"version,attr"`
	Groups   []FieldGroup `xml:"field-groups>field-group"`
	Packages []Package    `xml:"packages>review-package"`
}

func Load() (Catalog, error) {
	groups, err := readAssets[FieldGroup](assets, fieldAssets, validateGroup)
	if err != nil {
		return Catalog{}, err
	}
	packages, err := readAssets[Package](assets, packageAssets, validatePackage)
	if err != nil {
		return Catalog{}, err
	}
	result := Catalog{Version: Version, Groups: groups, Packages: packages}
	if err := result.validateMembership(); err != nil {
		return Catalog{}, err
	}
	return result, nil
}

func WriteCatalog(out io.Writer) error {
	catalog, err := Load()
	if err != nil {
		return err
	}
	return writeXML(out, catalog)
}

func writeXML(out io.Writer, value any) error {
	data, err := xml.MarshalIndent(value, "", reportIndent)
	if err != nil {
		return err
	}
	body := append([]byte(xml.Header), data...)
	body = append(body, '\n')
	n, err := out.Write(body)
	if err == nil && n != len(body) {
		return io.ErrShortWrite
	}
	return err
}

func readAssets[T any](files fs.FS, pattern string, check func(T, string) bool) ([]T, error) {
	names, err := fs.Glob(files, pattern)
	if err != nil {
		return nil, err
	}
	entries := make([]T, 0, len(names))
	for _, name := range names {
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, err
		}
		if len(data) > maximumAssetBytes {
			return nil, fmt.Errorf("%w: %s exceeds asset bounds", ErrInvalidCatalog, name)
		}
		if !validAssetShape(data) {
			return nil, fmt.Errorf("%w: %s has an invalid XML structure", ErrInvalidCatalog, name)
		}
		var entry T
		if err := xml.Unmarshal(data, &entry); err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrInvalidCatalog, name, err)
		}
		if !check(entry, strings.TrimSuffix(path.Base(name), xmlSuffix)) {
			return nil, fmt.Errorf("%w: %s fails schema checks", ErrInvalidCatalog, name)
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func (c Catalog) validateMembership() error {
	fields := make(map[string]struct{})
	rules := make(map[string]struct{})
	for _, group := range c.Groups {
		for _, field := range group.Fields {
			if _, found := fields[field.ID]; found {
				return fmt.Errorf("%w: duplicate field %s", ErrInvalidCatalog, field.ID)
			}
			fields[field.ID] = struct{}{}
		}
	}
	for _, p := range c.Packages {
		for _, rule := range p.Rules {
			if _, found := rules[rule.Ref]; found {
				return fmt.Errorf("%w: duplicate rule %s", ErrInvalidCatalog, rule.Ref)
			}
			rules[rule.Ref] = struct{}{}
		}
	}
	if len(fields) < minimumFields || len(rules) == 0 {
		return fmt.Errorf("%w: incomplete catalog", ErrInvalidCatalog)
	}
	return nil
}

func (c Catalog) PackageID(ruleID string) (string, bool) {
	for _, p := range c.Packages {
		for _, rule := range p.Rules {
			if rule.Ref == ruleID {
				return p.ID, true
			}
		}
	}
	return "", false
}
