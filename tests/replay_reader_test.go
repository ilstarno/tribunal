// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/reportview"
	"github.com/ilstarno/tribunal/internal/store"
	"github.com/ilstarno/tribunal/internal/usecase"
)

var errJournalSource = errors.New("journal source disconnected")

type failingJournalReader struct{}

func (failingJournalReader) Read([]byte) (int, error) {
	return 0, errJournalSource
}

func TestReplayDistinguishesReadFailureFromTruncation(t *testing.T) {
	valid := portableJournal(t, portableCasePath)
	cases := map[string]struct {
		input io.Reader
		want  error
	}{
		"read failure after terminal record": {io.MultiReader(strings.NewReader(valid), failingJournalReader{}), errJournalSource},
		"missing final newline":              {strings.NewReader(strings.TrimSuffix(valid, "\n")), store.ErrJournal},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			err := usecase.Export(t.Context(), tc.input, &out, reportview.HTML)
			if !errors.Is(err, tc.want) || out.Len() != 0 {
				t.Fatalf("got error %v with %d bytes, want %v and no output", err, out.Len(), tc.want)
			}
		})
	}
}
