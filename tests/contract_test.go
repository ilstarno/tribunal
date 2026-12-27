// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"io"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

const (
	capabilityCommand              = "capabilities"
	inspectCycloneDXVEXCommand     = "inspect-cyclonedx-vex"
	contractVersion                = 1
	contractCommandCount           = 78
	inspectReviewPackageCommand    = "inspect-review-package"
	reviewLogicCommand             = "review-logic"
	consultSQLCommand              = "consult-sql"
	inspectSQLCommand              = "inspect-sql"
	lambdaURLSnapshotCommand       = "check-aws-lambda-url-config"
	terraformCoverageCommand       = "terraform-coverage"
	checkRecoveryCommand           = "check-failure-recovery"
	lambdaURLPlanCommand           = "check-terraform-lambda-url-iam"
	checkCancellationCommand       = "check-cancellation-cutoff"
	azureWebAppPlanCommand         = "check-terraform-azure-web-app-https-only"
	checkCapacityCommand           = "check-allocation-capacity"
	ec2MetadataPlanCommand         = "check-terraform-ec2-imdsv2"
	checkApprovalCommand           = "check-approval-independence"
	sqsSSEPlanCommand              = "check-terraform-sqs-managed-sse"
	azureKeyVaultPlanCommand       = "check-terraform-azure-key-vault-network"
	checkRetryEffectsCommand       = "check-retry-effects"
	workflowIntakeCommand          = "workflow-intake"
	checkWorkflowCommand           = "check-workflow"
	checkWorkflowPolicyCommand     = "check-workflow-policy"
	inspectNginxAutoindexCommand   = "inspect-nginx-autoindex"
	replayGitLabCodeQualityCommand = "replay-gitlab-codequality"
	k8sDeploymentCommand           = "check-k8s-deployment-host-network"
	cloudflareZoneCommand          = "check-cloudflare-zone-ssl"
	cloudflareZoneOutput           = "tribunal-cloudflare-zone-ssl-configuration-json"
	azureAccountCommand            = "check-azure-storage-account"
	gcsBucketCommand               = "check-gcp-storage-bucket"
	awsBucketCommand               = "check-aws-s3-bucket"
	githubBranchCommand            = "check-github-branch"
)

type blockedInput struct{}

func (blockedInput) Read([]byte) (int, error) { return 0, errors.New("unexpected stdin read") }

