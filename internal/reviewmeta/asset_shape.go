// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reviewmeta

import (
	"bytes"
	"encoding/xml"
	"io"
	"slices"
	"strings"
)

const (
	fieldRoot      = "field-group"
	packageRoot    = "review-package"
	fieldElement   = "field"
	ruleElement    = "rule"
	titleElement   = "title"
	scopeElement   = "scope"
	xmlDeclaration = "xml"
)

func validAssetShape(data []byte) bool {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var stack []string
	root := ""
	children := map[string]int{}
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return len(stack) == 0 && (root == fieldRoot || (root == packageRoot && children[titleElement] == 1 && children[scopeElement] == 1))
		}
		if err != nil {
			return false
		}
		switch node := token.(type) {
		case xml.StartElement:
			name := node.Name.Local
			if !validAssetElement(node) {
				return false
			}
			switch len(stack) {
			case 0:
				if root != "" || (name != fieldRoot && name != packageRoot) {
					return false
				}
				root = name
			case 1:
				if !assetChild(root, name) {
					return false
				}
				children[name]++
			default:
				return false
			}
			stack = append(stack, name)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(bytes.TrimSpace(node)) != 0 && (len(stack) != 2 || (stack[1] != titleElement && stack[1] != scopeElement)) {
				return false
			}
		case xml.ProcInst:
			if node.Target != xmlDeclaration || root != "" {
				return false
			}
		case xml.Directive:
			return false
		}
	}
}

func assetChild(root, name string) bool {
	if root == fieldRoot {
		return name == fieldElement
	}
	return name == titleElement || name == scopeElement || name == ruleElement
}

func validAssetElement(node xml.StartElement) bool {
	if node.Name.Space != "" {
		return false
	}
	var attrs []string
	switch node.Name.Local {
	case fieldRoot, packageRoot:
		attrs = []string{"id", "version"}
	case fieldElement:
		attrs = []string{"description", "id", "kind"}
	case ruleElement:
		attrs = []string{"ref"}
	}
	if len(node.Attr) != len(attrs) {
		return false
	}
	names := make([]string, 0, len(attrs))
	for _, attr := range node.Attr {
		if attr.Name.Space != "" || strings.TrimSpace(attr.Value) == "" {
			return false
		}
		names = append(names, attr.Name.Local)
	}
	slices.Sort(names)
	return slices.Equal(names, attrs)
}
