// Project: Tribunal contributors
// Author: Indrit Zeqiri

package usecase

import (
	"iter"

	"github.com/ilstarno/tribunal/internal/event"
)

type deltaKind uint8

const (
	currentOnly deltaKind = iota
	baselineOnly
	shared
)

func coordinateChanges(before, after []event.Finding) iter.Seq2[deltaKind, event.Finding] {
	return func(yield func(deltaKind, event.Finding) bool) {
		baseline, current := before, after
		for len(baseline) > 0 && len(current) > 0 {
			order := event.CompareFindings(baseline[0], current[0])
			switch {
			case order < 0:
				if !yield(baselineOnly, baseline[0]) {
					return
				}
				baseline = baseline[1:]
			case order > 0:
				if !yield(currentOnly, current[0]) {
					return
				}
				current = current[1:]
			default:
				if !yield(shared, current[0]) {
					return
				}
				baseline, current = baseline[1:], current[1:]
			}
		}
		for _, item := range baseline {
			if !yield(baselineOnly, item) {
				return
			}
		}
		for _, item := range current {
			if !yield(currentOnly, item) {
				return
			}
		}
	}
}
