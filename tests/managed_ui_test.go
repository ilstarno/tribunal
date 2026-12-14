// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"strings"
	"testing"
)

const (
	csharpCertificateCase = `using System.Net.Http;
var handler = new HttpClientHandler {
    ServerCertificateCustomValidationCallback = HttpClientHandler.DangerousAcceptAnyServerCertificateValidator
};
var other = System.Net.Http.HttpClientHandler.DangerousAcceptAnyServerCertificateValidator;
`
	csharpCertificateFixed = `using System.Net.Http;
var handler = new HttpClientHandler();
var note = "HttpClientHandler.DangerousAcceptAnyServerCertificateValidator";
var unrelated = CustomHandler.DangerousAcceptAnyServerCertificateValidator;
// HttpClientHandler.DangerousAcceptAnyServerCertificateValidator
`
	reactHTMLCase  = "const node = <article dangerouslySetInnerHTML={{__html: content}} />;\n"
	reactHTMLFixed = `const node = <article>{content}</article>;
const note = '<article dangerouslySetInnerHTML={{__html: content}} />';
const settings = {dangerouslySetInnerHTML: content};
const separate = <article data-dangerouslySetInnerHTML={content} />;
const noHTML = <article dangerouslySetInnerHTML />;
`
)

func TestManagedUIChecks(t *testing.T) {
	root := t.TempDir()
	fixtures := []struct {
		path, source, fixed, rule string
		count                     int
	}{
		{"client.cs", csharpCertificateCase, csharpCertificateFixed, "csharp.security.certificate-verification-disabled", 2},
		{"page.jsx", reactHTMLCase, reactHTMLFixed, "react.security.raw-html-review", 1},
		{"widget.tsx", reactHTMLCase, reactHTMLFixed, "react.security.raw-html-review", 1},
	}

	for _, fixture := range fixtures {
		writeFixture(t, root, fixture.path, fixture.source)
	}
	docket := runOK(t, []string{"scan", root}, "")
	for _, fixture := range fixtures {
		key := `"rule":"` + fixture.rule + `","path":"` + fixture.path + `"`
		if count := strings.Count(docket, key); count != fixture.count {
			t.Fatalf("%s: got %d findings, want %d: %s", fixture.path, count, fixture.count, docket)
		}
		writeFixture(t, root, fixture.path, fixture.fixed)
	}
	if fixed := runOK(t, []string{"scan", root}, ""); fixed != empty {
		t.Fatal(fixed)
	}
}
