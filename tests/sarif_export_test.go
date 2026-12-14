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
	replaySARIFCommand = "replay-sarif"
	sarifExportIntake  = "ingest-sarif"
	sarifExportPath    = "src/a b#%é.go"
	sarifExportEncoded = "src/a%20b%23%25%C3%A9.go"
	sarifExportSource  = "private content omitted from SARIF"
	sarifExportDocket  = `{"findings":[{"rule":"manual","path":"src/a b#%é.go","line":2}]}`
)

func TestSARIFExportRoundTripsRecordedCoordinates(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, sarifExportPath, sarifExportSource)
	journal := filepath.Join(t.TempDir(), exampleName)
	runOK(t, []string{"verify", root, journal}, sarifExportDocket)
	log := read(t, journal)
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	args := []string{replaySARIFCommand}
	out := runOK(t, args, log)
	if out != runOK(t, args, log) || strings.Contains(out, sarifExportSource) || strings.Contains(out, root) {
		t.Fatal(out)
	}
	for _, field := range []string{`"version":"2.1.0"`, `"kind":"review"`, `"level":"none"`, sarifExportEncoded} {
		if !strings.Contains(out, field) {
			t.Fatal(out)
		}
	}
	if imported := runOK(t, []string{sarifExportIntake}, out); imported != sarifExportDocket {
		t.Fatal(imported)
	}
}

func TestSARIFExportRejectsInvalidReplay(t *testing.T) {
	log := disclosureJournal(t)
	for _, invalid := range []string{log[:len(log)-1], log + "{}\n"} {
		runRejected(t, []string{replaySARIFCommand}, invalid)
	}
}
