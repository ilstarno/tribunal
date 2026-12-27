// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"uuid"

	"github.com/ilstarno/tribunal/internal/casefile"
	"github.com/ilstarno/tribunal/internal/event"
)

const (
	markdownPath     = "`p [text](file) <img> &copy; | ``"
	markdownPathLine = "- File: ``` `p [text](file) <img> &copy; | `` ```\n"
	markdownRule     = "vendor/check"
	markdownLine     = 13
	markdownReviewID = "a1d5f304-67bf-4996-9ddc-a76be223c163"
	secondReviewID   = "a1d5f304-67bf-4996-9ddc-a76be223c164"
)

func TestMarkdownReview(t *testing.T) {
	entry := event.Checkpoint{Stage: event.Record, Findings: []event.Finding{{
		Rule: markdownRule, Path: markdownPath, Line: markdownLine, Reference: event.Unavailable,
	}}}
	item, err := casefile.New(markdownRule, markdownPath, markdownLine)
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := Markdown(&output, entry); err != nil {
		t.Fatal(err)
	}
	want := "# Tribunal review\n\nReview: 00000000-0000-0000-0000-000000000000\n\nCandidates are unverified and require human review. A file reference does not establish a vulnerability.\n" +
		"\n## Review candidate\n\n- Case: ` " + string(item.ID) + " `\n- Rule: ` vendor/check `\n" +
		markdownPathLine + "- Line: 13\n- Reference: File unavailable\n"
	if got := output.String(); got != want {
		t.Fatalf("got %q; want %q", got, want)
	}
}

func TestMarkdownInlineCode(t *testing.T) {
	cases := map[string]string{
		"`leading":   "`` `leading ``",
		"trailing``": "``` trailing`` ```",
		" `p` ":      "``  `p`  ``",
		"   ":        "`   `",
		"`":          "`` ` ``",
	}
	for input, want := range cases {
		if got := string(appendInlineCode(nil, input)); got != want {
			t.Errorf("appendInlineCode(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestMarkdownEmptyReport(t *testing.T) {
	var output bytes.Buffer
	entry := event.Checkpoint{Stage: event.Record, Findings: []event.Finding{}}
	if err := Markdown(&output, entry); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); !strings.HasSuffix(got, "\nNo review candidates were recorded. This is not a safety assessment.\n") {
		t.Fatalf("missing empty-state disclosure in %q", got)
	}
}

func TestMarkdownRejectsBeforeWriting(t *testing.T) {
	cases := map[string]event.Checkpoint{
		"nil":         {Stage: event.Record},
		"nonterminal": {Stage: event.Evidence, Findings: []event.Finding{}},
		"over limit":  {Stage: event.Record, Findings: make([]event.Finding, event.MaxFindings+1)},
		"bad path": {Stage: event.Record, Findings: []event.Finding{
			{Rule: markdownRule, Path: markdownPath, Line: markdownLine},
			{Rule: markdownRule, Path: "file.go\n<script>", Line: markdownLine},
		}},
	}
	for name, entry := range cases {
		t.Run(name, func(t *testing.T) {
			var output bytes.Buffer
			if err := Markdown(&output, entry); err == nil || output.Len() != 0 {
				t.Fatalf("error=%v output=%q", err, output.Bytes())
			}
		})
	}
}

type shortReportWriter struct{}

func (shortReportWriter) Write([]byte) (int, error) {
	return 0, nil
}

func TestMarkdownWriterFailure(t *testing.T) {
	entry := event.Checkpoint{Stage: event.Record, Findings: []event.Finding{}}
	if err := Markdown(brokenWriter{}, entry); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("want closed pipe, got %v", err)
	}
	if err := Markdown(shortReportWriter{}, entry); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("want short write, got %v", err)
	}
}

