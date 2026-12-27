// Project: Tribunal contributors
// Author: Indrit Zeqiri

package syntaxtree

import (
	"context"

	gts "github.com/odvcencio/gotreesitter"
)

type treeBuilder struct {
	grammar *gts.Language
	size    uint32
	tree    Tree
}

func (b *treeBuilder) append(ctx context.Context, node *gts.Node, parent int, field string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	depth := 0
	if parent != NoParent {
		depth = b.tree.nodes[parent].Depth + 1
	}
	if depth > maxDepth || len(b.tree.nodes) >= maxNodes {
		return ErrBudget
	}
	if node == nil || node.StartByte() > node.EndByte() || node.EndByte() > b.size {
		return ErrParse
	}
	index := len(b.tree.nodes)
	point := node.StartPoint()
	record := Node{
		Kind: node.Type(b.grammar), Field: field, Parent: parent, Depth: depth, Index: index,
		StartByte: node.StartByte(), EndByte: node.EndByte(),
		Line: point.Row + 1, Column: point.Column + 1,
		Named: node.IsNamed(), Extra: node.IsExtra(), Error: node.IsError(), Missing: node.IsMissing(),
	}
	b.tree.recovered = b.tree.recovered || record.Error || record.Missing
	b.tree.nodes = append(b.tree.nodes, record)
	for i := range node.ChildCount() {
		if err := b.append(ctx, node.Child(i), index, node.FieldNameForChild(i, b.grammar)); err != nil {
			return err
		}
	}
	b.tree.nodes[index].SubtreeEnd = len(b.tree.nodes)
	return nil
}
