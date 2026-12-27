// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"encoding/json/v2"
	"fmt"
	"io"
)

const (
	draft202012              = "https://json-schema.org/draft/2020-12/schema"
	objectType               = "object"
	integerType              = "integer"
	stringType               = "string"
	proposalVersionField     = "version"
	proposalKindField        = "kind"
	proposalCaseField        = "case"
	proposalAssessmentField  = "assessment"
	proposalExplanationField = "explanation"
	proposalChangeField      = "proposed_change"
	proposalRegressionField  = "regression_check"
	caseUUIDLength           = 36
	caseUUIDPattern          = `^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`
	caseDescription          = "Copy the case UUID from the current consultation request. Tribunal verifies the match separately."
	schemaTitle              = "Tribunal consultation proposal"
)

type proposalSchema struct {
	Dialect              string                    `json:"$schema"`
	Title                string                    `json:"title"`
	Type                 string                    `json:"type"`
	AdditionalProperties bool                      `json:"additionalProperties"`
	Properties           map[string]schemaProperty `json:"properties"`
	Required             []string                  `json:"required"`
	If                   schemaClause              `json:"if"`
	Then                 schemaClause              `json:"then"`
}

type schemaClause struct {
	Properties map[string]schemaProperty `json:"properties"`
	Required   []string                  `json:"required"`
}

type schemaProperty struct {
	Type        string       `json:"type,omitempty"`
	Constant    any          `json:"const,omitzero"`
	Enum        []assessment `json:"enum,omitempty"`
	Pattern     string       `json:"pattern,omitempty"`
	MaxLength   int          `json:"maxLength,omitzero"`
	MinLength   int          `json:"minLength,omitzero"`
	Description string       `json:"description,omitempty"`
}

func WriteProposalSchema(out io.Writer) error {
	text := schemaProperty{Type: stringType, Description: fmt.Sprintf("Plain text, at most %d UTF-8 bytes. Tribunal separately checks bytes and disallowed characters.", maxTextBytes)}
	nonempty := text
	nonempty.MinLength = 1
	return json.MarshalWrite(out, proposalSchema{
		Dialect: draft202012, Title: schemaTitle, Type: objectType, AdditionalProperties: false,
		Properties: map[string]schemaProperty{
			proposalVersionField:     {Type: integerType, Constant: version},
			proposalKindField:        {Type: stringType, Constant: findingResponseFrame},
			proposalCaseField:        {Type: stringType, Pattern: caseUUIDPattern, MaxLength: caseUUIDLength, Description: caseDescription},
			proposalAssessmentField:  {Type: stringType, Enum: []assessment{likelyIssue, needsContext, notAnIssue}},
			proposalExplanationField: nonempty,
			proposalChangeField:      text,
			proposalRegressionField:  text,
		},
		Required: []string{proposalVersionField, proposalKindField, proposalCaseField, proposalAssessmentField, proposalExplanationField},
		If: schemaClause{
			Properties: map[string]schemaProperty{proposalAssessmentField: {Constant: likelyIssue}},
			Required:   []string{proposalAssessmentField},
		},
		Then: schemaClause{
			Properties: map[string]schemaProperty{proposalChangeField: nonempty, proposalRegressionField: nonempty},
			Required:   []string{proposalChangeField, proposalRegressionField},
		},
	}, json.Deterministic(true))
}
