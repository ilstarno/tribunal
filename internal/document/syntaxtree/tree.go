// Project: Tribunal contributors
// Author: Indrit Zeqiri

package syntaxtree

import "iter"

type Tree struct {
	nodes     []Node
	recovered bool
}

func (t Tree) Nodes() iter.Seq[Node] {
	return func(yield func(Node) bool) {
		for _, node := range t.nodes {
			if !yield(node) {
				return
			}
		}
	}
}

func (t Tree) Recovered() bool {
	return t.recovered
}

func (t Tree) At(index int) (Node, bool) {
	if index < 0 || index >= len(t.nodes) {
		return Node{}, false
	}
	return t.nodes[index], true
}

func (t Tree) Children(index int) iter.Seq[Node] {
	return func(yield func(Node) bool) {
		parent, ok := t.At(index)
		if !ok {
			return
		}
		for child := index + 1; child < parent.SubtreeEnd; {
			node := t.nodes[child]
			if !yield(node) {
				return
			}
			child = node.SubtreeEnd
		}
	}
}
