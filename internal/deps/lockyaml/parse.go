// Project: Tribunal contributors
// Author: Indrit Zeqiri

package lockyaml

import (
	"bytes"
	"errors"
	"unicode/utf8"

	gts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/yaml"
)

const (
	MaxBytes        = 8 << 20
	maxParserBytes  = 32 << 20
	maxParserMicros = 5_000_000
	maxNodes        = 100_000
	maxDepth        = 64
	maxScalarBytes  = 4 << 10
)

var (
	ErrSyntax = errors.New("invalid or unsupported lockfile YAML syntax")
	ErrLimit  = errors.New("lockfile YAML exceeds limits")
)

func Parse(raw []byte) (Value, error) {
	if len(raw) > MaxBytes {
		return Value{}, ErrLimit
	}
	if !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
		return Value{}, ErrSyntax
	}
	parser := gts.NewParser(yaml.Language())
	parser.SetMemoryBudgetBytes(maxParserBytes)
	parser.SetTimeoutMicros(maxParserMicros)
	tree, err := parser.Parse(raw)
	if tree != nil {
		defer tree.Release()
	}
	if err != nil || tree == nil {
		return Value{}, ErrSyntax
	}
	if tree.ParseStoppedEarly() {
		return Value{}, ErrLimit
	}
	root := tree.RootNode()
	if root == nil || root.HasErrorOrMissing() || int(root.EndByte()) != len(raw) {
		return Value{}, ErrSyntax
	}
	reader := projection{raw: raw}
	return reader.read(root, 0)
}
