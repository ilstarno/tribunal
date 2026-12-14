package pipeline

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/ilstarno/tribunal/internal/event"
	"github.com/ilstarno/tribunal/internal/platform"
)

const (
	maxDocketBytes = 1 << 20
	maxClaims      = 1024
	ruleToken      = `^[A-Za-z0-9_.-]{1,128}$`
)

func Docket(in io.Reader) ([]event.Finding, error) {
	data, err := io.ReadAll(io.LimitReader(in, maxDocketBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read docket: %w", err)
	}
	if len(data) > maxDocketBytes {
		return nil, fmt.Errorf("%w: input exceeds size limit", ErrDocket)
	}
	var input submission
	if err := json.Unmarshal(data, &input, json.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("%w: expected one strict JSON docket", ErrDocket)
	}
	if input.Findings == nil || len(input.Findings) > maxClaims {
		return nil, fmt.Errorf("%w: invalid findings list", ErrDocket)
	}
	rule := regexp.MustCompile(ruleToken)
	findings := make([]event.Finding, 0, len(input.Findings))
	seen := make(map[claim]struct{}, len(input.Findings))
	for i, item := range input.Findings {
		if item.Line == 0 || !rule.MatchString(item.Rule) || !platform.ValidPath(item.Path) {
			return nil, fmt.Errorf("%w: invalid finding at index %d", ErrDocket, i)
		}
		if _, exists := seen[item]; exists {
			continue
		}
		seen[item] = struct{}{}
		findings = append(findings, event.Finding{Rule: item.Rule, Path: item.Path, Line: item.Line, Reference: event.Unchecked})
	}
	slices.SortFunc(findings, compare)
	return findings, nil
}

func compare(a, b event.Finding) int {
	if byPath := strings.Compare(a.Path, b.Path); byPath != 0 {
		return byPath
	}
	if a.Line < b.Line {
		return -1
	}
	if a.Line > b.Line {
		return 1
	}
	return strings.Compare(a.Rule, b.Rule)
}
