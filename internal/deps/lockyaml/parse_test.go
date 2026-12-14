// Project: Tribunal contributors
// Author: Indrit Zeqiri

package lockyaml

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestTypedProjection(t *testing.T) {
	const fixture = "top: {empty: '', list: [one, 'two'], object: {name: \"example\"}} # metadata\n"
	root, err := Parse([]byte(fixture))
	if err != nil || root.Kind() != Mapping {
		t.Fatalf("parse kind %v, error %v", root.Kind(), err)
	}
	top := root.Field("top")
	empty, ok := top.Field("empty").Text()
	if !ok || empty != "" || top.Field("none").Kind() != Missing || top.FieldCount() != 3 {
		t.Fatal("empty, absent and mapped entries are not distinct")
	}
	list := top.Field("list")
	if list.Kind() != Sequence {
		t.Fatalf("list kind %v", list.Kind())
	}
	var values []string
	for item := range list.Items() {
		text, ok := item.Text()
		if !ok {
			t.Fatalf("item kind %v", item.Kind())
		}
		values = append(values, text)
	}
	if !slices.Equal(values, []string{"one", "two"}) {
		t.Fatalf("list values %q", values)
	}
	name, ok := top.Field("object").Field("name").Text()
	if !ok || name != "example" {
		t.Fatalf("name %q present %t", name, ok)
	}
}

func TestProjectionRejectsUnsupportedYAMLAndBounds(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  error
	}{
		{"plain: one\n'plain': two\n", ErrSyntax},
		{"data: &a one\nnext: *a\n", ErrSyntax},
		{"data: !!str one\n", ErrSyntax},
		{"data: one\n---\ndata: two\n", ErrSyntax},
		{"data: \x00\n", ErrSyntax},
		{"data: " + strings.Repeat("a", maxScalarBytes+1) + "\n", ErrLimit},
	} {
		value, err := Parse([]byte(tc.input))
		if !errors.Is(err, tc.want) || value.Kind() != Missing {
			t.Fatalf("fixture %q: kind %v with error %v; want %v", tc.input, value.Kind(), err, tc.want)
		}
	}
}

func TestProjectionRejectsIncompleteFlow(t *testing.T) {
	value, err := Parse([]byte("data: [one, two\n"))
	if value.Kind() != Missing || (!errors.Is(err, ErrSyntax) && !errors.Is(err, ErrLimit)) {
		t.Fatalf("kind %v with error %v; want rejected flow", value.Kind(), err)
	}
}
