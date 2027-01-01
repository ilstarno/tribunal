// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

type Command string

const (
	ReviewLogicCommand               Command = "review-logic"
	CheckWorkflowCommand             Command = "check-workflow"
	CheckApprovalIndependenceCommand Command = "check-approval-independence"
	CheckRetryEffectsCommand         Command = "check-retry-effects"
	CheckAllocationCapacityCommand   Command = "check-allocation-capacity"
	CheckFailureRecoveryCommand      Command = "check-failure-recovery"
	CheckCancellationCutoffCommand   Command = "check-cancellation-cutoff"
)
