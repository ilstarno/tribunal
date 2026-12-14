// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"errors"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/scan/ignore"
)

const gitIgnoreFixture = `# root policy
/root.go
cache/
foo/bar
**/generated/*.go
tree/**/secret
separate/**
*.log
!keep.log
\#notice
\!literal
space\` + " " + `
escaped\*
unit[0-9].go
unit[!a-z].go
`

func TestRootIgnorePolicy(t *testing.T) {
	p, err := ignore.Read(strings.NewReader(gitIgnoreFixture), strings.NewReader("keep.log\n!/root.go\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path string
		dir  bool
		want bool
	}{
		{"root.go", false, false}, {"nested/root.go", false, false},
		{"nested/cache", true, true}, {"nested/cache", false, false},
		{"foo/bar", false, true}, {"other/foo/bar", false, false},
		{"generated/a.go", false, true}, {"a/generated/a.go", false, true},
		{"a/generated/child/a.go", false, false},
		{"tree/secret", false, true}, {"tree/a/b/secret", false, true},
		{"separate", true, false}, {"separate/a/b", false, true},
		{"a/file.log", false, true}, {"keep.log", false, true},
		{"#notice", false, true}, {"!literal", false, true},
		{"space ", false, true}, {"space", false, false},
		{"escaped*", false, true}, {"escapedXYZ", false, false},
		{"unit4.go", false, true}, {"unitX.go", false, true}, {"unitz.go", false, false},
	} {
		if got := p.Excludes(tc.path, tc.dir); got != tc.want {
			t.Errorf("%s directory=%t: got %t, want %t", tc.path, tc.dir, got, tc.want)
		}
	}
}

func TestIgnoreRejectsMalformedWithoutPartialPolicy(t *testing.T) {
	for _, raw := range []string{"!", "[abc", "[[:digit:]]", "[.-0]", "dangling\\", "a\\/b", "a\x00b"} {
		p, err := ignore.Read(strings.NewReader("keep.go"), strings.NewReader(raw))
		if !errors.Is(err, ignore.ErrPattern) || p.Excludes("keep.go", false) {
			t.Errorf("%q: %v", raw, err)
		}
	}
}

func TestIgnoreBounds(t *testing.T) {
	limits := []string{strings.Repeat("a", 1025), strings.Repeat("a\n", 257), strings.Repeat("#", 65537)}
	for _, raw := range limits {
		if _, err := ignore.Read(nil, strings.NewReader(raw)); !errors.Is(err, ignore.ErrLimit) {
			t.Fatal(err)
		}
	}
}

func TestIgnoreUsesGitByteWildcards(t *testing.T) {
	p, err := ignore.Read(strings.NewReader("\xef\xbb\xbf?\nexplicit-é\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Excludes("a", false) || p.Excludes("é", false) || !p.Excludes("explicit-é", false) {
		t.Fatal("wrong match for non-ASCII path")
	}
}
