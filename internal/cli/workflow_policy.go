// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

import (
	"strconv"

	"github.com/ilstarno/tribunal/internal/workflowlogic"
)

const policyRevisionBits = 32

func parseWorkflowPolicySelection(args []string) (workflowlogic.PolicySelection, bool) {
	if len(args) != commandAndTwoValuesArity {
		return workflowlogic.PolicySelection{}, false
	}
	revision, err := strconv.ParseUint(args[2], decimalBase, policyRevisionBits)
	if err != nil || args[2] != strconv.FormatUint(revision, decimalBase) {
		return workflowlogic.PolicySelection{}, false
	}
	selected := workflowlogic.PolicySelection{ID: args[1], Revision: uint32(revision)}
	return selected, selected.Valid()
}
