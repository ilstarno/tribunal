// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bufio"
	"bytes"
	"encoding/json/v2"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/ilstarno/tribunal/internal/cli"
)

const (
	sqlInputKind    = "sql-input"
	sqlRequestKind  = "sql-review-request"
	sqlProposalKind = "sql-review-proposal"
	sqlRecordKind   = "sql-review-record"
	sqlNoRecovery   = "no-recovery-observed"
	sqlCheckDialect = "check-dialect"
	sqlCheckSyntax  = "check-syntax"
)

type sqlReply struct {
	Version     int    `json:"version"`
	Kind        string `json:"kind"`
	Case        string `json:"case"`
	Assessment  string `json:"assessment"`
	Explanation string `json:"explanation"`
}

func TestSQLConsultationExchange(t *testing.T) {
	const clean = "SELECT 'private-value';"
	const recovered = "SELECT 1::integer;"
	_ = runOK(t, []string{inspectSQLCommand}, clean)
	for _, tc := range []struct {
		name, input, assessment string
		alter                   func(sqlReply) string
		pass                    bool
	}{
		{"clean", clean, sqlNoRecovery, nil, true},
		{"recovery", recovered, sqlCheckDialect, nil, true},
		{"long input frame", clean + "\n/*" + strings.Repeat("x", 20<<10) + "*/", sqlNoRecovery, nil, true},
		{"false clean conclusion", recovered, sqlNoRecovery, nil, false},
		{"false recovery conclusion", clean, sqlCheckSyntax, nil, false},
		{"unknown assessment", clean, "fixed", nil, false},
		{"wrong case", clean, sqlNoRecovery, func(reply sqlReply) string {
			reply.Case = "00000000-0000-0000-0000-000000000000"
			return jsonSQLReply(t, reply)
		}, false},
		{"unknown field", clean, sqlNoRecovery, func(reply sqlReply) string {
			return strings.Replace(jsonSQLReply(t, reply), "{", "{\"tool_call\":{},", 1)
		}, false},
		{"duplicate field", clean, sqlNoRecovery, func(reply sqlReply) string { return strings.Replace(jsonSQLReply(t, reply), "{", "{\"version\":1,", 1) }, false},
		{"oversized response", clean, sqlNoRecovery, func(reply sqlReply) string {
			reply.Explanation = strings.Repeat("z", 17<<10)
			return jsonSQLReply(t, reply)
		}, false},
		{"bidi response", clean, sqlNoRecovery, func(reply sqlReply) string { reply.Explanation = "note\u202e"; return jsonSQLReply(t, reply) }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				stdin, input := io.Pipe()
				stdout, output := io.Pipe()
				defer input.Close()
				defer stdout.Close()
				var stderr bytes.Buffer
				result := make(chan int, 1)
				go func() {
					defer output.Close()
					result <- cli.Run(t.Context(), []string{consultSQLCommand}, stdin, output, &stderr)
				}()
				body, err := json.Marshal(struct {
					Version int    `json:"version"`
					Kind    string `json:"kind"`
					Source  string `json:"source"`
				}{1, sqlInputKind, tc.input})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := input.Write(append(body, '\n')); err != nil {
					t.Fatal(err)
				}
				reader := bufio.NewReader(stdout)
				request, err := reader.ReadBytes('\n')
				if err != nil || !bytes.Contains(request, []byte(sqlRequestKind)) || bytes.Contains(request, []byte("private-value")) || bytes.Contains(request, []byte("SELECT")) {
					t.Fatal("request framing or source privacy", err)
				}
				var contract struct {
					Allowed             []string `json:"allowed_assessments"`
					ResponseKind        string   `json:"response_kind"`
					MaxExplanationBytes int      `json:"max_explanation_bytes"`
				}
				if err := json.Unmarshal(request, &contract); err != nil || contract.ResponseKind != sqlProposalKind || contract.MaxExplanationBytes != 2048 {
					t.Fatal("invalid machine-readable contract", err)
				}
				if tc.alter == nil && tc.pass != slices.Contains(contract.Allowed, tc.assessment) {
					t.Fatal("accepted assessments diverge from advertised values")
				}
				reply := sqlReply{1, sqlProposalKind, readID(t, string(request)), tc.assessment, "Review only the supplied grammar observation."}
				answer := jsonSQLReply(t, reply)
				if tc.alter != nil {
					answer = tc.alter(reply)
				}
				go func() { defer input.Close(); _, _ = io.WriteString(input, answer+"\n") }()
				record, err := io.ReadAll(reader)
				if err != nil {
					t.Fatal(err)
				}
				code := <-result
				if tc.pass {
					if code != 0 || !bytes.Contains(record, []byte(sqlRecordKind)) || !bytes.Contains(record, []byte(pendingKind)) || bytes.Contains(record, []byte("private-value")) || stderr.Len() != 0 {
						t.Fatal("expected pending review", code, stderr.String())
					}
				} else if code != 1 || len(record) != 0 || stderr.Len() == 0 {
					t.Fatal("expected proposal refusal", code, len(record))
				}
			})
		})
	}
}

func jsonSQLReply(t *testing.T, reply sqlReply) string {
	t.Helper()
	body, err := json.Marshal(reply)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestSQLConsultationRejectsBadInput(t *testing.T) {
	for _, raw := range []string{
		`{"version":1,"kind":"sql-input","source":null}` + "\n",
		`{"version":1,"kind":"sql-input","source":""}` + "\n",
		`{"version":1,"kind":"sql-input","source":"SELECT 1;","tool_call":{}}` + "\n",
		`{"version":1,"kind":"sql-input","source":"SELECT 1;"}`,
		`{"version":1,"kind":"sql-input","source":"` + strings.Repeat(" ", (512<<10)+1) + `"}` + "\n",
	} {
		runRejected(t, []string{consultSQLCommand}, raw)
	}
}
