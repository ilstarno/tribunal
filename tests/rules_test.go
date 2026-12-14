// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"encoding/json/v2"
	"io"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const (
	rulesCommand        = "rules"
	rulesVersion        = 1
	wantRuleCount       = 14
	wantClassifiedCount = 9
	cweURI              = "https://cwe.mitre.org/data/definitions/"
)

func TestRuleCatalog(t *testing.T) {
	var out, stderr bytes.Buffer
	args := []string{rulesCommand}
	if code := cli.Run(t.Context(), args, blockedInput{}, &out, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("catalog exit %d: %s", code, &stderr)
	}
	if got := runOK(t, args, "not a checkout or an input catalog"); got != out.String() {
		t.Fatal("catalog depends on stdin or output order")
	}
	var catalog struct {
		Version int `json:"version"`
		Rules   []struct {
			ID             string `json:"id"`
			ReviewCategory *struct {
				ID        string `json:"id"`
				URI       string `json:"uri"`
				Condition string `json:"condition"`
			} `json:"review_category"`
		} `json:"rules"`
	}
	if err := json.Unmarshal(out.Bytes(), &catalog, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if catalog.Version != rulesVersion || len(catalog.Rules) != wantRuleCount {
		t.Fatal(out.String())
	}
	want := map[string]string{
		"abap.security.native-sql-review":                             "",
		"apex.security.explicit-without-sharing":                      "",
		"c.security.unbounded-gets":                                   "CWE-242",
		"cpp.security.unbounded-gets":                                 "CWE-242",
		"csharp.security.certificate-verification-disabled":           "CWE-295",
		"go.security.http-header-timeout-implicit":                    "",
		"go.security.rsa-key-below-2048":                              "CWE-326",
		"go.security.tls-verification-disabled":                       "CWE-295",
		"java.security.weak-message-digest":                           "CWE-328",
		"javascript.security.https-certificate-verification-disabled": "CWE-295",
		"kotlin.security.weak-message-digest":                         "CWE-328",
		"python.security.subprocess-shell-enabled":                    "",
		"react.security.raw-html-review":                              "",
		"rust.security.reqwest-certificate-verification-disabled":     "CWE-295",
	}
	previous := ""
	classified := 0
	for _, rule := range catalog.Rules {
		id, exists := want[rule.ID]
		if !exists || rule.ID <= previous || (id == "") != (rule.ReviewCategory == nil) {
			t.Fatal(out.String())
		}
		previous = rule.ID
		if category := rule.ReviewCategory; category != nil {
			expectedURI := cweURI + strings.TrimPrefix(id, "CWE-") + ".html"
			if category.ID != id || category.URI != expectedURI || category.Condition == "" {
				t.Fatal(out.String())
			}
			classified++
		}
	}
	if classified != wantClassifiedCount {
		t.Fatal(out.String())
	}
	if code := cli.Run(t.Context(), []string{rulesCommand, "extra"}, blockedInput{}, io.Discard, io.Discard); code != 2 {
		t.Fatalf("extra argument gave exit %d", code)
	}
}
