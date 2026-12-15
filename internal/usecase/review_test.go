// Project: Tribunal contributors
// Author: Indrit Zeqiri

package usecase

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"

	"github.com/ilstarno/tribunal/internal/event"
)

type testReviewJournal struct {
	lastStage event.Stage
	appendErr error
	closeErr  error
	closes    int
}

func (j *testReviewJournal) Append(_ context.Context, entry event.Checkpoint) error {
	j.lastStage = entry.Stage
	return j.appendErr
}

func (j *testReviewJournal) Close() error {
	j.closes++
	return j.closeErr
}

func TestReviewCloseFailureSuppressesReport(t *testing.T) {
	source, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()

	closeErr := errors.New("journal close failure")
	log := &testReviewJournal{closeErr: closeErr}
	var out bytes.Buffer
	err = writeReview(t.Context(), source, log, []event.Finding{}, &out)
	if !errors.Is(err, closeErr) || log.lastStage != event.Record || log.closes != 1 || out.Len() != 0 {
		t.Fatalf("err=%v last stage=%v closes=%d output=%q", err, log.lastStage, log.closes, out.Bytes())
	}
}

func TestReviewRetainsStageAndCleanupErrors(t *testing.T) {
	appendErr := errors.New("journal append failure")
	closeErr := errors.New("journal close failure")
	log := &testReviewJournal{appendErr: appendErr, closeErr: closeErr}
	var out bytes.Buffer
	err := writeReview(t.Context(), nil, log, []event.Finding{}, &out)
	if !errors.Is(err, appendErr) || !errors.Is(err, closeErr) || log.closes != 1 || out.Len() != 0 {
		t.Fatalf("err=%v closes=%d output=%q", err, log.closes, out.Bytes())
	}
}
