// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
	"github.com/ilstarno/tribunal/internal/event"
	"github.com/ilstarno/tribunal/internal/pipeline"
)

func BenchmarkOfflineMixedReview(b *testing.B) {
	root := b.TempDir()
	corpus := reviewCorpus()
	size := 0
	for _, fixture := range corpus {
		writeFixture(b, root, path.Join(corpusSeeded, fixture.path), fixture.seeded)
		writeFixture(b, root, path.Join(corpusControl, fixture.path), fixture.control)
		size += len(fixture.seeded) + len(fixture.control)
	}
	journal := filepath.Join(b.TempDir(), exampleName)
	args := []string{reviewCommand, root, journal}
	checkMixedReviewBenchmark(b, root, args)
	if err := os.Remove(journal); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	ctx := b.Context()
	var diagnostics bytes.Buffer
	for b.Loop() {
		if code := cli.Run(ctx, args, strings.NewReader(""), io.Discard, &diagnostics); code != 0 {
			b.Fatalf("exit %d: %s", code, &diagnostics)
		}
		if err := os.Remove(journal); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(size), "source-B/op")
	b.ReportMetric(float64(2*len(corpus)), "source-files/op")
}

func checkMixedReviewBenchmark(b *testing.B, root string, args []string) {
	b.Helper()
	docket := runOK(b, []string{corpusScanCommand, root}, "")
	expected, err := pipeline.Docket(strings.NewReader(docket))
	if err != nil {
		b.Fatal(err)
	}
	remaining := make(map[[2]string]int)
	for _, fixture := range reviewCorpus() {
		for rule, occurrences := range fixture.rules {
			remaining[[2]string{path.Join(corpusSeeded, fixture.path), rule}] = occurrences
		}
	}
	for i, candidate := range expected {
		key := [2]string{candidate.Path, candidate.Rule}
		if remaining[key] == 0 {
			b.Fatalf("unexpected candidate %v", key)
		}
		remaining[key]--
		expected[i].Reference = event.Present
	}
	for key, count := range remaining {
		if count != 0 {
			b.Fatalf("missing %d candidate(s) for %v", count, key)
		}
	}
	var result struct {
		Verdict  string          `json:"verdict"`
		Findings []event.Finding `json:"findings"`
	}
	checkWorkflowFixture(b, args, "", &result)
	if result.Verdict != corpusVerdict || !slices.Equal(result.Findings, expected) {
		b.Fatal("mixed review changed the candidate coordinates or reference states")
	}
}
