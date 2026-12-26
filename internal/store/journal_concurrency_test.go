// Project: Tribunal contributors
// Author: Indrit Zeqiri

package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"testing/synctest"
	"uuid"

	"github.com/ilstarno/tribunal/internal/event"
)

func TestUninitializedJournal(t *testing.T) {
	for _, log := range []*Journal{nil, {}} {
		if err := log.Append(t.Context(), event.Checkpoint{}); !errors.Is(err, os.ErrInvalid) {
			t.Fatalf("expected invalid journal, got %v", err)
		}
		if err := log.Close(); !errors.Is(err, os.ErrInvalid) {
			t.Fatalf("expected invalid journal, got %v", err)
		}
	}
}

func TestAppendCancellationWhileWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log := &Journal{gate: make(chan struct{}, 1)}
		log.gate <- struct{}{}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		result := make(chan error, 1)
		go func() { result <- log.Append(ctx, event.Checkpoint{}) }()
		synctest.Wait()
		cancel()
		synctest.Wait()
		if err := <-result; !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}
		<-log.gate
	})
}

func TestConcurrentAppendPreservesJournal(t *testing.T) {
	const workers = 8
	path := filepath.Join(t.TempDir(), "checks.ndjson")
	log, err := Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	entry := event.Checkpoint{Version: event.JournalVersion, Review: uuid.NewV7(), Findings: []event.Finding{}}
	for _, stage := range []event.Stage{event.Docket, event.Evidence, event.Record} {
		entry.Stage = stage
		var group sync.WaitGroup
		results := make(chan error, workers)
		for range workers {
			group.Go(func() { results <- log.Append(t.Context(), entry) })
		}
		group.Wait()
		close(results)
		accepted := 0
		for result := range results {
			if result == nil {
				accepted++
			} else if !errors.Is(result, ErrJournal) {
				t.Fatal(result)
			}
		}
		if accepted != 1 {
			t.Fatalf("stage %s accepted %d concurrent appends", stage, accepted)
		}
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	if err := log.Append(t.Context(), entry); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("expected closed journal, got %v", err)
	}
	input, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	if result, err := Replay(t.Context(), input); err != nil || result.Review != entry.Review {
		t.Fatalf("invalid replay: %+v, %v", result, err)
	}
}

func TestAppendFailurePreventsContinuation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "checks.ndjson")
	log, err := Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := log.file.Close(); err != nil {
		t.Fatal(err)
	}
	entry := event.Checkpoint{Version: event.JournalVersion, Review: uuid.NewV7(), Findings: []event.Finding{}, Stage: event.Docket}
	initial := log.Append(t.Context(), entry)
	if initial == nil || !errors.Is(initial, os.ErrClosed) {
		t.Fatalf("expected write failure, got %v", initial)
	}
	if next := log.Append(t.Context(), entry); next != initial {
		t.Fatalf("failed writer returned a different result: %v", next)
	}
}

func TestConcurrentCloseAndAppend(t *testing.T) {
	path := filepath.Join(t.TempDir(), "checks.ndjson")
	log, err := Create(path)
	if err != nil {
		t.Fatal(err)
	}
	entry := event.Checkpoint{Version: event.JournalVersion, Review: uuid.NewV7(), Findings: []event.Finding{}, Stage: event.Docket}
	const workers = 2
	results := make(chan error, workers)
	var group sync.WaitGroup
	group.Go(func() { results <- log.Append(t.Context(), entry) })
	group.Go(func() { results <- log.Close() })
	group.Wait()
	close(results)
	for result := range results {
		if result != nil && !errors.Is(result, os.ErrClosed) {
			t.Fatal(result)
		}
	}
	input, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	if info, err := input.Stat(); err != nil {
		t.Fatal(err)
	} else if info.Size() != 0 {
		if result, err := ReadCheckpoint(t.Context(), input); err != nil || result.Review != entry.Review {
			t.Fatalf("append interrupted during close: %+v, %v", result, err)
		}
	}
}
