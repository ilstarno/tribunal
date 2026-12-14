// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"context"

	gts "github.com/odvcencio/gotreesitter"
)

type syntaxWalk struct {
	label   language
	grammar *gts.Language
	source  []byte
	path    string
	found   []finding
}

func (w *syntaxWalk) visit(ctx context.Context, node *gts.Node, depth int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if depth > maxSyntaxDepth {
		return errSyntaxBudget
	}
	var rule string
	if w.label == pythonSource {
		rule = w.python(node)
	} else {
		rule = w.javascript(node)
	}
	if rule != "" {
		if len(w.found) == maxFindings {
			return ErrFindingsLimit
		}
		w.found = append(w.found, finding{Rule: rule, Path: w.path, Line: int(node.StartPoint().Row) + 1})
	}
	for i := range node.NamedChildCount() {
		if err := w.visit(ctx, node.NamedChild(i), depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (w *syntaxWalk) field(n *gts.Node, name string) *gts.Node {
	if n == nil {
		return nil
	}
	return n.ChildByFieldName(name, w.grammar)
}

func (w *syntaxWalk) text(n *gts.Node) string {
	if n == nil {
		return ""
	}
	return n.Text(w.source)
}

func (w *syntaxWalk) kind(n *gts.Node, name string) bool {
	return n != nil && n.Type(w.grammar) == name
}
