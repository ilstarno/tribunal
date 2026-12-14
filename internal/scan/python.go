// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import gts "github.com/odvcencio/gotreesitter"

const (
	pythonCall          = "call"
	functionField       = "function"
	argsField           = "arguments"
	attributeNode       = "attribute"
	objectField         = "object"
	attributeField      = "attribute"
	subprocessQualifier = "subprocess"
	pythonRun           = "run"
	pythonPopen         = "Popen"
	keywordNode         = "keyword_argument"
	nameField           = "name"
	valueField          = "value"
	shellKeyword        = "shell"
	pythonTrue          = "true"
	pythonShellRule     = "python.security.subprocess-shell-enabled"
)

func (w *syntaxWalk) python(n *gts.Node) string {
	if !w.kind(n, pythonCall) {
		return ""
	}
	fn := w.field(n, functionField)
	if !w.kind(fn, attributeNode) || w.text(w.field(fn, objectField)) != subprocessQualifier {
		return ""
	}
	method := w.text(w.field(fn, attributeField))
	if method != pythonRun && method != pythonPopen {
		return ""
	}
	args := w.field(n, argsField)
	if args == nil {
		return ""
	}
	for i := range args.NamedChildCount() {
		arg := args.NamedChild(i)
		if w.kind(arg, keywordNode) && w.text(w.field(arg, nameField)) == shellKeyword && w.kind(w.field(arg, valueField), pythonTrue) {
			return pythonShellRule
		}
	}
	return ""
}
