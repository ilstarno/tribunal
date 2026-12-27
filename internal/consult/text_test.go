// Project: Tribunal contributors
// Author: Indrit Zeqiri

package consult

import (
	"strings"
	"testing"
)

func TestTextValidation(t *testing.T) {
	cases := []struct {
		name     string
		text     string
		blank    bool
		optional bool
		required bool
	}{
		{name: "empty", blank: true, optional: true},
		{name: "space", text: " ", blank: true, optional: true},
		{name: "unicode space", text: "\u2003", blank: true, optional: true},
		{name: "description", text: "Explanation", optional: true, required: true},
		{name: "maximum", text: strings.Repeat("a", maxTextBytes), optional: true, required: true},
		{name: "oversize", text: strings.Repeat("a", maxTextBytes+1)},
		{name: "control", text: "first\nsecond"},
		{name: "format control", text: "first\u202esecond"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if isBlankText(tc.text) != tc.blank || validText(tc.text, false) != tc.optional || validText(tc.text, true) != tc.required {
				t.Fatalf("unexpected validation results")
			}
		})
	}
}
