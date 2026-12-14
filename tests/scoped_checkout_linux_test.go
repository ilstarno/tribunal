//go:build linux && (amd64 || arm64)

// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

const (
	scopedWalk    = "scan-scope"
	scopedFiles   = "scan-files"
	scopedMaxFile = 1 << 20
)

type scopedResult struct {
	Coverage map[string]int `json:"coverage"`
	Findings []struct {
		Path string `json:"path"`
	} `json:"findings"`
}

func TestScopedWalkAndListUseSameRules(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"src/a.go", "src/b.go", "src/ignored.go", ".hidden/x.go", "vendor/x.go", ".git/x.go", "tmp/rescue.go"} {
		writeFixture(t, root, name, reviewSource)
	}
	writeFixture(t, root, ".gitignore", "src/*.go\ntmp/\n")
	writeFixture(t, root, ".contextgraphignore", "!src/a.go\n!src/b.go\n!tmp/rescue.go\n")
	writeFixture(t, root, "src/.gitignore", "a.go\n")
	writeFixture(t, root, "big.go", strings.Repeat(" ", scopedMaxFile+1))
	writeFixture(t, root, "other.txt", "unrelated")
	if err := os.Symlink("src", filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("src/a.go", filepath.Join(root, "leaf.go")); err != nil {
		t.Fatal(err)
	}

	walk := runOK(t, []string{scopedWalk, root}, "")
	replay := runOK(t, []string{scopedWalk, root}, "")
	if walk != replay {
		t.Fatal("walk output changed")
	}
	list := runOK(t, []string{scopedFiles, root}, `["src/b.go","src/a.go","src/a.go","src/ignored.go","alias/a.go","leaf.go","big.go",".hidden/x.go","vendor/x.go",".git/x.go","tmp/rescue.go"]`)
	w, l := decodeScoped(t, walk), decodeScoped(t, list)
	expected := []string{"src/a.go", "src/a.go", "src/a.go", "src/b.go", "src/b.go", "src/b.go"}
	for _, result := range []scopedResult{w, l} {
		paths := make([]string, 0, len(result.Findings))
		for _, finding := range result.Findings {
			paths = append(paths, finding.Path)
		}
		if !slices.Equal(paths, expected) || result.Coverage["scanned"] != 2 || result.Coverage["oversized"] != 1 || result.Coverage["symlinks"] != 2 {
			t.Fatalf("bad result: %+v", result)
		}
	}
	if empty := decodeScoped(t, runOK(t, []string{scopedFiles, root}, "[]")); len(empty.Findings) != 0 || empty.Coverage["scanned"] != 0 {
		t.Fatalf("empty selection broadened: %+v", empty)
	}
}

func TestScopedWalkRejectsSymlinkedPolicyAndInvalidSelection(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "valid.go", reviewSource)
	external := t.TempDir()
	writeFixture(t, external, "policy", "*.go\n")
	if err := os.Symlink(filepath.Join(external, "policy"), filepath.Join(root, ".gitignore")); err != nil {
		t.Fatal(err)
	}
	runRejected(t, []string{scopedWalk, root}, "")
	if err := os.Remove(filepath.Join(root, ".gitignore")); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{`["valid.go","../outside.go"]`, `["valid.go","missing.go"]`} {
		runRejected(t, []string{scopedFiles, root}, input)
	}
}

func TestScopedWalkSkipsSpecialFilesAndAcceptsExactSize(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "exact.go", reviewSource+strings.Repeat(" ", scopedMaxFile-len(reviewSource)))
	if err := syscall.Mkfifo(filepath.Join(root, "pipe.go"), testPermissions); err != nil {
		t.Fatal(err)
	}
	got := decodeScoped(t, runOK(t, []string{scopedWalk, root}, ""))
	if got.Coverage["scanned"] != 1 || got.Coverage["unsupported"] != 1 || len(got.Findings) != 3 {
		t.Fatalf("incorrect scope accounting: %+v", got)
	}
}

func decodeScoped(t *testing.T, body string) scopedResult {
	t.Helper()
	var out scopedResult
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	return out
}
