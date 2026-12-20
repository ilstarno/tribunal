// Project: Tribunal contributors
// Author: Indrit Zeqiri

package store

import (
	"bufio"
	"context"
	"io"

	"github.com/ilstarno/tribunal/internal/event"
)

const separatorLineBytes = 1

type journalEnd uint8

const (
	journalEOF journalEnd = iota
	journalPairSeparator
)

type JournalPair struct {
	Baseline event.Checkpoint
	Current  event.Checkpoint
}

func ReplayPair(ctx context.Context, source io.Reader) (JournalPair, error) {
	reader := bufio.NewReaderSize(source, maxCheckpoint)
	baseline, err := completedRecord(readCheckpoint(ctx, reader, journalPairSeparator))
	if err != nil {
		return JournalPair{}, err
	}
	current, err := completedRecord(readCheckpoint(ctx, reader, journalEOF))
	if err != nil {
		return JournalPair{}, err
	}
	return JournalPair{Baseline: baseline, Current: current}, nil
}
