// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tomltree

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/document"
)

func TestLoad(t *testing.T) {
	const body = `title = "example"
["root.part"]
literal = 'value'
list = ["a", "b",]
inline = { a.b = true }
[[root.items]]
key = 7
[[root.items]]
key = 8
`
	tree, err := Load(t.Context(), strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	root, err := tree.Table("root.part")
	if err != nil || root["literal"] != "value" {
		t.Fatal("quoted key or literal not preserved")
	}
	if count, err := root.StringCount("list"); count != 2 || err != nil {
		t.Fatal(count, err)
	}
	if _, err := root.Table("list"); !errors.Is(err, ErrDocument) {
		t.Fatal("array accepted as table")
	}
}

func TestRejectInvalidDocument(t *testing.T) {
	for _, input := range []string{
		"key=1\nkey=2", "a.b=1\n[a]\nb=2", "key=[", "key=\"\xff\"",
		"key=" + strings.Repeat("[", document.MaxDepth+1) + "0" + strings.Repeat("]", document.MaxDepth+1),
		strings.Repeat("a.", document.MaxDepth+1) + "a=1",
		strings.Repeat(" ", document.MaxBytes+1),
		"key=[" + strings.Repeat("1,", maxNodes) + "1]",
	} {
		got, err := Load(t.Context(), strings.NewReader(input))
		if !errors.Is(err, ErrDocument) || got != nil {
			t.Fatal("invalid document accepted or partial tree returned", err)
		}
	}
}

func TestCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if tree, err := Load(ctx, strings.NewReader("key=1")); tree != nil || !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation ignored")
	}
}

func FuzzLoadTOML(f *testing.F) {
	for _, seed := range []string{"key=1", "key=1\nkey=2", "[project]\ndependencies=['a']", "[[array]]\nvalue=1", "key={ a.b=[1,2] }"} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, body []byte) {
		_, _ = Load(t.Context(), bytes.NewReader(body))
	})
}
