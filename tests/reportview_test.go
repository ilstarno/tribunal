// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"uuid"

	"github.com/ilstarno/tribunal/internal/casefile"
	"github.com/ilstarno/tribunal/internal/event"
	"github.com/ilstarno/tribunal/internal/reportview"
)

const (
	reportGolden      = "testdata/review.html"
	reportReview      = "a1d5f304-67bf-4996-9ddc-a76be223c163"
	reportRule        = "go.security.sample"
	reportPath        = "src/a & b.go"
	reportUnsafePath  = "src/<sample>.go"
	reportEscapedPath = "src/&lt;sample&gt;.go"
	reportBadPath     = "../outside.go"
	reportLine        = 17
)

func TestHTMLReportGolden(t *testing.T) {
	entry := htmlReportEntry(t, reportPath)
	var out bytes.Buffer
	if err := reportview.HTML(&out, entry); err != nil {
		t.Fatal(err)
	}
	golden, err := os.ReadFile(reportGolden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out.Bytes(), golden) {
		t.Fatalf("HTML differs from %s:\n%s", reportGolden, out.Bytes())
	}
}

func TestHTMLReportTreatsPathsAsText(t *testing.T) {
	var out bytes.Buffer
	if err := reportview.HTML(&out, htmlReportEntry(t, reportUnsafePath)); err != nil {
		t.Fatal(err)
	}
	if rendered := out.String(); strings.Contains(rendered, reportUnsafePath) ||
		!strings.Contains(rendered, reportEscapedPath) ||
		strings.Contains(rendered, "href=") || strings.Contains(rendered, "src=") {
		t.Fatal(rendered)
	}
}

func TestHTMLReportRejectsInvalidCaseBeforeWriting(t *testing.T) {
	entry := htmlReportEntry(t, reportPath)
	entry.Findings = append(entry.Findings, event.Finding{Rule: reportRule, Path: reportBadPath, Line: reportLine})
	var out bytes.Buffer
	if err := reportview.HTML(&out, entry); !errors.Is(err, casefile.ErrInvalidFinding) || out.Len() != 0 {
		t.Fatalf("invalid finding: %v, wrote %d bytes", err, out.Len())
	}
}

func TestHTMLReportSurfacesWriteFailure(t *testing.T) {
	reader, writer := io.Pipe()
	if err := reader.CloseWithError(io.ErrClosedPipe); err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if err := reportview.HTML(writer, htmlReportEntry(t, reportPath)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("writer failure: %v", err)
	}
}

func htmlReportEntry(t *testing.T, path string) event.Checkpoint {
	t.Helper()
	review, err := uuid.Parse(reportReview)
	if err != nil {
		t.Fatal(err)
	}
	return event.Checkpoint{Review: review, Stage: event.Record, Findings: []event.Finding{
		{Rule: reportRule, Path: path, Line: reportLine, Reference: event.Present},
	}}
}
