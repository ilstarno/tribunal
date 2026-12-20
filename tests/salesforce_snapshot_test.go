// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"strings"
	"testing"
)

const (
	sfPermissionSetCommand = "check-sf-permission-set-modify-all-data"
	sfExpectedID           = "0PS000000000001GAA"
	sfOtherID              = "0PS000000000002GAA"
	sfControl              = "salesforce-permission-set-modify-all-data-disabled"
	sfSource               = "salesforce-permission-set-query-snapshot"
	sfDefaultReport        = `{"version":1,"control":"` + sfControl + `","source":"` + sfSource + `","status":"satisfied"}`
	sfViolationReport      = `{"version":1,"control":"` + sfControl + `","source":"` + sfSource + `","status":"violation"}`
	sfPermissionSetRow     = `{"attributes":{"type":"PermissionSet","url":"/services/data/v65.0/sobjects/PermissionSet/` + sfExpectedID + `"},"Id":"` + sfExpectedID + `","PermissionsModifyAllData":false}`
	sfPayload              = `{"status":0,"result":{"totalSize":1,"done":true,"records":[` + sfPermissionSetRow + `]},"warnings":[]}`
	sfPermission           = `"PermissionsModifyAllData":false`
)

func TestSalesforcePermissionSetSnapshotCLI(t *testing.T) {
	args := []string{sfPermissionSetCommand, sfExpectedID}
	cases := []struct{ name, input, want string }{
		{"not granted", sfPayload, sfDefaultReport},
		{"granted", strings.Replace(sfPayload, sfPermission, `"PermissionsModifyAllData":true`, 1), sfViolationReport},
		{"benign extensions", strings.Replace(sfPayload, `"status":0`, `"extra":{"detail":"DO NOT EXPORT"},"status":0`, 1), sfDefaultReport},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out := runOK(t, args, tc.input)
			if strings.TrimSpace(out) != tc.want {
				t.Fatal(out)
			}
		})
	}
}

func TestSalesforcePermissionSetSnapshotRefusesInvalidEvidence(t *testing.T) {
	args := []string{sfPermissionSetCommand, sfExpectedID}
	cases := []struct{ name, from, to string }{
		{"query failure", `"status":0`, `"status":1`},
		{"missing status", `"status":0,`, ""},
		{"invalid status", `"status":0`, `"status":null`},
		{"null boolean", sfPermission, `"PermissionsModifyAllData":null`},
		{"text boolean", sfPermission, `"PermissionsModifyAllData":"false"`},
		{"missing boolean", "," + sfPermission, ""},
		{"missing required metadata", `"type":"PermissionSet",`, ""},
		{"mis-cased instead", sfPermission, `"permissionsModifyAllData":false`},
		{"mis-cased alongside", sfPermission, sfPermission + `,"permissions_modify_all_data":true`},
		{"mis-cased scope", `"Id":"` + sfExpectedID + `"`, `"Id":"` + sfExpectedID + `","ID":"` + sfOtherID + `"`},
		{"duplicate key", sfPermission, sfPermission + `,"PermissionsModifyAllData":true`},
		{"duplicate ignored key", sfPermission, sfPermission + `,"ignored":{"key":true,"key":false}`},
		{"wrong ID", `"Id":"` + sfExpectedID + `"`, `"Id":"` + sfOtherID + `"`},
		{"mismatched type", `"type":"PermissionSet"`, `"type":"Profile"`},
		{"incomplete results", `"done":true`, `"done":false`},
		{"missing done", `"done":true,`, ""},
		{"multiple reported", `"totalSize":1`, `"totalSize":2`},
		{"missing total size", `"totalSize":1,`, ""},
		{"zero rows", sfPermissionSetRow, ""},
		{"multiple rows", sfPermissionSetRow, sfPermissionSetRow + "," + sfPermissionSetRow},
		{"continuation", `"done":true`, `"done":true,"nextRecordsUrl":null`},
		{"trailing object", sfPayload, sfPayload + "{}"},
		{"invalid utf8", `"warnings":[]`, `"warnings":["` + "\xff" + `"]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runRejected(t, args, strings.Replace(sfPayload, tc.from, tc.to, 1))
		})
	}
	for _, id := range []string{"", "0PS000000000001", "0ps000000000001GAA", "0PS000000000001AAA", "0PS00000000000!GAA"} {
		runRejected(t, []string{sfPermissionSetCommand, id}, sfPayload)
	}
}
