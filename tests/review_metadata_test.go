// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
	"encoding/xml"
	"slices"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/reviewmeta"
)

const (
	packagesCommand = "review-packages"
	evidenceCommand = "case-evidence"
	evidenceCount   = 120
)

func TestReviewPackagesCoverShippedRulesExactlyOnce(t *testing.T) {
	body := runOK(t, []string{packagesCommand}, "")
	if body != runOK(t, []string{packagesCommand}, "") {
		t.Fatal("review packages changed between calls")
	}
	var got reviewmeta.Catalog
	if err := xml.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	var source struct {
		Rules []struct {
			ID string `json:"id"`
		} `json:"rules"`
	}
	if err := json.Unmarshal([]byte(runOK(t, []string{rulesCommand}, "")), &source); err != nil {
		t.Fatal(err)
	}
	var actual, expected []string
	for _, p := range got.Packages {
		for _, rule := range p.Rules {
			actual = append(actual, rule.Ref)
		}
	}
	for _, rule := range source.Rules {
		expected = append(expected, rule.ID)
	}
	slices.Sort(actual)
	slices.Sort(expected)
	if !slices.Equal(actual, expected) {
		t.Fatalf("packaged rules %v, want %v", actual, expected)
	}
	count := 0
	for _, g := range got.Groups {
		count += len(g.Fields)
	}
	if count != evidenceCount || len(got.Groups) != 12 || len(got.Packages) != 8 {
		t.Fatalf("got %d fields across %d groups and %d packages", count, len(got.Groups), len(got.Packages))
	}
}

type observedXMLField struct {
	ID     string  `xml:"id,attr"`
	Kind   string  `xml:"kind,attr"`
	State  string  `xml:"state,attr"`
	Source string  `xml:"source,attr"`
	Value  *string `xml:"value"`
}

func TestCaseEvidenceExportsTypedSlotsFromRecordedCase(t *testing.T) {
	log := disclosureJournal(t)
	item := disclosureCase(t, draftSourcePath, draftSourceLine)
	args := []string{evidenceCommand, string(item.ID)}
	output := runOK(t, args, log)
	if output != runOK(t, args, log) || strings.Contains(output, draftPrivateBody) {
		t.Fatal("non-deterministic evidence or unexpected source")
	}
	var got struct {
		XMLName xml.Name `xml:"case-evidence"`
		Version int      `xml:"version,attr"`
		Groups  []struct {
			Fields []observedXMLField `xml:"field"`
		} `xml:"group"`
	}
	if err := xml.Unmarshal([]byte(output), &got); err != nil {
		t.Fatal(err)
	}
	fields := make(map[string]observedXMLField, evidenceCount)
	for _, group := range got.Groups {
		for _, f := range group.Fields {
			if _, ok := fields[f.ID]; ok {
				t.Fatalf("duplicate field %s", f.ID)
			}
			if (f.State == "observed") != (f.Value != nil && f.Source != "") {
				t.Fatalf("invalid state/value pairing for %s", f.ID)
			}
			fields[f.ID] = f
		}
	}
	if got.Version != reviewmeta.Version || len(fields) != evidenceCount {
		t.Fatalf("unsupported version or incomplete evidence: %d, %d", got.Version, len(fields))
	}
	for id, want := range map[string]string{
		"case_id": string(item.ID), "rule_id": draftRule, "relative_path": draftSourcePath,
		"file_reference_state": "file-present", "candidate_state": "unverified", "line_start": "2",
	} {
		if field := fields[id]; field.Value == nil || *field.Value != want {
			t.Fatalf("%s did not preserve recorded value %q", id, want)
		}
	}
	if fields["line_start"].Kind != string(reviewmeta.NonnegativeInteger) ||
		fields["package_id"].State != "not-applicable" ||
		fields["parser_version"].State != "not-collected" {
		t.Fatal("export guessed unrecorded evidence")
	}
	runRejected(t, args, log[:len(log)-1])
	runRejected(t, []string{evidenceCommand, string(disclosureCase(t, draftAbsentPath, draftSourceLine).ID)}, log)
}
