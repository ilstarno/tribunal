// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import "testing"

func TestNuGetVersionIdentity(t *testing.T) {
	for _, test := range []struct {
		input string
		want  string
	}{
		{"1", "1.0.0"},
		{"0001.002", "1.2.0"},
		{"1.2.3.0-BETA.2+Build.000", "1.2.3-beta.2"},
		{"1.2.3.4-BETA", "1.2.3.4-beta"},
		{"[1.2.3,)", ""},
		{"1.2.3-beta.01", ""},
		{"1.2.3-beta..1", ""},
		{"1.2.3+", ""},
		{"1.2.3.4.0", ""},
		{"2147483648.2.3", ""},
		{"", ""},
	} {
		t.Run(test.input, func(t *testing.T) {
			got, ok := NuGetVersion(test.input)
			if got != test.want || ok != (test.want != "") {
				t.Fatalf("got %q, %t; want %q", got, ok, test.want)
			}
		})
	}
}
