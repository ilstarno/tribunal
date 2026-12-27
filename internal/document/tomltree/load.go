// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tomltree

import (
	"context"
	"errors"
	"io"
	"unicode/utf8"

	"github.com/ilstarno/tribunal/internal/document"
	toml "github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
)

const maxNodes = 32768

var ErrDocument = errors.New("invalid or oversized TOML document")

func Load(ctx context.Context, in io.Reader) (Table, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(in, document.MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > document.MaxBytes || !utf8.Valid(body) {
		return nil, ErrDocument
	}
	if err := validateSyntax(ctx, body); err != nil {
		return nil, err
	}
	var root map[string]any
	if err := toml.Unmarshal(body, &root); err != nil {
		return nil, ErrDocument
	}
	remaining := maxNodes
	if !validateTree(root, 0, &remaining) {
		return nil, ErrDocument
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return Table(root), nil
}

func validateSyntax(ctx context.Context, body []byte) error {
	var parser unstable.Parser
	parser.Reset(body)
	remaining := maxNodes
	for parser.NextExpression() {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !validateExpression(parser.Expression(), 0, &remaining) {
			return ErrDocument
		}
	}
	if parser.Error() != nil {
		return ErrDocument
	}
	return nil
}

func validateExpression(node *unstable.Node, depth int, remaining *int) bool {
	*remaining--
	if *remaining < 0 || depth > document.MaxDepth {
		return false
	}
	switch node.Kind {
	case unstable.KeyValue, unstable.Table, unstable.ArrayTable:
		keys := node.Key()
		count := 0
		for keys.Next() {
			count++
			if count > document.MaxDepth {
				return false
			}
		}
	}
	children := node.Children()
	for children.Next() {
		if !validateExpression(children.Node(), depth+1, remaining) {
			return false
		}
	}
	return true
}

func validateTree(value any, depth int, remaining *int) bool {
	*remaining--
	if *remaining < 0 || depth > document.MaxDepth {
		return false
	}
	switch node := value.(type) {
	case map[string]any:
		for _, item := range node {
			if !validateTree(item, depth+1, remaining) {
				return false
			}
		}
	case []any:
		for _, item := range node {
			if !validateTree(item, depth+1, remaining) {
				return false
			}
		}
	case []map[string]any:
		for _, item := range node {
			if !validateTree(item, depth+1, remaining) {
				return false
			}
		}
	}
	return true
}
