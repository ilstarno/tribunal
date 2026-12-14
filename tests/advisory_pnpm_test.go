// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"path/filepath"
	"strings"
	"testing"
)

const (
	pnpmManifestFormat = "pnpm"
	pnpmLockFilename   = "pnpm-lock.yaml"
	pnpmLockFixture    = `lockfileVersion: '9.0'

settings:
  autoInstallPeers: true
  excludeLinksFromLockfile: false

importers:
  .:
    dependencies:
      '@demo/lib':
        specifier: ^1.2.0
        version: 1.2.3

packages:
  '@demo/lib@1.2.3':
    resolution: {integrity: sha512-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA==}

snapshots:
  '@demo/lib@1.2.3': {}
`
	pnpmDeclared         = "specifier: ^1.2.0"
	pnpmAlias            = "specifier: npm:foreign@^1.2.0"
	pnpmLocked           = "version: 1.2.3"
	pnpmWorkspace        = "version: link:../sibling"
	pnpmIntegrity        = "integrity: sha512-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=="
	pnpmAlternateTarball = "tarball: 'https://example.invalid/other.tgz'"
)

func TestPNPMAdvisoriesUseLockedPackage(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, pnpmLockFilename)
	writeFixture(t, root, pnpmLockFilename, pnpmLockFixture)
	args := []string{advisoryCommand, pnpmManifestFormat, path}
	report := runOK(t, args, npmFixtureAdvisory)
	if report != runOK(t, args, npmFixtureAdvisory) ||
		!strings.Contains(report, `"name":"@demo/lib","version":"1.2.3"`) ||
		!strings.Contains(report, `"evidence":"resolved"`) ||
		!strings.Contains(report, `"id":"EXAMPLE-1"`) {
		t.Fatal(report)
	}
	semverReport := runOK(t, []string{advisoryCommand, rangeOption, pnpmManifestFormat, path}, npmFixtureAdvisory)
	if !strings.Contains(semverReport, `"semver-range"`) {
		t.Fatal(semverReport)
	}
}

func TestPNPMAdvisoriesRejectUnsupportedLayout(t *testing.T) {
	root := t.TempDir()
	for _, changed := range []string{
		strings.Replace(pnpmLockFixture, pnpmDeclared, pnpmAlias, 1),
		strings.Replace(pnpmLockFixture, pnpmLocked, pnpmWorkspace, 1),
		strings.Replace(pnpmLockFixture, pnpmIntegrity, pnpmAlternateTarball, 1),
		pnpmLockFixture + "\n---\nlockfileVersion: '9.0'\n",
	} {
		writeFixture(t, root, pnpmLockFilename, changed)
		runRejected(t, []string{advisoryCommand, pnpmManifestFormat, filepath.Join(root, pnpmLockFilename)}, npmFixtureAdvisory)
	}
}
