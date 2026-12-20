// Project: Tribunal contributors
// Author: Indrit Zeqiri

package awsconfig

import (
	"bytes"
	"encoding/xml"
	"io"
	"strconv"
	"strings"
)

const (
	s3XMLRoot            = "PublicAccessBlockConfiguration"
	s3XMLNamespace       = "http://s3.amazonaws.com/doc/2006-03-01/"
	s3XMLDeclaration     = "xml"
	s3XMLBlockACLs       = "BlockPublicAcls"
	s3XMLIgnoreACLs      = "IgnorePublicAcls"
	s3XMLBlockPolicy     = "BlockPublicPolicy"
	s3XMLRestrictBuckets = "RestrictPublicBuckets"
)

func accessBlockDocument(raw []byte) bool {
	d := xml.NewDecoder(bytes.NewReader(raw))
	var declaration, closed bool
	for {
		token, err := d.Token()
		if err == io.EOF {
			return closed
		}
		if err != nil {
			return false
		}
		switch value := token.(type) {
		case xml.CharData:
			if strings.TrimSpace(string(value)) != "" {
				return false
			}
		case xml.ProcInst:
			if declaration || closed || value.Target != s3XMLDeclaration {
				return false
			}
			declaration = true
		case xml.StartElement:
			if closed || value.Name.Local != s3XMLRoot || !accessBlockNamespace(value.Name.Space) || !accessBlockFields(d, value) {
				return false
			}
			closed = true
		default:
			return false
		}
	}
}

func accessBlockNamespace(space string) bool {
	return space == "" || space == s3XMLNamespace
}

func accessBlockFields(d *xml.Decoder, root xml.StartElement) bool {
	seen := make(map[string]struct{})
	for {
		token, err := d.Token()
		if err != nil {
			return false
		}
		switch value := token.(type) {
		case xml.EndElement:
			return value.Name == root.Name
		case xml.CharData:
			if strings.TrimSpace(string(value)) != "" {
				return false
			}
		case xml.StartElement:
			if value.Name.Space != root.Name.Space || !accessBlockField(value.Name.Local) {
				return false
			}
			if _, duplicate := seen[value.Name.Local]; duplicate || !accessBlockBoolean(d, value) {
				return false
			}
			seen[value.Name.Local] = struct{}{}
		default:
			return false
		}
	}
}

func accessBlockField(name string) bool {
	switch name {
	case s3XMLBlockACLs, s3XMLIgnoreACLs, s3XMLBlockPolicy, s3XMLRestrictBuckets:
		return true
	default:
		return false
	}
}

func accessBlockBoolean(d *xml.Decoder, start xml.StartElement) bool {
	token, err := d.Token()
	data, ok := token.(xml.CharData)
	if err != nil || !ok {
		return false
	}
	if _, err := strconv.ParseBool(string(data)); err != nil {
		return false
	}
	token, err = d.Token()
	end, ok := token.(xml.EndElement)
	return err == nil && ok && end.Name == start.Name
}
