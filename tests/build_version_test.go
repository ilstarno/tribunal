// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"encoding/json/v2"
	"io"
	"runtime"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const buildVersionCommand = "version"

func TestBuildVersionCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := cli.Run(t.Context(), []string{buildVersionCommand}, blockedInput{}, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("unexpected CLI result %d: %s", code, &stderr)
	}
	var got struct {
		Version   int    `json:"version"`
		GoVersion string `json:"go_version"`
		GOOS      string `json:"goos"`
		GOARCH    string `json:"goarch"`
		Revision  string `json:"revision"`
		Dirty     *bool  `json:"dirty"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &got, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if got.Version != 1 || got.GoVersion != runtime.Version() || got.GOOS != runtime.GOOS || got.GOARCH != runtime.GOARCH {
		t.Fatal(stdout.String())
	}
	if code := cli.Run(t.Context(), []string{buildVersionCommand, "extra"}, blockedInput{}, io.Discard, io.Discard); code != 2 {
		t.Fatalf("wanted usage error, got %d", code)
	}
}
