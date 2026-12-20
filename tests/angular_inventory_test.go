// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"strconv"
	"strings"
	"testing"
)

const angularInventoryArgument = "angular"

func TestAngularInventoryReportsWorkspaceCoordinatesOnly(t *testing.T) {
	const workspace = `{"version":1,"$schema":"https://private.example","newProjectRoot":"/never-read","projects":{"portal":{"root":"","projectType":"application","sourceRoot":"src","architect":{"build":{"builder":"ignore:builder","options":{"secrets":"private-options"}}}},"@example/shared":{"root":"not-present/shared","projectType":"library","sourceRoot":""},"other":{"root":"not-present/other","projectType":"library"}}}`
	const reordered = `{"projects":{"other":{"projectType":"library","root":"not-present/other"},"portal":{"sourceRoot":"src","projectType":"application","root":""},"@example/shared":{"sourceRoot":"","projectType":"library","root":"not-present/shared"}},"version":1}`
	const expected = `{"version":1,"projects":[{"name":"@example/shared","project_type":"library","root":"not-present/shared","source_root":""},{"name":"other","project_type":"library","root":"not-present/other"},{"name":"portal","project_type":"application","root":"","source_root":"src"}]}`
	args := []string{projectInventoryCommand, angularInventoryArgument}
	first := runOK(t, args, workspace)
	if strings.TrimSpace(first) != expected || runOK(t, args, reordered) != first {
		t.Fatalf("unexpected workspace report: %s", first)
	}
	const emptyReport = `{"version":1,"projects":[]}`
	for _, noProjects := range []string{`{"version":1}`, `{"version":1,"projects":{}}`} {
		if got := strings.TrimSpace(runOK(t, args, noProjects)); got != emptyReport {
			t.Fatalf("empty workspace report: %s", got)
		}
	}
}

func TestAngularInventoryRejectsInvalidWorkspaceWithoutOutput(t *testing.T) {
	const header = `{"version":1,"projects":{"app":`
	const footer = `}}`
	const library = `{"root":"","projectType":"library"}`
	args := []string{projectInventoryCommand, angularInventoryArgument}
	cases := []string{
		`{}`, `{"version":null}`, `{"version":"1"}`, `{"version":2}`, `{"version":1,"projects":null}`,
		`{"version":1,"projects":[]}`, `{"version":1,"projects":{"../app":` + library + `}}`,
		`{"version":1,"projects":{"App":` + library + `,"\u0041pp":` + library + `}}`,
		header + `null` + footer,
		header + `{"projectType":"library"}` + footer,
		header + `{"projectType":"library","root":null}` + footer,
		header + `{"projectType":null,"root":""}` + footer,
		header + `{"projectType":"server","root":""}` + footer,
		header + `{"projectType":"library","root":"../app"}` + footer,
		header + `{"projectType":"library","root":"/app"}` + footer,
		header + `{"projectType":"library","root":"C:app"}` + footer,
		header + `{"projectType":"library","root":"app\\nested"}` + footer,
		header + `{"projectType":"library","root":"app\u202e"}` + footer,
		header + `{"projectType":"library","root":"","sourceRoot":null}` + footer,
		header + `{"projectType":"library","root":"","sourceRoot":"../src"}` + footer,
		header + `{"projectType":"library","root":"","architect":{"id":1,"\u0069d":2}}` + footer,
		header + library + footer + "{}",
		"{\"version\":1,\"ignored\":\"\xff\"}",
		`{"version":1,"ignored":` + strings.Repeat("[", 32) + "0" + strings.Repeat("]", 32) + "}",
		`{"version":1,"ignored":"` + strings.Repeat("x", 512<<10) + `"}`,
	}
	for _, input := range cases {
		runRejected(t, args, input)
	}
	const overProjectLimit = 129
	rows := make([]string, 0, overProjectLimit)
	for i := range overProjectLimit {
		rows = append(rows, `"app`+strconv.Itoa(i)+`":`+library)
	}
	runRejected(t, args, `{"version":1,"projects":{`+strings.Join(rows, ",")+`}}`)
}
