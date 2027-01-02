// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type loadLimitTrace struct {
	Version       uint32                 `json:"version"`
	History       history                `json:"history"`
	MaxQueueDepth *uint64                `json:"max_queue_depth"`
	MaxWaitMillis *uint64                `json:"max_wait_millis"`
	Observations  []loadLimitObservation `json:"observations"`
}

type loadLimitObservation struct {
	Sequence   uint32  `json:"sequence"`
	QueueDepth *uint64 `json:"queue_depth"`
	WaitMillis *uint64 `json:"wait_millis"`
}
