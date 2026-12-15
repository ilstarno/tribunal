// Project: Tribunal contributors
// Author: Indrit Zeqiri

package operator

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type failedConfirmation struct {
	err error
}

func (w failedConfirmation) Write([]byte) (int, error) {
	return 0, w.err
}

func TestSetupReportsInstalledGuideWhenConfirmationFails(t *testing.T) {
	for name, writerErr := range map[string]error{"closed pipe": io.ErrClosedPipe, "short write": nil} {
		t.Run(name, func(t *testing.T) {
			checkout := t.TempDir()
			err := Setup(t.Context(), checkout, "", failedConfirmation{err: writerErr})
			want := writerErr
			if want == nil {
				want = io.ErrShortWrite
			}
			if !errors.Is(err, want) || !strings.Contains(err.Error(), "installed "+defaultFile) {
				t.Fatalf("want installed status and cause %v, got %v", want, err)
			}
			path := filepath.Join(checkout, defaultFile)
			body, err := os.ReadFile(path)
			if err != nil || string(body) != guide {
				t.Fatalf("expected the complete guide to remain: %v", err)
			}
		})
	}
}
