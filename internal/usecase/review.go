// Project: Tribunal contributors
// Author: Indrit Zeqiri

package usecase

import (
	"context"
	"errors"
	"io"
	"os"
	"uuid"

	"github.com/ilstarno/tribunal/internal/event"
	"github.com/ilstarno/tribunal/internal/graph"
	"github.com/ilstarno/tribunal/internal/pipeline"
	"github.com/ilstarno/tribunal/internal/report"
	"github.com/ilstarno/tribunal/internal/store"
)

func Review(ctx context.Context, checkout, journal string, in io.Reader, out io.Writer) (err error) {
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
	defer func() { err = errors.Join(err, log.Close()) }()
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
	return report.Write(out, current)
}

func Replay(ctx context.Context, in io.Reader, out io.Writer) error {
	record, err := store.Replay(ctx, in)
	if err != nil {
		return err
	}
	return report.Write(out, record)
}
