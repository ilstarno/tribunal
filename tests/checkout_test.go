// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	reviewSource = `package sample
import (
 "crypto/tls"
 "crypto/rsa"
 "net/http"
)
var _ = tls.Config{InsecureSkipVerify: true}
var _ = http.Server{}
func newKey() { _, _ = rsa.GenerateKey(nil, 1024) }
`
	correctedSource = `package sample
import (
 "crypto/tls"
 "crypto/rsa"
 "net/http"
 "time"
)
var _ = tls.Config{}
var _ = http.Server{ReadHeaderTimeout: 5*time.Second}
func newKey() { _, _ = rsa.GenerateKey(nil, 2048) }
`
)

func TestCheckoutFindsAndClearsThreeIssues(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "src/z.go", "package example")
	writeFixture(t, root, "src/settings.go", reviewSource)
	writeFixture(t, root, "vendor/excluded.go", "not Go")
	writeFixture(t, root, "src/settings_test.go", "not Go")
	writeFixture(t, root, ".git/excluded.go", "not Go")
	actual := runOK(t, []string{"scan", root}, "")
	var d struct {
		Findings []struct {
			Rule string `json:"rule"`
			Path string `json:"path"`
		} `json:"findings"`
	}
	if err := json.Unmarshal([]byte(actual), &d); err != nil {
		t.Fatal(err)
	}
	var rules []string
	for _, f := range d.Findings {
		if f.Path != "src/settings.go" {
			t.Fatal(actual)
		}
		rules = append(rules, f.Rule)
	}
	if !slices.Equal(rules, []string{disabledTLS, "go.security.http-header-timeout-implicit", "go.security.rsa-key-below-2048"}) {
		t.Fatal(actual)
	}
	journal := filepath.Join(t.TempDir(), exampleName)
	report := runOK(t, []string{"verify", root, journal}, actual)
	if strings.Count(report, `"reference":"file-present"`) != 3 {
		t.Fatal(report)
	}
	if replay := runOK(t, []string{"replay"}, read(t, journal)); replay != report {
		t.Fatal(replay)
	}
	writeFixture(t, root, "src/settings.go", correctedSource)
	if now := runOK(t, []string{"scan", root}, ""); now != empty {
		t.Fatal(now)
	}
}

func TestCheckoutDoesNotReturnAPartialDocket(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "a.go", reviewSource)
	writeFixture(t, root, "z.go", "not Go")
	runRejected(t, []string{"scan", root}, "")
	writeFixture(t, root, "z.go", strings.Repeat(" ", (1<<20)+1))
	runRejected(t, []string{"scan", root}, "")
}

func TestCheckoutSkipsExternalSymlinks(t *testing.T) {
	root := t.TempDir()
	external := t.TempDir()
	writeFixture(t, external, "outside.go", reviewSource)
	if err := os.Symlink(filepath.Join(external, "outside.go"), filepath.Join(root, "alias.go")); err != nil {
		t.Skip(err)
	}
	if got := runOK(t, []string{"scan", root}, ""); got != empty {
		t.Fatal(got)
	}
}

func writeFixture(t *testing.T, root, name, contents string) {
	t.Helper()
	filename := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(filename), directoryPermissions); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filename, []byte(contents), testPermissions); err != nil {
		t.Fatal(err)
	}
}
