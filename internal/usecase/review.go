// Project: Tribunal contributors
// Author: Indrit Zeqiri

package usecase

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"uuid"

	"github.com/ilstarno/tribunal/internal/event"
	"github.com/ilstarno/tribunal/internal/graph"
	"github.com/ilstarno/tribunal/internal/pipeline"
	"github.com/ilstarno/tribunal/internal/report"
	"github.com/ilstarno/tribunal/internal/store"
)

func Review(ctx context.Context, checkout, journal string, in io.Reader, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	findings, err := pipeline.Docket(in)
	if err != nil {
		return err
	}
	root, journal, err := reviewPaths(ctx, checkout, journal)
	if err != nil {
		return err
	}
	source, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer source.Close()
	log, err := store.Create(journal)
	if err != nil {
		return err
	}
	return writeReview(ctx, source, log, findings, out)
}

type reviewJournal interface {
	Append(context.Context, event.Checkpoint) error
	Close() error
}

func writeReview(ctx context.Context, source *os.Root, log reviewJournal, findings []event.Finding, out io.Writer) (err error) {
	closed := false
	defer func() {
		if !closed {
			err = errors.Join(err, closeReviewJournal(log))
		}
	}()
	current := event.Checkpoint{Version: event.JournalVersion, Review: uuid.NewV7(), Stage: event.Docket, Findings: findings}
	if err := log.Append(ctx, current); err != nil {
		return err
	}
	current.Findings, err = pipeline.Evidence(ctx, graph.New(source), findings)
	if err != nil {
		return err
	}
	current.Stage = event.Evidence
	if err := log.Append(ctx, current); err != nil {
		return err
	}
	current.Stage = event.Record
	if err := log.Append(ctx, current); err != nil {
		return err
	}
	closed = true
	if err := closeReviewJournal(log); err != nil {
		return err
	}
	return report.Write(out, current)
}

func closeReviewJournal(log reviewJournal) error {
	if err := log.Close(); err != nil {
		return fmt.Errorf("close review journal: %w", err)
	}
	return nil
}

func Replay(ctx context.Context, in io.Reader, out io.Writer) error {
	return Export(ctx, in, out, report.Write)
}
