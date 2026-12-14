package scan

import (
	"go/ast"
	"strconv"
)

func tlsAliases(source *ast.File) map[string]struct{} {
	aliases := make(map[string]struct{})
	for _, imported := range source.Imports {
		path, err := strconv.Unquote(imported.Path.Value)
		if err != nil || path != tlsImport {
			continue
		}
		name := defaultTLSName
		if imported.Name != nil {
			name = imported.Name.Name
		}
		if name != dotImport && name != blankImport {
			aliases[name] = struct{}{}
		}
	}
	return aliases
}

func isTLSConfig(expr ast.Expr, aliases map[string]struct{}) bool {
	qualified, ok := ast.Unparen(expr).(*ast.SelectorExpr)
	if !ok || qualified.Sel.Name != configType {
		return false
	}
	qualifier, ok := qualified.X.(*ast.Ident)
	if !ok || qualifier.Obj != nil {
		return false
	}
	_, found := aliases[qualifier.Name]
	return found
}

func skipsVerification(expr ast.Expr) bool {
	field, ok := expr.(*ast.KeyValueExpr)
	if !ok {
		return false
	}
	key, ok := field.Key.(*ast.Ident)
	if !ok || key.Name != insecureField {
		return false
	}
	value, ok := ast.Unparen(field.Value).(*ast.Ident)
	return ok && value.Name == trueIdentifier && value.Obj == nil
}
