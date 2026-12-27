// Project: Tribunal contributors
// Author: Indrit Zeqiri

package xmltree

import (
	"encoding/xml"
	"strings"
)

const (
	xmlPrefix   = "xml"
	xmlnsPrefix = "xmlns"
	xmlURI      = "http://www.w3.org/XML/1998/namespace"
	xmlnsURI    = "http://www.w3.org/2000/xmlns/"
)

func declaration(name xml.Name) (string, bool) {
	if name.Space == xmlnsPrefix {
		return name.Local, true
	}
	if name.Space == "" && name.Local == xmlnsPrefix {
		return "", true
	}
	return "", false
}

func bindings(attrs []xml.Attr) (map[string]string, error) {
	var result map[string]string
	for _, attr := range attrs {
		prefix, ok := declaration(attr.Name)
		if !ok {
			continue
		}
		if prefix == xmlnsPrefix || attr.Value == xmlnsURI || (prefix == xmlPrefix) != (attr.Value == xmlURI) || (prefix != "" && attr.Value == "") {
			return nil, ErrDocument
		}
		if result == nil {
			result = make(map[string]string)
		}
		if _, exists := result[prefix]; exists {
			return nil, ErrDocument
		}
		result[prefix] = attr.Value
	}
	return result, nil
}

func lookup(prefix string, frames []frame, current map[string]string) (string, bool) {
	if prefix == xmlPrefix {
		return xmlURI, true
	}
	if value, ok := current[prefix]; ok {
		return value, true
	}
	for i := len(frames) - 1; i >= 0; i-- {
		if value, ok := frames[i].bindings[prefix]; ok {
			return value, true
		}
	}
	return "", prefix == ""
}

func resolve(name xml.Name, frames []frame, current map[string]string, attribute bool) (xml.Name, error) {
	if strings.Contains(name.Local, ":") || strings.Contains(name.Space, ":") {
		return xml.Name{}, ErrDocument
	}
	if attribute {
		if _, ok := declaration(name); ok {
			return xml.Name{Space: xmlnsURI, Local: name.Local}, nil
		}
		if name.Space == "" {
			return name, nil
		}
	}
	if name.Space == xmlnsPrefix {
		return xml.Name{}, ErrDocument
	}
	uri, ok := lookup(name.Space, frames, current)
	if !ok {
		return xml.Name{}, ErrDocument
	}
	return xml.Name{Space: uri, Local: name.Local}, nil
}

func makeNode(item xml.StartElement, frames []frame) (*Node, map[string]string, error) {
	current, err := bindings(item.Attr)
	if err != nil {
		return nil, nil, err
	}
	name, err := resolve(item.Name, frames, current, false)
	if err != nil {
		return nil, nil, err
	}
	node := &Node{Name: name, Lexical: item.Name}
	seen := make(map[xml.Name]bool, len(item.Attr))
	for _, attr := range item.Attr {
		resolved, err := resolve(attr.Name, frames, current, true)
		if err != nil || seen[resolved] {
			return nil, nil, ErrDocument
		}
		seen[resolved] = true
		node.Attributes = append(node.Attributes, Attribute{Name: resolved, Lexical: attr.Name, Value: attr.Value})
	}
	return node, current, nil
}
