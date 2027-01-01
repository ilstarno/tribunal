// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

import "github.com/ilstarno/tribunal/internal/workflowlogic"

type command string

const scanGo command = "scan-go"
const scanCheckout command = "scan"
const consultSchema command = "consult-schema"
const consultFinding command = "consult"
const consultSQL command = "consult-sql"
const reviewLogic command = command(workflowlogic.ReviewLogicCommand)
const consultLogicFlag = "--consult"
const decimalBase = 10
const lineBits = 32
const sarifIntake command = "ingest-sarif"
const provePolicy command = "prove-policy"
const checkWorkflow command = command(workflowlogic.CheckWorkflowCommand)
const checkFailureRecovery command = command(workflowlogic.CheckFailureRecoveryCommand)
const checkCancellationCutoff command = command(workflowlogic.CheckCancellationCutoffCommand)
const checkAllocationCapacity command = command(workflowlogic.CheckAllocationCapacityCommand)
const checkApprovalIndependence command = command(workflowlogic.CheckApprovalIndependenceCommand)
const checkRetryEffects command = command(workflowlogic.CheckRetryEffectsCommand)
const checkWorkflowPolicy command = "check-workflow-policy"
const terraformCoverage command = "terraform-coverage"
const workflowCoverage command = "workflow-coverage"
const workflowIntake command = "workflow-intake"
const doctor command = "doctor"
const guide command = "operator-guide"
const setup command = "setup"
const help command = "--help"
const installAgents = "--install-agents"
const reviewCheckout command = "review"
const reviewScope command = "review-scope"
const scanScope command = "scan-scope"
const scanFiles command = "scan-files"
const discover command = "capabilities"
const listRules command = "rules"
const listReviewPackages command = "review-packages"
const inspectReviewPackage command = "inspect-review-package"
const caseEvidence command = "case-evidence"
const projectInventory command = "project-inventory"
const inspectSQL command = "inspect-sql"
const planEC2Metadata command = "check-terraform-ec2-imdsv2"
const planSQSEncryption command = "check-terraform-sqs-managed-sse"
const checkLambdaURLSnapshot command = "check-aws-lambda-url-config"
const planLambdaURLIAM command = "check-terraform-lambda-url-iam"
const planAzureWebApp command = "check-terraform-azure-web-app-https-only"
const planAzureKeyVault command = "check-terraform-azure-key-vault-network"
const planAzureStorage command = "check-terraform-azure-storage-network"
const planPrivateALB command = "check-terraform-alb-private"
const planCloudRunIngress command = "check-terraform-cloud-run-internal"
const planRDSAccess command = "check-terraform-rds-private"
const azureStorageAccount command = "check-azure-storage-account"
const sapSubaccountBeta command = "check-sap-btp-subaccount-beta-features"
const salesforcePermissionSet command = "check-sf-permission-set-modify-all-data"
const kubernetesDeploymentHostNetwork command = "check-k8s-deployment-host-network"
const cloudflareZoneSSL command = "check-cloudflare-zone-ssl"
const gcsBucket command = "check-gcp-storage-bucket"
const awsS3Bucket command = "check-aws-s3-bucket"
const githubBranchRule command = "check-github-branch"
const planS3 command = "check-terraform-s3"
const listCoverage command = "coverage"
const showBuildVersion command = "version"
const replayCI command = "replay-ci"
const reviewStatus command = "review-status"
const reviewStatusNote command = "review-status-note"
const gateReview command = "review-gate"
const candidateBudgetBits = 32
const dependencyAdvisories command = "advisories"
const exportCases command = "cases"
const inspectOpenVEX command = "inspect-openvex"
const inspectCSAFVEX command = "inspect-csaf-vex"
const inspectCycloneDXVEX command = "inspect-cyclonedx-vex"
const lintInTotoStatement command = "lint-in-toto-statement"
const lintSLSAProvenance command = "lint-slsa-provenance"
const ssvcCISACoordinator command = "ssvc-cisa-coordinator"
const inspectCVERecord command = "inspect-cve-record"
const disclosureDraft command = "disclosure-draft"
const exportHTML command = "replay-html"
const exportSonar command = "replay-sonar"
const exportGitLabCodeQuality command = "replay-gitlab-codequality"
const inspectNginxAutoindex command = "inspect-nginx-autoindex"
const inspectHAProxyStatsSockets command = "inspect-haproxy-stats-sockets"
const reviewDelta command = "review-delta"
const gateReviewDelta command = "review-delta-gate"
const exportSARIF command = "replay-sarif"
const exportMarkdown command = "replay-markdown"

const (
	commandOnlyArity         = 1
	commandAndValueArity     = 2
	commandAndTwoValuesArity = 3
	consultArity             = 4
	awsBucketArity           = 4
	azureAccountArity        = 4
	setupArity               = 3
	setupClientArity         = 4
)

