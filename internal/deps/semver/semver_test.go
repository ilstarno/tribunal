// Project: Tribunal contributors
// Author: Indrit Zeqiri

package semver

import (
	"strings"
	"testing"
)

func TestParseBoundsAndSyntax(t *testing.T) {
	for _, input := range []string{
		"0.0.0", "1.2.3", "1.2.3-alpha.0", "1.2.3-01a", "1.2.3+001.B",
		strings.Repeat("9", maxVersionBytes-4) + ".0.0",
	} {
		if _, ok := Parse(input); !ok {
			t.Errorf("rejected %q", input)
		}
	}
	for _, input := range []string{
		"", "v1.2.3", "1.2", "1.2.3.4", "01.2.3", "1.02.3", "1.2.03",
		"1.2.3-00", "1.2.3-01", "1.2.3-", "1.2.3+", "1.2.3-rc..1",
		"1.2.3-α", "1.2.3+foo+bar", "1.2.3+foo.", "1.2.3+foo_bar",
		"1.2.3 ", " 1.2.3", "1.2.3\x00",
		strings.Repeat("9", maxVersionBytes-3) + ".0.0",
	} {
		if _, ok := Parse(input); ok {
			t.Errorf("accepted %q", input)
		}
	}
}

func TestComparePrecedence(t *testing.T) {
	ordered := []string{
		"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta",
		"1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-rc.1", "1.0.0",
		"1.0.1", "1.1.0", "2.0.0", "99999999999999999999.0.0", "100000000000000000000.0.0",
	}
	for i, first := range ordered {
		a := mustVersion(t, first)
		if Compare(a, a) != 0 {
			t.Fatalf("%q not equal to itself", first)
		}
		for _, second := range ordered[i+1:] {
			b := mustVersion(t, second)
			if Compare(a, b) != -1 || Compare(b, a) != 1 {
				t.Errorf("%q did not sort before %q", first, second)
			}
		}
	}
	if Compare(mustVersion(t, "1.0.0+001"), mustVersion(t, "1.0.0+002")) != 0 {
		t.Fatal("build metadata changed precedence")
	}
	if Compare(mustVersion(t, "1.0.0-99999999999999999999"), mustVersion(t, "1.0.0-100000000000000000000")) != -1 {
		t.Fatal("large prerelease identifiers sorted incorrectly")
	}
}

func FuzzCompare(f *testing.F) {
	f.Add("1.0.0-beta.2", "1.0.0-beta.11", "1.0.0")
	f.Add("1.0.0+one", "1.0.0+two", "1.0.0")
	f.Add("1.0.0", "1.0.0", "invalid")
	f.Fuzz(func(t *testing.T, x, y, z string) {
		a, okA := Parse(x)
		b, okB := Parse(y)
		c, okC := Parse(z)
		if !okA || !okB || !okC {
			return
		}
		ab, bc, ac := Compare(a, b), Compare(b, c), Compare(a, c)
		if Compare(a, a) != 0 || ab != -Compare(b, a) || ab <= 0 && bc <= 0 && ac > 0 {
			t.Fatal("comparison is not a consistent ordering")
		}
	})
}

func mustVersion(t *testing.T, input string) Version {
	t.Helper()
	v, ok := Parse(input)
	if !ok {
		t.Fatalf("rejected %q", input)
	}
	return v
}
