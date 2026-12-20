// Project: Tribunal contributors
// Author: Indrit Zeqiri

package slsaprovenance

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
	digestFixture    = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	subjectFixture   = `{"name":"never-open-private-artifact","digest":{"sha256":"` + digestFixture + `"}}`
	parsedBuildType  = "https://fixture.invalid/Build/V1"
	parsedBuilderID  = "urn:example:PrivateBuilder"
	externalFixture  = `"externalParameters":{"secret":"keep private","bogus_uri":"https://external.invalid/private"}`
	buildFixture     = `"buildDefinition":{"buildType":"` + parsedBuildType + `",` + externalFixture + `}`
	runFixture       = `"runDetails":{"builder":{"id":"` + parsedBuilderID + `"}}`
	statementCore    = `{"_type":"https://in-toto.io/Statement/v1","predicateType":"https://slsa.dev/provenance/v1","subject":[` + subjectFixture + `]`
	statementFixture = statementCore + `,"predicate":{` + buildFixture + `,` + runFixture + `}}`
	expectedReport   = `{"version":1,"profile":"slsa-build-provenance-v1-sha256","subject_count":1,"assessment":"structure-only"}`
)

func TestLintSLSAProvenanceStructureOnly(t *testing.T) {
	metadata := `,"internalParameters":[4],"resolvedDependencies":[{"name":"ignored"}]`
	extra := strings.Replace(statementFixture, buildFixture, strings.TrimSuffix(buildFixture, "}")+metadata+"}", 1)
	for _, input := range []string{statementFixture, extra} {
		var out bytes.Buffer
		if err := Lint(t.Context(), strings.NewReader(input), &out); err != nil || strings.TrimSpace(out.String()) != expectedReport {
			t.Fatalf("unexpected result: %v, %q", err, &out)
		}
	}
}

func TestLintSLSAProvenanceRefusesInvalid(t *testing.T) {
	mutations := [][2]string{
		{predicateType, "https://slsa.dev/spec/v1.2/build-provenance"},
		{predicateType, "https://slsa.dev/provenance/v0.2"},
		{predicateType, "https://slsa.dev/provenance/v1.2"},
		{parsedBuildType, "/relative/build"},
		{parsedBuildType, "https://Fixture.invalid/Build/V1"},
		{parsedBuilderID, "URN:Example"},
		{parsedBuilderID, "urn:bad%xy"},
		{parsedBuilderID, "urn: contains-space"},
		{parsedBuilderID, "urn:" + strings.Repeat("a", 2048)},
		{`"` + parsedBuilderID + `"`, `null`},
		{buildFixture, `"buildDefinition":null`},
		{buildFixture, `"buildDefinition":{}`},
		{buildFixture, `"BuildDefinition":{}`},
		{runFixture, `"runDetails":[]`},
		{runFixture, `"runDetails":{"builder":{"ID":"urn:wrong:case"}}`},
		{runFixture, `"runDetails":{"builder":{"id":"urn:good:id","ID":"urn:bad:id"}}`},
		{externalFixture, `"externalParameters":null`},
		{externalFixture, `"externalParameters":[]`},
		{externalFixture, `"external_parameters":{}`},
		{externalFixture, `"externalParameters":{"ignored":1,"ignored":2}`},
		{digestFixture, strings.ToUpper(digestFixture)},
	}
	for _, mutation := range mutations {
		input := strings.Replace(statementFixture, mutation[0], mutation[1], 1)
		if input == statementFixture {
			t.Fatalf("fixture did not match %q", mutation[0])
		}
		reject(t, input)
	}
	reject(t, statementCore+"}")
	reject(t, statementCore+`,"predicate":{}}`)
	reject(t, statementFixture+`{}`)
	reject(t, `{"payload":"x","payloadType":"application/vnd.in-toto+json","signatures":[]}`)
}

func TestLintSLSAProvenanceCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Lint(ctx, strings.NewReader(statementFixture), io.Discard); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func reject(t *testing.T, input string) {
	t.Helper()
	var out bytes.Buffer
	if err := Lint(t.Context(), strings.NewReader(input), &out); err == nil || out.Len() != 0 || strings.Contains(err.Error(), "private") {
		t.Fatalf("expected clean refusal, got %v and %q", err, &out)
	}
}

func FuzzLintSLSAProvenance(f *testing.F) {
	f.Add(statementFixture)
	f.Add(statementCore + "}")
	f.Add(statementFixture + " {}")
	f.Fuzz(func(t *testing.T, input string) {
		var out bytes.Buffer
		err := Lint(t.Context(), strings.NewReader(input), &out)
		if err != nil {
			if out.Len() != 0 {
				t.Fatalf("unexpected partial result: %v, %q", err, &out)
			}
			return
		}
		var result report
		if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.Assessment != structureOnly ||
			result.Profile != reportProfile || result.SubjectCount < 1 {
			t.Fatalf("unexpected result: %q, %v", &out, err)
		}
	})
}
