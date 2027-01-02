// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type valueComparisonTrace struct {
	Version      uint32                       `json:"version"`
	History      history                      `json:"history"`
	Observations []valueComparisonObservation `json:"observations"`
}

type valueComparisonObservation struct {
	Sequence  uint32 `json:"sequence"`
	Reference *int64 `json:"reference_value"`
	Applied   *int64 `json:"applied_value"`
}
