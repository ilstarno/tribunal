// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const (
	workflowCoverageCommand     = "workflow-coverage"
	workflowCoverageTraceStatus = "trace-check"
	workflowCoverageUnavailable = "not-implemented"
	workflowFamilyCount         = 17
	workflowTraceFamilyCount    = 10
)

func TestWorkflowCoverageMatchesHandbookAndExecutableChecks(t *testing.T) {
	type entry struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Status   string `json:"status"`
		Command  string `json:"command"`
		Evidence string `json:"evidence"`
		Example  string `json:"example"`
	}
	var coverage struct {
		Version     int     `json:"version"`
		Checks      int     `json:"trace_check_families"`
		Unavailable int     `json:"not_implemented_families"`
		Native      bool    `json:"native_evidence_extraction"`
		Families    []entry `json:"families"`
	}
	args := []string{workflowCoverageCommand}
	raw := runOK(t, args, "unused standard input")
	if again := runOK(t, args, ""); again != raw {
		t.Fatalf("catalog is not deterministic")
	}
	if err := json.Unmarshal([]byte(raw), &coverage, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if coverage.Version != 1 || coverage.Native || len(coverage.Families) != workflowFamilyCount {
		t.Fatalf("unexpected catalog: %s", raw)
	}
	guide, err := os.ReadFile(filepath.Join("..", "brain", "business-logic.md"))
	if err != nil {
		t.Fatal(err)
	}
	rows := regexp.MustCompile(`(?m)^\| (BL-[0-9][0-9]) \|`).FindAllSubmatch(guide, -1)
	if len(rows) != workflowFamilyCount {
		t.Fatalf("unexpected handbook family count: %d", len(rows))
	}
	expected := map[string]entry{
		"BL-04": {Command: checkWorkflowCommand, Example: "examples/workflow-trace.json"},
		"BL-05": {Command: checkApprovalCommand, Example: "examples/approval-trace.json"},
		"BL-07": {Command: checkRetryEffectsCommand, Example: "examples/retry-effects-trace.json"},
		"BL-08": {Command: checkCapacityCommand, Example: "examples/capacity-trace.json"},
		"BL-09": {Command: checkRecoveryCommand, Example: "examples/recovery-trace.json"},
		"BL-10": {Command: checkCancellationCommand, Example: "examples/cancellation-trace.json"},
		"BL-11": {Command: reviewLogicCommand, Example: "examples/business-value-review.json"},
		"BL-16": {Command: reviewLogicCommand, Example: "examples/decision-evidence-review.json"},
		"BL-06": {Command: reviewLogicCommand, Example: "examples/value-comparison-review.json"},
		"BL-15": {Command: reviewLogicCommand, Example: "examples/load-limit-review.json"},
	}
	var checked, unavailable int
	for index, family := range coverage.Families {
		if family.ID != fmt.Sprintf("BL-%02d", index+1) || family.ID != string(rows[index][1]) || family.Name == "" {
			t.Fatalf("unexpected family at %d: %+v", index, family)
		}
		baseline, ok := expected[family.ID]
		if !ok {
			unavailable++
			if family.Status != workflowCoverageUnavailable || family.Command != "" || family.Evidence != "" || family.Example != "" {
				t.Fatalf("unimplemented family claimed executable coverage: %+v", family)
			}
			continue
		}
		checked++
		if family.Status != workflowCoverageTraceStatus || family.Command != baseline.Command ||
			family.Example != baseline.Example || family.Evidence != "supplied-trace" {
			t.Fatalf("unexpected check mapping: %+v", family)
		}
		if family.Command == reviewLogicCommand {
			assertBundleCoverage(t, family.ID, family.Example)
		} else {
			exerciseCoverageExample(t, family.Command, family.Example)
		}
	}
	if checked != workflowTraceFamilyCount || coverage.Checks != checked || coverage.Unavailable != unavailable {
		t.Fatalf("incorrect coverage counts: %s", raw)
	}
}

