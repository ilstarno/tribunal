// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const projectInventoryCommand = "project-inventory"
const npmInventoryArgument = "npm"

func TestProjectInventoryDeclarationEvidence(t *testing.T) {
	const manifest = `{"scripts":{"prepare":"do not run"},"type":"module","dependencies":{"react":"^19.0.0","unrelated":"npm:react@latest","@angular/core":"~21.0.0"},"devDependencies":{"react":"latest"},"peerDependencies":{"react":"https://credentials@example.com/example.tgz"},"optionalDependencies":{"react":"file:../react","react-dom":"latest"}}`
	const reordered = `{"optionalDependencies":{"react-dom":"latest","react":"file:../react"},"peerDependencies":{"react":"https://credentials@example.com/example.tgz"},"devDependencies":{"react":"latest"},"dependencies":{"@angular/core":"~21.0.0","react":"^19.0.0","unrelated":"npm:react@latest"},"type":"module","scripts":{"prepare":"do not run"}}`
	const expected = `{"version":1,"declared_js_module_format":"esm","framework_declarations":[{"package":"@angular/core","section":"dependencies"},{"package":"react","section":"dependencies"},{"package":"react","section":"devDependencies"}]}`
	args := []string{projectInventoryCommand, npmInventoryArgument}
	first := runOK(t, args, manifest)
	if strings.TrimSpace(first) != expected {
		t.Fatalf("inventory = %s, want %s", first, expected)
	}
	if second := runOK(t, args, reordered); second != first {
		t.Fatal("reordered keys changed output bytes")
	}
	const extraSections = `{"version":1,"declared_js_module_format":"commonjs","framework_declarations":[{"package":"react","section":"optionalDependencies"},{"package":"@angular/core","section":"peerDependencies"}]}`
	if got := strings.TrimSpace(runOK(t, args, `{"type":"commonjs","optionalDependencies":{"react":"^19"},"peerDependencies":{"@angular/core":"^21"}}`)); got != extraSections {
		t.Fatalf("optional and peer declaration inventory: %s", got)
	}
	const empty = `{"version":1,"declared_js_module_format":"unspecified","framework_declarations":[]}`
	if got := strings.TrimSpace(runOK(t, args, `{"type":"other","overrides":{"react":"latest"},"name":"react"}`)); got != empty {
		t.Fatalf("inventory inferred from unrelated attributes: %s", got)
	}
	const replacements = `{"dependencies":{"react":"npm:another@1","@angular/core":"workspace:*"},"optionalDependencies":{"react":"git+https://example.com/a","@angular/core":"package.tgz"}}`
	if got := strings.TrimSpace(runOK(t, args, replacements)); got != empty {
		t.Fatalf("inventory accepted replacement declarations: %s", got)
	}
}

func TestProjectInventoryRejectsMalformedInputWithoutOutput(t *testing.T) {
	const rejectedExit = 1
	args := []string{projectInventoryCommand, npmInventoryArgument}
	cases := []string{
		`null`, `[]`, `{}{}`, `{"type":null}`, `{"dependencies":null}`,
		`{"dependencies":{"react":false}}`, `{"type": "module", "type": "commonjs"}`,
		`{"unrelated":{"name": "x", "\u006eame": "y"}}`,
		"{\"name\":\"\xff\"}",
		`{"unrelated":` + strings.Repeat("[", 32) + "0" + strings.Repeat("]", 32) + "}",
		`{"unrelated":"` + strings.Repeat("a", 512<<10) + `"}`,
	}
	for i, input := range cases {
		var out, diagnostic bytes.Buffer
		if code := cli.Run(t.Context(), args, strings.NewReader(input), &out, &diagnostic); code != rejectedExit || out.Len() != 0 || diagnostic.Len() == 0 {
			t.Errorf("case %d: exit %d, stdout %d bytes, stderr %q", i, code, out.Len(), diagnostic.String())
		}
	}
}

func TestProjectInventoryInvalidArgumentsDoNotRead(t *testing.T) {
	const usageExit = 2
	for _, args := range [][]string{
		{projectInventoryCommand}, {projectInventoryCommand, "unknown"}, {projectInventoryCommand, npmInventoryArgument, "extra"},
	} {
		var out, diagnostic bytes.Buffer
		if code := cli.Run(t.Context(), args, blockedInput{}, &out, &diagnostic); code != usageExit || out.Len() != 0 {
			t.Errorf("invalid arguments %v: exit %d, stdout %q", args, code, out.String())
		}
	}
}
