// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type capacityObservation struct {
	Sequence  uint32  `json:"sequence"`
	UsedUnits *uint64 `json:"used_units"`
}

type capacityTrace struct {
	Version      uint32                `json:"version"`
	History      history               `json:"history"`
	Observations []capacityObservation `json:"observations"`
}
