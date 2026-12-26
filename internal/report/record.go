// Project: Tribunal contributors
// Author: Indrit Zeqiri

package report

import (
	"encoding/json/v2"
	"fmt"
	"io"

	"github.com/ilstarno/tribunal/internal/event"
)

const (
	schema  = 1
	verdict = "unverified"
	newline = '\n'
)

func Write(out io.Writer, entry event.Checkpoint) error {
	body, err := json.Marshal(record{Version: schema, Review: entry.Review.String(), Verdict: verdict, Findings: entry.Findings})
	if err != nil {
		return fmt.Errorf("encode report: %w", err)
	}
	return writeJSONLine(out, body)
}

func writeJSONLine(out io.Writer, body []byte) error {
	body = append(body, newline)
	written, err := out.Write(body)
	if err == nil && written != len(body) {
		return io.ErrShortWrite
	}
	return err
}

type record struct {
	Version  int             `json:"version"`
	Review   string          `json:"review"`
	Verdict  string          `json:"verdict"`
	Findings []event.Finding `json:"findings"`
}
