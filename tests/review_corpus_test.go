// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/event"
	"github.com/ilstarno/tribunal/internal/pipeline"
)

const (
	corpusScanCommand    = "scan"
	corpusSeeded         = "seeded"
	corpusControl        = "controls"
	corpusVerdict        = "unverified"
	corpusReplayCommand  = "replay"
	corpusJavaScriptRule = "javascript.security.https-certificate-verification-disabled"
)

func TestOfflineReviewCorpus(t *testing.T) {
	root, controlsRoot := t.TempDir(), t.TempDir()
	args := []string{corpusScanCommand, root}
	want := make(map[[2]string]int)
	for _, f := range reviewCorpus() {
		seededPath := path.Join(corpusSeeded, f.path)
		writeFixture(t, root, seededPath, f.seeded)
		writeFixture(t, root, path.Join(corpusControl, f.path), f.control)
		writeFixture(t, controlsRoot, f.path, f.control)
		for rule, count := range f.rules {
			want[[2]string{seededPath, rule}] = count
		}
	}
	docket := runOK(t, args, "")
	if again := runOK(t, args, ""); again != docket {
		t.Fatal("repeated scans produced different dockets")
	}
	controls := runOK(t, []string{corpusScanCommand, controlsRoot}, "")
	if strings.TrimSpace(controls) != empty {
		t.Fatalf("corrected-only checkout produced candidates: %s", controls)
	}
	var result struct {
		Findings []struct {
			Rule string `json:"rule"`
			Path string `json:"path"`
		} `json:"findings"`
	}
	if err := json.Unmarshal([]byte(docket), &result); err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool)
	unexpected := 0
	for _, found := range result.Findings {
		key := [2]string{found.Path, found.Rule}
		if want[key] <= 0 {
			unexpected++
			t.Errorf("unexpected candidate: %s in %s", found.Rule, found.Path)
		} else {
			want[key]--
			seen[found.Rule] = true
		}
	}
	missed := 0
	for key, count := range want {
		if count > 0 {
			missed += count
			t.Errorf("missed %d candidate(s): %s in %s", count, key[1], key[0])
		}
	}
	checkCorpusCatalog(t, seen)
	checkCorpusReview(t, root, docket)
	checkCorpusReview(t, controlsRoot, controls)
	matched := len(result.Findings) - unexpected
	precision := corpusRate(matched, matched+unexpected)
	recall := corpusRate(matched, matched+missed)
	t.Logf("synthetic fixtures: %d; rules exercised: %d; matched: %d; missed: %d; unexpected: %d; precision: %.4f; recall: %.4f",
		len(reviewCorpus())*2, len(seen), matched, missed, unexpected, precision, recall)
}

func corpusRate(matched, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(matched) / float64(total)
}

func checkCorpusReview(t *testing.T, root string, docket string) {
	t.Helper()
	want, err := pipeline.Docket(strings.NewReader(docket))
	if err != nil {
		t.Fatal(err)
	}
	for i := range want {
		want[i].Reference = event.Present
	}
	journal := filepath.Join(t.TempDir(), exampleName)
	body := runOK(t, []string{reviewCommand, root, journal}, "")
	var got struct {
		Verdict  string          `json:"verdict"`
		Findings []event.Finding `json:"findings"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if got.Verdict != corpusVerdict || !slices.Equal(got.Findings, want) {
		t.Fatalf("review changed candidate coordinates or reference status: %s", body)
	}
	log := read(t, journal)
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	if replay := runOK(t, []string{corpusReplayCommand}, log); replay != body {
		t.Fatal("review replay after removing the checkout changed the report")
	}
	sarif := runOK(t, []string{replaySARIFCommand}, log)
	if imported := runOK(t, []string{sarifExportIntake}, sarif); imported != docket {
		t.Fatal("SARIF round trip changed the mixed-stack docket")
	}
}

func checkCorpusCatalog(t *testing.T, seen map[string]bool) {
	t.Helper()
	var catalog struct {
		Rules []struct {
			ID string `json:"id"`
		} `json:"rules"`
	}
	output := runOK(t, []string{rulesCommand}, "")
	if err := json.Unmarshal([]byte(output), &catalog); err != nil {
		t.Fatal(err)
	}
	if len(seen) != len(catalog.Rules) {
		t.Errorf("corpus exercised %d rules, catalog lists %d", len(seen), len(catalog.Rules))
	}
	for _, rule := range catalog.Rules {
		if !seen[rule.ID] {
			t.Errorf("catalog rule missing from corpus: %s", rule.ID)
		}
	}
}

type reviewCorpusFixture struct {
	path, seeded, control string
	rules                 map[string]int
}

func reviewCorpus() []reviewCorpusFixture {
	javaControl := strings.NewReplacer(`"md5"`, `"SHA-256"`, `"SHA1"`, `"SHA-256"`).Replace(javaReviewSample)
	kotlinControl := strings.NewReplacer(`"SHA-1"`, `"SHA-256"`, `("MD5", p)`, `("SHA-256", p)`).Replace(kotlinReviewSample)
	apexControl := strings.NewReplacer("without sharing class Ledger", "with sharing class Ledger",
		"WITHOUT SHARING class Upper", "with sharing class Upper").Replace(apexReviewText)
	return []reviewCorpusFixture{
		{"settings.go", reviewSource, correctedSource, map[string]int{
			disabledTLS: 1, "go.security.http-header-timeout-implicit": 1, "go.security.rsa-key-below-2048": 1,
		}},
		{"app.py", pyCase, pyCorrected, map[string]int{"python.security.subprocess-shell-enabled": 1}},
		{"client.js", jsCase, jsCorrected, map[string]int{corpusJavaScriptRule: 1}},
		{"client.ts", tsCase, tsCorrected, map[string]int{corpusJavaScriptRule: 1}},
		{"client.tsx", tsxCase, tsxCorrected, map[string]int{corpusJavaScriptRule: 1}},
		{"reader.c", cUnboundedRead, cBoundedRead, map[string]int{"c.security.unbounded-gets": 1}},
		{"reader.cpp", cppUnboundedRead, cppBoundedRead, map[string]int{"cpp.security.unbounded-gets": 1}},
		{"client.rs", rustInvalidTrust, rustStrictTrust, map[string]int{"rust.security.reqwest-certificate-verification-disabled": 1}},
		{"client.cs", csharpCertificateCase, csharpCertificateFixed, map[string]int{"csharp.security.certificate-verification-disabled": 2}},
		{"page.jsx", reactHTMLCase, reactHTMLFixed, map[string]int{"react.security.raw-html-review": 1}},
		{"Digest.java", javaReviewSample, javaControl, map[string]int{"java.security.weak-message-digest": 2}},
		{"digest.kt", kotlinReviewSample, kotlinControl, map[string]int{"kotlin.security.weak-message-digest": 2}},
		{apexReviewPath, apexReviewText, apexControl, map[string]int{apexReviewRule: 2}},
		{"sample.prog.abap", abapNativeSQLSample, abapNoNativeSQLSample, map[string]int{"abap.security.native-sql-review": 2}},
	}
}
