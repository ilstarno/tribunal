// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/ilstarno/tribunal/internal/event"
)

const (
	markdownIntro     = "# Tribunal review\n\nReview: %s\n\nCandidates are unverified and require human review. A file reference does not establish a vulnerability.\n"
	markdownEmpty     = "\nNo review candidates were recorded. This is not a safety assessment.\n"
	markdownCase      = "\n## Review candidate\n\n- Case: "
	markdownRuleLabel = "\n- Rule: "
	markdownFile      = "\n- File: "
	markdownLineLabel = "\n- Line: "
	markdownReference = "\n- Reference: "
	codeBacktick      = '`'
	minimumFenceWidth = 1
	asciiSpace        = " "
	decimalBase       = 10
	initialRowBytes   = 256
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
		return nil
	}
	buffer := make([]byte, 0, initialRowBytes)
	for _, r := range page.Rows {
		buffer = appendMarkdownRow(buffer[:0], r)
		if _, err := writer.Write(buffer); err != nil {
			return fmt.Errorf("write Markdown report: %w", err)
		}
	}
	return nil
}

func appendMarkdownRow(buffer []byte, r row) []byte {
	buffer = append(buffer, markdownCase...)
	buffer = appendInlineCode(buffer, string(r.Case))
	buffer = append(buffer, markdownRuleLabel...)
	buffer = appendInlineCode(buffer, r.Rule)
	buffer = append(buffer, markdownFile...)
	buffer = appendInlineCode(buffer, r.Path)
	buffer = append(buffer, markdownLineLabel...)
	buffer = strconv.AppendUint(buffer, uint64(r.Line), decimalBase)
	buffer = append(buffer, markdownReference...)
	buffer = append(buffer, r.Reference...)
	return append(buffer, '\n')
}

func appendInlineCode(buffer []byte, value string) []byte {
	width, run := minimumFenceWidth, 0
	for i := range len(value) {
		if value[i] == codeBacktick {
			run++
			width = max(width, run+minimumFenceWidth)
		} else {
			run = 0
		}
	}
	for range width {
		buffer = append(buffer, codeBacktick)
	}
	// commonmark removes one pad space on each edge, except for all-space values
	padded := len(strings.Trim(value, asciiSpace)) != 0
	if padded {
		buffer = append(buffer, asciiSpace...)
	}
	buffer = append(buffer, value...)
	if padded {
		buffer = append(buffer, asciiSpace...)
	}
	for range width {
		buffer = append(buffer, codeBacktick)
	}
	return buffer
}
