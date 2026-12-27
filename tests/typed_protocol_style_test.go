// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	goSourceSuffix = ".go"
	goTestSuffix   = "_test.go"
)

func TestTypedProtocolComparisons(t *testing.T) {
	for _, name := range []string{"consult", "workflowlogic", "reviewpack", "kubeclient", "kubesnapshot"} {
		dir := filepath.Join("..", "internal", name)
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), goSourceSuffix) || strings.HasSuffix(entry.Name(), goTestSuffix) {
				continue
			}
			checkTypedComparisons(t, filepath.Join(dir, entry.Name()))
		}
	}
}

func checkTypedComparisons(t *testing.T, path string) {
	t.Helper()
	files := token.NewFileSet()
	tree, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(tree, func(node ast.Node) bool {
		switch item := node.(type) {
		case *ast.BinaryExpr:
			if (item.Op == token.EQL || item.Op == token.NEQ) && (stringLiteral(item.X) || stringLiteral(item.Y)) {
				t.Errorf("raw comparison at %s", files.Position(item.Pos()))
			}
		case *ast.SwitchStmt:
			for _, statement := range item.Body.List {
				clause, ok := statement.(*ast.CaseClause)
				if !ok {
					continue
				}
				for _, expr := range clause.List {
					if stringLiteral(expr) {
						t.Errorf("raw case at %s", files.Position(expr.Pos()))
					}
				}
			}
		}
		return true
	})
}

func stringLiteral(expr ast.Expr) bool {
	literal, ok := expr.(*ast.BasicLit)
	return ok && literal.Kind == token.STRING
}
