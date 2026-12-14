// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bufio"
	"bytes"
	"encoding/json/v2"
	"io"
	"strings"
	"testing"
	"testing/synctest"
	"uuid"

	"github.com/ilstarno/tribunal/internal/cli"
)

const (
	reviewPath   = "src/client.go"
	reviewLine   = "3"
	requestKind  = "review-request"
	proposalKind = "review-proposal"
	pendingKind  = "needs-human-review"
)

func TestConsultAcceptsOnlyBoundedMatchingProposals(t *testing.T) {
	cases := []struct {
		name   string
		change func(string) string
		pass   bool
	}{
		{"valid two-way exchange", func(s string) string { return s }, true},
		{"wrong case", func(s string) string { return strings.Replace(s, readID(t, s), uuid.Nil().String(), 1) }, false},
		{"unknown tool call", func(s string) string { return strings.Replace(s, "{", `{"tool_call":{} ,`, 1) }, false},
		{"duplicate field", func(s string) string { return strings.Replace(s, "{", `{"version":1,`, 1) }, false},
		{"proposal exceeds input bound", func(s string) string { return strings.Repeat("x", 17<<10) }, false},
		{"false final verdict", func(s string) string { return strings.Replace(s, "likely-issue", "fixed", 1) }, false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				stdin, input := io.Pipe()
				stdout, output := io.Pipe()
				var stderr bytes.Buffer
				result := make(chan int, 1)
				go func() {
					defer output.Close()
					result <- cli.Run(t.Context(), []string{"consult", disabledTLS, reviewPath, reviewLine}, stdin, output, &stderr)
				}()
				defer input.Close()
				defer stdout.Close()
				reader := bufio.NewReader(stdout)
				request, err := reader.ReadBytes('\n')
				if err != nil || !bytes.Contains(request, []byte(requestKind)) {
					t.Fatalf("bad request: %s %v", request, err)
				}
				id := readID(t, string(request))
				proposal := `{"version":1,"kind":"review-proposal","case":"` + id + `","assessment":"likely-issue","explanation":"certificate checking is disabled","proposed_change":"remove the override","regression_check":"rerun the same source check"}`
				go func() { defer input.Close(); _, _ = io.WriteString(input, test.change(proposal)+"\n") }()
				body, err := io.ReadAll(reader)
				if err != nil {
					t.Fatal(err)
				}
				code := <-result
				if test.pass {
					if code != 0 || !bytes.Contains(body, []byte(pendingKind)) || stderr.Len() != 0 {
						t.Fatalf("expected pending review: %s %s", body, &stderr)
					}
				} else if code != 1 || len(body) != 0 || stderr.Len() == 0 {
					t.Fatalf("expected refusal, got %d: %s %s", code, body, &stderr)
				}
			})
		})
	}
}

func readID(t *testing.T, body string) string {
	t.Helper()
	var f struct {
		Case string `json:"case"`
	}
	if err := json.Unmarshal([]byte(body), &f); err != nil {
		t.Fatal(err)
	}
	if id, err := uuid.Parse(f.Case); err != nil || id == uuid.Nil() {
		t.Fatalf("invalid case: %q", f.Case)
	}
	return f.Case
}
