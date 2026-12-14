// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	doctorCommand = "doctor"
	setupCommand  = "setup"
	setupFlag     = "--install-agents"
	projectGuide  = "AGENTS.md"
	claudeGuide   = "CLAUDE.md"
)

func TestOperatorSetupPreservesExistingInstructions(t *testing.T) {
	target := t.TempDir()
	guide := runOK(t, []string{"operator-guide"}, "")
	if !strings.Contains(guide, "don't change the") || !strings.Contains(guide, "tribunal doctor CHECKOUT") {
		t.Fatal(guide)
	}
	if got := strings.TrimSpace(runOK(t, []string{setupCommand, setupFlag, target}, "")); got != projectGuide {
		t.Fatal(got)
	}
	if read(t, filepath.Join(target, projectGuide)) != guide {
		t.Fatal("guide content differs")
	}
	writeFixture(t, target, projectGuide, "project instructions")
	runRejected(t, []string{setupCommand, setupFlag, target}, "")
	if read(t, filepath.Join(target, projectGuide)) != "project instructions" {
		t.Fatal("instructions were overwritten")
	}
	if got := strings.TrimSpace(runOK(t, []string{setupCommand, setupFlag, target, "claude"}, "")); got != claudeGuide {
		t.Fatal(got)
	}
	if read(t, filepath.Join(target, claudeGuide)) != guide {
		t.Fatal("Claude guide content differs")
	}
}

func TestOperatorSetupRefusesExistingSymlink(t *testing.T) {
	target := t.TempDir()
	outside := t.TempDir()
	writeFixture(t, outside, projectGuide, "preserve")
	outsideFile := filepath.Join(outside, projectGuide)
	if err := os.Symlink(outsideFile, filepath.Join(target, projectGuide)); err != nil {
		t.Skip(err)
	}
	runRejected(t, []string{setupCommand, setupFlag, target}, "")
	if read(t, outsideFile) != "preserve" {
		t.Fatal("external file changed")
	}
}

func TestDoctorChecksTheSelectedCheckout(t *testing.T) {
	target := t.TempDir()
	if got := runOK(t, []string{doctorCommand, target}, ""); !strings.Contains(got, `"status":"checkout-readable"`) || !strings.Contains(got, `"executable_sha256":"`) {
		t.Fatal(got)
	}
	runRejected(t, []string{doctorCommand, filepath.Join(target, "missing")}, "")
	entries, err := os.ReadDir(target)
	if err != nil || len(entries) != 0 {
		t.Fatalf("doctor wrote files: %v %v", entries, err)
	}
}
