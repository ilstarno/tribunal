// Project: Tribunal contributors
// Author: Indrit Zeqiri

package report

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"io"
	"testing"

	"github.com/ilstarno/tribunal/internal/event"
)

type testReportWriter func([]byte) (int, error)

func (w testReportWriter) Write(data []byte) (int, error) { return w(data) }

func TestJSONReportWrites(t *testing.T) {
	entry := event.Checkpoint{Stage: event.Record, Findings: []event.Finding{}}
	for _, tc := range []struct {
		name  string
		write func(io.Writer, event.Checkpoint) error
		field string
	}{
		{name: "record", write: Write, field: "findings"},
		{name: "cases", write: Cases, field: "cases"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("short", func(t *testing.T) {
				writer := testReportWriter(func(data []byte) (int, error) { return len(data) - 1, nil })
				if err := tc.write(writer, entry); !errors.Is(err, io.ErrShortWrite) {
					t.Fatalf("expected short write, got %v", err)
				}
			})
			t.Run("failed", func(t *testing.T) {
				writer := testReportWriter(func([]byte) (int, error) { return 0, io.ErrClosedPipe })
				if err := tc.write(writer, entry); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatalf("expected writer error, got %v", err)
				}
			})
			t.Run("complete", func(t *testing.T) {
				var output bytes.Buffer
				if err := tc.write(&output, entry); err != nil {
					t.Fatal(err)
				}
				want := `{"version":1,"review":"` + entry.Review.String() + `","verdict":"unverified","` + tc.field + `":[]}` + string(newline)
				if output.String() != want {
					t.Fatalf("wanted %q, got %q", want, output.String())
				}
				var document map[string]any
				if err := json.Unmarshal(output.Bytes(), &document); err != nil {
					t.Fatal(err)
				}
			})
		})
	}
}
