// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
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
	unicodeCasePath  = "docs/cafe\u0301/資料.txt"
	unicodeSARIFPath = "docs/cafe%CC%81/%E8%B3%87%E6%96%99.txt"
)

func TestReplayKeepsRecordedCoordinateAcrossPlatforms(t *testing.T) {
	logText := portableJournal(t, portableCasePath)

	recordedCase, err := casefile.New(caseRule, portableCasePath, caseLine)
	if err != nil {
		t.Fatal(err)
	}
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

func portableJournal(t *testing.T, path string) string {
	t.Helper()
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
		Findings: []event.Finding{{Rule: caseRule, Path: path, Line: caseLine, Reference: event.Unchecked}},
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

	return read(t, journal)
}

func TestReplayKeepsExactUnicodeCoordinates(t *testing.T) {
	log := portableJournal(t, unicodeCasePath)
	item, err := casefile.New(caseRule, unicodeCasePath, caseLine)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range [...]string{"replay-html", replayMarkdownCommand} {
		t.Run(command, func(t *testing.T) {
			out := runOK(t, []string{command}, log)
			for _, expected := range [...]string{unicodeCasePath, string(item.ID), "File unavailable"} {
				if !strings.Contains(out, expected) {
					t.Fatalf("missing %q in %s", expected, command)
				}
			}
		})
	}
	sarif := runOK(t, []string{replaySARIFCommand}, log)
	if !strings.Contains(sarif, unicodeSARIFPath) {
		t.Fatalf("missing exact URI in SARIF: %s", sarif)
	}
	docket := runOK(t, []string{sarifExportIntake}, sarif)
	var imported struct {
		Findings []struct {
			Rule string `json:"rule"`
			Path string `json:"path"`
			Line uint32 `json:"line"`
		} `json:"findings"`
	}
	if err := json.Unmarshal([]byte(docket), &imported, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if len(imported.Findings) != 1 {
		t.Fatalf("unexpected findings: %s", docket)
	}
	got := imported.Findings[0]
	if got.Path != unicodeCasePath || got.Rule != caseRule || got.Line != caseLine {
		t.Fatalf("coordinate changed after SARIF round trip: %+v", got)
	}
}
