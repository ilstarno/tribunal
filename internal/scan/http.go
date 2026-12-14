// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import "go/ast"

const (
	httpImport          = "net/http"
	httpPackage         = "http"
	serverType          = "Server"
	headerTimeout       = "ReadHeaderTimeout"
	readTimeout         = "ReadTimeout"
	ruleUnboundedHeader = "go.security.http-header-timeout-implicit"
)

func missingHeaderTimeout(lit *ast.CompositeLit, aliases map[string]struct{}) bool {
	if !qualifiedType(lit.Type, aliases, serverType) {
		return false
	}
	for _, item := range lit.Elts {
		field, ok := item.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		key, ok := field.Key.(*ast.Ident)
		if !ok {
			return false
		}
		if key.Name == headerTimeout || key.Name == readTimeout {
			return false
		}
	}
	return true
}
