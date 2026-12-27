// Project: Tribunal contributors
// Author: Indrit Zeqiri

package reportview

import "github.com/ilstarno/tribunal/internal/event"

type referenceSummary struct {
	Total       int
	Present     int
	Unavailable int
	Unchecked   int
}

func summarizeReferences(findings []event.Finding) referenceSummary {
	result := referenceSummary{Total: len(findings)}
	for _, finding := range findings {
		switch finding.Reference {
		case event.Present:
			result.Present++
		case event.Unavailable:
			result.Unavailable++
		default:
			result.Unchecked++
		}
	}
	return result
}
