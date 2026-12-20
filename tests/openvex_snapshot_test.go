// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const (
	inspectOpenVEXCommand = "inspect-openvex"
	vexEnvelope           = `{"@context":"https://openvex.dev/ns/v0.2.0","@id":"urn:example:private-document","author":"do not expose this author","timestamp":"2099-04-03T07:06:05-05:00","version":1,"statements":[`
	vexEnvelopeEnd        = `]}`
	vexStatementStart     = `{"vulnerability":{"name":"CVE-2099-0010"},"products":[{"@id":"pkg:generic/private-product"},{"@id":"pkg:generic/private-other-product"}],`
	vexAffected           = vexStatementStart + `"status":"affected","action_statement":"private action text"}`
	vexFixed              = vexStatementStart + `"status":"fixed"}`
	vexNotAffected        = vexStatementStart + `"status":"not_affected","impact_statement":"private impact text"}`
	vexJustified          = vexStatementStart + `"status":"not_affected","justification":"component_not_present"}`
	vexInvestigating      = vexStatementStart + `"status":"under_investigation"}`
	vexSingle             = vexEnvelope + vexAffected + vexEnvelopeEnd
	vexEmpty              = vexEnvelope + vexEnvelopeEnd
	vexCombined           = vexEnvelope + vexAffected + "," + vexFixed + "," + vexNotAffected + "," + vexJustified + "," + vexInvestigating + vexEnvelopeEnd
	vexAllReport          = `{"version":1,"format":"openvex-0.2.0","statement_count":5,"declared_status_counts":{"not_affected":2,"affected":1,"fixed":1,"under_investigation":1},"verification":"unverified"}`
)

func TestOpenVEXSnapshotCLI(t *testing.T) {
	args := []string{inspectOpenVEXCommand}
	out := runOK(t, args, vexCombined)
	if strings.TrimSpace(out) != vexAllReport || out != runOK(t, args, vexCombined) {
		t.Fatal(out)
	}
}

func TestOpenVEXSnapshotRejectsArgumentsBeforeReading(t *testing.T) {
	const usageExit = 2
	var stdout, stderr bytes.Buffer
	args := []string{inspectOpenVEXCommand, "https://example.invalid"}
	if code := cli.Run(t.Context(), args, blockedInput{}, &stdout, &stderr); code != usageExit || stdout.Len() != 0 || stderr.Len() == 0 {
		t.Fatalf("code %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
}

func TestOpenVEXSnapshotRefusesInvalidEvidence(t *testing.T) {
	args := []string{inspectOpenVEXCommand}
	cases := []struct{ name, original, old, new string }{
		{"other context", vexSingle, "ns/v0.2.0", "ns/v0.1.0"},
		{"inline context", vexSingle, `"https://openvex.dev/ns/v0.2.0"`, `{}`},
		{"null author", vexSingle, `"do not expose this author"`, `null`},
		{"relative document id", vexSingle, `"urn:example:private-document"`, `"nested/document"`},
		{"invalid timestamp", vexSingle, `"2099-04-03T07:06:05-05:00"`, `"2099-04-40"`},
		{"zero version", vexSingle, `"version":1`, `"version":0`},
		{"decimal version", vexSingle, `"version":1`, `"version":1.5`},
		{"missing statement list", vexSingle, `"statements":[` + vexAffected + `]`, `"extension":[]`},
		{"empty statement list", vexSingle, vexSingle, vexEmpty},
		{"action alias beside canonical", vexSingle, `"action_statement":"private action text"`, `"action_statement":"private action text","ActionStatement":"alternate"`},
		{"impact alias beside canonical", vexEnvelope + vexNotAffected + vexEnvelopeEnd, `"impact_statement":"private impact text"`, `"impact_statement":"private impact text","IMPACT_STATEMENT":"alternate"`},
		{"null statement list", vexSingle, `[` + vexAffected + `]`, `null`},
		{"unknown status", vexSingle, `"status":"affected"`, `"status":"confirmed"`},
		{"status alias", vexSingle, `"status":"affected"`, `"status":"affected","Status":"fixed"`},
		{"duplicate status", vexSingle, `"status":"affected"`, `"status":"affected","status":"fixed"`},
		{"null optional status field", vexSingle, `"private action text"`, `null`},
		{"missing action", vexSingle, `,"action_statement":"private action text"`, ""},
		{"missing product identity", vexSingle, `"@id":"pkg:generic/private-product"`, `"identifiers":{"purl":"pkg:generic/private-product"}`},
		{"empty product list", vexSingle, `[{"@id":"pkg:generic/private-product"},{"@id":"pkg:generic/private-other-product"}]`, `[]`},
		{"blank vulnerability", vexSingle, `"CVE-2099-0010"`, `"  "`},
		{"missing not affected explanation", vexEnvelope + vexNotAffected + vexEnvelopeEnd, `,"impact_statement":"private impact text"`, ""},
		{"unrecognized reason", vexEnvelope + vexJustified + vexEnvelopeEnd, "component_not_present", "unrecognized"},
		{"duplicate ignored field", vexSingle, `"version":1`, `"version":1,"ignored":{"v":0,"v":1}`},
		{"trailing input", vexSingle, vexSingle, vexSingle + `{}`},
		{"invalid utf8", vexSingle, "private action text", "\xff"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { runRejected(t, args, strings.Replace(tc.original, tc.old, tc.new, 1)) })
	}
}
