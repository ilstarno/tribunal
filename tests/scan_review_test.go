// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const reviewCommand = "review"

func TestReviewRunsCheckoutAndJournalInOneCommand(t *testing.T) {
	root := t.TempDir()
	journalPath := filepath.Join(t.TempDir(), exampleName)
	writeFixture(t, root, sourcePath, sample)
	report := runOK(t, []string{reviewCommand, root, journalPath}, "")
	if !strings.Contains(report, disabledTLS) || !strings.Contains(report, `"reference":"file-present"`) ||
		!strings.Contains(report, `"verdict":"unverified"`) {
		t.Fatal(report)
	}
	if got := runOK(t, []string{"replay"}, read(t, journalPath)); got != report {
		t.Fatal(got)
	}
}

func TestReviewSkipsJournalWhenScanFails(t *testing.T) {
	root := t.TempDir()
	journalPath := filepath.Join(t.TempDir(), exampleName)
	writeFixture(t, root, sourcePath, "package")
	runRejected(t, []string{reviewCommand, root, journalPath}, "")
	if _, err := os.Stat(journalPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected journal: %v", err)
	}
}
