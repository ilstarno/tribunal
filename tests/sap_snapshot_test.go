// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"strings"
	"testing"
)

const (
	sapBetaCommand   = "check-sap-btp-subaccount-beta-features"
	sapGlobalID      = "aaaaaaaa-0000-1234-8000-000000000001"
	sapSubID         = "bbbbbbbb-0000-1234-8000-000000000002"
	sapOtherSubID    = "cccccccc-0000-1234-8000-000000000003"
	sapOtherGlobalID = "dddddddd-0000-1234-8000-000000000004"
	sapPrivateName   = "not-for-the-report"
	sapBetaDisabled  = `"betaEnabled":false`
	sapBetaEnabled   = `"betaEnabled":true`
	sapRow           = `{"guid":"` + sapSubID + `","globalAccountGUID":"` + sapGlobalID + `",` + sapBetaDisabled + `,"state":"OK","displayName":"` + sapPrivateName + `","usedForProduction":"UNSET"}`
	sapDocument      = `{"value":[` + sapRow + `]}`
	sapSatisfied     = `{"version":1,"control":"sap-btp-subaccount-beta-features-disabled","source":"sap-btp-subaccounts-cli-snapshot","status":"satisfied"}`
	sapViolation     = `{"version":1,"control":"sap-btp-subaccount-beta-features-disabled","source":"sap-btp-subaccounts-cli-snapshot","status":"violation"}`
)

func TestSAPBTPSubaccountBetaSnapshotCLI(t *testing.T) {
	args := []string{sapBetaCommand, sapGlobalID, sapSubID}
	other := strings.Replace(sapRow, sapSubID, sapOtherSubID, 1)
	other = strings.Replace(other, sapBetaDisabled, sapBetaEnabled, 1)
	cases := []struct{ name, input, want string }{
		{"disabled", sapDocument, sapSatisfied},
		{"enabled", strings.Replace(sapDocument, sapBetaDisabled, sapBetaEnabled, 1), sapViolation},
		{"select one among siblings", strings.Replace(sapDocument, sapRow, other+","+sapRow, 1), sapSatisfied},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if out := strings.TrimSpace(runOK(t, args, tc.input)); out != tc.want {
				t.Fatalf("unexpected report: %q", out)
			}
		})
	}
}

func TestSAPBTPSubaccountBetaSnapshotRefusesInvalidEvidence(t *testing.T) {
	args := []string{sapBetaCommand, sapGlobalID, sapSubID}
	cases := []struct{ name, from, to string }{
		{"wrong envelope", sapDocument, sapRow},
		{"no rows", sapRow, ""},
		{"null rows", `[` + sapRow + `]`, "null"},
		{"ambiguous row", sapRow, sapRow + "," + sapRow},
		{"different global", sapGlobalID, sapOtherGlobalID},
		{"different subaccount", sapSubID, sapOtherSubID},
		{"missing scoped account", `"globalAccountGUID":"` + sapGlobalID + `",`, ""},
		{"null scope", `"guid":"` + sapSubID + `"`, `"guid":null`},
		{"noncanonical id", sapSubID, strings.ToUpper(sapSubID)},
		{"null beta", sapBetaDisabled, `"betaEnabled":null`},
		{"text beta", sapBetaDisabled, `"betaEnabled":"false"`},
		{"missing beta", sapBetaDisabled + ",", ""},
		{"pending row", `"state":"OK"`, `"state":"PROCESSING"`},
		{"no state", `"state":"OK",`, ""},
		{"alias field", sapBetaDisabled, sapBetaDisabled + `,"beta_enabled":true`},
		{"duplicate id key", `"guid":"` + sapSubID + `"`, `"guid":"` + sapSubID + `","guid":"` + sapSubID + `"`},
		{"duplicate ignored key", `"usedForProduction":"UNSET"`, `"usedForProduction":{"duplicate":1,"duplicate":2}`},
		{"partial envelope", `"value":`, `"@odata.nextLink":null,"value":`},
		{"trailing value", sapDocument, sapDocument + `{}`},
		{"invalid utf8", sapPrivateName, "\xff"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { runRejected(t, args, strings.Replace(sapDocument, tc.from, tc.to, 1)) })
	}
	for _, id := range []string{"", strings.ToUpper(sapGlobalID), "00000000-0000-0000-0000-000000000000", sapSubID} {
		runRejected(t, []string{sapBetaCommand, id, sapSubID}, sapDocument)
	}
}
