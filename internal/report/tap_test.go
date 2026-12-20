// Project: Tribunal contributors
// Author: Indrit Zeqiri

package report

import (
	"errors"
	"io"
	"testing"
)

type shortTAPWriter struct{}

func (shortTAPWriter) Write(data []byte) (int, error) { return len(data) - 1, nil }

func TestTAPRejectsShortWrite(t *testing.T) {
	if err := WriteTAP(shortTAPWriter{}, CandidateAssertion{}); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("expected short write, got %v", err)
	}
}
