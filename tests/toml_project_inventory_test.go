// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"strings"
	"testing"
)

const (
	pythonMeta = "pyproject"
	cargoMeta  = "cargo"
)

func TestPythonProjectDeclarations(t *testing.T) {
	const input = `[build-system]
requires = ["private-build>=1"]
build-backend = "private-build.backend"
[project]
name = "private-project"
dependencies = ["private-runtime @ https://example.invalid/pkg"]
dynamic = ["version"]
[project.optional-dependencies]
test = ["private-test", "private-other"]
[project.scripts]
private-utility = "private.module:run"
[project.gui-scripts]
private-ui = "private.module:main"
[project.entry-points.private]
entry = "private.module:main"
[dependency-groups]
dev = ["private-lint", {include-group = "test"}]
test = ["private-unit"]
[tool.private]
dependencies = ["must-not-count"]
`
	const expected = `{"version":1,"project_declared":true,"build_system_declared":true,"declared_build_requirements":1,"declared_dependencies":1,"declared_optional_groups":1,"declared_optional_dependencies":2,"declared_dependency_groups":2,"declared_group_dependencies":2,"declared_group_includes":1,"declared_dynamic_fields":1,"declared_tool_sections":1,"declared_scripts":1,"declared_gui_scripts":1,"declared_entry_point_groups":1}`
	args := []string{projectInventoryCommand, pythonMeta}
	if got := strings.TrimSpace(runOK(t, args, input)); got != expected {
		t.Fatal(got)
	}
	for _, bad := range []string{"[project]\ndependencies=1", "[project.optional-dependencies]\ntest=[1]", "[dependency-groups]\ntest=[{include-group=1}]", "[project]\ndependencies=[]\ndependencies=[]"} {
		runRejected(t, args, bad)
	}
}

func TestCargoProjectDeclarations(t *testing.T) {
	const input = `[package]
name = "private-crate"
[dependencies]
private = "1"
[dev-dependencies]
local = {path = "../private"}
[build-dependencies]
build = {version = "2"}
[workspace]
members = ["private/*"]
exclude = ["private/excluded"]
default-members = ["private/app"]
[workspace.dependencies]
shared = {git = "https://example.invalid/private"}
[target.'cfg(unix)'.dependencies]
unix = {workspace = true}
[target.'cfg(unix)'.dev-dependencies]
dev = "1"
[target.'cfg(windows)'.build-dependencies]
build = "1"
[features]
private = ["dep:private"]
[lib]
path = "private/lib.rs"
[package.metadata]
dependencies = ["must-not-count"]
`
	const expected = `{"version":1,"package_declared":true,"workspace_declared":true,"library_declared":true,"declared_dependencies":1,"declared_dev_dependencies":1,"declared_build_dependencies":1,"declared_workspace_dependencies":1,"declared_target_sections":2,"declared_target_dependencies":1,"declared_target_dev_dependencies":1,"declared_target_build_dependencies":1,"declared_features":1,"declared_workspace_members":1,"declared_workspace_exclusions":1,"declared_workspace_default_members":1}`
	args := []string{projectInventoryCommand, cargoMeta}
	if got := strings.TrimSpace(runOK(t, args, input)); got != expected {
		t.Fatal(got)
	}
	for _, bad := range []string{"dependencies=1", "[dependencies]\nprivate=false", "[workspace]\nmembers=[1]", "[target]\nunix=1", "[features]\na=[1]"} {
		runRejected(t, args, bad)
	}
}
