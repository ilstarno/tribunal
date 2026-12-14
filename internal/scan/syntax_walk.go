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
	rule := w.rule(node)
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

func (w *syntaxWalk) rule(node *gts.Node) string {
	switch w.label {
	case pythonSource:
		return w.python(node)
	case javaSource, kotlinSource:
		return w.jvm(node)
	case rustSource, cSource, cppSource:
		return w.native(node)
	case csharpSource:
		return w.managedUI(node)
	case apexSource:
		return w.apex(node)
	case javascriptSource, typescriptSource, jsxSource, tsxSource:
		if rule := w.managedUI(node); rule != "" {
			return rule
		}
		return w.javascript(node)
	default:
		return ""
	}
}
