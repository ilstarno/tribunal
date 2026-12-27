// Project: Tribunal contributors
// Author: Indrit Zeqiri

package syntaxtree

const NoParent = -1

type Node struct {
	Kind       string
	Field      string
	Index      int
	SubtreeEnd int
	Parent     int
	Depth      int
	StartByte  uint32
	EndByte    uint32
	Line       uint32
	Column     uint32
	Named      bool
	Extra      bool
	Error      bool
	Missing    bool
}
