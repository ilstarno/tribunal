// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
	"strings"
	"testing"
)

func TestSQLSyntaxReport(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source string
		status string
	}{
		{"select", "SELECT 'private-value', 42;\nSELECT 7;", "parsed"},
		{"create", "CREATE TABLE example (id INTEGER PRIMARY KEY, name TEXT);", "parsed"},
		{"join", "SELECT a.id FROM a INNER JOIN b ON a.id=b.id;", "parsed"},
		{"postgres-cast-not-validated-by-generic-grammar", "SELECT 1::integer;", "recovered"},
		{"missing", "SELECT a::int,\n-- x\n", "recovered"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const grammarID = "generic-sql"
			raw := runOK(t, []string{inspectSQLCommand}, tc.source)
			var report struct {
				Grammar string `json:"grammar"`
				Status  string `json:"syntax_status"`
				Nodes   int    `json:"syntax_nodes"`
				Errors  int    `json:"error_nodes"`
				Missing int    `json:"missing_nodes"`
			}
			if err := json.Unmarshal([]byte(raw), &report); err != nil {
				t.Fatal(err)
			}
			if report.Grammar != grammarID || report.Status != tc.status || report.Nodes == 0 || strings.Contains(raw, "private-value") {
				t.Fatal(raw)
			}
			if tc.status == "recovered" && report.Errors+report.Missing == 0 {
				t.Fatal("missing recovery evidence")
			}
			if raw != runOK(t, []string{inspectSQLCommand}, tc.source) {
				t.Fatal("nondeterministic report")
			}
		})
	}
	for _, input := range []string{"\xff", strings.Repeat(" ", 512<<10+1)} {
		runRejected(t, []string{inspectSQLCommand}, input)
	}
}
