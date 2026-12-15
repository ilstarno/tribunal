// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import "testing"

const (
	portableGoldenJournal = "testdata/portable-replay.ndjson"
	portableGoldenReport  = "testdata/portable-replay.md"
)

func TestPortableMarkdownReplayMatchesGoldenBytes(t *testing.T) {
	input := read(t, portableGoldenJournal)
	want := read(t, portableGoldenReport)
	got := runOK(t, []string{replayMarkdownCommand}, input)
	if got != want {
		t.Fatalf("Markdown replay differs from the shared fixture:\n got %q\nwant %q", got, want)
	}
}