const (
	verify      command = "verify"
	replay      command = "replay"
	usagePrefix         = "usage: tribunal scan-scope CHECKOUT" +
		" | tribunal scan-files CHECKOUT < FILES.json" +
		" | tribunal advisories [--semver] [--coverage] (go|npm|cargo|nuget|pypi|pip-inspect|gradle|maven-tree|composer|yarn|yarn-modern|pnpm|cyclonedx|spdx) MANIFEST < OSV.json" +
		" | tribunal review CHECKOUT JOURNAL" +
		" | tribunal review-scope CHECKOUT JOURNAL" +
		" | tribunal capabilities" +
		" | tribunal rules" +
		" | tribunal coverage" +
		" | tribunal project-inventory ("
	usageSuffix = ") < MANIFEST" +
		" | tribunal inspect-sql < SOURCE.sql" +
		" | tribunal check-sap-btp-subaccount-beta-features GLOBAL_ACCOUNT_ID SUBACCOUNT_ID < SUBACCOUNTS.json" +
		" | tribunal check-sf-permission-set-modify-all-data EXPECTED_ID < QUERY.json" +
		" | tribunal check-k8s-deployment-host-network NAMESPACE NAME < DEPLOYMENT.json" +
		" | tribunal check-cloudflare-zone-ssl ZONE_ID" +
		" | tribunal check-gcp-storage-bucket BUCKET EXPECTED_PROJECT_NUMBER" +
		" | tribunal check-aws-s3-bucket REGION BUCKET EXPECTED_ACCOUNT" +
		" | tribunal check-azure-storage-account SUBSCRIPTION RESOURCE_GROUP ACCOUNT" +
		" | tribunal check-github-branch OWNER/REPO BRANCH" +
		" | tribunal check-terraform-s3 ADDRESS < PLAN.json" +
		" | tribunal check-terraform-alb-private ADDRESS < PLAN.json" +
		" | tribunal check-terraform-rds-private ADDRESS < PLAN.json" +
		" | tribunal check-terraform-cloud-run-internal ADDRESS < PLAN.json" +
		" | tribunal check-terraform-azure-storage-network ADDRESS < PLAN.json" +
		" | tribunal check-terraform-azure-key-vault-network ADDRESS < PLAN.json" +
		" | tribunal check-terraform-sqs-managed-sse ADDRESS < PLAN.json" +
		" | tribunal check-terraform-ec2-imdsv2 ADDRESS < PLAN.json" +
		" | tribunal check-terraform-lambda-url-iam ADDRESS < PLAN.json" +
		" | tribunal check-aws-lambda-url-config EXPECTED_ARN < CONFIG.json" +
		" | tribunal check-terraform-azure-web-app-https-only ADDRESS < PLAN.json" +
		" | tribunal review-packages" +
		" | tribunal inspect-review-package EXPECTED_SHA256 < PACKAGE.xml" +
		" | tribunal case-evidence CASE-ID < JOURNAL" +
		" | tribunal version" +
		" | tribunal doctor CHECKOUT" +
		" | tribunal operator-guide" +
		" | tribunal setup --install-agents CHECKOUT [claude]" +
		" | tribunal prove-policy < MODEL" +
		" | tribunal workflow-intake < ANSWERS.json" +
		" | tribunal check-workflow < TRACE.json" +
		" | tribunal check-workflow-policy POLICY_ID REVISION < REQUEST.json" +
		" | tribunal check-retry-effects < TRACE.json" +
		" | tribunal check-approval-independence < TRACE.json" +
		" | tribunal check-allocation-capacity MAX_UNITS < TRACE.json" +
		" | tribunal check-cancellation-cutoff < TRACE.json" +
		" | tribunal check-failure-recovery < TRACE.json" +
		" | tribunal workflow-coverage | tribunal terraform-coverage" +
		" | tribunal consult RULE PATH LINE" +
		" | tribunal consult-sql" +
		" | tribunal review-logic [--consult] < BUNDLE" +
		" | tribunal consult-schema" +
		" | tribunal verify CHECKOUT JOURNAL < findings.json" +
		" | tribunal replay < JOURNAL" +
		" | tribunal replay-ci (junit|tap) MAX_CANDIDATES < JOURNAL" +
		" | tribunal review-delta-gate MAX_CURRENT_ONLY < JOURNAL_PAIR.ndjson" +
		" | tribunal review-delta < JOURNAL_PAIR.ndjson" +
		" | tribunal review-status < JOURNAL" +
		" | tribunal review-status-note NOTE < JOURNAL" +
		" | tribunal review-gate MAX_CANDIDATES < JOURNAL" +
		" | tribunal cases < JOURNAL" +
		" | tribunal ssvc-cisa-coordinator < INPUT.json" +
		" | tribunal lint-slsa-provenance < STATEMENT.json" +
		" | tribunal lint-in-toto-statement < STATEMENT.json" +
		" | tribunal inspect-haproxy-stats-sockets < GLOBAL.cfg" +
		" | tribunal inspect-nginx-autoindex < LOCATION.conf" +
		" | tribunal inspect-cyclonedx-vex < BOM.json" +
		" | tribunal inspect-csaf-vex < DOCUMENT.json" +
		" | tribunal inspect-openvex < DOCUMENT.json" +
		" | tribunal inspect-cve-record EXPECTED_CVE_ID < RECORD.json" +
		" | tribunal disclosure-draft CASE-ID < JOURNAL" +
		" | tribunal replay-html < JOURNAL" +
		" | tribunal replay-gitlab-codequality < JOURNAL" +
		" | tribunal replay-sonar < JOURNAL" +
		" | tribunal replay-sarif < JOURNAL" +
		" | tribunal replay-markdown < JOURNAL" +
		" | tribunal ingest-sarif < SARIF" +
		" | tribunal scan CHECKOUT" +
		" | tribunal scan-go RELATIVE_PATH < SOURCE.go"
)
