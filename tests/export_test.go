// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/casefile"
)

const (
	casesCommand      = "cases"
	htmlReplayCommand = "replay-html"
	replayCommand     = "replay"
)

func TestOfflineCaseExports(t *testing.T) {
	journal := filepath.Join(t.TempDir(), exampleName)
	root := t.TempDir()
	runOK(t, []string{"verify", root, journal}, docket)
	log := read(t, journal)
	for _, operation := range []string{casesCommand, htmlReplayCommand} {
		t.Run(operation, func(t *testing.T) {
			args := []string{operation}
			first := runOK(t, args, log)
			item, err := casefile.New("manual", "a.go", 2)
			if err != nil || !strings.Contains(first, string(item.ID)) {
				t.Fatalf("case ID missing: %v", err)
			}
			if second := runOK(t, args, log); second != first {
				t.Fatal("export changed during replay")
			}
		})
	}
}

func TestReplayRejectsConsistentlyInvalidFinding(t *testing.T) {
	journal := filepath.Join(t.TempDir(), exampleName)
	runOK(t, []string{"verify", t.TempDir(), journal}, docket)
	log := read(t, journal)
	for _, mutation := range []struct{ old, invalid string }{
		{`"path":"a.go"`, `"path":"../a.go"`},
		{`"rule":"manual"`, `"rule":""`},
		{`"line":2`, `"line":0`},
		{`"path":"a.go"`, `"path":"zz.go"`},
	} {
		invalid := strings.ReplaceAll(log, mutation.old, mutation.invalid)
		if invalid == log {
			t.Fatalf("fixture lacks %s", mutation.old)
		}
		for _, operation := range []string{replayCommand, casesCommand, htmlReplayCommand} {
			runRejected(t, []string{operation}, invalid)
		}
	}
}
