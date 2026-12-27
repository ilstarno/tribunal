// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"strings"
	"testing"
)

const (
	mavenMeta    = "maven-pom"
	msbuildMeta  = "msbuild"
	goModuleMeta = "go-mod"
)

func TestMavenProjectDeclarationInventory(t *testing.T) {
	const manifest = `<?xml version="1.0" encoding="UTF-8"?><project xmlns="http://maven.apache.org/POM/4.0.0" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:schemaLocation="https://private.example/schema"><modelVersion>4.0.0</modelVersion><parent><artifactId>private-parent</artifactId></parent><packaging>pom</packaging><modules><module>../private</module></modules><dependencies><dependency><artifactId>private-dependency</artifactId></dependency><dependency/></dependencies><dependencyManagement><dependencies><dependency/></dependencies></dependencyManagement><build><plugins><plugin><dependencies><dependency/></dependencies></plugin></plugins><pluginManagement><plugins><plugin/></plugins></pluginManagement></build><profiles><profile><dependencies><dependency/></dependencies></profile></profiles></project>`
	const expected = `{"version":1,"parent_declared":true,"packaging_declared":true,"declared_dependencies":2,"declared_managed_dependencies":1,"declared_modules":1,"declared_profiles":1,"declared_build_plugins":1,"declared_managed_plugins":1}`
	if got := strings.TrimSpace(runOK(t, []string{projectInventoryCommand, mavenMeta}, manifest)); got != expected {
		t.Fatalf("got %s", got)
	}
	const empty = `{"version":1,"parent_declared":false,"packaging_declared":false,"declared_dependencies":0,"declared_managed_dependencies":0,"declared_modules":0,"declared_profiles":0,"declared_build_plugins":0,"declared_managed_plugins":0}`
	if got := strings.TrimSpace(runOK(t, []string{projectInventoryCommand, mavenMeta}, `<project><properties><dependencies><dependency/></dependencies></properties></project>`)); got != empty {
		t.Fatalf("got %s", got)
	}
}

func TestMSBuildProjectDeclarationInventory(t *testing.T) {
	const manifest = `<Project Sdk="private-sdk"><PropertyGroup><TargetFramework>net10.0</TargetFramework><TargetFrameworks>net10.0;net9.0</TargetFrameworks></PropertyGroup><PropertyGroup Condition="private-condition"/><ItemGroup><PackageReference Include="private-package"/><PackageReference Update="private-other"/><ProjectReference Include="../private.csproj"/></ItemGroup><Import Project="private.props"/><ImportGroup><Import Project="private.targets"/></ImportGroup><Sdk Name="private-other-sdk"/><Target Name="private-target"><ItemGroup><PackageReference Include="not-top-level"/></ItemGroup></Target></Project>`
	const expected = `{"version":1,"root_sdk_declared":true,"declared_sdk_elements":1,"declared_property_groups":2,"declared_item_groups":1,"declared_framework_properties":2,"declared_package_references":2,"declared_project_references":1,"declared_imports":2,"declared_targets":1}`
	if got := strings.TrimSpace(runOK(t, []string{projectInventoryCommand, msbuildMeta}, manifest)); got != expected {
		t.Fatalf("got %s", got)
	}
	const legacy = `<Project xmlns="http://schemas.microsoft.com/developer/msbuild/2003"><PropertyGroup><TargetFrameworkVersion>v4.8</TargetFrameworkVersion></PropertyGroup></Project>`
	const wantLegacy = `{"version":1,"root_sdk_declared":false,"declared_sdk_elements":0,"declared_property_groups":1,"declared_item_groups":0,"declared_framework_properties":1,"declared_package_references":0,"declared_project_references":0,"declared_imports":0,"declared_targets":0}`
	if got := strings.TrimSpace(runOK(t, []string{projectInventoryCommand, msbuildMeta}, legacy)); got != wantLegacy {
		t.Fatalf("got %s", got)
	}
}

