//go:build windows && (amd64 || arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	windowsScopeWalk     = "scan-scope"
	windowsScopeFiles    = "scan-files"
	windowsInsideSource  = "src/inside.go"
	windowsOutsideSource = "outside.go"
)

func TestWindowsScopedCheckoutKeepsReadsInsideRoot(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	writeFixture(t, root, windowsInsideSource, reviewSource)
	writeFixture(t, root, "src/ignored.go", reviewSource)
	writeFixture(t, root, ".gitignore", "src/ignored.go\n")
	writeFixture(t, outside, windowsOutsideSource, reviewSource)

	makeWindowsJunction(t, filepath.Join(root, "junction"), outside)
	hardlink := filepath.Join(root, "linked.go")
	if err := os.Link(filepath.Join(outside, windowsOutsideSource), hardlink); err != nil {
		t.Fatal(err)
	}
	walk := runOK(t, []string{windowsScopeWalk, root}, "")
	selected := runOK(t, []string{windowsScopeFiles, root}, `["src/inside.go","src/ignored.go","junction/outside.go","linked.go",".gitignore"]`)
	if walk != selected {
		t.Fatalf("walk/list differ:\n%s\n%s", walk, selected)
	}
	if walk != runOK(t, []string{windowsScopeWalk, root}, "") {
		t.Fatal("walk output changed")
	}
	var report struct {
		Coverage map[string]int `json:"coverage"`
		Findings []struct {
			Path string `json:"path"`
		} `json:"findings"`
	}
	if err := json.Unmarshal([]byte(walk), &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Findings) != 3 || report.Coverage["scanned"] != 1 ||
		report.Coverage["symlinks"] != 1 || report.Coverage["unsupported"] != 1 {
		t.Fatalf("bad checkout scope: %s", walk)
	}
	for _, finding := range report.Findings {
		if finding.Path != windowsInsideSource {
			t.Fatalf("unexpected source: %q", finding.Path)
		}
	}
	journal := filepath.Join(t.TempDir(), exampleName)
	reportJSON := runOK(t, []string{scopedReviewCommand, root, journal}, "")
	if strings.Count(reportJSON, windowsInsideSource) != len(report.Findings) ||
		strings.Contains(reportJSON, windowsOutsideSource) || strings.Contains(reportJSON, "linked.go") {
		t.Fatal(reportJSON)
	}
	if replayed := runOK(t, []string{"replay"}, read(t, journal)); replayed != reportJSON {
		t.Fatal("strict review replay did not reproduce the report")
	}
	runRejected(t, []string{windowsScopeFiles, root}, `["src/inside.go","../outside.go"]`)
	runRejected(t, []string{windowsScopeWalk, filepath.Join(root, "junction")}, "")
}

func makeWindowsJunction(t *testing.T, link, target string) {
	t.Helper()
	cmd := exec.Command("cmd.exe", "/d", "/c", "mklink", "/J", link, target)
	if result, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("create test junction: %v: %s", err, strings.TrimSpace(string(result)))
	}
	t.Cleanup(func() {
		if err := os.Remove(link); err != nil {
			t.Errorf("remove test junction: %v", err)
		}
	})
}