func TestMarkdownDistinguishesEmptyReviews(t *testing.T) {
	for _, id := range []string{markdownReviewID, secondReviewID} {
		review, err := uuid.Parse(id)
		if err != nil {
			t.Fatal(err)
		}
		entry := event.Checkpoint{Review: review, Stage: event.Record, Findings: []event.Finding{}}
		var output bytes.Buffer
		if err := Markdown(&output, entry); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(output.String(), "\nReview: "+id+"\n") {
			t.Fatalf("missing review %s in %q", id, output.String())
		}
	}
}

type markdownWriteProbe struct {
	calls   int
	bytes   int
	largest int
	failAt  int
}

func (p *markdownWriteProbe) Write(data []byte) (int, error) {
	p.calls++
	if p.calls == p.failAt {
		return 0, io.ErrClosedPipe
	}
	p.bytes += len(data)
	p.largest = max(p.largest, len(data))
	return len(data), nil
}

func TestMarkdownWritesBoundedChunks(t *testing.T) {
	entry := event.Checkpoint{Stage: event.Record, Findings: make([]event.Finding, event.MaxFindings)}
	for i := range entry.Findings {
		entry.Findings[i] = event.Finding{Rule: markdownRule, Path: markdownPath, Line: markdownLine, Reference: event.Unavailable}
	}
	probe := &markdownWriteProbe{}
	if err := Markdown(probe, entry); err != nil {
		t.Fatal(err)
	}
	if probe.calls <= len(entry.Findings) || probe.bytes <= probe.largest {
		t.Fatalf("report was not streamed: %+v", probe)
	}
	const maximumFixtureChunk = 512
	if probe.largest > maximumFixtureChunk {
		t.Fatalf("unexpected chunk size %d", probe.largest)
	}
}

func TestMarkdownReusesRowBufferWithoutChangingOutput(t *testing.T) {
	findings := []event.Finding{
		{Rule: markdownRule, Path: markdownPath, Line: markdownLine, Reference: event.Unavailable},
		{Rule: markdownRule, Path: "é.go", Line: 2, Reference: event.Present},
	}
	var joined bytes.Buffer
	if err := Markdown(&joined, event.Checkpoint{Stage: event.Record, Findings: findings}); err != nil {
		t.Fatal(err)
	}
	var expected bytes.Buffer
	for i, finding := range findings {
		var single bytes.Buffer
		if err := Markdown(&single, event.Checkpoint{Stage: event.Record, Findings: []event.Finding{finding}}); err != nil {
			t.Fatal(err)
		}
		part := single.Bytes()
		if i != 0 {
			start := bytes.Index(part, []byte(markdownCase))
			if start < 0 {
				t.Fatal("missing row")
			}
			part = part[start:]
		}
		expected.Write(part)
	}
	if !bytes.Equal(joined.Bytes(), expected.Bytes()) {
		t.Fatal("reused row differs from standalone rows")
	}
}

func TestMarkdownStopsAfterWriteFailure(t *testing.T) {
	const failAt = 2
	entry := event.Checkpoint{Stage: event.Record, Findings: []event.Finding{
		{Rule: markdownRule, Path: markdownPath, Line: markdownLine, Reference: event.Unavailable},
		{Rule: markdownRule, Path: markdownPath, Line: markdownLine, Reference: event.Unavailable},
	}}
	probe := &markdownWriteProbe{failAt: failAt}
	if err := Markdown(probe, entry); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("want closed pipe, got %v", err)
	}
	if probe.calls != failAt {
		t.Fatalf("continued writing after failure: %+v", probe)
	}
}

func BenchmarkMarkdownMaximumFindings(b *testing.B) {
	entry := event.Checkpoint{Stage: event.Record, Findings: make([]event.Finding, event.MaxFindings)}
	for i := range entry.Findings {
		entry.Findings[i] = event.Finding{Rule: markdownRule, Path: markdownPath, Line: markdownLine, Reference: event.Unavailable}
	}
	b.ReportAllocs()
	for b.Loop() {
		if err := Markdown(io.Discard, entry); err != nil {
			b.Fatal(err)
		}
	}
}
