// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

import (
	"encoding/json/v2"
	"io"
)

const (
	packageDigestArg        = "expected_sha256"
	packageInputXML         = "tribunal-review-package-update-xml"
	packageInspectionJSON   = "tribunal-review-package-inspection-json"
	logicConsultArg         = "consult_optional"
	logicBundleInput        = "tribunal-workflow-bundle-json-or-consultation-ndjson"
	logicBundleOutput       = "tribunal-workflow-review-json-or-consultation-ndjson"
	azureStorageAccountJSON = "tribunal-azure-storage-account-configuration-json"
	azureSubscriptionArg    = "subscription"
	azureResourceGroupArg   = "resource_group"
	azureStorageNameArg     = "account"
	cloudflareZoneSSLJSON   = "tribunal-cloudflare-zone-ssl-configuration-json"
	cloudflareZoneArg       = "zone_id"
	gcsBucketJSON           = "tribunal-gcp-storage-bucket-configuration-json"
	gcsBucketArg            = "bucket"
	gcsProjectArg           = "expected_project_number"
	awsS3BucketJSON         = "tribunal-aws-s3-bucket-configuration-json"
	awsRegionArg            = "region"
	awsBucketArg            = "bucket"
	awsExpectedAccountArg   = "expected_account"
	githubRepositoryArg     = "owner_repository"
	githubBranchArg         = "branch"
	githubBranchRuleJSON    = "tribunal-github-branch-rule-json"
	proposalSchemaJSON      = "consult_proposal_json_schema"
	projectManifest         = "project_manifest"
	terraformPlan           = "terraform_plan_json"
	resourceAddress         = "resource_address"
	configurationResult     = "configuration_result_json"
	projectInventoryJSON    = "project_inventory_json"
	sqlSource               = "sql_source"
	sqlSyntaxJSON           = "tribunal-sql-syntax-json"
	protocolVersion         = 1
	sourceArg               = "relative_path"
	caseIDArg               = "case_id"
	cveIDArg                = "expected_cve_id"
	checkoutArg             = "checkout"
	journalArg              = "journal"
	ruleArg                 = "rule"
	clientArg               = "client_optional"
	guideArg                = "operator_guide"
	lineArg                 = "line"
	manifestFormatArg       = "manifest_format"
	manifestPathArg         = "manifest_path"
	ciFormatArg             = "ci_format"
	candidateBudgetArg      = "max_candidates"
	reviewNoteArg           = "note"
	deltaBudgetArg          = "max_current_only"
	workflowTraceJSON       = "workflow_trace_json"
	workflowAnswersJSON     = "workflow_intake_answers_json"
	workflowQuestionJSON    = "tribunal-workflow-intake-json"
	workflowResultJSON      = "tribunal-workflow-result-json"
)

const (
	lambdaExpectedARN         = "expected_function_arn"
	lambdaURLConfigJSON       = "aws-lambda-get-function-url-config-json"
	lambdaSnapshotResultJSON  = "tribunal-lambda-url-configuration-result-json"
	terraformCoverageJSON     = "tribunal-terraform-coverage-json"
	workflowCoverageJSON      = "tribunal-workflow-coverage-json"
	capacityLimitArg          = "max_units"
	recoveryTraceJSON         = "tribunal-recovery-trace-json"
	recoveryResultJSON        = "tribunal-recovery-result-json"
	cancellationTraceJSON     = "tribunal-cancellation-trace-json"
	cancellationResultJSON    = "tribunal-cancellation-result-json"
	capacityTraceJSON         = "tribunal-capacity-trace-json"
	capacityResultJSON        = "tribunal-capacity-result-json"
	approvalTraceJSON         = "tribunal-approval-trace-json"
	approvalResultJSON        = "tribunal-approval-result-json"
	retryEffectsTraceJSON     = "tribunal-retry-effects-trace-json"
	retryEffectsResultJSON    = "tribunal-retry-effects-result-json"
	workflowPolicyRequestJSON = "tribunal-workflow-policy-request-json"
	workflowPolicyResultJSON  = "tribunal-workflow-policy-result-json"
	workflowPolicyIDArg       = "policy_id"
	workflowPolicyRevisionArg = "policy_revision"
)

const (
	sapSubaccountInput            = "sap_btp_subaccounts_json"
	sapSubaccountOutput           = "tribunal-sap-btp-subaccount-beta-features-json"
	sapGlobalAccountArg           = "global_account_id"
	sapSubaccountArg              = "subaccount_id"
	salesforcePermissionSetInput  = "salesforce_permission_set_query_json"
	salesforcePermissionSetOutput = "tribunal-salesforce-permission-set-modify-all-data-json"
	salesforcePermissionSetArg    = "expected_permission_set_id"
	kubernetesDeploymentInput     = "kubernetes_deployment_json"
	kubernetesDeploymentOutput    = "tribunal-k8s-deployment-host-network-json"
	kubernetesNamespaceArg        = "namespace"
	kubernetesNameArg             = "name"
)