func exerciseCoverageExample(t *testing.T, command, example string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", filepath.FromSlash(example)))
	if err != nil {
		t.Fatal(err)
	}
	assertCoverageDecision(t, command, string(raw), "violation")
	switch command {
	case checkWorkflowCommand:
		incomplete := strings.Replace(string(raw), "complete-from-start", "partial", 1)
		assertCoverageDecision(t, command, incomplete, "inconclusive")
		corrected := strings.NewReplacer(
			`"sequence": 3, "event": "order.dispatched"`, `"sequence": 3, "event": "payment.confirmed"`,
			`"sequence": 4, "event": "payment.confirmed"`, `"sequence": 4, "event": "order.dispatched"`,
		).Replace(string(raw))
		assertCoverageDecision(t, command, corrected, "satisfied-in-trace")
	case checkApprovalCommand:
		incomplete := strings.Replace(string(raw), `"event": "approved", "actor_id": "staff-a"`, `"event": "approved", "actor_id": null`, 1)
		assertCoverageDecision(t, command, incomplete, "inconclusive")
		corrected := strings.Replace(string(raw), `"event": "approved", "actor_id": "staff-a"`, `"event": "approved", "actor_id": "staff-b"`, 1)
		assertCoverageDecision(t, command, corrected, "satisfied-in-trace")
	case checkCapacityCommand:
		incomplete := strings.Replace(string(raw), `"used_units": 11`, `"used_units": null`, 1)
		assertCoverageDecision(t, command, incomplete, "inconclusive")
		corrected := strings.Replace(string(raw), `"used_units": 11`, `"used_units": 10`, 1)
		assertCoverageDecision(t, command, corrected, "satisfied-in-trace")
	case checkRecoveryCommand:
		corrected := strings.NewReplacer(
			`"sequence": 1, "event": "reconciliation-handoff-accepted"`, `"sequence": 1, "event": "failed"`,
			`"sequence": 2, "event": "failed"`, `"sequence": 2, "event": "reconciliation-handoff-accepted"`,
		).Replace(string(raw))
		assertCoverageDecision(t, command, corrected, "satisfied-in-trace")
		assertCoverageDecision(t, command, strings.Replace(string(raw), "complete-from-start", "partial", 1), "inconclusive")
	case checkCancellationCommand:
		corrected := strings.NewReplacer(
			`"sequence": 1, "event": "cancellation-effective"`, `"sequence": 1, "event": "action-committed"`,
			`"sequence": 2, "event": "action-committed"`, `"sequence": 2, "event": "cancellation-effective"`,
		).Replace(string(raw))
		assertCoverageDecision(t, command, corrected, "satisfied-in-trace")
		incomplete := strings.Replace(corrected, "complete-from-start", "partial", 1)
		assertCoverageDecision(t, command, incomplete, "inconclusive")
	case checkRetryEffectsCommand:
		incomplete := strings.Replace(string(raw), `, "reservation-b"`, "", 1)
		assertCoverageDecision(t, command, incomplete, "inconclusive")
		corrected := strings.Replace(incomplete, "partial", "complete-from-start", 1)
		assertCoverageDecision(t, command, corrected, "satisfied-in-trace")
	default:
		t.Fatalf("no regression fixtures for %s", command)
	}
}

func assertCoverageDecision(t *testing.T, command, trace, want string) {
	t.Helper()
	args := []string{command}
	if command == checkCapacityCommand {
		args = append(args, "10")
	}
	raw := runOK(t, args, trace)
	var result struct {
		Outcome string `json:"outcome"`
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil || result.Outcome != want {
		t.Fatalf("%s wanted %s, got %q (%v)", command, want, raw, err)
	}
}

func TestWorkflowCoverageRejectsArgumentsWithoutReport(t *testing.T) {
	var out, stderr bytes.Buffer
	code := cli.Run(t.Context(), []string{workflowCoverageCommand, "extra"}, strings.NewReader(""), &out, &stderr)
	if code != 2 || out.Len() != 0 {
		t.Fatalf("unexpected result %d with output %q", code, out.Bytes())
	}
}
