// Project: Tribunal contributors
// Author: Indrit Zeqiri

package store

import (
	"bufio"
	"context"
	"errors"
	"io"
)

const journalBufferBytes = 16 << 10

type journalLineReader struct {
	reader  *bufio.Reader
	scratch []byte
}

func newJournalLineReader(source io.Reader) *journalLineReader {
	return &journalLineReader{reader: bufio.NewReaderSize(source, journalBufferBytes)}
}

func (r *journalLineReader) readLine(ctx context.Context) ([]byte, error) {
	line := r.scratch[:0]
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		part, err := r.reader.ReadSlice(newline)
		if len(part) > maxCheckpoint-len(line) {
			return nil, bufio.ErrBufferFull
		}
		if len(line) == 0 && !errors.Is(err, bufio.ErrBufferFull) {
			return part, err
		}
		line = appendJournalFragment(line, part)
		r.scratch = line[:0]
		if !errors.Is(err, bufio.ErrBufferFull) {
			return line, err
		}
		if len(line) == maxCheckpoint {
			return nil, bufio.ErrBufferFull
		}
	}
}

func appendJournalFragment(line, part []byte) []byte {
	required := len(line) + len(part)
	if required > cap(line) {
		// grow only as needed and never reserve more than one checkpoint
		capacity := min(maxCheckpoint, max(required, cap(line)*2))
		next := make([]byte, len(line), capacity)
		copy(next, line)
		line = next
	}
	return append(line, part...)
}
