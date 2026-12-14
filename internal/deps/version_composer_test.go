// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import "testing"

func TestComposerVersionStableIdentity(t *testing.T) {
	for _, test := range []struct{ input, want string }{
		{"v1.02", "1.2.0.0"},
		{"1.2.0.0", "1.2.0.0"},
		{"V1.2.0.1", "1.2.0.1"},
		{"2024.6.11", "2024.6.11.0"},
		{"1.2.0-rc.1", ""},
		{"1.2.0+patch", ""},
		{"dev-main", ""},
		{"1.2.0.0.0", ""},
		{"1.2..0", ""},
		{"20260101", ""},
	} {
		got, ok := ComposerVersion(test.input)
		if got != test.want || ok != (test.want != "") {
			t.Errorf("got %q and %t for %q; want %q", got, ok, test.input, test.want)
		}
	}
}
