// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowintake

type status string

const (
	answering  status = "answering"
	needsInput status = "needs-input"
	recorded   status = "recorded"
)
