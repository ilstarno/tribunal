// Project: Tribunal contributors
// Author: Indrit Zeqiri

package usecase

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
)

type statusNote string

const (
	noteInspectCheckpoint statusNote = "inspect-checkpoint"
	noteReadLocalRecord   statusNote = "read-local-record"
	noteAskHuman          statusNote = "seek-human-review"
	noteAdvisory                     = "advisory-only"
)

var ErrReviewStatusNote = errors.New("invalid review status note")

type reviewStatusNote struct {
	Version    int            `json:"version"`
	Status     reviewProgress `json:"status"`
	Note       statusNote     `json:"note"`
	Assessment string         `json:"assessment"`
}

func ReviewStatusNote(ctx context.Context, approvedNote string, in io.Reader, out io.Writer) error {
	note := statusNote(approvedNote)
	switch note {
	case noteInspectCheckpoint, noteReadLocalRecord, noteAskHuman:
	default:
		return ErrReviewStatusNote
	}
	progress, err := readReviewProgress(ctx, in)
	if err != nil {
		return err
	}
	if note == noteInspectCheckpoint && progress.State != statusIncomplete ||
		note == noteReadLocalRecord && progress.State != statusRecorded {
		return ErrReviewStatusNote
	}
	return json.MarshalWrite(out, reviewStatusNote{Version: statusSchemaVersion, Status: progress, Note: note, Assessment: noteAdvisory})
}
