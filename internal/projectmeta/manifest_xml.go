// Project: Tribunal contributors
// Author: Indrit Zeqiri

package projectmeta

import (
	"bytes"
	"context"
	"encoding/xml"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	manifestXMLBOM    = "\xef\xbb\xbf"
	manifestXMLTarget = "xml"
)

var manifestXMLDeclaration = regexp.MustCompile(`^version[ \t\r\n]*=[ \t\r\n]*("1\.0"|'1\.0')([ \t\r\n]+encoding[ \t\r\n]*=[ \t\r\n]*("(?i:utf-8)"|'(?i:utf-8)'))?[ \t\r\n]*$`)

func outsideManifestXML(r rune) bool {
	return (r < ' ' && r != '\t' && r != '\r' && r != '\n') || r == '\uFFFE' || r == '\uFFFF'
}

func readProjectXML(ctx context.Context, in io.Reader, rootName, namespace string, invalid error, visit func(xmlPath, xml.StartElement), text *xmlTextObserver) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	body, err := io.ReadAll(io.LimitReader(in, manifestBytes+1))
	if err != nil {
		return err
	}
	if len(body) > manifestBytes || !utf8.Valid(body) || bytes.ContainsFunc(body, outsideManifestXML) {
		return invalid
	}
	decoder := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(body, []byte(manifestXMLBOM))))
	var path xmlPath
	seen := false
	var value strings.Builder
	textDepth := 0
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		offset := decoder.InputOffset()
		token, err := decoder.Token()
		if err == io.EOF && seen && len(path) == 0 {
			return nil
		}
		if err != nil {
			return invalid
		}
		switch item := token.(type) {
		case xml.StartElement:
			if len(path) == 0 {
				if seen || item.Name.Local != rootName || (item.Name.Space != "" && item.Name.Space != namespace) {
					return invalid
				}
				seen = true
			} else if item.Name.Space != path[0].Space {
				return invalid
			}
			if len(path) >= manifestDepth || duplicateXMLAttributes(item.Attr) {
				return invalid
			}
			path = append(path, item.Name)
			visit(path, item)
			if textDepth != 0 {
				value.Reset()
				textDepth = 0
			}
			if text != nil && text.selectPath(path) {
				textDepth = len(path)
			}
		case xml.EndElement:
			if len(path) == 0 || path[len(path)-1] != item.Name {
				return invalid
			}
			if textDepth == len(path) {
				text.observe(strings.TrimSpace(value.String()))
				value.Reset()
				textDepth = 0
			}
			path = path[:len(path)-1]
		case xml.CharData:
			if textDepth != 0 {
				value.Write(item)
			}
			if len(path) == 0 && len(bytes.Trim(item, " \t\r\n")) != 0 {
				return invalid
			}
		case xml.ProcInst:
			if offset != 0 || item.Target != manifestXMLTarget || !manifestXMLDeclaration.Match(item.Inst) {
				return invalid
			}
		case xml.Comment:
		default:
			return invalid
		}
	}
}

func duplicateXMLAttributes(attrs []xml.Attr) bool {
	seen := make(map[xml.Name]struct{}, len(attrs))
	for _, attr := range attrs {
		if _, exists := seen[attr.Name]; exists {
			return true
		}
		seen[attr.Name] = struct{}{}
	}
	return false
}
