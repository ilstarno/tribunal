// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"
)

const javaReviewSample = `final class Digest {
  Object old() throws Exception {
    return java.security.MessageDigest.getInstance("md5");
  }
  Object provider(java.security.Provider provider) throws Exception {
    return java.security.MessageDigest.getInstance("SHA1", provider);
  }
  Object lookalike() {
    return custom.security.MessageDigest.getInstance("MD5");
  }
  String note = "java.security.MessageDigest.getInstance";
}
`

const kotlinReviewSample = `fun old() = java.security.MessageDigest.getInstance("SHA-1")
fun provider(p: java.security.Provider) =
    java.security.MessageDigest.getInstance("MD5", p)
fun lookalike() = custom.security.MessageDigest.getInstance("MD5")
fun dynamic(s: String) = java.security.MessageDigest.getInstance("$s")
val text = "java.security.MessageDigest.getInstance"
`

func TestJVMDigestReview(t *testing.T) {
	for _, fixture := range [...]struct {
		path   string
		source string
		fixed  string
		rule   string
		lines  []int
	}{
		{
			"Digest.java", javaReviewSample,
			strings.NewReplacer(`"md5"`, `"SHA-256"`, `"SHA1"`, `"SHA-256"`).Replace(javaReviewSample),
			"java.security.weak-message-digest", []int{3, 6},
		},
		{
			"digest.kt", kotlinReviewSample,
			strings.NewReplacer(`"SHA-1"`, `"SHA-256"`, `("MD5", p)`, `("SHA-256", p)`).Replace(kotlinReviewSample),
			"kotlin.security.weak-message-digest", []int{1, 3},
		},
	} {
		t.Run(fixture.path, func(t *testing.T) {
			root := t.TempDir()
			writeFixture(t, root, fixture.path, fixture.source)
			got := runOK(t, []string{"scan", root}, "")
			var docket struct {
				Findings []struct {
					Rule string `json:"rule"`
					Path string `json:"path"`
					Line int    `json:"line"`
				} `json:"findings"`
			}
			if err := json.Unmarshal([]byte(got), &docket); err != nil {
				t.Fatal(err)
			}
			var lines []int
			for _, found := range docket.Findings {
				if found.Path != fixture.path || found.Rule != fixture.rule {
					t.Fatal(got)
				}
				lines = append(lines, found.Line)
			}
			if !slices.Equal(lines, fixture.lines) {
				t.Fatal(got)
			}
			writeFixture(t, root, fixture.path, fixture.fixed)
			if corrected := runOK(t, []string{"scan", root}, ""); corrected != empty {
				t.Fatal(corrected)
			}
		})
	}
}
