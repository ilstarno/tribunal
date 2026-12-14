// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"go/ast"
	"go/token"
	"strconv"
)

const (
	rsaImport       = "crypto/rsa"
	rsaPackage      = "rsa"
	generateKey     = "GenerateKey"
	rsaArity        = 2
	bitsPosition    = 1
	minRSAKeyBits   = 2048
	ruleShortRSAKey = "go.security.rsa-key-below-2048"
)

func shortRSAKey(call *ast.CallExpr, aliases map[string]struct{}) bool {
	if len(call.Args) != rsaArity || !qualifiedType(call.Fun, aliases, generateKey) {
		return false
	}
	size, ok := ast.Unparen(call.Args[bitsPosition]).(*ast.BasicLit)
	if !ok || size.Kind != token.INT {
		return false
	}
	bits, err := strconv.ParseUint(size.Value, 0, 64)
	return err == nil && bits < minRSAKeyBits
}
