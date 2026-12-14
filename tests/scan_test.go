// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"path/filepath"
	"strings"
	"testing"
)

const (
	sourcePath  = "client.go"
	disabledTLS = "go.security.tls-verification-disabled"
	sample      = `package client
import transport "crypto/tls"

type Config struct { InsecureSkipVerify bool }
var _ = Config{InsecureSkipVerify: true}
var _ = transport.Config{InsecureSkipVerify: false}
func shadowed() {
 true := false
 _ = transport.Config{InsecureSkipVerify: true}
}
func configured() {
 //line forged.go:912
 _ = transport.Config{InsecureSkipVerify: true}
}
`
)

func TestGoReviewDocket(t *testing.T) {
	got := runOK(t, []string{"scan-go", sourcePath}, sample)
	if strings.Count(got, disabledTLS) != 1 || !strings.Contains(got, `"line":13`) || strings.Contains(got, "forged.go") {
		t.Fatal(got)
	}
	report := runOK(t, []string{"verify", t.TempDir(), filepath.Join(t.TempDir(), exampleName)}, got)
	if !strings.Contains(report, `"verdict":"unverified"`) || !strings.Contains(report, `"reference":"file-unavailable"`) {
		t.Fatal(report)
	}
	fixed := strings.Replace(sample, "//line forged.go:912\n _ = transport.Config{InsecureSkipVerify: true}", "_ = transport.Config{}", 1)
	if got := runOK(t, []string{"scan-go", sourcePath}, fixed); got != empty {
		t.Fatal(got)
	}
}

func TestGoRejectsInvalidInputs(t *testing.T) {
	runRejected(t, []string{"scan-go", "../" + sourcePath}, sample)
	runRejected(t, []string{"scan-go", sourcePath}, "package")
	runRejected(t, []string{"scan-go", sourcePath}, strings.Repeat(" ", 1<<20)+sample)
}
