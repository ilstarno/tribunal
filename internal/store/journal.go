// Project: Tribunal contributors
// Author: Indrit Zeqiri

package store

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"uuid"

	"github.com/ilstarno/tribunal/internal/event"
	"github.com/ilstarno/tribunal/internal/platform"
)

const (
	maxCheckpoint = 4 << 20
	newline       = '\n'
	privateMode   = 0600
)

type Journal struct {
	file           *os.File
	gate           chan struct{}
	previousDigest checkpointDigest
	previousStage  event.Stage
	previousReview uuid.UUID
	failed         error
	closed         bool
}

func Create(path string) (*Journal, error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, privateMode)
	if err != nil {
		return nil, fmt.Errorf("create journal: %w", err)
	}
	return &Journal{file: f, gate: make(chan struct{}, 1)}, nil
}

func (j *Journal) Close() error {
	if j == nil || j.gate == nil {
		return os.ErrInvalid
	}
	j.gate <- struct{}{}
	defer func() { <-j.gate }()
	if j.closed {
		return os.ErrClosed
	}
	j.closed = true
	return j.file.Close()
}

func (j *Journal) Append(ctx context.Context, checkpoint event.Checkpoint) error {
	if j == nil || j.gate == nil {
		return os.ErrInvalid
	}
	select {
	case j.gate <- struct{}{}:
		defer func() { <-j.gate }()
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if j.closed {
		return os.ErrClosed
	}
	if j.failed != nil {
		return j.failed
	}
	next := event.Next(j.previousStage)
	if next == event.NoStage || checkpoint.Stage != next ||
		(j.previousStage != event.NoStage && checkpoint.Review != j.previousReview) {
		return ErrJournal
	}
	body, digest, err := seal(checkpoint, j.previousDigest)
	if err != nil {
		return fmt.Errorf("encode checkpoint: %w", err)
	}
	if len(body) >= maxCheckpoint {
		return ErrJournal
	}
	if _, err := j.file.Write(append(body, newline)); err != nil {
		j.failed = fmt.Errorf("write checkpoint: %w", err)
		return j.failed
	}
	if err := j.file.Sync(); err != nil {
		j.failed = fmt.Errorf("sync checkpoint: %w", err)
		return j.failed
	}
	j.previousDigest = digest
	j.previousStage = checkpoint.Stage
	j.previousReview = checkpoint.Review
	return nil
}

func Replay(ctx context.Context, source io.Reader) (event.Checkpoint, error) {
	return completedRecord(ReadCheckpoint(ctx, source))
}

func completedRecord(previous event.Checkpoint, err error) (event.Checkpoint, error) {
	if err != nil {
		return event.Checkpoint{}, err
	}
	if previous.Stage != event.Record {
		return event.Checkpoint{}, fmt.Errorf("%w: review has no completed record", ErrJournal)
	}
	return previous, nil
}

func ReadCheckpoint(ctx context.Context, source io.Reader) (event.Checkpoint, error) {
	return readCheckpoint(ctx, bufio.NewReaderSize(source, maxCheckpoint), journalEOF)
}

func readCheckpoint(ctx context.Context, reader *bufio.Reader, end journalEnd) (event.Checkpoint, error) {
	var previous event.Checkpoint
	var chain replayChain
	for {
		if err := ctx.Err(); err != nil {
			return event.Checkpoint{}, err
		}
		line, err := reader.ReadSlice(newline)
		if errors.Is(err, io.EOF) && len(line) == 0 {
			if end != journalEOF {
				return event.Checkpoint{}, ErrJournal
			}
			break
		}
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, bufio.ErrBufferFull) {
				return event.Checkpoint{}, ErrJournal
			}
			return event.Checkpoint{}, fmt.Errorf("read journal: %w", err)
		}
		if end == journalPairSeparator && len(line) == separatorLineBytes && line[0] == newline {
			break
		}
		if len(bytes.TrimSpace(line)) == 0 {
			return event.Checkpoint{}, ErrJournal
		}
		payload, err := chain.payload(line)
		if err != nil {
			return event.Checkpoint{}, err
		}
		current, err := decode(previous, payload)
		if err != nil {
			return event.Checkpoint{}, err
		}
		previous = current
	}
	if previous.Stage == event.NoStage {
		return event.Checkpoint{}, ErrJournal
	}
	if err := ctx.Err(); err != nil {
		return event.Checkpoint{}, err
	}
	return previous, nil
}

func decode(previous event.Checkpoint, line []byte) (event.Checkpoint, error) {
	next := event.Next(previous.Stage)
	if next == event.NoStage {
		return event.Checkpoint{}, ErrJournal
	}

	var current event.Checkpoint
	if err := json.Unmarshal(line, &current, json.RejectUnknownMembers(true)); err != nil {
		return event.Checkpoint{}, ErrJournal
	}
	if current.Version != event.JournalVersion || current.Review == uuid.Nil() || current.Stage != next {
		return event.Checkpoint{}, ErrJournal
	}
	if previous.Stage != event.NoStage && current.Review != previous.Review {
		return event.Checkpoint{}, ErrJournal
	}
	if !consistent(previous, current) {
		return event.Checkpoint{}, ErrJournal
	}
	return current, nil
}

func consistent(previous, current event.Checkpoint) bool {
	if current.Findings == nil || len(current.Findings) > event.MaxFindings {
		return false
	}
	if previous.Stage != event.NoStage && len(previous.Findings) != len(current.Findings) {
		return false
	}
	for i, item := range current.Findings {
		if current.Stage == event.Docket {
			if item.Reference != event.Unchecked || item.Line == 0 ||
				!platform.ValidRule(item.Rule) || !platform.ValidCoordinatePath(item.Path) ||
				(i > 0 && event.CompareFindings(current.Findings[i-1], item) >= 0) {
				return false
			}
			continue
		}
		old := previous.Findings[i]
		if old.Rule != item.Rule || old.Path != item.Path || old.Line != item.Line {
			return false
		}
		if item.Reference != event.Present && item.Reference != event.Unavailable {
			return false
		}
		if current.Stage == event.Record && old.Reference != item.Reference {
			return false
		}
	}
	return true
}