func TestCapabilitiesContract(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := cli.Run(t.Context(), []string{capabilityCommand}, blockedInput{}, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("unexpected CLI result %d: %s", code, &stderr)
	}
	var manifest struct {
		Version  int `json:"version"`
		Commands []struct {
			Name      string   `json:"name"`
			Arguments []string `json:"arguments"`
			Input     string   `json:"stdin"`
			Output    string   `json:"stdout"`
			Writes    []string `json:"writes"`
		} `json:"commands"`
		ExitCodes map[string]int `json:"exit_codes"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &manifest, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if manifest.Version != contractVersion || len(manifest.Commands) != contractCommandCount || manifest.ExitCodes["usage"] != 2 || manifest.ExitCodes["candidate_budget_exceeded"] != 4 {
		t.Fatal(stdout.String())
	}
	for i, expected := range []string{capabilityCommand, consultSchemaCommand, "consult", "ingest-sarif", "prove-policy", checkWorkflowCommand, workflowIntakeCommand, "doctor", "operator-guide", "setup", "review", "scan", "scan-go", "verify", "replay", "cases", "replay-html", "advisories", "scan-scope", "scan-files", rulesCommand, disclosureCommand, replaySARIFCommand, replayMarkdownCommand, scopedReviewCommand, projectInventoryCommand, s3Command, albCommand, rdsPrivateCommand, coverageCommand, buildVersionCommand, reviewGateCommand, "review-packages", "case-evidence", reviewStatusCommand, reviewStatusNoteCommand, ciReplayCommand, azStorageCommand, k8sDeploymentCommand, cloudflareZoneCommand, gcsBucketCommand, awsBucketCommand, azureAccountCommand, githubBranchCommand, sfPermissionSetCommand, sapBetaCommand, replaySonarCommand, inspectCVERecordCommand, inspectOpenVEXCommand, lintInTotoStatementCommand, ssvcCISACoordinatorCommand, inspectCSAFVEXCommand, lintSLSAProvenanceCommand, inspectCycloneDXVEXCommand, replayGitLabCodeQualityCommand, inspectNginxAutoindexCommand, reviewDeltaCommand, inspectHAProxyStatsSocketsCommand, reviewDeltaGateCommand, checkWorkflowPolicyCommand, cloudRunPlanCommand, checkRetryEffectsCommand, azureKeyVaultPlanCommand, workflowCoverageCommand, sqsSSEPlanCommand, checkApprovalCommand, ec2MetadataPlanCommand, checkCapacityCommand, azureWebAppPlanCommand, checkCancellationCommand, lambdaURLPlanCommand, checkRecoveryCommand, terraformCoverageCommand, lambdaURLSnapshotCommand, inspectSQLCommand, consultSQLCommand, reviewLogicCommand, inspectReviewPackageCommand} {
		got := manifest.Commands[i]
		if expected == inspectReviewPackageCommand && (len(got.Arguments) != 1 || got.Arguments[0] != "expected_sha256" || got.Input != "tribunal-review-package-update-xml" || got.Output != "tribunal-review-package-inspection-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected external package capability: %+v", got)
		}
		if expected == reviewLogicCommand && (len(got.Arguments) != 1 || got.Arguments[0] != "consult_optional" || got.Input != "tribunal-workflow-bundle-json-or-consultation-ndjson" || got.Output != "tribunal-workflow-review-json-or-consultation-ndjson" || len(got.Writes) != 0) {
			t.Fatalf("unexpected logic review capability: %+v", got)
		}
		if expected == consultSQLCommand && (len(got.Arguments) != 0 || got.Input != "tribunal-sql-consultation-input-ndjson" || got.Output != "tribunal-sql-consultation-output-ndjson" || len(got.Writes) != 0) {
			t.Fatalf("unexpected SQL consultation capability: %+v", got)
		}
		if expected == inspectSQLCommand && (len(got.Arguments) != 0 || got.Input != "sql_source" || got.Output != "tribunal-sql-syntax-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected SQL syntax capability: %+v", got)
		}
		if expected == workflowCoverageCommand && (len(got.Arguments) != 0 || got.Input != "none" ||
			got.Output != "tribunal-workflow-coverage-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected workflow coverage capability: %+v", got)
		}
		if expected == lambdaURLSnapshotCommand && (len(got.Arguments) != 1 || got.Arguments[0] != "expected_function_arn" ||
			got.Input != "aws-lambda-get-function-url-config-json" || got.Output != "tribunal-lambda-url-configuration-result-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected Lambda URL snapshot contract: %+v", got)
		}
		if expected == reviewStatusNoteCommand && (len(got.Arguments) != 1 || got.Arguments[0] != "note" ||
			got.Input != "tribunal-journal-ndjson" || got.Output != "tribunal-review-status-note-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected status-note contract: %+v", got)
		}
		if expected == checkRecoveryCommand && (len(got.Arguments) != 0 ||
			got.Input != "tribunal-recovery-trace-json" || got.Output != "tribunal-recovery-result-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected recovery contract: %+v", got)
		}
		if expected == checkCancellationCommand && (len(got.Arguments) != 0 ||
			got.Input != "tribunal-cancellation-trace-json" || got.Output != "tribunal-cancellation-result-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected cancellation contract: %+v", got)
		}
		if expected == checkCapacityCommand && (len(got.Arguments) != 1 || got.Arguments[0] != "max_units" ||
			got.Input != "tribunal-capacity-trace-json" || got.Output != "tribunal-capacity-result-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected capacity trace capability: %+v", got)
		}
		if expected == checkApprovalCommand && (len(got.Arguments) != 0 || got.Input != "tribunal-approval-trace-json" ||
			got.Output != "tribunal-approval-result-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected approval trace capability: %+v", got)
		}
		if expected == checkRetryEffectsCommand && (len(got.Arguments) != 0 || got.Input != "tribunal-retry-effects-trace-json" ||
			got.Output != "tribunal-retry-effects-result-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected retry effects capability: %+v", got)
		}
		if expected == checkWorkflowPolicyCommand && (len(got.Arguments) != 2 || got.Arguments[0] != "policy_id" ||
			got.Arguments[1] != "policy_revision" || got.Input != "tribunal-workflow-policy-request-json" ||
			got.Output != "tribunal-workflow-policy-result-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected workflow policy command contract: %+v", got)
		}
		if expected == workflowIntakeCommand && (len(got.Arguments) != 0 || got.Input != "workflow_intake_answers_json" || got.Output != "tribunal-workflow-intake-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected workflow intake command contract: %+v", got)
		}
		if expected == checkWorkflowCommand && (len(got.Arguments) != 0 || got.Input != "workflow_trace_json" || got.Output != "tribunal-workflow-result-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected workflow trace command contract: %+v", got)
		}
		if expected == azureAccountCommand && (len(got.Arguments) != 3 || got.Arguments[0] != "subscription" || got.Arguments[1] != "resource_group" || got.Arguments[2] != "account" || got.Input != "none" || got.Output != "tribunal-azure-storage-account-configuration-json") {
			t.Fatalf("unexpected Azure command contract: %+v", got)
		}
		if expected == ssvcCISACoordinatorCommand && (len(got.Arguments) != 0 || got.Input != "tribunal-ssvc-cisa-coordinator-input-json" || got.Output != "tribunal-ssvc-cisa-coordinator-decision-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected SSVC coordinator command contract: %+v", got)
		}
		if expected == lintInTotoStatementCommand && (len(got.Arguments) != 0 || got.Input != "in-toto-statement-v1-json" || got.Output != "tribunal-in-toto-statement-lint-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected in-toto lint command contract: %+v", got)
		}
		if expected == lintSLSAProvenanceCommand && (len(got.Arguments) != 0 || got.Input != "in-toto-statement-v1-json" || got.Output != "tribunal-slsa-provenance-lint-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected SLSA provenance command contract: %+v", got)
		}
		if expected == inspectCycloneDXVEXCommand && (len(got.Arguments) != 0 || got.Input != "cyclonedx-1.6-json" || got.Output != "tribunal-cyclonedx-vex-status-snapshot-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected CycloneDX VEX state summary command contract: %+v", got)
		}
		if expected == inspectCSAFVEXCommand && (len(got.Arguments) != 0 || got.Input != "csaf-vex-2.0-json" || got.Output != "tribunal-csaf-vex-status-snapshot-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected CSAF VEX snapshot command contract: %+v", got)
		}
		if expected == inspectOpenVEXCommand && (len(got.Arguments) != 0 || got.Input != "openvex-0.2.0-json" || got.Output != "tribunal-openvex-status-snapshot-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected OpenVEX snapshot command contract: %+v", got)
		}
		if expected == inspectCVERecordCommand && (len(got.Arguments) != 1 || got.Arguments[0] != "expected_cve_id" || got.Input != "cve-record-format-5.2-json" || got.Output != "tribunal-cve-record-snapshot-json") {
			t.Fatalf("unexpected CVE Record snapshot command contract: %+v", got)
		}
		if expected == reviewDeltaCommand && (len(got.Arguments) != 0 || got.Input != "tribunal-journal-pair-ndjson" || got.Output != "tribunal-review-delta-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected review-delta command contract: %+v", got)
		}
		if expected == reviewDeltaGateCommand && (len(got.Arguments) != 1 || got.Arguments[0] != "max_current_only" || got.Input != "tribunal-journal-pair-ndjson" || got.Output != "none" || len(got.Writes) != 0) {
			t.Fatalf("unexpected review-delta-gate command contract: %+v", got)
		}
		if expected == inspectHAProxyStatsSocketsCommand && (len(got.Arguments) != 0 || got.Input != "haproxy-global-cfg" || got.Output != "tribunal-haproxy-stats-sockets-snapshot-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected HAProxy command contract: %+v", got)
		}
		if expected == inspectNginxAutoindexCommand && (len(got.Arguments) != 0 || got.Input != "nginx-location-conf" || got.Output != "tribunal-nginx-autoindex-snapshot-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected NGINX autoindex command contract: %+v", got)
		}
		if expected == replayGitLabCodeQualityCommand && (len(got.Arguments) != 0 || got.Input != "tribunal-journal-ndjson" || got.Output != "gitlab-code-quality-json" || len(got.Writes) != 0) {
			t.Fatalf("unexpected GitLab Code Quality export contract: %+v", got)
		}
		if expected == replaySonarCommand && (len(got.Arguments) != 0 || got.Input != "tribunal-journal-ndjson" || got.Output != "sonarqube-generic-issues-json") {
			t.Fatalf("unexpected SonarQube replay command contract: %+v", got)
		}
		if expected == sapBetaCommand && (len(got.Arguments) != 2 || got.Arguments[0] != "global_account_id" || got.Arguments[1] != "subaccount_id" || got.Input != "sap_btp_subaccounts_json" || got.Output != "tribunal-sap-btp-subaccount-beta-features-json") {
			t.Fatalf("unexpected SAP BTP snapshot command contract: %+v", got)
		}
		if expected == sfPermissionSetCommand && (len(got.Arguments) != 1 || got.Arguments[0] != "expected_permission_set_id" || got.Input != "salesforce_permission_set_query_json" || got.Output != "tribunal-salesforce-permission-set-modify-all-data-json") {
			t.Fatalf("unexpected Salesforce snapshot command contract: %+v", got)
		}
		if expected == k8sDeploymentCommand && (len(got.Arguments) != 2 || got.Arguments[0] != "namespace" || got.Arguments[1] != "name" || got.Input != "kubernetes_deployment_json" || got.Output != "tribunal-k8s-deployment-host-network-json") {
			t.Fatalf("unexpected Kubernetes command contract: %+v", got)
		}
		if expected == cloudflareZoneCommand && (len(got.Arguments) != 1 || got.Arguments[0] != "zone_id" || got.Input != "none" || got.Output != cloudflareZoneOutput) {
			t.Fatalf("unexpected Cloudflare command contract: %+v", got)
		}
		if expected == gcsBucketCommand && (len(got.Arguments) != 2 || got.Arguments[0] != "bucket" || got.Arguments[1] != "expected_project_number" || got.Input != "none" || got.Output != "tribunal-gcp-storage-bucket-configuration-json") {
			t.Fatalf("unexpected Cloud Storage command contract: %+v", got)
		}
		if expected == awsBucketCommand && (len(got.Arguments) != 3 || got.Arguments[0] != "region" || got.Arguments[1] != "bucket" || got.Arguments[2] != "expected_account" || got.Input != "none" || got.Output != "tribunal-aws-s3-bucket-configuration-json") {
			t.Fatalf("unexpected AWS command contract: %+v", got)
		}
		if expected == githubBranchCommand && (len(got.Arguments) != 2 || got.Arguments[0] != "owner_repository" || got.Arguments[1] != "branch" || got.Input != "none" || got.Output != "tribunal-github-branch-rule-json") {
			t.Fatalf("unexpected GitHub command contract: %+v", got)
		}
		if (expected == s3Command || expected == albCommand || expected == rdsPrivateCommand || expected == cloudRunPlanCommand || expected == azStorageCommand || expected == sqsSSEPlanCommand || expected == ec2MetadataPlanCommand || expected == azureKeyVaultPlanCommand || expected == azureWebAppPlanCommand || expected == lambdaURLPlanCommand) && (len(got.Arguments) != 1 || got.Arguments[0] != "resource_address" || got.Input != "terraform_plan_json" || got.Output != "configuration_result_json") {
			t.Fatalf("unexpected Terraform plan command contract: %+v", got)
		}
		if got.Name != expected || got.Input == "" || got.Output == "" || ((expected == "verify" || expected == "setup" || expected == "review" || expected == scopedReviewCommand) != (len(got.Writes) == 1)) {
			t.Fatal(stdout.String())
		}
	}
	if code := cli.Run(t.Context(), []string{capabilityCommand, "extra"}, blockedInput{}, io.Discard, io.Discard); code != 2 {
		t.Fatalf("wanted usage error, got %d", code)
	}
}
