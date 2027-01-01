// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type businessValueTrace struct {
	Version      uint32                     `json:"version"`
	History      history                    `json:"history"`
	Minimum      *int64                     `json:"minimum"`
	Maximum      *int64                     `json:"maximum"`
	Observations []businessValueObservation `json:"observations"`
}

type businessValueObservation struct {
	Sequence uint32 `json:"sequence"`
	Value    *int64 `json:"value"`
}
