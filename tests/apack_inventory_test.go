// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const (
	apackArgument = "apack"
	apackXMLStart = `<?xml version="1.0" encoding="utf-8"?><sap:abap xmlns:sap="http://www.sap.com/abapxml" version="1.0"><sap:values><DATA>`
	apackXMLEnd   = `</DATA></sap:values></sap:abap>`
	apackProject  = `<GROUP_ID>example.org/team</GROUP_ID><ARTIFACT_ID>project</ARTIFACT_ID><VERSION>0.2</VERSION><REPOSITORY_TYPE>abapGit</REPOSITORY_TYPE><GIT_URL>https://secret@example.org/project</GIT_URL>`
	apackRows     = `<DEPENDENCIES><item><GROUP_ID>example.org</GROUP_ID><ARTIFACT_ID>zeta</ARTIFACT_ID><GIT_URL>https://secret@example.org/zeta</GIT_URL><TARGET_PACKAGE>private</TARGET_PACKAGE></item><item><GROUP_ID>example.org</GROUP_ID><ARTIFACT_ID>alpha</ARTIFACT_ID><VERSION>1.0.3</VERSION></item></DEPENDENCIES>`
)

func TestAPACKInventory(t *testing.T) {
	const expected = `{"version":1,"project":{"group_id":"example.org/team","artifact_id":"project","declared_version":"0.2"},"dependencies":[{"group_id":"example.org","artifact_id":"alpha","declared_version":"1.0.3"},{"group_id":"example.org","artifact_id":"zeta"}]}`
	args := []string{projectInventoryCommand, apackArgument}
	plain := apackXMLStart + apackProject + apackRows + apackXMLEnd
	bomAndOtherPrefix := "\ufeff" + strings.ReplaceAll(strings.ReplaceAll(plain, "sap:", "other:"), "xmlns:sap=", "xmlns:other=")
	first := runOK(t, args, plain)
	if strings.TrimSpace(first) != expected || runOK(t, args, bomAndOtherPrefix) != first {
		t.Fatalf("inventory did not match the declaration contract: %s", first)
	}
	if got := runOK(t, args, apackXMLStart+apackProject+apackXMLEnd); !strings.Contains(got, `"dependencies":[]`) {
		t.Fatalf("empty dependency inventory: %s", got)
	}
}

func TestAPACKInventoryRejectsMalformedInput(t *testing.T) {
	const rejectedExit = 1
	body := apackXMLStart + apackProject + apackRows + apackXMLEnd
	var excessRows strings.Builder
	for index := range 257 {
		fmt.Fprintf(&excessRows, `<item><GROUP_ID>example.org</GROUP_ID><ARTIFACT_ID>artifact-%d</ARTIFACT_ID></item>`, index)
	}
	cases := []string{
		body + body,
		apackXMLStart + apackProject + "<DEPENDENCIES>" + excessRows.String() + "</DEPENDENCIES>" + apackXMLEnd,
		strings.Replace(body, ">abapGit<", ">unknown<", 1),
		strings.Replace(body, `encoding="utf-8"`, `encoding="utf-16"`, 1),
		strings.Replace(body, `xmlns:sap="http://www.sap.com/abapxml"`, `xmlns="http://www.sap.com/abapxml"`, 1),
		body + `<?after rejected?>`,
		body + "<!--\xff-->",
		strings.Repeat(" ", 512<<10) + body,
		strings.Replace(body, "<DATA>", "<!DOCTYPE DATA><DATA>", 1),
		strings.Replace(body, `xmlns:sap="http://www.sap.com/abapxml"`, `xmlns:unbound="http://www.sap.com/abapxml"`, 1),
		strings.Replace(body, `xmlns:sap="http://www.sap.com/abapxml"`, `xmlns:sap="http://www.sap.com/abapxml" xmlns:sap="http://www.sap.com/abapxml"`, 1),
		strings.Replace(body, "<DATA>", `<DATA xmlns="urn:unexpected">`, 1),
		strings.Replace(body, "</DATA>", "fail</DATA>", 1),
		strings.Replace(body, "</DATA>", "<UNKNOWN/></DATA>", 1),
		strings.Replace(body, "</DATA>", "<VERSION>0.2</VERSION></DATA>", 1),
		strings.Replace(body, ">zeta<", ">alpha<", 1),
		strings.Replace(body, ">example.org/team<", ">../unsafe<", 1),
		strings.Replace(body, "</item>", "</DATA>", 1),
	}
	args := []string{projectInventoryCommand, apackArgument}
	for i, input := range cases {
		var out, stderr bytes.Buffer
		if code := cli.Run(t.Context(), args, strings.NewReader(input), &out, &stderr); code != rejectedExit || out.Len() != 0 || stderr.Len() == 0 {
			t.Errorf("case %d: exit %d, stdout %d bytes, stderr %q", i, code, out.Len(), stderr.String())
		}
	}
}
