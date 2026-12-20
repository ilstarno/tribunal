// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const salesforceDXArgument = "salesforce-dx"

func TestSalesforceDXInventoryReportsOnlyDeclarations(t *testing.T) {
	const input = `{"name":"unreported-project","namespace":"","sfdcLoginUrl":"https://private.example","sourceApiVersion":"64.0","packageDirectories":[{"path":"./not-present/pkg","package":"Example Named Package","versionNumber":"64.0.0.NEXT","versionName":"unreported-version","default":true},{"path":"another-never-opened","default":false},{"path":"third-not-present","package":"Example Two","versionNumber":"1.2.1.8"}],"packageAliases":{"unreported-alias":"unreported-ID"}}`
	const reordered = `{"packageAliases":{"unreported-alias":"unreported-ID"},"packageDirectories":[{"default":true,"versionName":"unreported-version","versionNumber":"64.0.0.NEXT","package":"Example Named Package","path":"./not-present/pkg"},{"default":false,"path":"another-never-opened"},{"versionNumber":"1.2.1.8","package":"Example Two","path":"third-not-present"}],"sourceApiVersion":"64.0","sfdcLoginUrl":"https://private.example","namespace":"","name":"unreported-project"}`
	const expected = `{"version":1,"declared_source_api_version":"64.0","package_directories":[{"path":"./not-present/pkg","declared_default":true,"named_package":true,"declared_version":"64.0.0.NEXT"},{"path":"another-never-opened","declared_default":false},{"path":"third-not-present","named_package":true,"declared_version":"1.2.1.8"}]}`
	args := []string{projectInventoryCommand, salesforceDXArgument}
	output := runOK(t, args, input)
	if strings.TrimSpace(output) != expected || runOK(t, args, reordered) != output {
		t.Fatalf("unexpected inventory: %s", output)
	}
	const minimumInput = `{"packageDirectories":[{"path":"nowhere"}]}`
	const minimumOutput = `{"version":1,"package_directories":[{"path":"nowhere"}]}`
	if got := strings.TrimSpace(runOK(t, args, minimumInput)); got != minimumOutput {
		t.Fatalf("omitted declarations became inferred values: %s", got)
	}
}

func TestSalesforceDXInventoryRejectsUnsupportedManifest(t *testing.T) {
	const directoryPrefix = `{"packageDirectories":[`
	const directorySuffix = `]}`
	args := []string{projectInventoryCommand, salesforceDXArgument}
	for _, input := range []string{
		`{}`, `{"packageDirectories":null}`, directoryPrefix + directorySuffix,
		directoryPrefix + `null` + directorySuffix,
		directoryPrefix + `{"path":"app","default":null}` + directorySuffix,
		directoryPrefix + `{"path":"app","default":"true"}` + directorySuffix,
		directoryPrefix + `{"path":"app","default":true,"\u0064efault":false}` + directorySuffix,
		directoryPrefix + `{"path":null}` + directorySuffix,
		directoryPrefix + `{"path":"../app"}` + directorySuffix,
		directoryPrefix + `{"path":"/app"}` + directorySuffix,
		directoryPrefix + `{"path":"C:app"}` + directorySuffix,
		directoryPrefix + `{"path":"app\\child"}` + directorySuffix,
		directoryPrefix + `{"path":"app","default":true},{"path":"./app"}` + directorySuffix,
		directoryPrefix + `{"path":"app"},{"path":"other"}` + directorySuffix,
		directoryPrefix + `{"path":"app","default":true},{"path":"other","default":true}` + directorySuffix,
		directoryPrefix + `{"path":"app","package":"First"}` + directorySuffix,
		directoryPrefix + `{"path":"app","package":null,"versionNumber":"1.0.0.NEXT"}` + directorySuffix,
		directoryPrefix + `{"path":"app","versionNumber":"1.0.0.NEXT"}` + directorySuffix,
		directoryPrefix + `{"path":"app","package":"First","versionNumber":"1.0.0.LATEST"}` + directorySuffix,
		directoryPrefix + `{"path":"app","dependencies":[]}` + directorySuffix,
		`{"packageDirectories":[{"path":"app"}],"sourceApiVersion":null}`,
		`{"packageDirectories":[{"path":"app"}],"sourceApiVersion":64.0}`,
		`{"packageDirectories":[{"path":"app"}],"packageAliases":{"x":null}}`,
		`{"packageDirectories":[{"path":"app"}],"plugins":{}}`,
		`{"packageDirectories":[{"path":"app"}],"sfdcLoginUrl":"` + strings.Repeat("x", 512<<10) + `"}`,
		"{\"packageDirectories\":[{\"path\":\"\xff\"}]}",
		directoryPrefix + `{"path":"app"}` + directorySuffix + "{}",
	} {
		runRejected(t, args, input)
	}
}

func TestSalesforceDXInventoryArgumentAndCapability(t *testing.T) {
	const usageExit = 2
	var out, diagnostic bytes.Buffer
	args := []string{projectInventoryCommand, salesforceDXArgument, "extra"}
	if code := cli.Run(t.Context(), args, blockedInput{}, &out, &diagnostic); code != usageExit || out.Len() != 0 {
		t.Fatalf("extra argument: exit %d, stdout %q", code, out.String())
	}
	const capability = `{"name":"project-inventory","arguments":["manifest_format"],"stdin":"project_manifest_json","stdout":"project_inventory_json","writes":[]}`
	if report := runOK(t, []string{"capabilities"}, ""); !strings.Contains(report, capability) {
		t.Fatal("missing project manifest capability")
	}
}
