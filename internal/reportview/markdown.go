// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/ilstarno/tribunal/internal/event"
)

const (
	markdownIntro     = "# Tribunal review\n\nCandidates are unverified and require human review. A file reference does not establish a vulnerability.\n"
	markdownEmpty     = "\nNo review candidates were recorded. This is not a safety assessment.\n"
	markdownRow       = "\n## Review candidate\n\n- Case: %s\n- Rule: %s\n- File: %s\n- Line: %d\n- Reference: %s\n"
	codeBacktick      = '`'
	minimumFenceWidth = 1
	asciiSpace        = " "
)

var errMarkdownCheckpoint = errors.New("Markdown report requires a bounded terminal checkpoint")

func Markdown(out io.Writer, entry event.Checkpoint) error {
	if entry.Stage != event.Record || entry.Findings == nil || len(entry.Findings) > event.MaxFindings {
		return errMarkdownCheckpoint
	}
	page, err := makePage(entry)
	if err != nil {
		return err
	}
	var report strings.Builder
	report.WriteString(markdownIntro)
	if len(page.Rows) == 0 {
		report.WriteString(markdownEmpty)
	}
	for _, r := range page.Rows {
		fmt.Fprintf(&report, markdownRow, inlineCode(string(r.Case)), inlineCode(r.Rule), inlineCode(r.Path), r.Line, r.Reference)
	}
	if err := writeMarkdown(out, report.String()); err != nil {
		return fmt.Errorf("write Markdown report: %w", err)
	}
	return nil
}

func writeMarkdown(out io.Writer, report string) error {
	written, err := io.WriteString(out, report)
	if err != nil {
		return err
	}
	if written != len(report) {
		return io.ErrShortWrite
	}
	return nil
}

func inlineCode(value string) string {
	width, run := minimumFenceWidth, 0
	for i := range len(value) {
		if value[i] == codeBacktick {
			run++
			width = max(width, run+minimumFenceWidth)
		} else {
			run = 0
		}
	}
	fence := strings.Repeat(string(codeBacktick), width)
	// commonmark removes one pad space on each edge, except for all-space values
	if len(strings.Trim(value, asciiSpace)) == 0 {
		return fence + value + fence
	}
	return fence + asciiSpace + value + asciiSpace + fence
}
