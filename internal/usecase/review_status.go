// Project: Tribunal contributors
// Author: Indrit Zeqiri

package usecase

import (
	"context"
	"encoding/json/v2"
	"io"

	"github.com/ilstarno/tribunal/internal/event"
	"github.com/ilstarno/tribunal/internal/store"
)

const (
	statusSchemaVersion = 1
	statusIncomplete    = "incomplete"
	statusRecorded      = "recorded"
)

type reviewProgress struct {
	Version int         `json:"version"`
	State   string      `json:"state"`
	Last    event.Stage `json:"last_checkpoint"`
	Next    event.Stage `json:"next_checkpoint,omitempty"`
}

func ReviewStatus(ctx context.Context, in io.Reader, out io.Writer) error {
	checkpoint, err := store.ReadCheckpoint(ctx, in)
	if err != nil {
		return err
	}
	progress := reviewProgress{Version: statusSchemaVersion, State: statusIncomplete, Last: checkpoint.Stage, Next: event.Next(checkpoint.Stage)}
	if checkpoint.Stage == event.Record {
		progress.State = statusRecorded
	}
	return json.MarshalWrite(out, progress)
}
