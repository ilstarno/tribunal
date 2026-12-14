// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"path/filepath"
	"strings"
	"testing"
)

const (
	chainVersion        = 2
	chainDigestBytesHex = 64
)

type journalEnvelope struct {
	Version    int            `json:"version"`
	Checkpoint jsontext.Value `json:"checkpoint"`
	Digest     string         `json:"digest"`
}

func TestJournalChecksumsAndLegacyReplay(t *testing.T) {
	root := t.TempDir()
	journal := filepath.Join(t.TempDir(), exampleName)
	want := runOK(t, []string{"verify", root, journal}, docket)
	log := read(t, journal)
	lines := strings.Split(strings.TrimSuffix(log, "\n"), "\n")
	var legacy strings.Builder
	var oldDigest string
	for _, line := range lines {
		var frame journalEnvelope
		if err := json.Unmarshal([]byte(line), &frame, json.RejectUnknownMembers(true)); err != nil {
			t.Fatal(err)
		}
		if frame.Version != chainVersion || len(frame.Digest) != chainDigestBytesHex || frame.Digest == oldDigest {
			t.Fatalf("incorrect checksum envelope: %+v", frame)
		}
		oldDigest = frame.Digest
		legacy.Write(frame.Checkpoint)
		legacy.WriteByte('\n')
	}
	for _, contents := range []string{log, legacy.String()} {
		if got := runOK(t, []string{replayCommand}, contents); got != want {
			t.Fatal("replay changed report")
		}
	}
	changed := strings.ReplaceAll(log, `"path":"a.go"`, `"path":"b.go"`)
	if changed == log {
		t.Fatal("fixture did not change")
	}
	oldLines := strings.Split(legacy.String(), "\n")
	for _, contents := range []string{
		changed,
		strings.Join([]string{lines[0], oldLines[1], lines[2], ""}, "\n"),
		strings.Join([]string{oldLines[0], lines[1], lines[2], ""}, "\n"),
		strings.Join([]string{lines[0], lines[2], lines[1], ""}, "\n"),
		strings.Join([]string{lines[0], lines[1], ""}, "\n"),
	} {
		runRejected(t, []string{replayCommand}, contents)
	}
}
