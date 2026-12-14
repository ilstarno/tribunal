// Project: Tribunal contributors
// Author: Indrit Zeqiri

package deps

import (
	"errors"
	"io"
	"strconv"
	"strings"
	"testing"
)

func TestReadComposerInventory(t *testing.T) {
	const input = `{
		"packages":[
			{"name":"sample/zeta","version":"v2.6.1","source":{"type":"git"},"require":{"php":"^8.1"}},
			{"name":"sample/alpha","version":"1.0.0","dist":{"type":"zip","url":"https://example.invalid/alpha.zip"}}
		],
		"packages-dev":[{"name":"sample/helpers","version":"3.1.2"}],
		"aliases":[],"platform":{"php":"^8.1"},"platform-dev":{"ext-json":"*"},
		"plugin-api-version":"2.6.0","content-hash":"synthetic"
	}`
	rows, err := ReadComposer(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	want := []Dependency{
		{Ecosystem: Packagist, Name: "sample/helpers", Version: "3.1.2", Locator: "packages-dev/sample/helpers", Evidence: Resolved},
		{Ecosystem: Packagist, Name: "sample/alpha", Version: "1.0.0", Locator: "packages/sample/alpha", Evidence: Resolved},
		{Ecosystem: Packagist, Name: "sample/zeta", Version: "v2.6.1", Locator: "packages/sample/zeta", Evidence: Resolved},
	}
	if len(rows) != len(want) {
		t.Fatalf("got %d rows; want %d", len(rows), len(want))
	}
	for i := range want {
		if rows[i] != want[i] {
			t.Errorf("row %d = %+v; want %+v", i, rows[i], want[i])
		}
	}
}

func TestReadComposerRejectsInvalidOrUnsupportedInventory(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  error
	}{
		{"duplicate key", `{"packages":[],"packages":[],"packages-dev":[]}`, ErrComposerInvalid},
		{"duplicate name", `{"packages":[{"name":"x/y","version":"1.2.3"}],"packages-dev":[{"name":"x/y","version":"1.2.3"}]}`, ErrComposerInvalid},
		{"duplicate row field", `{"packages":[{"name":"x/y","version":"1.2.3","version":"2.0.0"}],"packages-dev":[]}`, ErrComposerInvalid},
		{"trailing object", `{"packages":[],"packages-dev":[]}{}`, ErrComposerInvalid},
		{"upper-case name", `{"packages":[{"name":"X/Y","version":"1.2.3"}],"packages-dev":[]}`, ErrComposerInvalid},
		{"not an array", `{"packages":[],"packages-dev":{}}`, ErrComposerInvalid},
		{"null row", `{"packages":[null],"packages-dev":[]}`, ErrComposerInvalid},
		{"unexpected utf-8", "{\"packages\":[],\"packages-dev\":[],\"comment\":\"\xff\"}", ErrComposerInvalid},
		{"version constraint", `{"packages":[{"name":"x/y","version":"^1.2.3"}],"packages-dev":[]}`, ErrComposerUnsupported},
		{"aliases", `{"packages":[],"packages-dev":[],"aliases":[{"package":"sample/tool","version":"dev-main","alias":"1.1"}]}`, ErrComposerUnsupported},
		{"alias wrong kind", `{"packages":[],"packages-dev":[],"aliases":{}}`, ErrComposerInvalid},
		{"branch", `{"packages":[{"name":"x/y","version":"dev-main"}],"packages-dev":[]}`, ErrComposerUnsupported},
		{"path package", `{"packages":[{"name":"x/y","version":"1.2.3","dist":{"type":"path"}}],"packages-dev":[]}`, ErrComposerUnsupported},
		{"unavailable dev inventory", `{"packages":[],"packages-dev":null}`, ErrComposerUnsupported},
		{"missing dev inventory", `{"packages":[]}`, ErrComposerUnsupported},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := ReadComposer(strings.NewReader(tc.input))
			if rows != nil || !errors.Is(err, tc.want) {
				t.Fatalf("got %+v, %v; want no rows and %v", rows, err, tc.want)
			}
		})
	}
}

func TestReadComposerEnforcesBounds(t *testing.T) {
	bytes := io.MultiReader(strings.NewReader(`{"packages":[],"packages-dev":[]}`), strings.NewReader(strings.Repeat(" ", composerMaxBytes)))
	if rows, err := ReadComposer(bytes); rows != nil || !errors.Is(err, ErrComposerLimit) {
		t.Fatalf("oversized byte input yielded %+v, %v", rows, err)
	}
	var raw strings.Builder
	raw.WriteString(`{"packages":[`)
	for i := range composerMaxRows + 1 {
		if i != 0 {
			raw.WriteByte(',')
		}
		raw.WriteString(`{"name":"sample/pkg`)
		raw.WriteString(strconv.Itoa(i))
		raw.WriteString(`","version":"1.0.0"}`)
	}
	raw.WriteString(`],"packages-dev":[]}`)
	if rows, err := ReadComposer(strings.NewReader(raw.String())); rows != nil || !errors.Is(err, ErrComposerLimit) {
		t.Fatalf("oversized row inventory yielded %d rows, %v", len(rows), err)
	}
}
