// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"encoding/json/v2"
	"slices"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const consultSchemaCommand = "consult-schema"

func TestConsultSchemaCLI(t *testing.T) {
	const (
		successCode     = 0
		usageCode       = 2
		assessmentName  = "assessment"
		proposedName    = "proposed_change"
		regressionName  = "regression_check"
		kindName        = "kind"
		versionName     = "version"
		caseName        = "case"
		explanationName = "explanation"
		expectedFields  = 7
	)
	var out, diagnostics bytes.Buffer
	args := []string{consultSchemaCommand}
	if code := cli.Run(t.Context(), args, blockedInput{}, &out, &diagnostics); code != successCode || diagnostics.Len() != 0 {
		t.Fatalf("schema exit %d: %s", code, diagnostics.String())
	}
	if got := runOK(t, args, "unused"); got != out.String() {
		t.Fatal("schema changed with stdin or across calls")
	}
	var metadata struct {
		Dialect    string `json:"$schema"`
		Properties map[string]struct {
			Constant  any      `json:"const"`
			Enum      []string `json:"enum"`
			MinLength *int     `json:"minLength"`
			MaxLength *int     `json:"maxLength"`
		} `json:"properties"`
		AdditionalProperties *bool    `json:"additionalProperties"`
		Required             []string `json:"required"`
		Then                 struct {
			Required []string `json:"required"`
		} `json:"then"`
	}
	if err := json.Unmarshal(out.Bytes(), &metadata); err != nil {
		t.Fatal(err)
	}
	properties := metadata.Properties
	if len(properties) != expectedFields || metadata.Dialect != "https://json-schema.org/draft/2020-12/schema" ||
		properties[kindName].Constant != "review-proposal" || metadata.AdditionalProperties == nil || *metadata.AdditionalProperties {
		t.Fatalf("unexpected schema: %s", out.String())
	}
	if !slices.Equal(metadata.Required, []string{versionName, kindName, caseName, assessmentName, explanationName}) ||
		!slices.Equal(metadata.Then.Required, []string{proposedName, regressionName}) ||
		!slices.Equal(properties[assessmentName].Enum, []string{"likely-issue", "needs-context", "not-an-issue"}) {
		t.Fatalf("schema fields are inconsistent: %s", out.String())
	}
	for name, property := range properties {
		switch name {
		case caseName:
			if property.MaxLength == nil || *property.MaxLength != 36 || property.MinLength != nil {
				t.Fatal("case UUID should be the only wire field with a maximum character count")
			}
		case explanationName:
			if property.MaxLength != nil || property.MinLength == nil || *property.MinLength != 1 {
				t.Fatal("explanation should require nonempty text")
			}
		default:
			if property.MinLength != nil || property.MaxLength != nil {
				t.Fatalf("unexpected character bounds on %s", name)
			}
		}
	}

	out.Reset()
	if exit := cli.Run(t.Context(), append(args, "extra"), blockedInput{}, &out, &diagnostics); exit != usageCode || out.Len() != 0 {
		t.Fatalf("extra argument: exit %d, stdout %q", exit, out.String())
	}
}
