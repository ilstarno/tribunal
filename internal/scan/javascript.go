// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import gts "github.com/odvcencio/gotreesitter"

const (
	javascriptCall     = "call_expression"
	memberNode         = "member_expression"
	propertyField      = "property"
	propertyKeyField   = "key"
	httpsQualifier     = "https"
	httpsRequest       = "request"
	httpsGet           = "get"
	objectNode         = "object"
	pairNode           = "pair"
	rejectUnauthorized = "rejectUnauthorized"
	javascriptFalse    = "false"
	javascriptTLSRule  = "javascript.security.https-certificate-verification-disabled"
)

func (w *syntaxWalk) javascript(n *gts.Node) string {
	if !w.kind(n, javascriptCall) {
		return ""
	}
	fn := w.field(n, functionField)
	if !w.kind(fn, memberNode) || w.text(w.field(fn, objectField)) != httpsQualifier {
		return ""
	}
	method := w.text(w.field(fn, propertyField))
	if method != httpsRequest && method != httpsGet {
		return ""
	}
	args := w.field(n, argsField)
	if args == nil {
		return ""
	}
	for i := range args.NamedChildCount() {
		if w.insecureHTTPSOptions(args.NamedChild(i)) {
			return javascriptTLSRule
		}
	}
	return ""
}

func (w *syntaxWalk) insecureHTTPSOptions(n *gts.Node) bool {
	if !w.kind(n, objectNode) {
		return false
	}
	for i := range n.NamedChildCount() {
		item := n.NamedChild(i)
		if !w.kind(item, pairNode) {
			continue
		}
		if w.text(w.field(item, propertyKeyField)) == rejectUnauthorized && w.kind(w.field(item, valueField), javascriptFalse) {
			return true
		}
	}
	return false
}
