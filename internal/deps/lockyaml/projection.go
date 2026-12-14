// Project: Tribunal contributors
// Author: Indrit Zeqiri

package lockyaml

import (
	"encoding/json/v2"
	"strings"

	gts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/yaml"
)

const (
	nodeStream        = "stream"
	nodeDocument      = "document"
	nodeBlock         = "block_node"
	nodeFlow          = "flow_node"
	nodeBlockMapping  = "block_mapping"
	nodeFlowMapping   = "flow_mapping"
	nodeBlockSequence = "block_sequence"
	nodeFlowSequence  = "flow_sequence"
	nodeSequenceDash  = "-"
	nodeColon         = ":"
	nodeMergeKey      = "<<"
	nodeMappingPair   = "block_mapping_pair"
	nodeFlowPair      = "flow_pair"
	nodeComment       = "comment"
	nodeItem          = "block_sequence_item"
	nodePlain         = "plain_scalar"
	nodeSingle        = "single_quote_scalar"
	nodeDouble        = "double_quote_scalar"
)

type projection struct {
	raw   []byte
	nodes int
}

func (p *projection) read(n *gts.Node, depth int) (Value, error) {
	if n == nil || n.IsMissing() || n.IsError() {
		return Value{}, ErrSyntax
	}
	p.nodes++
	if p.nodes > maxNodes || depth > maxDepth {
		return Value{}, ErrLimit
	}
	switch kind := n.Type(yaml.Language()); kind {
	case nodeStream, nodeDocument, nodeBlock, nodeFlow, nodeItem:
		child, ok := onlyChild(n)
		if !ok {
			return Value{}, ErrSyntax
		}
		return p.read(child, depth+1)
	case nodeBlockMapping, nodeFlowMapping:
		return p.mapping(n, depth+1)
	case nodeBlockSequence, nodeFlowSequence:
		return p.sequence(n, depth+1)
	case nodePlain, nodeSingle, nodeDouble:
		return p.scalar(n, kind)
	default:
		return Value{}, ErrSyntax
	}
}

func onlyChild(n *gts.Node) (*gts.Node, bool) {
	var child *gts.Node
	for i := 0; i < n.ChildCount(); i++ {
		item := n.Child(i)
		if item.Type(yaml.Language()) == nodeComment || n.Type(yaml.Language()) == nodeItem && item.Type(yaml.Language()) == nodeSequenceDash {
			continue
		}
		if child != nil || !item.IsNamed() {
			return nil, false
		}
		child = item
	}
	return child, child != nil
}

func (p *projection) mapping(n *gts.Node, depth int) (Value, error) {
	fields := make(map[string]Value)
	for i := 0; i < n.ChildCount(); i++ {
		pair := n.Child(i)
		if !pair.IsNamed() {
			continue
		}
		switch pair.Type(yaml.Language()) {
		case nodeComment:
			continue
		case nodeMappingPair, nodeFlowPair:
			if err := p.field(fields, pair, depth); err != nil {
				return Value{}, err
			}
		default:
			return Value{}, ErrSyntax
		}
	}
	return Value{fields: fields, kind: Mapping}, nil
}

func (p *projection) field(fields map[string]Value, pair *gts.Node, depth int) error {
	var keyNode, valueNode *gts.Node
	for i := 0; i < pair.ChildCount(); i++ {
		part := pair.Child(i)
		if part.Type(yaml.Language()) == nodeComment || part.Type(yaml.Language()) == nodeColon {
			continue
		}
		if !part.IsNamed() || valueNode != nil {
			return ErrSyntax
		}
		if keyNode == nil {
			keyNode = part
			continue
		}
		valueNode = part
	}
	key, err := p.read(keyNode, depth)
	if err != nil {
		return err
	}
	if key.text == "" || key.text == nodeMergeKey {
		return ErrSyntax
	}
	if _, exists := fields[key.text]; exists {
		return ErrSyntax
	}
	value, err := p.read(valueNode, depth)
	if err != nil {
		return err
	}
	fields[key.text] = value
	return nil
}

func (p *projection) sequence(n *gts.Node, depth int) (Value, error) {
	items := make([]Value, 0)
	for i := 0; i < n.ChildCount(); i++ {
		child := n.Child(i)
		if !child.IsNamed() {
			continue
		}
		if child.Type(yaml.Language()) == nodeComment {
			continue
		}
		item, err := p.read(child, depth)
		if err != nil {
			return Value{}, err
		}
		items = append(items, item)
	}
	return Value{items: items, kind: Sequence}, nil
}

func (p *projection) scalar(n *gts.Node, kind string) (Value, error) {
	if int(n.EndByte()-n.StartByte()) > maxScalarBytes {
		return Value{}, ErrLimit
	}
	text := n.Text(p.raw)
	if strings.ContainsAny(text, "\r\n\t") {
		return Value{}, ErrSyntax
	}
	switch kind {
	case nodeSingle:
		if len(text) < 2 {
			return Value{}, ErrSyntax
		}
		text = strings.ReplaceAll(text[1:len(text)-1], "''", "'")
	case nodeDouble:
		var decoded string
		if err := json.Unmarshal([]byte(text), &decoded); err != nil {
			return Value{}, ErrSyntax
		}
		text = decoded
	}
	if strings.ContainsAny(text, "\x00\r\n\t") {
		return Value{}, ErrSyntax
	}
	return Value{text: text, kind: Scalar}, nil
}
