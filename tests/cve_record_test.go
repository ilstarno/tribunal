// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"strings"
	"testing"
)

const (
	inspectCVERecordCommand = "inspect-cve-record"
	cveFixtureID            = "CVE-2099-0010"
	cveOtherID              = "CVE-2099-0011"
	cveRecordType           = `"dataType":"CVE_RECORD"`
	cveVersionPatch         = `"dataVersion":"5.2.0"`
	cveVersionMinor         = `"dataVersion":"5.2"`
	cveMetaID               = `"cveId":"` + cveFixtureID + `"`
	cveAssigner             = `"assignerOrgId":"0ABC0000-1111-4222-8333-444444444444"`
	cveStatePublished       = `"state":"PUBLISHED"`
	cveStateRejected        = `"state":"REJECTED"`
	cveSerial               = `"serial":2`
	cveIgnored              = `,"containers":{"cna":{"title":"private data not included","transformer":{"unicode":"東京"}}}`
	cvePublishedInput       = `{` + cveRecordType + `,` + cveVersionPatch + `,"cveMetadata":{` + cveMetaID + `,` + cveAssigner + `,` + cveStatePublished + `,` + cveSerial + `}` + cveIgnored + `}`
	cvePublishedReport      = `{"version":1,"data_version":"5.2.0","cve_id":"` + cveFixtureID + `","declared_state":"PUBLISHED","serial":2,"verification":"unverified"}`
	cveRejectedReport       = `{"version":1,"data_version":"5.2","cve_id":"` + cveFixtureID + `","declared_state":"REJECTED","verification":"unverified"}`
)

func TestCVERecordSnapshotCLI(t *testing.T) {
	args := []string{inspectCVERecordCommand, cveFixtureID}
	rejected := strings.Replace(cvePublishedInput, cveStatePublished, cveStateRejected, 1)
	rejected = strings.Replace(rejected, cveVersionPatch, cveVersionMinor, 1)
	rejected = strings.Replace(rejected, ","+cveSerial, "", 1)
	for _, tc := range []struct{ name, input, want string }{
		{"published", cvePublishedInput, cvePublishedReport},
		{"rejected without serial", rejected, cveRejectedReport},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report := runOK(t, args, tc.input)
			if strings.TrimSpace(report) != tc.want || report != runOK(t, args, tc.input) {
				t.Fatal(report)
			}
		})
	}
}

func TestCVERecordSnapshotRejectsInvalidEvidence(t *testing.T) {
	args := []string{inspectCVERecordCommand, cveFixtureID}
	cases := []struct{ name, from, to string }{
		{"different record type", cveRecordType, `"dataType":"OSV"`},
		{"missing record type", cveRecordType + ",", ""},
		{"null version", cveVersionPatch, `"dataVersion":null`},
		{"other version", cveVersionPatch, `"dataVersion":"5.3.0"`},
		{"mis-cased as well as canonical", cveVersionPatch, cveVersionPatch + `,"data_version":"5.1"`},
		{"duplicate record type", cveRecordType, cveRecordType + "," + cveRecordType},
		{"ID mismatch", cveFixtureID, cveOtherID},
		{"ID case alias", cveMetaID, cveMetaID + `,"CVEID":"` + cveOtherID + `"`},
		{"ID wrong type", cveMetaID, `"cveId":9`},
		{"state reserved", cveStatePublished, `"state":"RESERVED"`},
		{"state lower case", cveStatePublished, `"state":"published"`},
		{"state alias", cveStatePublished, `"_STATE":"PUBLISHED"`},
		{"missing assigner", cveAssigner + ",", ""},
		{"invalid assigner", cveAssigner, `"assignerOrgId":"abc"`},
		{"wrong UUID version", cveAssigner, `"assignerOrgId":"0ABC0000-1111-7222-8333-444444444444"`},
		{"null assigner", cveAssigner, `"assignerOrgId":null`},
		{"missing containers", cveIgnored, ""},
		{"null containers", cveIgnored, `,"containers":null`},
		{"missing CNA", cveIgnored, `,"containers":{}`},
		{"null CNA", cveIgnored, `,"containers":{"cna":null}`},
		{"CNA alias", cveIgnored, `,"containers":{"CNA":{},"cna":{}}`},
		{"missing state", cveStatePublished + ",", ""},
		{"null state", cveStatePublished, `"state":null`},
		{"zero serial", cveSerial, `"serial":0`},
		{"negative serial", cveSerial, `"serial":-1`},
		{"string serial", cveSerial, `"serial":"2"`},
		{"fraction serial", cveSerial, `"serial":2.5`},
		{"null serial", cveSerial, `"serial":null`},
		{"serial overflow", cveSerial, `"serial":18446744073709551616`},
		{"trailing document", cvePublishedInput, cvePublishedInput + `{}`},
		{"duplicate ignored member", `"unicode":"東京"`, `"unicode":"東京","unicode":"東京"`},
		{"invalid UTF-8 ignored member", "東京", "\xff"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runRejected(t, args, strings.Replace(cvePublishedInput, tc.from, tc.to, 1))
		})
	}
	for _, id := range []string{"", "cve-2099-0010", "CVE-2099-001", "CVE-2099-" + strings.Repeat("9", 20), "CVE-2099-0010\n"} {
		runRejected(t, []string{inspectCVERecordCommand, id}, cvePublishedInput)
	}
}
