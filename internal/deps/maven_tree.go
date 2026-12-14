// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

const (
	mavenTreeMaxBytes  = 8 << 20
	mavenTreeMaxDepth  = 32
	mavenTreeMaxRows   = 8192
	mavenTreeRootDepth = 0
	mavenTreeChildren  = "children"
)

var (
	ErrMavenTreeInvalid     = errors.New("invalid Maven dependency tree")
	ErrMavenTreeUnsupported = errors.New("unsupported Maven dependency tree")
	ErrMavenTreeLimit       = errors.New("Maven dependency tree exceeds limits")
)

func ReadMavenTree(in io.Reader) ([]Dependency, error) {
	raw, err := io.ReadAll(io.LimitReader(in, mavenTreeMaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read Maven dependency tree: %w", err)
	}
	if len(raw) > mavenTreeMaxBytes {
		return nil, ErrMavenTreeLimit
	}

	reader := mavenTreeReader{
		decoder: jsontext.NewDecoder(bytes.NewReader(raw)),
		rows:    make([]Dependency, 0),
		seen:    make(map[string]string),
	}
	if err := reader.node(mavenTreeRootDepth); err != nil {
		return nil, err
	}
	if _, err := reader.decoder.ReadToken(); !errors.Is(err, io.EOF) {
		return nil, ErrMavenTreeInvalid
	}
	slices.SortFunc(reader.rows, func(a, b Dependency) int { return strings.Compare(a.Name, b.Name) })
	return reader.rows, nil
}

type mavenTreeReader struct {
	decoder *jsontext.Decoder
	rows    []Dependency
	seen    map[string]string
	nodes   int
}

func (r *mavenTreeReader) node(depth int) error {
	if depth > mavenTreeMaxDepth || r.nodes == mavenTreeMaxRows+1 {
		return ErrMavenTreeLimit
	}
	r.nodes++
	if !r.readKind(jsontext.KindBeginObject) {
		return ErrMavenTreeInvalid
	}
	var node mavenTreeNode
	for r.decoder.PeekKind() != jsontext.KindEndObject {
		key, err := r.readString()
		if err != nil {
			return err
		}
		if key == mavenTreeChildren {
			if err := r.children(depth + 1); err != nil {
				return err
			}
			continue
		}
		field := node.field(key)
		if field == nil {
			return ErrMavenTreeInvalid
		}
		value, err := r.readString()
		if err != nil {
			return err
		}
		*field = &value
	}
	if !r.readKind(jsontext.KindEndObject) {
		return ErrMavenTreeInvalid
	}
	return r.record(node, depth == mavenTreeRootDepth)
}

func (r *mavenTreeReader) children(depth int) error {
	if !r.readKind(jsontext.KindBeginArray) {
		return ErrMavenTreeInvalid
	}
	for r.decoder.PeekKind() != jsontext.KindEndArray {
		if err := r.node(depth); err != nil {
			return err
		}
	}
	if !r.readKind(jsontext.KindEndArray) {
		return ErrMavenTreeInvalid
	}
	return nil
}

func (r *mavenTreeReader) record(node mavenTreeNode, root bool) error {
	name, version, err := node.identity(root)
	if err != nil {
		return err
	}
	if prior, duplicate := r.seen[name]; duplicate {
		if root || prior != version {
			return ErrMavenTreeInvalid
		}
		return nil
	}
	r.seen[name] = version
	if !root {
		r.rows = append(r.rows, Dependency{
			Ecosystem: Maven, Name: name, Version: version, Locator: name + mavenTreeSeparator + version, Evidence: Resolved,
		})
	}
	return nil
}

func (r *mavenTreeReader) readKind(kind jsontext.Kind) bool {
	value, err := r.decoder.ReadToken()
	return err == nil && value.Kind() == kind
}

func (r *mavenTreeReader) readString() (string, error) {
	value, err := r.decoder.ReadToken()
	if err != nil || value.Kind() != jsontext.KindString {
		return "", ErrMavenTreeInvalid
	}
	return value.String(), nil
}
