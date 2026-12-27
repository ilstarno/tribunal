// Project: Tribunal contributors
// Author: Indrit Zeqiri

package xmltree

import (
	"encoding/xml"
	"iter"
	"strings"
)

type Node struct {
	Name       xml.Name
	Lexical    xml.Name
	Attributes []Attribute
	Contents   []Content
}

func (n *Node) Children() iter.Seq[*Node] {
	return func(yield func(*Node) bool) {
		for _, content := range n.Contents {
			if content.Kind == Element && !yield(content.Node) {
				return
			}
		}
	}
}

func (n *Node) DirectText() string {
	var value strings.Builder
	for _, content := range n.Contents {
		if content.Kind == Text {
			value.WriteString(content.Value)
		}
	}
	return value.String()
}

func (n *Node) LeafText() (string, bool) {
	for range n.Children() {
		return "", false
	}
	return n.DirectText(), true
}
