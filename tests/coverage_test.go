// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"encoding/json/v2"
	"io"
	"slices"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const (
	coverageCommand = "coverage"
	coverageVersion = 1
	coverageFormat  = "sarif-2.1.0"
	builtInStatus   = "built_in_checks"
	sharedStatus    = "shared_source_checks"
	importStatus    = "import_only"
	coverageSuccess = 0
	coverageUsage   = 2
	sharedJSRule    = "javascript.security.https-certificate-verification-disabled"
	reactJSXRule    = "react.security.raw-html-review"
)

type coverageEntry struct {
	ID     string   `json:"id"`
	Status string   `json:"status"`
	Rules  []string `json:"rule_ids"`
}

type coverageResponse struct {
	Version int             `json:"version"`
	Format  string          `json:"findings_import"`
	Targets []coverageEntry `json:"targets"`
}

func TestCoverageCatalog(t *testing.T) {
	var out, stderr bytes.Buffer
	args := []string{coverageCommand}
	if code := cli.Run(t.Context(), args, blockedInput{}, &out, &stderr); code != coverageSuccess || stderr.Len() != 0 {
		t.Fatalf("coverage exit %d: %s", code, &stderr)
	}
	if got := runOK(t, args, "not an input"); got != out.String() {
		t.Fatal("coverage depends on stdin or output order")
	}
	var catalog coverageResponse
	if err := json.Unmarshal(out.Bytes(), &catalog, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if catalog.Version != coverageVersion || catalog.Format != coverageFormat {
		t.Fatal(out.String())
	}
	checkCoverageTargets(t, catalog.Targets, catalogRuleIDs(t))
	if code := cli.Run(t.Context(), []string{coverageCommand, "extra"}, blockedInput{}, io.Discard, io.Discard); code != coverageUsage {
		t.Fatalf("extra argument gave exit %d", code)
	}
}

func catalogRuleIDs(t *testing.T) map[string]bool {
	t.Helper()
	var catalog struct {
		Rules []struct {
			ID string `json:"id"`
		} `json:"rules"`
	}
	if err := json.Unmarshal([]byte(runOK(t, []string{rulesCommand}, "")), &catalog); err != nil {
		t.Fatal(err)
	}
	ids := make(map[string]bool, len(catalog.Rules))
	for _, rule := range catalog.Rules {
		ids[rule.ID] = true
	}
	return ids
}

func checkCoverageTargets(t *testing.T, targets []coverageEntry, rules map[string]bool) {
	t.Helper()
	want := map[string]string{
		"abap": builtInStatus, "angular": sharedStatus, "apex": builtInStatus,
		"c": builtInStatus, "cpp": builtInStatus, "csharp": builtInStatus,
		"go": builtInStatus, "java": builtInStatus, "javascript": builtInStatus,
		"kotlin": builtInStatus, "nodejs": sharedStatus, "python": builtInStatus,
		"react": builtInStatus, "ruby": importStatus, "rust": builtInStatus,
		"typescript": sharedStatus,
	}
	if len(targets) != len(want) {
		t.Fatalf("got %d targets, want %d", len(targets), len(want))
	}
	frameworkRules := map[string][]string{
		"angular": {sharedJSRule},
		"nodejs":  {sharedJSRule},
		"react":   {sharedJSRule, reactJSXRule},
	}
	builtIn := make(map[string]bool, len(rules))
	var previous string
	for _, target := range targets {
		if target.ID <= previous || target.Status != want[target.ID] {
			t.Fatalf("unexpected target %+v", target)
		}
		previous = target.ID
		if target.Rules == nil || (len(target.Rules) == 0) != (target.Status == importStatus) {
			t.Fatalf("incorrect rules for %+v", target)
		}
		if ids, framework := frameworkRules[target.ID]; framework && !slices.Equal(target.Rules, ids) {
			t.Fatalf("got rules %v for %s, want %v", target.Rules, target.ID, ids)
		}
		for _, id := range target.Rules {
			if !rules[id] {
				t.Fatalf("%s refers to unknown rule %q", target.ID, id)
			}
			if target.Status == builtInStatus {
				builtIn[id] = true
			}
		}
	}
	for id := range rules {
		if !builtIn[id] {
			t.Fatalf("rule %q is missing from coverage", id)
		}
	}
}
