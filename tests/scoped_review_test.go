// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const scopedReviewCommand = "review-scope"

func TestScopedReviewRecordsOnlyFilesInsidePolicy(t *testing.T) {
	root := t.TempDir()
	journal := filepath.Join(t.TempDir(), exampleName)
	writeFixture(t, root, sourcePath, sample)
	if !nativeScopedReviewAvailable() {
		runRejected(t, []string{scopedReviewCommand, root, journal}, "")
		assertNoScopedJournal(t, journal)
		return
	}
	const ignored = "excluded.go"
	writeFixture(t, root, ignored, sample)
	writeFixture(t, root, ".gitignore", ignored+"\n")
	report := runOK(t, []string{scopedReviewCommand, root, journal}, "")
	if !strings.Contains(report, disabledTLS) || !strings.Contains(report, sourcePath) ||
		strings.Contains(report, ignored) || !strings.Contains(report, `"reference":"file-present"`) {
		t.Fatal(report)
	}
	if got := runOK(t, []string{"replay"}, read(t, journal)); got != report {
		t.Fatal(got)
	}
}

func TestScopedReviewLeavesNoJournalWhenScanFails(t *testing.T) {
	root := t.TempDir()
	journal := filepath.Join(t.TempDir(), exampleName)
	writeFixture(t, root, sourcePath, "package")
	runRejected(t, []string{scopedReviewCommand, root, journal}, "")
	assertNoScopedJournal(t, journal)
}

func assertNoScopedJournal(t *testing.T, journal string) {
	t.Helper()
	if _, err := os.Stat(journal); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected journal: %v", err)
	}
}

func nativeScopedReviewAvailable() bool {
	return (runtime.GOOS == "linux" || runtime.GOOS == "windows") &&
		(runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64")
}
