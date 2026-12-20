// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
	"github.com/ilstarno/tribunal/internal/pipeline"
)

const (
	exampleName     = "review.ndjson"
	docket          = `{"findings":[{"rule":"manual","path":"z.go","line":9},{"rule":"manual","path":"a.go","line":2},{"rule":"manual","path":"a.go","line":2}]}`
	empty           = `{"findings":[]}`
	testPermissions = 0600
)

func TestReviewAndReplay(t *testing.T) {
	root := t.TempDir()
	journal := filepath.Join(t.TempDir(), exampleName)
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package sample"), testPermissions); err != nil {
		t.Fatal(err)
	}
	report := runOK(t, []string{"verify", root, journal}, docket)
	for _, word := range []string{`"verdict":"unverified"`, `"reference":"file-present"`, `"reference":"file-unavailable"`} {
		if !strings.Contains(report, word) {
			t.Errorf("missing %s in %s", word, report)
		}
	}
	if strings.Count(report, `"path":"a.go"`) != 1 || strings.Index(report, "a.go") > strings.Index(report, "z.go") {
		t.Fatalf("bad order or duplicate: %s", report)
	}
	log := read(t, journal)
	if got := runOK(t, []string{"replay"}, log); got != report {
		t.Fatalf("different replay: %s", got)
	}
	if len(strings.Split(strings.TrimSpace(log), "\n")) != 3 {
		t.Fatal("expected three durable stages")
	}
	for _, log := range []string{log[:len(log)-1], strings.Replace(log, `"stage":"evidence"`, `"stage":"record"`, 1), strings.Replace(log, `"version":1`, `"version":2`, 1), log + "{}\n"} {
		runRejected(t, []string{"replay"}, log)
	}
}

func TestNoCheckoutWritesOrOverwrite(t *testing.T) {
	root := t.TempDir()
	inside := filepath.Join(root, exampleName)
	runRejected(t, []string{"verify", root, inside}, empty)
	if _, err := os.Stat(inside); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("checkout changed: %v", err)
	}
	outside := filepath.Join(t.TempDir(), exampleName)
	if err := os.WriteFile(outside, []byte("keep"), testPermissions); err != nil {
		t.Fatal(err)
	}
	runRejected(t, []string{"verify", root, outside}, empty)
	if read(t, outside) != "keep" {
		t.Fatal("existing journal overwritten")
	}
}

func TestSymlinkOutsideCheckout(t *testing.T) {
	root := t.TempDir()
	other := filepath.Join(t.TempDir(), "outside")
	if err := os.Mkdir(other, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "secret"), []byte("must not read"), testPermissions); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, filepath.Join(root, "outside")); err != nil {
		t.Skip(err)
	}
	report := runOK(t, []string{"verify", root, filepath.Join(t.TempDir(), exampleName)}, `{"findings":[{"rule":"manual","path":"outside/secret","line":1}]}`)
	if !strings.Contains(report, `"reference":"file-unavailable"`) || strings.Contains(report, "must not read") {
		t.Fatal(report)
	}
}

func TestRejectInvalidDockets(t *testing.T) {
	cases := []string{
		`{"findings":[],"findings":[]}`,
		`{"findings":[],"instructions":"run something"}`,
		`{"findings":[{"rule":"manual","path":"../outside","line":1}]}`,
		`{"findings":[{"rule":"manual","path":"C:outside","line":1}]}`,
		`{"findings":[{"rule":"manual","path":"relative","line":0}]}`,
		`{"findings":[{"rule":"manual","path":"relative","line":1,"payload":"anything"}]}`,
		`{"findings":null}`, empty + empty,
		strings.Repeat(" ", 1<<20) + empty,
		strings.Replace(docket, "a.go", string([]byte{0xff}), 1),
	}
	for _, input := range cases {
		if _, err := pipeline.Docket(strings.NewReader(input)); !errors.Is(err, pipeline.ErrDocket) {
			t.Errorf("invalid docket accepted: %v", err)
		}
	}
}

func FuzzDocket(f *testing.F) {
	f.Add(docket)
	f.Add(empty)
	f.Add(`{"findings":[{"path":"../outside","line":1}]}`)
	f.Fuzz(func(t *testing.T, input string) {
		findings, err := pipeline.Docket(strings.NewReader(input))
		if err == nil && findings == nil {
			t.Fatal("accepted without findings list")
		}
	})
}

func runOK(t testing.TB, args []string, in string) string {
	t.Helper()
	var out, stderr bytes.Buffer
	if code := cli.Run(t.Context(), args, strings.NewReader(in), &out, &stderr); code != 0 {
		t.Fatalf("exit %d: %s", code, &stderr)
	}
	return out.String()
}

func runRejected(t *testing.T, args []string, in string) {
	t.Helper()
	var out, stderr bytes.Buffer
	if code := cli.Run(t.Context(), args, strings.NewReader(in), &out, &stderr); code != 1 || out.Len() != 0 || stderr.Len() == 0 {
		t.Fatalf("wanted visible rejection, got %d: %s %s", code, &out, &stderr)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}
