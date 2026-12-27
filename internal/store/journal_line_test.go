// Project: Tribunal contributors
// Author: Indrit Zeqiri

package store

import (
	"bufio"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestJournalLineBounds(t *testing.T) {
	for _, tc := range []struct {
		name       string
		size       int
		terminated bool
		want       error
	}{
		{name: "small", size: 20, terminated: true},
		{name: "buffer boundary", size: journalBufferBytes, terminated: true},
		{name: "fragmented", size: journalBufferBytes + 1, terminated: true},
		{name: "exact limit", size: maxCheckpoint, terminated: true},
		{name: "oversized", size: maxCheckpoint + 1, terminated: true, want: bufio.ErrBufferFull},
		{name: "unterminated limit", size: maxCheckpoint, want: bufio.ErrBufferFull},
		{name: "partial eof", size: journalBufferBytes + 1, want: io.EOF},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.Repeat("x", tc.size)
			if tc.terminated {
				input = input[:len(input)-1] + string(newline)
			}
			line, err := newJournalLineReader(strings.NewReader(input)).readLine(t.Context())
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			if !errors.Is(err, bufio.ErrBufferFull) && string(line) != input {
				t.Fatal("line bytes changed")
			}
			if cap(line) > maxCheckpoint {
				t.Fatal("line capacity exceeded bound")
			}
		})
	}
}

func TestReplayFragmentedLegacyJournal(t *testing.T) {
	input, review := pairFixture(t, false)
	padding := strings.Repeat(" ", journalBufferBytes)
	padded := padding + strings.ReplaceAll(strings.TrimSuffix(input, pairDelimiter), pairDelimiter, pairDelimiter+padding) + pairDelimiter
	result, err := Replay(t.Context(), strings.NewReader(padded))
	if err != nil || result.Review != review {
		t.Fatalf("fragmented replay failed: %v", err)
	}
	pair, err := ReplayPair(t.Context(), strings.NewReader(padded+pairDelimiter+input))
	if err != nil || pair.Baseline.Review != review || pair.Current.Review != review {
		t.Fatalf("fragmented pair replay failed: %v", err)
	}
}

func TestJournalLinePreservesFragmentReaderFailure(t *testing.T) {
	failure := errors.New("reader failed")
	input := io.MultiReader(strings.NewReader(strings.Repeat("x", journalBufferBytes)), pairErrorReader{err: failure})
	if _, err := newJournalLineReader(input).readLine(t.Context()); !errors.Is(err, failure) {
		t.Fatalf("lost reader failure: %v", err)
	}
}

func TestJournalLineCancellationBetweenFragments(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	reader := cancelReader{source: strings.NewReader(strings.Repeat("x", journalBufferBytes*2)), cancel: cancel}
	if _, err := newJournalLineReader(reader).readLine(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

type cancelReader struct {
	source io.Reader
	cancel context.CancelFunc
}

func (r cancelReader) Read(p []byte) (int, error) {
	n, err := r.source.Read(p)
	r.cancel()
	return n, err
}
