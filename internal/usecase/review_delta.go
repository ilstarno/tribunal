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
	for kind, item := range coordinateChanges(baseline, current) {
		switch kind {
		case baselineOnly:
			result.BaselineOnly = append(result.BaselineOnly, coordinate(item))
		case currentOnly:
			result.CurrentOnly = append(result.CurrentOnly, coordinate(item))
		case shared:
			result.Shared = append(result.Shared, coordinate(item))
		}
	}
	return result
}

func coordinate(finding event.Finding) reviewCoordinate {
	return reviewCoordinate{Rule: finding.Rule, Path: finding.Path, Line: finding.Line}
}
