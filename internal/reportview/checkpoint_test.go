// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/ilstarno/tribunal/internal/event"
)

func TestRenderersRequireBoundedTerminalCheckpoint(t *testing.T) {
	renderers := map[string]func(io.Writer, event.Checkpoint) error{
		"html": HTML, "markdown": Markdown, "sarif": SARIF,
	}
	rejected := map[string]event.Checkpoint{
		"nonterminal":  {Stage: event.Evidence, Findings: []event.Finding{}},
		"nil findings": {Stage: event.Record},
		"over limit":   {Stage: event.Record, Findings: make([]event.Finding, event.MaxFindings+1)},
	}
	for name, render := range renderers {
		t.Run(name, func(t *testing.T) {
			for name, entry := range rejected {
				t.Run(name, func(t *testing.T) {
					var output bytes.Buffer
					if err := render(&output, entry); !errors.Is(err, errReportCheckpoint) || output.Len() != 0 {
						t.Fatalf("error = %v; wrote %d bytes", err, output.Len())
					}
				})
			}
			var output bytes.Buffer
			empty := event.Checkpoint{Stage: event.Record, Findings: []event.Finding{}}
			if err := render(&output, empty); err != nil || output.Len() == 0 {
				t.Fatalf("valid empty checkpoint: error = %v; wrote %d bytes", err, output.Len())
			}
		})
	}
}

func TestRenderersRejectShortWrites(t *testing.T) {
	renderers := map[string]func(io.Writer, event.Checkpoint) error{
		"html": HTML, "markdown": Markdown, "sarif": SARIF,
	}
	entry := event.Checkpoint{Stage: event.Record, Findings: []event.Finding{}}
	for name, render := range renderers {
		t.Run(name, func(t *testing.T) {
			if err := render(shortReportWriter{}, entry); !errors.Is(err, io.ErrShortWrite) {
				t.Fatalf("want short write, got %v", err)
			}
		})
	}
}
