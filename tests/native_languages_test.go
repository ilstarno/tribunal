// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"strings"
	"testing"
)

const (
	rustInvalidTrust = `fn client() {
    reqwest::blocking::ClientBuilder::new().danger_accept_invalid_certs(/* reviewed */ true);
}
`
	rustStrictTrust = `fn client() {
    reqwest::Client::builder().danger_accept_invalid_certs(false);
    other::Client::builder().danger_accept_invalid_certs(true);
    let label = "reqwest::Client::builder().danger_accept_invalid_certs(true)";
}
`
	cUnboundedRead = `#include <stdio.h>
void read_line(char *buffer) { gets(buffer); }
`
	cBoundedRead = `#include <stdio.h>
void read_line(char *buffer) { fgets(buffer, 80, stdin); }
/* gets(buffer); */
`
	cppUnboundedRead = `#include <cstdio>
void read_line(char *buffer) { std::gets(buffer); }
`
	cppBoundedRead = `#include <cstdio>
void read_line(char *buffer) {
    std::fgets(buffer, 80, stdin);
    tokenizer::gets(buffer);
    const char *label = "std::gets(buffer)";
}
`
)

func TestNativeLanguageDefensiveChecks(t *testing.T) {
	cases := []struct{ path, original, corrected, rule string }{
		{"client.rs", rustInvalidTrust, rustStrictTrust, "rust.security.reqwest-certificate-verification-disabled"},
		{"reader.c", cUnboundedRead, cBoundedRead, "c.security.unbounded-gets"},
		{"reader.cpp", cppUnboundedRead, cppBoundedRead, "cpp.security.unbounded-gets"},
	}
	for _, fixture := range cases {
		t.Run(fixture.path, func(t *testing.T) {
			root := t.TempDir()
			writeFixture(t, root, fixture.path, fixture.original)
			args := []string{"scan", root}
			got := runOK(t, args, "")
			want := `"rule":"` + fixture.rule + `","path":"` + fixture.path + `","line":2`
			if !strings.Contains(got, want) {
				t.Fatalf("missing %s in %s", want, got)
			}
			writeFixture(t, root, fixture.path, fixture.corrected)
			if got := runOK(t, args, ""); got != empty {
				t.Fatalf("fixed source still reported: %s", got)
			}
		})
	}
}
