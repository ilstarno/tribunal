// Project: Tribunal contributors
// Author: Indrit Zeqiri

package store

import (
	"strings"
	"testing"
)

func BenchmarkReplaySmallJournal(b *testing.B) {
	input, review := pairFixture(b, true)
	b.SetBytes(int64(len(input)))
	b.ReportAllocs()
	for b.Loop() {
		result, err := Replay(b.Context(), strings.NewReader(input))
		if err != nil || result.Review != review {
			b.Fatalf("replay failed: %v", err)
		}
	}
}

func BenchmarkReplaySmallJournalPair(b *testing.B) {
	baseline, first := pairFixture(b, true)
	current, second := pairFixture(b, true)
	input := baseline + pairDelimiter + current
	b.SetBytes(int64(len(input)))
	b.ReportAllocs()
	for b.Loop() {
		result, err := ReplayPair(b.Context(), strings.NewReader(input))
		if err != nil || result.Baseline.Review != first || result.Current.Review != second {
			b.Fatalf("pair replay failed: %v", err)
		}
	}
}

func BenchmarkReplayFragmentedJournal(b *testing.B) {
	const fragmentPadding = 64 << 10
	input, review := pairFixture(b, false)
	padding := strings.Repeat(" ", fragmentPadding)
	input = padding + strings.ReplaceAll(strings.TrimSuffix(input, pairDelimiter), pairDelimiter, pairDelimiter+padding) + pairDelimiter
	b.SetBytes(int64(len(input)))
	b.ReportAllocs()
	for b.Loop() {
		result, err := Replay(b.Context(), strings.NewReader(input))
		if err != nil || result.Review != review {
			b.Fatalf("fragmented replay failed: %v", err)
		}
	}
}
