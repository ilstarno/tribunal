// Project: Tribunal contributors
// Author: Indrit Zeqiri

package xmltree

import (
	"bytes"
	"context"
	"encoding/xml"
	"io"
	"regexp"
	"unicode/utf8"
)

const (
	bom           = "\xef\xbb\xbf"
	xmlWhitespace = " \t\r\n"
)

var declarationPattern = regexp.MustCompile(`^version[ \t\r\n]*=[ \t\r\n]*("1\.0"|'1\.0')([ \t\r\n]+encoding[ \t\r\n]*=[ \t\r\n]*("(?i:utf-8)"|'(?i:utf-8)'))?[ \t\r\n]*$`)

func invalidCharacter(r rune) bool {
	return (r < ' ' && r != '\t' && r != '\r' && r != '\n') || r == '\uFFFE' || r == '\uFFFF'
}

func Load(ctx context.Context, source io.Reader) (*Node, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(source, MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > MaxBytes || !utf8.Valid(body) || bytes.ContainsFunc(body, invalidCharacter) {
		return nil, ErrDocument
	}
	decoder := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(body, []byte(bom))))
	var stack []frame
	var root *Node
	for count := 0; ; count++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		offset := decoder.InputOffset()
		token, err := decoder.RawToken()
		if err == io.EOF && root != nil && len(stack) == 0 {
			return root, nil
		}
		if err != nil || count >= MaxTokens {
			return nil, ErrDocument
		}
		switch item := token.(type) {
		case xml.StartElement:
			if len(stack) >= MaxDepth {
				return nil, ErrDocument
			}
			node, namespace, err := makeNode(item, stack)
			if err != nil {
				return nil, err
			}
			if len(stack) == 0 {
				if root != nil {
					return nil, ErrDocument
				}
				root = node
			} else {
				parent := stack[len(stack)-1].node
				parent.Contents = append(parent.Contents, Content{Kind: Element, Node: node})
			}
			stack = append(stack, frame{node: node, bindings: namespace})
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1].node.Lexical != item.Name {
				return nil, ErrDocument
			}
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(stack) == 0 {
				if len(bytes.Trim(item, xmlWhitespace)) != 0 {
					return nil, ErrDocument
				}
			} else {
				n := stack[len(stack)-1].node
				n.Contents = append(n.Contents, Content{Kind: Text, Value: string(item)})
			}
		case xml.Comment:
			if len(stack) > 0 {
				n := stack[len(stack)-1].node
				n.Contents = append(n.Contents, Content{Kind: Comment, Value: string(item)})
			}
		case xml.ProcInst:
			if offset != 0 || item.Target != xmlPrefix || !declarationPattern.Match(item.Inst) {
				return nil, ErrDocument
			}
		default:
			return nil, ErrDocument
		}
	}
}
