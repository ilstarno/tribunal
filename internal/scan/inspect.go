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
	locations := token.NewFileSet()
	source, err := parser.ParseFile(locations, path, src, 0)
	if err != nil {
		return ErrSourceSyntax
	}
	findings, err := inspect(ctx, locations, path, source)
	if err != nil {
		return err
	}
	return json.MarshalWrite(out, docket{Findings: findings})
}

func inspect(ctx context.Context, locations *token.FileSet, path string, source *ast.File) ([]finding, error) {
	findings := make([]finding, 0)
	aliases := tlsAliases(source)
	var scanErr error
	ast.Inspect(source, func(node ast.Node) bool {
		if scanErr != nil {
			return false
		}
		if scanErr = ctx.Err(); scanErr != nil {
			return false
		}
		lit, ok := node.(*ast.CompositeLit)
		if !ok || !isTLSConfig(lit.Type, aliases) {
			return true
		}
		for _, elem := range lit.Elts {
			if !skipsVerification(elem) {
				continue
			}
			if len(findings) == maxFindings {
				scanErr = ErrFindingsLimit
				return false
			}
			line := locations.PositionFor(elem.Pos(), false).Line
			findings = append(findings, finding{Rule: ruleTLSVerificationDisabled, Path: path, Line: line})
		}
		return true
	})
	return findings, scanErr
}
