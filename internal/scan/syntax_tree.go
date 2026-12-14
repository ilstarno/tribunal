// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"context"
	"errors"

	gts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/apex"
	"github.com/odvcencio/gotreesitter/grammars/c"
	"github.com/odvcencio/gotreesitter/grammars/c_sharp"
	"github.com/odvcencio/gotreesitter/grammars/cpp"
	"github.com/odvcencio/gotreesitter/grammars/java"
	"github.com/odvcencio/gotreesitter/grammars/javascript"
	"github.com/odvcencio/gotreesitter/grammars/kotlin"
	"github.com/odvcencio/gotreesitter/grammars/python"
	"github.com/odvcencio/gotreesitter/grammars/rust"
	"github.com/odvcencio/gotreesitter/grammars/tsx"
	"github.com/odvcencio/gotreesitter/grammars/typescript"
)

const (
	parseTimeMicros  = 5_000_000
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
	case javascriptSource, jsxSource:
		return javascript.Language()
	case typescriptSource:
		return typescript.Language()
	case tsxSource:
		return tsx.Language()
	case javaSource:
		return java.Language()
	case kotlinSource:
		return kotlin.Language()
	case rustSource:
		return rust.Language()
	case cSource:
		return c.Language()
	case cppSource:
		return cpp.Language()
	case csharpSource:
		return c_sharp.Language()
	case apexSource:
		return apex.Language()
	default:
		return nil
	}
}
