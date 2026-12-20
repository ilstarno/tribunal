// Project: Tribunal contributors
// Author: Indrit Zeqiri

package usecase

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"

	"github.com/ilstarno/tribunal/internal/event"
	"github.com/ilstarno/tribunal/internal/store"
)

const reviewDeltaVersion = 1

type reviewCoordinate struct {
	Rule string `json:"rule"`
	Path string `json:"path"`
	Line uint32 `json:"line"`
}

type reviewDelta struct {
	Version      int                `json:"version"`
	CurrentOnly  []reviewCoordinate `json:"current_only"`
	BaselineOnly []reviewCoordinate `json:"baseline_only"`
	Shared       []reviewCoordinate `json:"shared"`
}

func ReviewDelta(ctx context.Context, in io.Reader, out io.Writer) error {
	pair, err := store.ReplayPair(ctx, in)
	if err != nil {
		return err
	}
	report := compareCoordinates(pair.Baseline.Findings, pair.Current.Findings)
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := json.MarshalWrite(out, report); err != nil {
		return fmt.Errorf("write review delta: %w", err)
	}
	return nil
}

func compareCoordinates(baseline, current []event.Finding) reviewDelta {
	result := reviewDelta{
		Version:      reviewDeltaVersion,
		CurrentOnly:  []reviewCoordinate{},
		BaselineOnly: []reviewCoordinate{},
		Shared:       []reviewCoordinate{},
	}
	for len(baseline) > 0 && len(current) > 0 {
		order := event.CompareFindings(baseline[0], current[0])
		switch {
		case order < 0:
			result.BaselineOnly = append(result.BaselineOnly, coordinate(baseline[0]))
			baseline = baseline[1:]
		case order > 0:
			result.CurrentOnly = append(result.CurrentOnly, coordinate(current[0]))
			current = current[1:]
		default:
			result.Shared = append(result.Shared, coordinate(current[0]))
			baseline, current = baseline[1:], current[1:]
		}
	}
	for _, item := range baseline {
		result.BaselineOnly = append(result.BaselineOnly, coordinate(item))
	}
	for _, item := range current {
		result.CurrentOnly = append(result.CurrentOnly, coordinate(item))
	}
	return result
}

func coordinate(finding event.Finding) reviewCoordinate {
	return reviewCoordinate{Rule: finding.Rule, Path: finding.Path, Line: finding.Line}
}
