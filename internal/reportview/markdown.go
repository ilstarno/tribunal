// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import (
	"fmt"
	"io"
	"strings"

	"github.com/ilstarno/tribunal/internal/event"
)

const (
	markdownIntro     = "# Tribunal review\n\nReview: %s\n\nCandidates are unverified and require human review. A file reference does not establish a vulnerability.\n"
	markdownEmpty     = "\nNo review candidates were recorded. This is not a safety assessment.\n"
	markdownRow       = "\n## Review candidate\n\n- Case: %s\n- Rule: %s\n- File: %s\n- Line: %d\n- Reference: %s\n"
	codeBacktick      = '`'
	minimumFenceWidth = 1
	asciiSpace        = " "
)

func Markdown(out io.Writer, entry event.Checkpoint) error {
	page, err := makePage(entry)
	if err != nil {
		return err
	}
	writer := reportWriter{out}
	if _, err := fmt.Fprintf(writer, markdownIntro, page.Review); err != nil {
		return fmt.Errorf("write Markdown report: %w", err)
	}
	if len(page.Rows) == 0 {
		if _, err := writer.WriteString(markdownEmpty); err != nil {
			return fmt.Errorf("write Markdown report: %w", err)
		}
	}
	for _, r := range page.Rows {
		if _, err := fmt.Fprintf(writer, markdownRow, inlineCode(string(r.Case)), inlineCode(r.Rule), inlineCode(r.Path), r.Line, r.Reference); err != nil {
			return fmt.Errorf("write Markdown report: %w", err)
		}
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
