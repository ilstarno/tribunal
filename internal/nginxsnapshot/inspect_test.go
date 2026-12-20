// Project: Tribunal contributors
// Author: Indrit Zeqiri

package nginxsnapshot

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"strings"
	"testing"
)

const (
	locationStart   = "location /private/site/ {"
	locationEnd     = "}"
	positiveFixture = "# ignored autoindex off;\r\n" + locationStart + "\nroot /private/site;\ninternal;\n" +
		"autoindex # ignored; }\n on; # summer été\n}" + "# trailing comment"
	negativeFixture = locationStart + " autoindex off; index index.html; }"
	absentFixture   = locationStart + " autoindex_format json; # autoindex on;\n root /private/site; }"
)

func TestNginxAutoindexDeclaredSnapshot(t *testing.T) {
	for _, tc := range []struct {
		config   string
		expected state
	}{
		{positiveFixture, enabled},
		{negativeFixture, disabled},
		{absentFixture, absent},
		{"location / {}", absent},
		{"location /no-slash{autoindex off;}\n", disabled},
	} {
		from := strings.NewReader(tc.config)
		var out bytes.Buffer
		err := Inspect(t.Context(), from, &out)
		want := report{Version: reportVersion, Profile: profile, DeclaredState: tc.expected, Assessment: configurationOnly}
		var projected report
		if err != nil || json.Unmarshal(out.Bytes(), &projected, json.RejectUnknownMembers(true)) != nil || projected != want {
			t.Fatalf("want %+v, got %v %q", want, err, &out)
		}
	}
}

func TestNginxAutoindexRejectsUnsupportedGrammar(t *testing.T) {
	for _, input := range []string{
		"", "# comment only",
		"include /private/snapshot.conf;",
		"location /private/ {include /private/snapshot.conf; autoindex on;}",
		"location /private/ {\"include\" /private/snapshot.conf; autoindex on;}",
		"location /private/ {incl\\ude /private/snapshot.conf; autoindex on;}",
		"location /private/ {Include /private/snapshot.conf; autoindex on;}",
		"location /private/ {include /private/*.conf;}",
		"location ~ /private/ { autoindex on; }",
		"location ^~ /private/ { autoindex on; }",
		"location = /private/ { autoindex on; }",
		"location @private { autoindex on; }",
		"location private { autoindex on; }",
		"location /$private { autoindex on; }",
		"location /a%20b { autoindex on; }",
		"location \"/private/\" { autoindex on; }",
		"location /private/ { proxy_pass http://$backend; autoindex on; }",
		"location /private/ { Autoindex on; }",
		"location /private/ { autoindex on; autoindex on; }",
		"location /private/ { autoindex on; autoindex off; }",
		"location /private/ { autoindex on off; }",
		"location /private/ { autoindex; }",
		"location /private/ { autoindex true; }",
		"location /private/ { autoindex not-stated; }",
		"location /private/ { autoindex 'on'; }",
		"location /private/ { autoindex o\\n; }",
		"location /private/ { autoindex on# hidden;\n; }",
		"location /private/ { autoindex on # hidden;\n }",
		"location /private/ { root /private/ # hidden;\n }",
		"location /private/ { autoindex on; #hidden }",
		"location /private/ { autoindex on }",
		"location /private/ { if (a) { autoindex on; } }",
		"location /private/ { location /nested/ { autoindex on; } }",
		"location /private/ { location /nested/; }",
		negativeFixture + " location /another/ {}",
		negativeFixture + " trailing",
		negativeFixture + ";",
		strings.Replace(negativeFixture, "index.html", "\x00", 1),
		strings.Replace(negativeFixture, "index.html", "\xff", 1),
	} {
		reject(t, input)
	}
}

func TestNginxAutoindexBounds(t *testing.T) {
	const simpleDirective = " root /tmp; "
	fill := strings.Repeat(simpleDirective, maxDirectives)
	atBytes := negativeFixture + strings.Repeat(" ", maxInputBytes-len(negativeFixture))
	token := func(n int) string { return locationStart + " root " + strings.Repeat("a", n) + ";}" }
	args := func(n int) string { return locationStart + " index" + strings.Repeat(" a", n) + ";}" }
	for _, good := range []string{atBytes, locationStart + fill + locationEnd, token(maxTokenBytes), args(maxArguments)} {
		if err := Inspect(t.Context(), strings.NewReader(good), io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []string{atBytes + " ", locationStart + fill + simpleDirective + locationEnd, token(maxTokenBytes + 1), args(maxArguments + 1)} {
		reject(t, bad)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Inspect(ctx, strings.NewReader(negativeFixture), io.Discard); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func reject(t *testing.T, input string) {
	t.Helper()
	var out bytes.Buffer
	if err := Inspect(t.Context(), strings.NewReader(input), &out); !errors.Is(err, errSnapshot) || out.Len() != 0 {
		t.Fatalf("expected clean refusal for %q, got %v and %q", input, err, &out)
	}
}

func FuzzInspectNginxAutoindex(f *testing.F) {
	f.Add(positiveFixture)
	f.Add(negativeFixture)
	f.Add(absentFixture)
	f.Add("location /private/ { include /private/path; }")
	f.Fuzz(func(t *testing.T, input string) {
		var out bytes.Buffer
		if err := Inspect(t.Context(), strings.NewReader(input), &out); err != nil {
			if !errors.Is(err, errSnapshot) || out.Len() != 0 {
				t.Fatalf("unexpected refusal: %v %q", err, &out)
			}
			return
		}
		var result report
		if err := json.Unmarshal(out.Bytes(), &result, json.RejectUnknownMembers(true)); err != nil || result.Profile != profile ||
			result.Assessment != configurationOnly || !validState(result.DeclaredState) {
			t.Fatalf("unexpected output: %v %q", err, &out)
		}
	})
}

func validState(s state) bool {
	switch s {
	case enabled, disabled, absent:
		return true
	default:
		return false
	}
}