func capabilities(out io.Writer) error {
	actions := []operation{
		{Name: discover, Input: noInput, Output: contractJSON},
		{Name: consultSchema, Input: noInput, Output: proposalSchemaJSON},
		{Name: consultFinding, Arguments: []string{ruleArg, sourceArg, lineArg}, Input: proposalLine, Output: consultLines},
		{Name: sarifIntake, Input: sarifJSON, Output: docketJSON},
		{Name: provePolicy, Input: policyModelJSON, Output: policyCertificateJSON},
		{Name: checkWorkflow, Input: workflowTraceJSON, Output: workflowResultJSON},
		{Name: workflowIntake, Input: workflowAnswersJSON, Output: workflowQuestionJSON},
		{Name: doctor, Arguments: []string{checkoutArg}, Input: noInput, Output: diagnosticJSON},
		{Name: guide, Input: noInput, Output: markdown},
		{Name: setup, Arguments: []string{installAgents, checkoutArg, clientArg}, Input: noInput, Output: filename, Writes: []string{guideArg}},
		{Name: reviewCheckout, Arguments: []string{checkoutArg, journalArg}, Input: noInput, Output: reportJSON, Writes: []string{journalArg}},
		{Name: scanCheckout, Arguments: []string{checkoutArg}, Input: noInput, Output: docketJSON},
		{Name: scanGo, Arguments: []string{sourceArg}, Input: goSource, Output: docketJSON},
		{Name: verify, Arguments: []string{checkoutArg, journalArg}, Input: docketJSON, Output: reportJSON, Writes: []string{journalArg}},
		{Name: replay, Input: journalNDJSON, Output: reportJSON},
		{Name: exportCases, Input: journalNDJSON, Output: caseJSON},
		{Name: exportHTML, Input: journalNDJSON, Output: staticHTML},
		{Name: dependencyAdvisories, Arguments: []string{manifestFormatArg, manifestPathArg}, Input: osvJSON, Output: advisoryJSON},
		{Name: scanScope, Arguments: []string{checkoutArg}, Input: noInput, Output: scopedDocketJSON},
		{Name: scanFiles, Arguments: []string{checkoutArg}, Input: selectionJSON, Output: scopedDocketJSON},
		{Name: listRules, Input: noInput, Output: ruleCatalogJSON},
		{Name: disclosureDraft, Arguments: []string{caseIDArg}, Input: journalNDJSON, Output: disclosureJSON},
		{Name: exportSARIF, Input: journalNDJSON, Output: sarifJSON},
		{Name: exportMarkdown, Input: journalNDJSON, Output: markdown},
		{Name: reviewScope, Arguments: []string{checkoutArg, journalArg}, Input: noInput, Output: reportJSON, Writes: []string{journalArg}},
		{Name: projectInventory, Arguments: []string{manifestFormatArg}, Input: projectManifest, Output: projectInventoryJSON},
		{Name: planS3, Arguments: []string{resourceAddress}, Input: terraformPlan, Output: configurationResult},
		{Name: planPrivateALB, Arguments: []string{resourceAddress}, Input: terraformPlan, Output: configurationResult},
		{Name: planRDSAccess, Arguments: []string{resourceAddress}, Input: terraformPlan, Output: configurationResult},
		{Name: listCoverage, Input: noInput, Output: coverageCatalogJSON},
		{Name: showBuildVersion, Input: noInput, Output: buildVersionJSON},
		{Name: gateReview, Arguments: []string{candidateBudgetArg}, Input: journalNDJSON, Output: noOutput},
		{Name: listReviewPackages, Input: noInput, Output: reviewPackagesXML},
		{Name: caseEvidence, Arguments: []string{caseIDArg}, Input: journalNDJSON, Output: caseEvidenceXML},
		{Name: reviewStatus, Input: journalNDJSON, Output: reviewStatusJSON},
		{Name: reviewStatusNote, Arguments: []string{reviewNoteArg}, Input: journalNDJSON, Output: reviewStatusNoteJSON},
		{Name: replayCI, Arguments: []string{ciFormatArg, candidateBudgetArg}, Input: journalNDJSON, Output: ciAssertionReport},
		{Name: planAzureStorage, Arguments: []string{resourceAddress}, Input: terraformPlan, Output: configurationResult},
		{Name: kubernetesDeploymentHostNetwork, Arguments: []string{kubernetesNamespaceArg, kubernetesNameArg}, Input: kubernetesDeploymentInput, Output: kubernetesDeploymentOutput},
		{Name: cloudflareZoneSSL, Arguments: []string{cloudflareZoneArg}, Input: noInput, Output: cloudflareZoneSSLJSON},
		{Name: gcsBucket, Arguments: []string{gcsBucketArg, gcsProjectArg}, Input: noInput, Output: gcsBucketJSON},
		{Name: awsS3Bucket, Arguments: []string{awsRegionArg, awsBucketArg, awsExpectedAccountArg}, Input: noInput, Output: awsS3BucketJSON},
		{Name: azureStorageAccount, Arguments: []string{azureSubscriptionArg, azureResourceGroupArg, azureStorageNameArg}, Input: noInput, Output: azureStorageAccountJSON},
		{Name: githubBranchRule, Arguments: []string{githubRepositoryArg, githubBranchArg}, Input: noInput, Output: githubBranchRuleJSON},
		{Name: salesforcePermissionSet, Arguments: []string{salesforcePermissionSetArg}, Input: salesforcePermissionSetInput, Output: salesforcePermissionSetOutput},
		{Name: sapSubaccountBeta, Arguments: []string{sapGlobalAccountArg, sapSubaccountArg}, Input: sapSubaccountInput, Output: sapSubaccountOutput},
		{Name: exportSonar, Input: journalNDJSON, Output: sonarIssueJSON},
		{Name: inspectCVERecord, Arguments: []string{cveIDArg}, Input: cveRecordJSON, Output: cveSnapshotJSON},
		{Name: inspectOpenVEX, Input: openVEXDocumentJSON, Output: openVEXSnapshotJSON},
		{Name: lintInTotoStatement, Input: inTotoStatementJSON, Output: inTotoLintJSON},
		{Name: ssvcCISACoordinator, Input: ssvcCISACoordinatorInputJSON, Output: ssvcCISACoordinatorDecisionJSON},
		{Name: inspectCSAFVEX, Input: csafVEXDocumentJSON, Output: csafVEXSnapshotJSON},
		{Name: lintSLSAProvenance, Input: inTotoStatementJSON, Output: slsaProvenanceLintJSON},
		{Name: inspectCycloneDXVEX, Input: cycloneDXVEXDocumentJSON, Output: cycloneDXVEXSnapshotJSON},
		{Name: exportGitLabCodeQuality, Input: journalNDJSON, Output: gitLabCodeQualityJSON},
		{Name: inspectNginxAutoindex, Input: nginxLocationConf, Output: nginxAutoindexSnapshotJSON},
		{Name: reviewDelta, Input: reviewJournalPairNDJSON, Output: reviewDeltaJSON},
		{Name: inspectHAProxyStatsSockets, Input: haProxyGlobalCfg, Output: haProxyStatsSocketsSnapshotJSON},
		{Name: gateReviewDelta, Arguments: []string{deltaBudgetArg}, Input: reviewJournalPairNDJSON, Output: noOutput},
		{Name: checkWorkflowPolicy, Arguments: []string{workflowPolicyIDArg, workflowPolicyRevisionArg}, Input: workflowPolicyRequestJSON, Output: workflowPolicyResultJSON},
		{Name: planCloudRunIngress, Arguments: []string{resourceAddress}, Input: terraformPlan, Output: configurationResult},
		{Name: checkRetryEffects, Arguments: []string{}, Input: retryEffectsTraceJSON, Output: retryEffectsResultJSON},
		{Name: planAzureKeyVault, Arguments: []string{resourceAddress}, Input: terraformPlan, Output: configurationResult},
		{Name: workflowCoverage, Input: noInput, Output: workflowCoverageJSON},
		{Name: planSQSEncryption, Arguments: []string{resourceAddress}, Input: terraformPlan, Output: configurationResult},
		{Name: checkApprovalIndependence, Input: approvalTraceJSON, Output: approvalResultJSON},
		{Name: planEC2Metadata, Arguments: []string{resourceAddress}, Input: terraformPlan, Output: configurationResult},
		{Name: checkAllocationCapacity, Arguments: []string{capacityLimitArg}, Input: capacityTraceJSON, Output: capacityResultJSON},
		{Name: planAzureWebApp, Arguments: []string{resourceAddress}, Input: terraformPlan, Output: configurationResult},
		{Name: checkCancellationCutoff, Input: cancellationTraceJSON, Output: cancellationResultJSON},
		{Name: planLambdaURLIAM, Arguments: []string{resourceAddress}, Input: terraformPlan, Output: configurationResult},
		{Name: checkFailureRecovery, Input: recoveryTraceJSON, Output: recoveryResultJSON},
		{Name: terraformCoverage, Input: noInput, Output: terraformCoverageJSON},
		{Name: checkLambdaURLSnapshot, Arguments: []string{lambdaExpectedARN}, Input: lambdaURLConfigJSON, Output: lambdaSnapshotResultJSON},
		{Name: inspectSQL, Input: sqlSource, Output: sqlSyntaxJSON},
		{Name: consultSQL, Input: sqlConsultInput, Output: sqlConsultOutput},
		{Name: reviewLogic, Arguments: []string{logicConsultArg}, Input: logicBundleInput, Output: logicBundleOutput},
		{Name: inspectReviewPackage, Arguments: []string{packageDigestArg}, Input: packageInputXML, Output: packageInspectionJSON},
	}
	return json.MarshalWrite(out, contract{Version: protocolVersion, Commands: actions, ExitCodes: exitCodes{Success: success, Failure: failure, Usage: usage, PolicyMismatch: mismatchExit, CandidateBudgetExceeded: candidateBudgetExit}})
}
