// Project: Tribunal contributors
// Author: Indrit Zeqiri

package xmltree

type ContentKind uint8

const (
	Element ContentKind = iota + 1
	Text
	Comment
)

type Content struct {
	Kind  ContentKind
	Node  *Node
	Value string
}
