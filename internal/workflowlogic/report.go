// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type report struct {
	Version  uint32         `json:"version"`
	Evidence evidenceSource `json:"evidence"`
	History  history        `json:"history"`
	Events   uint32         `json:"events"`
	Outcome  outcome        `json:"outcome"`
	Rules    []ruleResult   `json:"rules"`
}

func combinedOutcome(results []ruleResult) outcome {
	var satisfiedCount, notObservedCount int
	for _, result := range results {
		switch result.Outcome {
		case violation:
			return violation
		case satisfied:
			satisfiedCount++
		case notObserved:
			notObservedCount++
		}
	}
	switch len(results) {
	case satisfiedCount:
		return satisfied
	case notObservedCount:
		return notObserved
	default:
		return inconclusive
	}
}
