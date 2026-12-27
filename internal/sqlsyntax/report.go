// Project: Tribunal contributors
// Author: Indrit Zeqiri

package sqlsyntax

import (
	"context"
	"encoding/json/v2"
	"io"

	"github.com/ilstarno/tribunal/internal/document/syntaxtree"
	"github.com/odvcencio/gotreesitter/grammars/sql"
)

const (
	version = 1
	grammar = "generic-sql"
)

type Report struct {
	Version         int         `json:"version"`
	Grammar         string      `json:"grammar"`
	GrammarHash     string      `json:"grammar_sha256"`
	Status          status      `json:"syntax_status"`
	Nodes           int         `json:"syntax_nodes"`
	NamedNodes      int         `json:"named_nodes"`
	MaxDepth        int         `json:"max_depth"`
	Errors          int         `json:"error_nodes"`
	Missing         int         `json:"missing_nodes"`
	FirstDiagnostic *diagnostic `json:"first_diagnostic,omitzero"`
}

func Inspect(ctx context.Context, in io.Reader) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	tree, err := syntaxtree.Load(ctx, sql.Language(), in)
	if err != nil {
		return Report{}, err
	}
	result := Report{Version: version, Grammar: grammar, GrammarHash: sql.BlobSHA256, Status: parsed}
	if tree.Recovered() {
		result.Status = recovered
	}
	for node := range tree.Nodes() {
		if err := ctx.Err(); err != nil {
			return Report{}, err
		}
		result.Nodes++
		result.MaxDepth = max(result.MaxDepth, node.Depth)
		if node.Named {
			result.NamedNodes++
		}
		if node.Error {
			result.Errors++
		}
		if node.Missing {
			result.Missing++
		}
		if result.FirstDiagnostic == nil && (node.Error || node.Missing) {
			result.FirstDiagnostic = &diagnostic{Line: node.Line, Column: node.Column, Missing: node.Missing}
		}
	}
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	return result, nil
}

func (r Report) Recovered() bool {
	return r.Status == recovered
}

func Write(ctx context.Context, in io.Reader, out io.Writer) error {
	report, err := Inspect(ctx, in)
	if err != nil {
		return err
	}
	return json.MarshalWrite(out, report)
}
