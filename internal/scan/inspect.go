// Project: Tribunal contributors
// Author: Indrit Zeqiri

package scan

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"strings"

	"github.com/ilstarno/tribunal/internal/platform"
)

const goSuffix = ".go"

func Go(ctx context.Context, path string, in io.Reader, out io.Writer) error {
	if !platform.ValidPath(path) || !strings.HasSuffix(path, goSuffix) {
		return ErrPath
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	src, err := io.ReadAll(io.LimitReader(in, maxSourceBytes+1))
	if err != nil {
		return fmt.Errorf("read source: %w", err)
	}
	if len(src) > maxSourceBytes {
		return ErrSourceSize
	}
	findings, err := inspectSource(ctx, path, src)
	if err != nil {
		return err
	}
	return json.MarshalWrite(out, docket{Findings: findings})
}

func inspectSource(ctx context.Context, path string, src []byte) ([]finding, error) {
	locations := token.NewFileSet()
	source, err := parser.ParseFile(locations, path, src, 0)
	if err != nil {
		return nil, ErrSourceSyntax
	}
	return inspect(ctx, locations, path, source)
}

func inspect(ctx context.Context, locations *token.FileSet, path string, source *ast.File) ([]finding, error) {
	findings := make([]finding, 0)
	tls := importAliases(source, tlsImport, defaultTLSName)
	http := importAliases(source, httpImport, httpPackage)
	rsa := importAliases(source, rsaImport, rsaPackage)
	var scanErr error
	add := func(rule string, pos token.Pos) {
		if scanErr != nil {
			return
		}
		if len(findings) == maxFindings {
			scanErr = ErrFindingsLimit
			return
		}
		line := locations.PositionFor(pos, false).Line
		findings = append(findings, finding{Rule: rule, Path: path, Line: line})
	}
	ast.Inspect(source, func(node ast.Node) bool {
		if scanErr != nil {
			return false
		}
		if scanErr = ctx.Err(); scanErr != nil {
			return false
		}
		switch n := node.(type) {
		case *ast.CompositeLit:
			if qualifiedType(n.Type, tls, configType) {
				for _, expr := range n.Elts {
					if skipsVerification(expr) {
						add(ruleTLSVerificationDisabled, expr.Pos())
					}
				}
			}
			if missingHeaderTimeout(n, http) {
				add(ruleUnboundedHeader, n.Pos())
			}
		case *ast.CallExpr:
			if shortRSAKey(n, rsa) {
				add(ruleShortRSAKey, n.Pos())
			}
		}
		return true
	})
	return findings, scanErr
}
