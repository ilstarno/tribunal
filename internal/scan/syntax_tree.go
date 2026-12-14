// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"context"
	"errors"

	gts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/javascript"
	"github.com/odvcencio/gotreesitter/grammars/python"
	"github.com/odvcencio/gotreesitter/grammars/tsx"
	"github.com/odvcencio/gotreesitter/grammars/typescript"
)

const (
	parseTimeMicros  = 500_000
	parseMemoryBytes = 32 << 20
	maxSyntaxDepth   = 256
)

var errSyntaxBudget = errors.New("source syntax exceeds review limits")

func inspectStructured(ctx context.Context, name string, src []byte, kind language) ([]finding, error) {
	lang := grammar(kind)
	parser := gts.NewParser(lang)
	parser.SetTimeoutMicros(parseTimeMicros)
	parser.SetMemoryBudgetBytes(parseMemoryBytes)
	tree, err := parser.Parse(src)
	if tree != nil {
		defer tree.Release()
	}
	if err != nil || tree == nil {
		return nil, ErrSourceSyntax
	}
	if tree.ParseStoppedEarly() {
		return nil, errSyntaxBudget
	}
	root := tree.RootNode()
	if root == nil || root.HasErrorOrMissing() {
		return nil, ErrSourceSyntax
	}
	state := syntaxWalk{label: kind, grammar: lang, source: src, path: name, found: make([]finding, 0)}
	if err := state.visit(ctx, root, 0); err != nil {
		return nil, err
	}
	return state.found, nil
}

func grammar(kind language) *gts.Language {
	switch kind {
	case pythonSource:
		return python.Language()
	case javascriptSource:
		return javascript.Language()
	case typescriptSource:
		return typescript.Language()
	case tsxSource:
		return tsx.Language()
	default:
		return nil
	}
}
