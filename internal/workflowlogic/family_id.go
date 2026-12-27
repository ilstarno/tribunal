// Project: Tribunal contributors
// Author: Indrit Zeqiri

package workflowlogic

const (
	verifiedActor          FamilyID = "BL-01"
	objectScope            FamilyID = "BL-02"
	delegatedAuthority     FamilyID = "BL-03"
	orderedPrerequisites   FamilyID = "BL-04"
	approvalIndependence   FamilyID = "BL-05"
	authoritativeValues    FamilyID = "BL-06"
	retryEffects           FamilyID = "BL-07"
	allocationCapacity     FamilyID = "BL-08"
	failureRecovery        FamilyID = "BL-09"
	cancellationCutoff     FamilyID = "BL-10"
	businessConstraints    FamilyID = "BL-11"
	instructionBoundaries  FamilyID = "BL-12"
	approvedDestinations   FamilyID = "BL-13"
	effectiveConfiguration FamilyID = "BL-14"
	loadLimits             FamilyID = "BL-15"
	decisionEvidence       FamilyID = "BL-16"
	releaseEvidence        FamilyID = "BL-17"
)

type FamilyID string
