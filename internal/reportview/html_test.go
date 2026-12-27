// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import (
	"bytes"
	"html/template"
	"io"
	"testing"

	"github.com/ilstarno/tribunal/internal/event"
)

func TestHTMLConcurrentOutput(t *testing.T) {
	entry := event.Checkpoint{Stage: event.Record, Findings: []event.Finding{{
		Rule: markdownRule, Path: markdownPath, Line: markdownLine, Reference: event.Unavailable,
	}}}
	page, err := makePage(entry)
	if err != nil {
		t.Fatal(err)
	}
	view, err := template.ParseFS(assets, htmlTemplate)
	if err != nil {
		t.Fatal(err)
	}
	var want bytes.Buffer
	if err := view.Execute(&want, page); err != nil {
		t.Fatal(err)
	}
	const renderers = 8
	for range renderers {
		t.Run("render", func(t *testing.T) {
			t.Parallel()
			var got bytes.Buffer
			if err := HTML(&got, entry); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got.Bytes(), want.Bytes()) {
				t.Fatal("HTML differs from independently parsed template")
			}
		})
	}
}

func BenchmarkHTMLEmptyReport(b *testing.B) {
	entry := event.Checkpoint{Stage: event.Record, Findings: []event.Finding{}}
	b.ReportAllocs()
	for b.Loop() {
		if err := HTML(io.Discard, entry); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkHTMLMaximumFindings(b *testing.B) {
	entry := event.Checkpoint{Stage: event.Record, Findings: make([]event.Finding, event.MaxFindings)}
	for i := range entry.Findings {
		entry.Findings[i] = event.Finding{Rule: markdownRule, Path: markdownPath, Line: markdownLine, Reference: event.Unavailable}
	}
	b.ReportAllocs()
	for b.Loop() {
		if err := HTML(io.Discard, entry); err != nil {
			b.Fatal(err)
		}
	}
}
