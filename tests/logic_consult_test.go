// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bufio"
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/ilstarno/tribunal/internal/cli"
)

const (
	logicInputKind    = "logic-input"
	logicRequestKind  = "logic-review-request"
	logicProposalKind = "logic-review-proposal"
	logicRecordKind   = "logic-review-record"
)

type testLogicProposal struct {
	Version     int      `json:"version"`
	Kind        string   `json:"kind"`
	Case        string   `json:"case"`
	Priorities  []string `json:"priorities"`
	Explanation string   `json:"explanation"`
}

func TestLogicConsultation(t *testing.T) {
	bundle := readLogicExample(t)
	initial := encodeLogic(t, struct {
		Version int             `json:"version"`
		Kind    string          `json:"kind"`
		Bundle  testLogicBundle `json:"bundle"`
	}{1, logicInputKind, bundle})
	for _, tc := range []struct {
		name       string
		priorities []string
		pass       bool
	}{
		{"valid", []string{"BL-04", "BL-07", "BL-08"}, true},
		{"omitted contradiction", []string{"BL-04", "BL-08"}, false},
		{"unknown family", []string{"BL-04", "BL-07", "BL-99"}, false},
		{"duplicate entry", []string{"BL-04", "BL-07", "BL-07"}, false},
		{"not an unresolved observation", []string{"BL-04", "BL-07", "BL-05"}, false},
		{"null priorities", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				stdin, input := io.Pipe()
				stdout, output := io.Pipe()
				defer input.Close()
				defer stdout.Close()
				result := make(chan int, 1)
				var stderr bytes.Buffer
				go func() {
					defer output.Close()
					result <- cli.Run(t.Context(), []string{reviewLogicCommand, logicConsultArg}, stdin, output, &stderr)
				}()
				if _, err := io.WriteString(input, initial+"\n"); err != nil {
					t.Fatal(err)
				}
				reader := bufio.NewReader(stdout)
				request, err := reader.ReadBytes('\n')
				if err != nil {
					t.Fatal(err)
				}
				var fields struct {
					Kind        string         `json:"kind"`
					Observation jsontext.Value `json:"observation"`
					Allowed     []string       `json:"allowed_priorities"`
					Required    []string       `json:"required_priorities"`
				}
				if err := json.Unmarshal(request, &fields); err != nil || fields.Kind != logicRequestKind || !slices.Equal(fields.Required, []string{"BL-04", "BL-07"}) || slices.Contains(fields.Allowed, "BL-05") {
					t.Fatal("invalid consultation request", err)
				}
				if strings.Contains(string(request), "reservation-a") || strings.Contains(string(request), "staff-a") {
					t.Fatal("trace leaked")
				}
				proposal := encodeLogic(t, testLogicProposal{1, logicProposalKind, readID(t, string(request)), tc.priorities, "Review the contradictions and gather more evidence."})
				go func() { defer input.Close(); _, _ = io.WriteString(input, proposal+"\n") }()
				record, err := io.ReadAll(reader)
				if err != nil {
					t.Fatal(err)
				}
				code := <-result
				if tc.pass {
					var final struct {
						Kind        string         `json:"kind"`
						Status      string         `json:"status"`
						Observation jsontext.Value `json:"observation"`
					}
					if err := json.Unmarshal(record, &final); err != nil || code != 0 || final.Kind != logicRecordKind || final.Status != pendingKind || !bytes.Equal(final.Observation, fields.Observation) || stderr.Len() != 0 {
						t.Fatal("expected advisory record retaining observation", err, code)
					}
				} else if code != 1 || len(record) != 0 || stderr.Len() == 0 {
					t.Fatal("expected rejection", code)
				}
			})
		})
	}
}

func TestLogicConsultationRejectsBadInput(t *testing.T) {
	for _, raw := range []string{
		`{"version":1,"kind":"logic-input","bundle":{"version":1,"cases":null}}` + "\n",
		`{"version":1,"kind":"logic-input","bundle":{"version":1,"cases":[]}}`,
		`{"version":1,"kind":"logic-input","bundle":{"version":1,"cases":[]},"tool_call":{}}` + "\n",
	} {
		runRejected(t, []string{reviewLogicCommand, logicConsultArg}, raw)
	}
}
