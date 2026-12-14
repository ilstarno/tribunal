// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"
)

const (
	apexReviewPath = "Ledger.cls"
	apexReviewRule = "apex.security.explicit-without-sharing"
	apexReviewText = `/* public without sharing class Comment {} */
public without sharing class Ledger {
    String note = 'without sharing';
}
public with sharing class Ordinary {}
public inherited sharing class Inherited {}
public WITHOUT SHARING class Upper {}
`
)

func TestApexSharingReview(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, apexReviewPath, apexReviewText)
	got := runOK(t, []string{"scan", root}, "")
	var docket struct {
		Findings []struct {
			Rule string `json:"rule"`
			Path string `json:"path"`
			Line int    `json:"line"`
		} `json:"findings"`
	}
	if err := json.Unmarshal([]byte(got), &docket); err != nil {
		t.Fatal(err)
	}
	var lines []int
	for _, found := range docket.Findings {
		if found.Path != apexReviewPath || found.Rule != apexReviewRule {
			t.Fatal(got)
		}
		lines = append(lines, found.Line)
	}
	if !slices.Equal(lines, []int{2, 7}) {
		t.Fatal(got)
	}

	corrected := strings.NewReplacer(
		"without sharing class Ledger", "with sharing class Ledger",
		"WITHOUT SHARING class Upper", "with sharing class Upper",
	).Replace(apexReviewText)
	writeFixture(t, root, apexReviewPath, corrected)
	if got := runOK(t, []string{"scan", root}, ""); got != empty {
		t.Fatal(got)
	}
}
