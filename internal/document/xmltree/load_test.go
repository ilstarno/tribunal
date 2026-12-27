// Project: Tribunal contributors
// Author: Indrit Zeqiri

package xmltree

import (
	"context"
	"encoding/xml"
	"errors"
	"strings"
	"testing"
)

func TestLoadPreservesTreeNamespacesAndMixedContent(t *testing.T) {
	const source = `<?xml version="1.0"?><root xmlns="urn:root" xmlns:p="urn:one" plain="value" p:key="other">before<p:child xmlns:p="urn:two">left<![CDATA[<data>]]><!--comment-->right<nested xmlns=""/></p:child>after<p:child/></root>`
	root, err := Load(t.Context(), strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	if root.Name != (xml.Name{Space: "urn:root", Local: "root"}) || root.Lexical.Space != "" {
		t.Fatalf("root %+v", root.Name)
	}
	if len(root.Contents) != 4 || root.Contents[0].Kind != Text || root.Contents[1].Kind != Element || root.Contents[2].Value != "after" {
		t.Fatal("lost mixed content order")
	}
	first := root.Contents[1].Node
	if first.Name.Space != "urn:two" || first.Lexical.Space != "p" || first.DirectText() != "left<data>right" {
		t.Fatal("namespace or text changed")
	}
	if _, ok := first.LeafText(); ok {
		t.Fatal("mixed content treated as leaf")
	}
	if root.Contents[3].Node.Name.Space != "urn:one" {
		t.Fatal("namespace scope leaked")
	}
	for child := range first.Children() {
		if child.Name.Space != "" {
			t.Fatal("default namespace was not reset")
		}
	}
	if root.Attributes[2].Name.Space != "" || root.Attributes[3].Name.Space != "urn:one" {
		t.Fatal("attribute namespace changed")
	}
}

func TestLoadRejectsMalformedAndUnsupportedDocuments(t *testing.T) {
	for _, bad := range []string{
		`<a></b>`, `<a/><b/>`, `<a/>x`, `<p:a/>`, `<a p:x="1"/>`, `<a xmlns:p="urn:x" xmlns:q="urn:x" p:x="1" q:x="2"/>`,
		`<a xmlns:xml="urn:wrong"/>`, `<a xmlns:p=""/>`, `<a xmlns:xmlns="urn:wrong"/>`, `<a xmlns="http://www.w3.org/2000/xmlns/"/>`,
		`<!DOCTYPE a [<!ENTITY external SYSTEM "file:///private">]><a/>`, `<a><?work x?></a>`, `<a xmlns:p="urn:x"><p:a></a></a>`,
		`<a xmlns:p="urn:x"><p:a:b/></a>`, `<a a="1" a="2"/>`, "<a>\xff</a>",
		strings.Repeat("<a>", MaxDepth+1) + strings.Repeat("</a>", MaxDepth+1),
		"<a>" + strings.Repeat(" ", MaxBytes) + "</a>",
		"<a>" + strings.Repeat("<b/>", MaxTokens) + "</a>",
	} {
		if root, err := Load(t.Context(), strings.NewReader(bad)); !errors.Is(err, ErrDocument) || root != nil {
			t.Fatalf("expected refusal: %v", err)
		}
	}
}

func TestLoadCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if root, err := Load(ctx, strings.NewReader("<a/>")); !errors.Is(err, context.Canceled) || root != nil {
		t.Fatalf("cancellation: %v", err)
	}
}

func FuzzLoadXML(f *testing.F) {
	f.Add(`<root/>`)
	f.Add(`<p:root xmlns:p="urn:example"><child>text</child></p:root>`)
	f.Add(`<!DOCTYPE root><root/>`)
	f.Fuzz(func(t *testing.T, input string) {
		root, err := Load(t.Context(), strings.NewReader(input))
		if err != nil {
			if root != nil {
				t.Fatal("partial AST")
			}
			return
		}
		if root == nil || root.Name.Local == "" {
			t.Fatal("missing root")
		}
	})
}
