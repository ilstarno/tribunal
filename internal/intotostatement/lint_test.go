// Project: Tribunal contributors
// Author: Indrit Zeqiri

package intotostatement

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

const (
	digestValue           = "a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1a1"
	subjectItem           = `{"name":"/never/open/artifact","digest":{"sha256":"` + digestValue + `"}}`
	predicateTypeURI      = "https://fixture.invalid/Predicate/V1"
	beforeSubjects        = `{"_type":"https://in-toto.io/Statement/v1","predicateType":"` + predicateTypeURI + `","subject":[`
	afterSubjects         = `]}`
	validStatementFixture = beforeSubjects + subjectItem + afterSubjects
)

func TestStatementBounds(t *testing.T) {
	full := beforeSubjects + strings.Repeat(subjectItem+",", maxSubjects-1) + subjectItem + afterSubjects
	good := []string{
		full,
		strings.Replace(validStatementFixture, predicateTypeURI, "urn:example:Predicate", 1),
		strings.TrimSuffix(validStatementFixture, "}") + `,"predicate":{"private":[null,{"a":1}]}}`,
		validStatementFixture + strings.Repeat(" ", maxInputBytes-len(validStatementFixture)),
	}
	for _, input := range good {
		if err := Lint(t.Context(), strings.NewReader(input), io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	bad := []string{
		full + " " + validStatementFixture,
		beforeSubjects + strings.Repeat(subjectItem+",", maxSubjects) + subjectItem + afterSubjects,
		validStatementFixture + strings.Repeat(" ", maxInputBytes-len(validStatementFixture)+1),
		strings.TrimSuffix(validStatementFixture, "}") + `,"predicate":{"a":` +
			strings.Repeat("[", maxInputDepth) + `null` + strings.Repeat("]", maxInputDepth) + "}}",
		strings.Replace(validStatementFixture, predicateTypeURI, "urn:"+strings.Repeat("a", maxPredicateTypeBytes), 1),
	}
	for _, input := range bad {
		rejectStatement(t, input)
	}
}

func TestStatementInvalidShapes(t *testing.T) {
	mutations := [][2]string{
		{`"subject":[` + subjectItem + `] `, `"subject":[]`},
		{`"subject":[` + subjectItem + `]`, `"subject":null`},
		{`"subject":[` + subjectItem + `]`, `"other":[]`},
		{subjectItem, `null`},
		{`"digest":{"sha256":"` + digestValue + `"}`, `"digest":null`},
		{`"digest":{"sha256":"` + digestValue + `"}`, `"other":{}`},
		{`"digest":{"sha256":"` + digestValue + `"}`, `"digest":{"sha256":"` + digestValue + `","sha512":"1"}`},
		{`"digest":{"sha256":"` + digestValue + `"}`, `"digest":{"SHA256":"` + digestValue + `"}`},
		{`"digest":{"sha256":"` + digestValue + `"}`, `"digest":{"sha256":"` + digestValue + `","sha256":"` + digestValue + `"}`},
		{digestValue, strings.ToUpper(digestValue)},
		{digestValue, digestValue[:len(digestValue)-1]},
		{digestValue, strings.Repeat("g", len(digestValue))},
		{`"_type":"https://in-toto.io/Statement/v1"`, `"_type":"https://in-toto.io/Statement/v0.1"`},
		{`"_type":"https://in-toto.io/Statement/v1"`, `"_type":"https://in-toto.io/Statement/v1","Type":"other"`},
		{predicateTypeURI, "relative/path"},
		{predicateTypeURI, "HTTPS://fixture.invalid/Predicate/V1"},
		{predicateTypeURI, "https://Fixture.invalid/Predicate/V1"},
		{predicateTypeURI, "https:///Predicate/V1"},
		{predicateTypeURI, "urn:"},
		{predicateTypeURI, "urn:abc%q0"},
		{predicateTypeURI, "urn:abc space"},
		{predicateTypeURI, "urn:abc\xff"},
		{predicateTypeURI, "urn:é"},
		{predicateTypeURI, "urn:abc#fragment#second"},
		{predicateTypeURI, "urn:abc[bad]"},
		{afterSubjects, `],"predicate":null}`},
		{afterSubjects, `],"predicate":"not an object"}`},
		{afterSubjects, `],"predicate":{"a":1,"a":2}}`},
		{afterSubjects, `],"predicate_type":"urn:alias"}`},
	}
	for _, mutation := range mutations {
		replacement := strings.Replace(validStatementFixture, strings.TrimSpace(mutation[0]), mutation[1], 1)
		if replacement == validStatementFixture {
			t.Fatalf("fixture did not contain %q", mutation[0])
		}
		rejectStatement(t, replacement)
	}
	rejectStatement(t, `{"payloadType":"application/vnd.in-toto+json","payload":"cHJpdmF0ZQ==","signatures":[]}`)
}

func TestLintStatementCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := Lint(ctx, strings.NewReader(validStatementFixture), io.Discard)
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func rejectStatement(t *testing.T, input string) {
	t.Helper()
	var out bytes.Buffer
	if err := Lint(t.Context(), strings.NewReader(input), &out); !errors.Is(err, errStatement) || out.Len() != 0 {
		t.Fatalf("expected clean refusal, got %v and %q", err, &out)
	}
}

func FuzzLintStatement(f *testing.F) {
	f.Add(validStatementFixture)
	f.Add(validStatementFixture + " {}")
	f.Add(`{"_type":null}`)
	f.Fuzz(func(t *testing.T, input string) {
		var out bytes.Buffer
		err := Lint(t.Context(), strings.NewReader(input), &out)
		if err != nil && (!errors.Is(err, errStatement) || out.Len() != 0) {
			t.Fatalf("unexpected result: %v, %q", err, &out)
		}
	})
}
