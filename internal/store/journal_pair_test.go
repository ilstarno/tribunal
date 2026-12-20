// Project: Tribunal contributors
// Author: Indrit Zeqiri

package store

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
	"uuid"

	"github.com/ilstarno/tribunal/internal/event"
)

const pairDelimiter = "\n"

func TestReplayPairSupportsLegacyAndSealed(t *testing.T) {
	legacy, before := pairFixture(t, false)
	sealed, after := pairFixture(t, true)
	for _, tc := range []struct {
		input             string
		baseline, current uuid.UUID
	}{
		{legacy + pairDelimiter + sealed, before, after},
		{sealed + pairDelimiter + legacy, after, before},
	} {
		reader := iotest.OneByteReader(strings.NewReader(tc.input))
		pair, err := ReplayPair(t.Context(), reader)
		if err != nil || pair.Baseline.Review != tc.baseline || pair.Current.Review != tc.current {
			t.Fatalf("unexpected pair: %+v, %v", pair, err)
		}
	}
}

func TestReplayPairRejectsUnfinishedOrCorruptInputs(t *testing.T) {
	baseline, _ := pairFixture(t, true)
	current, _ := pairFixture(t, true)
	docket, _, _ := strings.Cut(current, pairDelimiter)
	changed := strings.Replace(current, `"stage":"record"`, `"stage":"docket"`, 1)
	for _, bad := range []string{
		baseline + current,
		baseline + "\r\n" + current,
		baseline + " \n" + current,
		baseline + "\n\n" + current,
		baseline + pairDelimiter + current + pairDelimiter,
		baseline + pairDelimiter + current + "{}\n",
		baseline + pairDelimiter + strings.TrimSuffix(current, pairDelimiter),
		strings.TrimSuffix(baseline, pairDelimiter) + pairDelimiter + current,
		pairDelimiter + current,
		baseline + pairDelimiter,
		docket + "\n\n" + current,
		baseline + "\n" + docket + "\n",
		baseline + pairDelimiter + changed,
		changed + pairDelimiter + baseline,
		baseline + pairDelimiter + strings.Repeat("x", maxCheckpoint) + pairDelimiter,
	} {
		if _, err := ReplayPair(t.Context(), strings.NewReader(bad)); !errors.Is(err, ErrJournal) {
			t.Fatalf("expected refusal, got %v", err)
		}
	}
}

func TestReplayPairChecksReaderErrorAfterCurrentRecord(t *testing.T) {
	text, _ := pairFixture(t, true)
	fail := errors.New("reader failed")
	source := io.MultiReader(strings.NewReader(text+pairDelimiter+text), pairErrorReader{err: fail})
	if _, err := ReplayPair(t.Context(), source); !errors.Is(err, fail) {
		t.Fatalf("lost reader failure: %v", err)
	}
}

func pairFixture(t testing.TB, sealed bool) (string, uuid.UUID) {
	t.Helper()
	entry := event.Checkpoint{Version: event.JournalVersion, Review: uuid.NewV7(), Findings: []event.Finding{}}
	var raw bytes.Buffer
	var previous checkpointDigest
	for _, stage := range []event.Stage{event.Docket, event.Evidence, event.Record} {
		entry.Stage = stage
		line, err := json.Marshal(entry)
		if sealed {
			line, previous, err = seal(entry, previous)
		}
		if err != nil {
			t.Fatal(err)
		}
		raw.Write(line)
		raw.WriteByte(newline)
	}
	return raw.String(), entry.Review
}

type pairErrorReader struct{ err error }

func (r pairErrorReader) Read([]byte) (int, error) { return 0, r.err }

func FuzzReplayPair(f *testing.F) {
	legacy, _ := pairFixture(f, false)
	sealed, _ := pairFixture(f, true)
	f.Add(legacy + pairDelimiter + sealed)
	f.Add(sealed + pairDelimiter + legacy)
	f.Add(legacy + sealed)
	f.Fuzz(func(t *testing.T, input string) {
		pair, err := ReplayPair(t.Context(), strings.NewReader(input))
		if err != nil {
			if !errors.Is(err, ErrJournal) {
				t.Fatal(err)
			}
			return
		}
		if pair.Baseline.Stage != event.Record || pair.Current.Stage != event.Record {
			t.Fatal("accepted a nonterminal checkpoint")
		}
	})
}
