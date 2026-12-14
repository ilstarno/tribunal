// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"encoding/json/v2"
	"strings"

	gts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/yaml"
)

const (
	pnpmYAMLStream        = "stream"
	pnpmYAMLDocument      = "document"
	pnpmYAMLBlock         = "block_node"
	pnpmYAMLFlow          = "flow_node"
	pnpmYAMLBlockMapping  = "block_mapping"
	pnpmYAMLFlowMapping   = "flow_mapping"
	pnpmYAMLBlockSequence = "block_sequence"
	pnpmYAMLFlowSequence  = "flow_sequence"
	pnpmYAMLSequenceDash  = "-"
	pnpmYAMLColon         = ":"
	pnpmYAMLMergeKey      = "<<"
	pnpmYAMLMappingPair   = "block_mapping_pair"
	pnpmYAMLFlowPair      = "flow_pair"
	pnpmYAMLComment       = "comment"
	pnpmYAMLItem          = "block_sequence_item"
	pnpmYAMLPlain         = "plain_scalar"
	pnpmYAMLSingle        = "single_quote_scalar"
	pnpmYAMLDouble        = "double_quote_scalar"
)

type pnpmValue struct {
	text    string
	fields  map[string]pnpmValue
	items   []pnpmValue
	present bool
}

type pnpmYAML struct {
	raw   []byte
	nodes int
}

func (p *pnpmYAML) read(n *gts.Node, depth int) (pnpmValue, error) {
	if n == nil || n.IsMissing() || n.IsError() {
		return pnpmValue{}, ErrPNPMLock
	}
	p.nodes++
	if p.nodes > pnpmMaxNodes || depth > pnpmMaxDepth {
		return pnpmValue{}, ErrPNPMLimit
	}
	switch kind := n.Type(yaml.Language()); kind {
	case pnpmYAMLStream, pnpmYAMLDocument, pnpmYAMLBlock, pnpmYAMLFlow, pnpmYAMLItem:
		child, ok := pnpmYAMLOnlyChild(n)
		if !ok {
			return pnpmValue{}, ErrPNPMLock
		}
		return p.read(child, depth+1)
	case pnpmYAMLBlockMapping, pnpmYAMLFlowMapping:
		return p.mapping(n, depth+1)
	case pnpmYAMLBlockSequence, pnpmYAMLFlowSequence:
		return p.sequence(n, depth+1)
	case pnpmYAMLPlain, pnpmYAMLSingle, pnpmYAMLDouble:
		return p.scalar(n, kind)
	default:
		return pnpmValue{}, ErrPNPMLock
	}
}

func pnpmYAMLOnlyChild(n *gts.Node) (*gts.Node, bool) {
	var child *gts.Node
	for i := 0; i < n.ChildCount(); i++ {
		item := n.Child(i)
		if item.Type(yaml.Language()) == pnpmYAMLComment || n.Type(yaml.Language()) == pnpmYAMLItem && item.Type(yaml.Language()) == pnpmYAMLSequenceDash {
			continue
		}
		if child != nil || !item.IsNamed() {
			return nil, false
		}
		child = item
	}
	return child, child != nil
}

func (p *pnpmYAML) mapping(n *gts.Node, depth int) (pnpmValue, error) {
	fields := make(map[string]pnpmValue)
	for i := 0; i < n.ChildCount(); i++ {
		pair := n.Child(i)
		if !pair.IsNamed() {
			continue
		}
		switch pair.Type(yaml.Language()) {
		case pnpmYAMLComment:
			continue
		case pnpmYAMLMappingPair, pnpmYAMLFlowPair:
			if err := p.field(fields, pair, depth); err != nil {
				return pnpmValue{}, err
			}
		default:
			return pnpmValue{}, ErrPNPMLock
		}
	}
	return pnpmValue{fields: fields, present: true}, nil
}

func (p *pnpmYAML) field(fields map[string]pnpmValue, pair *gts.Node, depth int) error {
	var keyNode, valueNode *gts.Node
	for i := 0; i < pair.ChildCount(); i++ {
		part := pair.Child(i)
		if part.Type(yaml.Language()) == pnpmYAMLComment || part.Type(yaml.Language()) == pnpmYAMLColon {
			continue
		}
		if !part.IsNamed() || valueNode != nil {
			return ErrPNPMLock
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
	if key.text == "" || key.text == pnpmYAMLMergeKey {
		return ErrPNPMLock
	}
	if _, exists := fields[key.text]; exists {
		return ErrPNPMLock
	}
	value, err := p.read(valueNode, depth)
	if err != nil {
		return err
	}
	fields[key.text] = value
	return nil
}

func (p *pnpmYAML) sequence(n *gts.Node, depth int) (pnpmValue, error) {
	items := make([]pnpmValue, 0)
	for i := 0; i < n.ChildCount(); i++ {
		child := n.Child(i)
		if !child.IsNamed() {
			continue
		}
		if child.Type(yaml.Language()) == pnpmYAMLComment {
			continue
		}
		item, err := p.read(child, depth)
		if err != nil {
			return pnpmValue{}, err
		}
		items = append(items, item)
	}
	return pnpmValue{items: items, present: true}, nil
}

func (p *pnpmYAML) scalar(n *gts.Node, kind string) (pnpmValue, error) {
	if int(n.EndByte()-n.StartByte()) > pnpmMaxScalarBytes {
		return pnpmValue{}, ErrPNPMLimit
	}
	text := n.Text(p.raw)
	if strings.ContainsAny(text, "\r\n\t") {
		return pnpmValue{}, ErrPNPMLock
	}
	switch kind {
	case pnpmYAMLSingle:
		if len(text) < 2 {
			return pnpmValue{}, ErrPNPMLock
		}
		text = strings.ReplaceAll(text[1:len(text)-1], "''", "'")
	case pnpmYAMLDouble:
		var decoded string
		if err := json.Unmarshal([]byte(text), &decoded); err != nil {
			return pnpmValue{}, ErrPNPMLock
		}
		text = decoded
	}
	if strings.ContainsAny(text, "\x00\r\n\t") {
		return pnpmValue{}, ErrPNPMLock
	}
	return pnpmValue{text: text, present: true}, nil
}