func TestBuildProjectXMLRejectsHostileOrAmbiguousInput(t *testing.T) {
	for _, target := range []struct{ format, root string }{{mavenMeta, "project"}, {msbuildMeta, "Project"}} {
		args := []string{projectInventoryCommand, target.format}
		open, close := "<"+target.root+">", "</"+target.root+">"
		for _, bad := range []string{
			`<wrong/>`, open + close + open + close, open + "<x>" + close,
			`<!DOCTYPE ` + target.root + ` [<!ENTITY external SYSTEM "file:///private">]>` + open + close,
			open + `<?unexpected x?>` + close, `<` + target.root + ` xmlns="urn:unexpected"/>`,
			open + `<foreign:element xmlns:foreign="urn:unexpected"/>` + close,
			`<` + target.root + ` a="x" a="y"/>`, open + strings.Repeat("<x>", 32) + strings.Repeat("</x>", 32) + close,
			open + strings.Repeat(" ", 512<<10) + close, open + "\xff" + close, open + close + "trailing",
		} {
			runRejected(t, args, bad)
		}
	}
}

func TestGoModuleProjectDeclarationInventory(t *testing.T) {
	const manifest = "module private.example/team/project\n\ngo 1.27.5\ntoolchain go1.27.5\nrequire (\nprivate.example/direct v1.2.3\nprivate.example/indirect v1.0.0 // indirect\n)\n"
	const expected = `{"version":1,"declared_go_version":"1.27.5","declared_toolchain":"go1.27.5","declared_direct_requirements":1,"declared_indirect_requirements":1}`
	args := []string{projectInventoryCommand, goModuleMeta}
	if got := strings.TrimSpace(runOK(t, args, manifest)); got != expected {
		t.Fatalf("got %s", got)
	}
	const empty = `{"version":1,"declared_direct_requirements":0,"declared_indirect_requirements":0}`
	if got := strings.TrimSpace(runOK(t, args, "module private.example/project\n")); got != empty {
		t.Fatalf("got %s", got)
	}
	for _, bad := range []string{"go 1.27\n", manifest + "replace private.example/direct => ../private\n", manifest + "go 1.27\n", manifest + strings.Repeat(" ", 512<<10)} {
		runRejected(t, args, bad)
	}
}

func TestBuildManifestFrameworkDeclarationsRemainLiteral(t *testing.T) {
	maven := runOK(t, []string{projectInventoryCommand, mavenMeta}, `<project><parent><groupId>org.springframework.boot</groupId></parent><dependencies><dependency><groupId>io.quarkus</groupId></dependency></dependencies></project>`)
	if !strings.Contains(maven, `"spring_boot_group_declared":true`) || !strings.Contains(maven, `"quarkus_group_declared":true`) {
		t.Fatalf("missing declarations: %s", maven)
	}
	maven = runOK(t, []string{projectInventoryCommand, mavenMeta}, `<project><groupId>org.springframework.boot</groupId><profiles><profile><dependencies><dependency><groupId>io.quarkus</groupId></dependency></dependencies></profile></profiles><dependencies><dependency><groupId>io.quarkus<other/>.platform</groupId></dependency></dependencies></project>`)
	if strings.Contains(maven, "spring_boot_group_declared") || strings.Contains(maven, "quarkus_group_declared") {
		t.Fatalf("inferred from nested or unrelated content: %s", maven)
	}
	web := runOK(t, []string{projectInventoryCommand, msbuildMeta}, `<Project Sdk="Microsoft.NET.Sdk.Web"/>`)
	if !strings.Contains(web, `"web_sdk_declared":true`) {
		t.Fatal(web)
	}
	web = runOK(t, []string{projectInventoryCommand, msbuildMeta}, `<Project Sdk="Microsoft.NET.Sdk.Web.Custom"/>`)
	if strings.Contains(web, "web_sdk_declared") {
		t.Fatal(web)
	}
	php := runOK(t, []string{projectInventoryCommand, "composer"}, `{"require":{"laravel/framework":"^12"},"require-dev":{"symfony/framework-bundle":"^7"}}`)
	if !strings.Contains(php, `"laravel_framework_declared":true`) || !strings.Contains(php, `"symfony_framework_bundle_declared":true`) {
		t.Fatal(php)
	}
	php = runOK(t, []string{projectInventoryCommand, "composer"}, `{"require":{"laravel/framework-extra":"*","symfony/console":"*"}}`)
	if strings.Contains(php, "framework_declared") || strings.Contains(php, "framework_bundle_declared") {
		t.Fatal(php)
	}
}
