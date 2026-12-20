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
	composerManifestArgument = "composer"
	dotnetManifestArgument   = "dotnet-global"
	metadataRejected         = 1
)

func TestComposerProjectMetadata(t *testing.T) {
	args := []string{projectInventoryCommand, composerManifestArgument}
	const want = `{"version":1,"declared_package_type":"project","require":{"declarations":3,"declares_php":true,"extension_declarations":1},"require_dev":{"declarations":0,"declares_php":false,"extension_declarations":0},"autoload_kind_count":1,"declared_script_count":1,"explicit_plugin_policy":true,"declares_platform_override":true}`
	const first = `{"type":"project","config":{"allow-plugins":{"private/name":true},"platform":{"php":"8.4"}},"require":{"php":"^8","ext-mbstring":"*","private/package":"dev-private"},"require-dev":{},"autoload":{"psr-4":{"Example\\":"private/src/"}},"scripts":{"setup":"do not execute"}}`
	const second = `{"scripts":{"setup":"do not execute"},"autoload":{"psr-4":{"Example\\":"private/src/"}},"require-dev":{},"require":{"ext-mbstring":"*","private/package":"dev-private","php":"^8"},"type":"project","config":{"platform":{"php":"8.4"},"allow-plugins":{"private/name":true}}}`
	a := runOK(t, args, first)
	if strings.TrimSpace(a) != want || runOK(t, args, second) != a {
		t.Fatalf("unexpected or unstable report: %s", a)
	}
	if got := strings.TrimSpace(runOK(t, args, `{"type":"private-installer","repositories":[{"url":"https://private.invalid"}]}`)); got != `{"version":1}` {
		t.Fatalf("reported unknown or private text: %s", got)
	}
}

func TestDotnetProjectMetadata(t *testing.T) {
	args := []string{projectInventoryCommand, dotnetManifestArgument}
	const input = `{"sdk":{"version":"10.0.100-preview.1","rollForward":"latestFeature","allowPrerelease":false,"paths":["private/root","$host$"],"errorMessage":"private string"},"msbuild-sdks":{"private/build-sdk":"2.0.0"}}`
	const want = `{"version":1,"declared_sdk_version":"10.0.100-preview.1","declared_roll_forward":"latestFeature","allow_prerelease":false,"declared_sdk_search_paths":2,"declared_msbuild_sdk_count":1}`
	if got := strings.TrimSpace(runOK(t, args, input)); got != want {
		t.Fatalf("unexpected report: %s", got)
	}
	if got := strings.TrimSpace(runOK(t, args, `{"sdk":{"paths":[]},"msbuild-sdks":{}}`)); got != `{"version":1,"declared_sdk_search_paths":0,"declared_msbuild_sdk_count":0}` {
		t.Fatalf("explicit emptiness lost: %s", got)
	}
	if got := strings.TrimSpace(runOK(t, args, `{}`)); got != `{"version":1}` {
		t.Fatalf("reported undeclared fields: %s", got)
	}
}

func TestEcosystemProjectMetadataFailsAtomically(t *testing.T) {
	cases := []struct{ format, input string }{
		{composerManifestArgument, `{"require":[]}`},
		{composerManifestArgument, `{"require":{"php":15}}`},
		{composerManifestArgument, `{"config":{"allow-plugins":null}}`},
		{composerManifestArgument, `{"config":{"platform":false}}`},
		{composerManifestArgument, `{"ignored":{"x":1,"x":2}}`},
		{composerManifestArgument, `{"scripts":{}}{}`},
		{dotnetManifestArgument, `{"sdk":null}`},
		{dotnetManifestArgument, `{"sdk":{"version":"10.0"}}`},
		{dotnetManifestArgument, `{"sdk":{"version":"10.0.100","rollForward":"surprise"}}`},
		{dotnetManifestArgument, `{"sdk":{"allowPrerelease":null}}`},
		{dotnetManifestArgument, `{"sdk":{"paths":[null]}}`},
		{dotnetManifestArgument, `{"msbuild-sdks":{"example":null}}`},
		{dotnetManifestArgument, `{"sdk":{"version":"10.0.100","version":"11.0.100"}}`},
		{dotnetManifestArgument, "{\"x\":\"\xff\"}"},
		{dotnetManifestArgument, `{"ignored":"` + strings.Repeat("a", 512<<10) + `"}`},
	}
	for i, tc := range cases {
		var out, diagnostic bytes.Buffer
		code := cli.Run(t.Context(), []string{projectInventoryCommand, tc.format}, strings.NewReader(tc.input), &out, &diagnostic)
		if code != metadataRejected || out.Len() != 0 || diagnostic.Len() == 0 {
			t.Errorf("case %d: exit=%d stdout=%d stderr=%d", i, code, out.Len(), diagnostic.Len())
		}
	}
}
