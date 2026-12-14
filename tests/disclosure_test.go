// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/casefile"
	"github.com/ilstarno/tribunal/internal/cli"
)

const (
	disclosureCommand = "disclosure-draft"
	disclosureVersion = 1
	draftRule         = "manual"
	draftSourcePath   = "a.go"
	draftSourceLine   = 2
	draftOtherPath    = "z.go"
	draftOtherLine    = 9
	draftAbsentPath   = "absent.go"
	draftPrivateBody  = "SOURCE-CONTENT-MUST-NOT-BE-COPIED"
	draftHumanReview  = "needs-human-review"
	draftUnknown      = "not-established"
)

type disclosureResult struct {
	Version   int           `json:"version"`
	Case      casefile.Case `json:"case"`
	Reference string        `json:"reference"`
	Verdict   string        `json:"verdict"`
	Status    string        `json:"status"`
	Unknowns  struct {
		Product    string `json:"affected_product"`
		Versions   string `json:"affected_versions"`
		Impact     string `json:"impact"`
		Remedy     string `json:"remediation"`
		Disclosure string `json:"disclosure_status"`
	} `json:"unknowns"`
}

func TestDisclosureDraftSelectsOneUnverifiedCase(t *testing.T) {
	log := disclosureJournal(t)
	for _, tc := range []struct {
		path      string
		line      uint32
		reference string
	}{
		{draftSourcePath, draftSourceLine, "file-present"},
		{draftOtherPath, draftOtherLine, "file-unavailable"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			item := disclosureCase(t, tc.path, tc.line)
			args := []string{disclosureCommand, string(item.ID)}
			first := runOK(t, args, log)
			if first != runOK(t, args, log) || strings.Contains(first, draftPrivateBody) {
				t.Fatal(first)
			}
			var got disclosureResult
			if err := json.Unmarshal([]byte(first), &got, json.RejectUnknownMembers(true)); err != nil {
				t.Fatal(err)
			}
			if got.Version != disclosureVersion || got.Case != item || got.Reference != tc.reference ||
				got.Verdict != "unverified" || got.Status != draftHumanReview {
				t.Fatal(first)
			}
			for _, unknown := range []string{
				got.Unknowns.Product, got.Unknowns.Versions, got.Unknowns.Impact, got.Unknowns.Remedy, got.Unknowns.Disclosure,
			} {
				if unknown != draftUnknown {
					t.Fatal(first)
				}
			}
		})
	}
}

func TestDisclosureDraftSupportsLegacyJournals(t *testing.T) {
	log := disclosureJournal(t)
	var legacy bytes.Buffer
	for row := range strings.SplitSeq(strings.TrimSpace(log), "\n") {
		var checkpoint struct {
			Checkpoint jsontext.Value `json:"checkpoint"`
		}
		if err := json.Unmarshal([]byte(row), &checkpoint); err != nil || len(checkpoint.Checkpoint) == 0 {
			t.Fatalf("decode test checkpoint: %v", err)
		}
		legacy.Write(checkpoint.Checkpoint)
		legacy.WriteByte('\n')
	}
	item := disclosureCase(t, draftSourcePath, draftSourceLine)
	args := []string{disclosureCommand, string(item.ID)}
	if got, want := runOK(t, args, legacy.String()), runOK(t, args, log); got != want {
		t.Fatalf("v1 draft differs from v2: %s", got)
	}
}

func TestDisclosureDraftRefusesInvalidReplayBeforeWriting(t *testing.T) {
	log := disclosureJournal(t)
	item := disclosureCase(t, draftSourcePath, draftSourceLine)
	absent := disclosureCase(t, draftAbsentPath, draftSourceLine)
	args := []string{disclosureCommand, string(item.ID)}
	for _, bad := range []string{
		log[:len(log)-1],
		log + "{}\n",
		strings.Replace(log, `"stage":"record"`, `"stage":"record-invalid"`, 1),
	} {
		runRejected(t, args, bad)
	}
	runRejected(t, []string{disclosureCommand, string(absent.ID)}, log)
	for _, bad := range []string{"", strings.Repeat("A", len(item.ID)), " " + string(item.ID)} {
		var out, stderr bytes.Buffer
		args[1] = bad
		code := cli.Run(t.Context(), args, blockedInput{}, &out, &stderr)
		if code != 1 || out.Len() != 0 || !strings.Contains(stderr.String(), casefile.ErrInvalidID.Error()) {
			t.Fatalf("bad id produced status %d and %q (%s)", code, out.String(), stderr.String())
		}
	}
}

func disclosureCase(t *testing.T, path string, line uint32) casefile.Case {
	t.Helper()
	item, err := casefile.New(draftRule, path, line)
	if err != nil {
		t.Fatal(err)
	}
	return item
}

func disclosureJournal(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFixture(t, root, draftSourcePath, draftPrivateBody)
	journal := filepath.Join(t.TempDir(), exampleName)
	runOK(t, []string{"verify", root, journal}, docket)
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	return read(t, journal)
}
