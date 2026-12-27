// Project: Tribunal contributors
// Author: Indrit Zeqiri

package syntaxtree

import (
	"context"
	"errors"
	"strings"
	"testing"

	gts "github.com/odvcencio/gotreesitter"

	"github.com/ilstarno/tribunal/internal/document"
	"github.com/odvcencio/gotreesitter/grammars/sql"
)

func TestSQLTree(t *testing.T) {
	const source = "SELECT 'private-value', 42;\nSELECT 7;\n"
	tree, err := Load(t.Context(), sql.Language(), strings.NewReader(source))
	if err != nil || tree.Recovered() {
		t.Fatal("expected complete tree", err)
	}
	var nodes []Node
	for node := range tree.Nodes() {
		if strings.Contains(node.Kind, "private-value") {
			t.Fatal("raw source in symbol")
		}
		if len(nodes) == 0 {
			if node.Parent != NoParent {
				t.Fatal("root has parent")
			}
		} else {
			if node.Parent < 0 || node.Parent >= len(nodes) || node.Depth != nodes[node.Parent].Depth+1 {
				t.Fatal("invalid parent relationship")
			}
		}
		if node.Index != len(nodes) || node.SubtreeEnd <= node.Index {
			t.Fatal("invalid ordered indexes")
		}
		for child := range tree.Children(node.Index) {
			if child.Parent != node.Index || child.SubtreeEnd > node.SubtreeEnd {
				t.Fatal("invalid child navigation")
			}
		}
		if node.EndByte > uint32(len(source)) {
			t.Fatal("invalid byte range")
		}
		nodes = append(nodes, node)
	}
	if len(nodes) < 2 {
		t.Fatal("tree missing children")
	}
}

func TestInputLimits(t *testing.T) {
	for _, input := range []string{"\xff", strings.Repeat(" ", document.MaxBytes+1)} {
		tree, err := Load(t.Context(), sql.Language(), strings.NewReader(input))
		if !errors.Is(err, ErrInput) || len(tree.nodes) != 0 {
			t.Fatal("invalid input returned tree", err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	tree, err := Load(ctx, sql.Language(), strings.NewReader("SELECT 1;"))
	if !errors.Is(err, context.Canceled) || len(tree.nodes) != 0 {
		t.Fatal("cancelled input returned tree", err)
	}
}

func TestTreeBounds(t *testing.T) {
	const source = "SELECT 1;"
	language := sql.Language()
	parsed, err := gts.NewParser(language).ParseStrict([]byte(source))
	if parsed != nil {
		defer parsed.Release()
	}
	if err != nil || parsed == nil {
		t.Fatal(err)
	}
	builder := treeBuilder{grammar: language, size: uint32(len(source)), tree: Tree{nodes: []Node{{Depth: maxDepth}}}}
	if err := builder.append(t.Context(), parsed.RootNode(), 0, ""); !errors.Is(err, ErrBudget) || len(builder.tree.nodes) != 1 {
		t.Fatal("depth bound ignored", err)
	}
	builder.tree.nodes = make([]Node, maxNodes)
	if err := builder.append(t.Context(), parsed.RootNode(), NoParent, ""); !errors.Is(err, ErrBudget) || len(builder.tree.nodes) != maxNodes {
		t.Fatal("node bound ignored", err)
	}
}

func FuzzLoadSQL(f *testing.F) {
	for _, seed := range []string{"SELECT 1;", "SELECT a::int,\n-- x\n", "SELECT 'hello';", "/* comment */"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		tree, err := Load(t.Context(), sql.Language(), strings.NewReader(input))
		if err != nil && len(tree.nodes) != 0 {
			t.Fatal("partial tree returned")
		}
	})
}

func TestConcurrentLoads(t *testing.T) {
	for _, input := range []string{"SELECT 1;", "SELECT 2;", "SELECT 3;", "SELECT 4;", "SELECT 5;", "SELECT 6;"} {
		t.Run(input, func(t *testing.T) {
			t.Parallel()
			tree, err := Load(t.Context(), sql.Language(), strings.NewReader(input))
			if err != nil || tree.Recovered() {
				t.Fatal("parallel load failed", err)
			}
			if root, ok := tree.At(0); !ok || root.EndByte != uint32(len(input)) {
				t.Fatal("incomplete tree")
			}
		})
	}
}
