// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reviewmeta

import (
	"bytes"
	"context"
	"slices"
	"strings"

	"github.com/ilstarno/tribunal/internal/document/xmltree"
)

func validAssetShape(data []byte) bool {
	root, err := xmltree.Load(context.Background(), bytes.NewReader(data))
	if err != nil || !validAssetElement(root) || len(strings.TrimSpace(root.DirectText())) != 0 {
		return false
	}
	rootName := root.Name.Local
	if rootName != fieldRoot && rootName != packageRoot {
		return false
	}
	children := make(map[string]int)
	for child := range root.Children() {
		name := child.Name.Local
		if !validAssetElement(child) || !assetChild(rootName, name) {
			return false
		}
		text, leaf := child.LeafText()
		if !leaf || (name != titleElement && name != scopeElement && len(strings.TrimSpace(text)) != 0) {
			return false
		}
		children[name]++
	}
	return rootName == fieldRoot || (children[titleElement] == 1 && children[scopeElement] == 1)
}

func assetChild(root, name string) bool {
	if root == fieldRoot {
		return name == fieldElement
	}
	return name == titleElement || name == scopeElement || name == ruleElement
}

func validAssetElement(node *xmltree.Node) bool {
	if node == nil || len(node.Name.Space) != 0 || node.Lexical != node.Name {
		return false
	}
	var attrs []string
	switch node.Name.Local {
	case fieldRoot, packageRoot:
		attrs = []string{idAttribute, versionAttribute}
	case fieldElement:
		attrs = []string{descriptionAttribute, idAttribute, kindAttribute}
	case ruleElement:
		attrs = []string{refAttribute}
	}
	if len(node.Attributes) != len(attrs) {
		return false
	}
	names := make([]string, 0, len(attrs))
	for _, attr := range node.Attributes {
		if len(attr.Name.Space) != 0 || attr.Lexical != attr.Name || len(strings.TrimSpace(attr.Value)) == 0 {
			return false
		}
		names = append(names, attr.Name.Local)
	}
	slices.Sort(names)
	return slices.Equal(names, attrs)
}
