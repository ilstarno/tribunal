// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import "testing"

func TestPyPIEqualityKey(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{" v01.02RC-1 ", "1.2rc1"},
		{"1.2.0c1", "1.2rc1"},
		{"0!1.2.0.0", "1.2"},
		{"1!1.2", "1!1.2"},
		{"1.2-1", "1.2.post1"},
		{"1.2.0_R.001", "1.2.post1"},
		{"1.2.0.preview+Corp-001", "1.2rc0+corp.1"},
		{"1.2B.POST.DEV", "1.2b0.post0.dev0"},
		{"1.2+Corp.0abc", "1.2+corp.0abc"},
		{"2!000", "2!0"},
		{"1.2.*", ""},
		{"^1.2", ""},
		{"1.2+corp..1", ""},
		{"foo", ""},
		{"1.2+ß", ""},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, ok := PyPIVersion(tc.input)
			if got != tc.want || ok != (tc.want != "") {
				t.Fatalf("got %q and %v, want %q", got, ok, tc.want)
			}
		})
	}
}

func TestPyPINameNormalization(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"Example_..Pkg", "example-pkg"},
		{"EXAMPLE-PKG", "example-pkg"},
		{"foo", "foo"},
		{"_foo", ""},
		{"test.foo-", ""},
		{" test ", ""},
		{"test[feature]", ""},
		{"hellö", ""},
	} {
		got, ok := PyPIName(tc.input)
		if got != tc.want || ok != (tc.want != "") {
			t.Errorf("name %q: got %q and %v, want %q", tc.input, got, ok, tc.want)
		}
	}
}
