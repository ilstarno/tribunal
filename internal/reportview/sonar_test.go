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

func TestSonarRejectsOutOfRangeAndShortWrite(t *testing.T) {
	finding := event.Finding{Rule: "rule", Path: "a.go", Line: sonarMaximumLine}
	checkpoint := event.Checkpoint{Stage: event.Record, Findings: []event.Finding{finding}}
	var out bytes.Buffer
	if err := Sonar(&out, checkpoint); err != nil || out.Len() == 0 {
		t.Fatalf("maximum line: %v", err)
	}
	if err := Sonar(sonarShortWriter{}, checkpoint); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("want io.ErrShortWrite, got %v", err)
	}
	out.Reset()
	checkpoint.Findings = append(checkpoint.Findings, event.Finding{Rule: "rule", Path: "b.go", Line: sonarMaximumLine + 1})
	if err := Sonar(&out, checkpoint); !errors.Is(err, errSonarCoordinate) || out.Len() != 0 {
		t.Fatalf("out of range: %v, %d bytes", err, out.Len())
	}
}

type sonarShortWriter struct{}

func (sonarShortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }
