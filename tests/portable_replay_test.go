// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"uuid"

	"github.com/ilstarno/tribunal/internal/casefile"
	"github.com/ilstarno/tribunal/internal/event"
	"github.com/ilstarno/tribunal/internal/platform"
	"github.com/ilstarno/tribunal/internal/store"
)

const (
	portableCasePath = "fixtures/CON/sample.go"
	windowsOS        = "windows"
)

func TestReplayKeepsRecordedCoordinateAcrossPlatforms(t *testing.T) {
	journal := filepath.Join(t.TempDir(), exampleName)
	log, err := store.Create(journal)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if log != nil {
			_ = log.Close()
		}
	}()

	checkpoint := event.Checkpoint{
		Version:  event.JournalVersion,
		Review:   uuid.NewV7(),
		Findings: []event.Finding{{Rule: caseRule, Path: portableCasePath, Line: caseLine, Reference: event.Unchecked}},
	}
	for _, stage := range [...]event.Stage{event.Docket, event.Evidence, event.Record} {
		checkpoint.Stage = stage
		if stage != event.Docket {
			checkpoint.Findings[0].Reference = event.Unavailable
		}
		if err := log.Append(t.Context(), checkpoint); err != nil {
			t.Fatal(err)
		}
	}
	err = log.Close()
	log = nil
	if err != nil {
		t.Fatal(err)
	}

	recordedCase, err := casefile.New(caseRule, portableCasePath, caseLine)
	if err != nil {
		t.Fatal(err)
	}
	logText := read(t, journal)
	for _, command := range [...]string{"replay", "cases", "replay-html", replayMarkdownCommand, replaySARIFCommand} {
		t.Run(command, func(t *testing.T) {
			out := runOK(t, []string{command}, logText)
			if !strings.Contains(out, portableCasePath) {
				t.Fatalf("%s lost the recorded coordinate", command)
			}
			switch command {
			case "cases", "replay-html", replayMarkdownCommand:
				if !strings.Contains(out, string(recordedCase.ID)) {
					t.Fatalf("%s lost the recorded case identity", command)
				}
			}
		})
	}
	if runtime.GOOS == windowsOS && platform.ValidPath(portableCasePath) {
		t.Fatal("Windows disk access must still reject the reserved name")
	}
}
