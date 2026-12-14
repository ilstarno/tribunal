// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
	"slices"
	"testing"
)

const abapNativeSQLSample = `REPORT z_security_review.
* EXEC SQL.
WRITE 'note: ''EXEC SQL.'' '.
WRITE |{ |nested. EXEC SQL.| } more. EXEC SQL.|.
" EXEC SQL.
EXEC SQLX.
PREFIX_EXEC SQL.
other EXEC SQL.
Write EXEC SQL.
 exec " a comment between keywords
 sql .
 SELECT code. EXEC SQL.
 ENDEXEC.
 ExEc SqL.
 SELECT code.
 ENDEXEC.
`

const abapNoNativeSQLSample = `REPORT z_security_review.
* EXEC SQL.
WRITE 'literal. EXEC SQL.'.
WRITE |text. EXEC SQL.|.
EXEC SQLX.
`

func TestABAPNativeSQLReview(t *testing.T) {
	const (
		path = "src/sample.prog.abap"
		rule = "abap.security.native-sql-review"
	)
	root := t.TempDir()
	writeFixture(t, root, path, abapNativeSQLSample)
	got := runOK(t, []string{"scan", root}, "")
	var docket struct {
		Findings []struct {
			Rule string `json:"rule"`
			Path string `json:"path"`
			Line int    `json:"line"`
		} `json:"findings"`
	}
	if err := json.Unmarshal([]byte(got), &docket); err != nil {
		t.Fatal(err)
	}
	var lines []int
	for _, found := range docket.Findings {
		if found.Path != path || found.Rule != rule {
			t.Fatal(got)
		}
		lines = append(lines, found.Line)
	}
	if !slices.Equal(lines, []int{10, 14}) {
		t.Fatal(got)
	}
	writeFixture(t, root, path, abapNoNativeSQLSample)
	if corrected := runOK(t, []string{"scan", root}, ""); corrected != empty {
		t.Fatal(corrected)
	}
}

func TestABAPUnterminatedInputFailsClosed(t *testing.T) {
	root := t.TempDir()
	for _, source := range []string{"WRITE 'unterminated", "WRITE |unterminated", "EXEC SQL.\nSELECT code\n"} {
		writeFixture(t, root, "broken.abap", source)
		runRejected(t, []string{"scan", root}, "")
	}
}
