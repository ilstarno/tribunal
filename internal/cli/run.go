// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

import (
	"context"
	"fmt"
	"io"
	"strconv"

	"github.com/ilstarno/tribunal/internal/awsconfig"
	"github.com/ilstarno/tribunal/internal/azureconfig"
	"github.com/ilstarno/tribunal/internal/cloudflareconfig"
	"github.com/ilstarno/tribunal/internal/consult"
	"github.com/ilstarno/tribunal/internal/csafvex"
	"github.com/ilstarno/tribunal/internal/cverecord"
	"github.com/ilstarno/tribunal/internal/cyclonedxvex"
	"github.com/ilstarno/tribunal/internal/gcsconfig"
	"github.com/ilstarno/tribunal/internal/githubconfig"
	"github.com/ilstarno/tribunal/internal/haproxysnapshot"
	"github.com/ilstarno/tribunal/internal/ingest"
	"github.com/ilstarno/tribunal/internal/intotostatement"
	"github.com/ilstarno/tribunal/internal/kubesnapshot"
	"github.com/ilstarno/tribunal/internal/nginxsnapshot"
	"github.com/ilstarno/tribunal/internal/openvex"
	"github.com/ilstarno/tribunal/internal/operator"
	"github.com/ilstarno/tribunal/internal/plancheck"
	"github.com/ilstarno/tribunal/internal/projectmeta"
	"github.com/ilstarno/tribunal/internal/proof"
	"github.com/ilstarno/tribunal/internal/report"
	"github.com/ilstarno/tribunal/internal/reportview"
	"github.com/ilstarno/tribunal/internal/reviewmeta"
	"github.com/ilstarno/tribunal/internal/salesforcesnapshot"
	"github.com/ilstarno/tribunal/internal/sapsnapshot"
	"github.com/ilstarno/tribunal/internal/scan"
	"github.com/ilstarno/tribunal/internal/slsaprovenance"
	"github.com/ilstarno/tribunal/internal/ssvc"
	"github.com/ilstarno/tribunal/internal/usecase"
	"github.com/ilstarno/tribunal/internal/workflowintake"
	"github.com/ilstarno/tribunal/internal/workflowlogic"
)

type command string

const scanGo command = "scan-go"
const scanCheckout command = "scan"
const consultSchema command = "consult-schema"
const consultFinding command = "consult"
const decimalBase = 10
const lineBits = 32
const sarifIntake command = "ingest-sarif"
const provePolicy command = "prove-policy"
const checkWorkflow command = "check-workflow"
const checkRetryEffects command = "check-retry-effects"
const checkWorkflowPolicy command = "check-workflow-policy"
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
const caseEvidence command = "case-evidence"
const projectInventory command = "project-inventory"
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
const npmInventoryFormat = "npm"
const composerInventoryFormat = "composer"
const dotnetInventoryFormat = "dotnet-global"
const angularInventoryFormat = "angular"
const apackInventoryFormat = "apack"
const salesforceDXInventoryFormat = "salesforce-dx"
const listCoverage command = "coverage"
const showBuildVersion command = "version"
const replayCI command = "replay-ci"
const reviewStatus command = "review-status"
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
	verify    command = "verify"
	replay    command = "replay"
	usageText         = "usage: tribunal scan-scope CHECKOUT | tribunal scan-files CHECKOUT < FILES.json | tribunal advisories [--semver] [--coverage] (go|npm|cargo|nuget|pypi|pip-inspect|gradle|maven-tree|composer|yarn|yarn-modern|pnpm|cyclonedx|spdx) MANIFEST < OSV.json | tribunal review CHECKOUT JOURNAL | tribunal review-scope CHECKOUT JOURNAL | tribunal capabilities | tribunal rules | tribunal coverage | tribunal project-inventory (npm|salesforce-dx|apack|angular|composer|dotnet-global) < MANIFEST | tribunal check-sap-btp-subaccount-beta-features GLOBAL_ACCOUNT_ID SUBACCOUNT_ID < SUBACCOUNTS.json | tribunal check-sf-permission-set-modify-all-data EXPECTED_ID < QUERY.json | tribunal check-k8s-deployment-host-network NAMESPACE NAME < DEPLOYMENT.json | tribunal check-cloudflare-zone-ssl ZONE_ID | tribunal check-gcp-storage-bucket BUCKET EXPECTED_PROJECT_NUMBER | tribunal check-aws-s3-bucket REGION BUCKET EXPECTED_ACCOUNT | tribunal check-azure-storage-account SUBSCRIPTION RESOURCE_GROUP ACCOUNT | tribunal check-github-branch OWNER/REPO BRANCH | tribunal check-terraform-s3 ADDRESS < PLAN.json | tribunal check-terraform-alb-private ADDRESS < PLAN.json | tribunal check-terraform-rds-private ADDRESS < PLAN.json | tribunal check-terraform-cloud-run-internal ADDRESS < PLAN.json | tribunal check-terraform-azure-storage-network ADDRESS < PLAN.json | tribunal check-terraform-azure-key-vault-network ADDRESS < PLAN.json | tribunal review-packages | tribunal case-evidence CASE-ID < JOURNAL | tribunal version | tribunal doctor CHECKOUT | tribunal operator-guide | tribunal setup --install-agents CHECKOUT [claude] | tribunal prove-policy < MODEL | tribunal workflow-intake < ANSWERS.json | tribunal check-workflow < TRACE.json | tribunal check-workflow-policy POLICY_ID REVISION < REQUEST.json | tribunal check-retry-effects < TRACE.json | tribunal consult RULE PATH LINE | tribunal consult-schema | tribunal verify CHECKOUT JOURNAL < findings.json | tribunal replay < JOURNAL | tribunal replay-ci (junit|tap) MAX_CANDIDATES < JOURNAL | tribunal review-delta-gate MAX_CURRENT_ONLY < JOURNAL_PAIR.ndjson | tribunal review-delta < JOURNAL_PAIR.ndjson | tribunal review-status < JOURNAL | tribunal review-gate MAX_CANDIDATES < JOURNAL | tribunal cases < JOURNAL | tribunal ssvc-cisa-coordinator < INPUT.json | tribunal lint-slsa-provenance < STATEMENT.json | tribunal lint-in-toto-statement < STATEMENT.json | tribunal inspect-haproxy-stats-sockets < GLOBAL.cfg | tribunal inspect-nginx-autoindex < LOCATION.conf | tribunal inspect-cyclonedx-vex < BOM.json | tribunal inspect-csaf-vex < DOCUMENT.json | tribunal inspect-openvex < DOCUMENT.json | tribunal inspect-cve-record EXPECTED_CVE_ID < RECORD.json | tribunal disclosure-draft CASE-ID < JOURNAL | tribunal replay-html < JOURNAL | tribunal replay-gitlab-codequality < JOURNAL | tribunal replay-sonar < JOURNAL | tribunal replay-sarif < JOURNAL | tribunal replay-markdown < JOURNAL | tribunal ingest-sarif < SARIF | tribunal scan CHECKOUT | tribunal scan-go RELATIVE_PATH < SOURCE.go"
)

func Run(ctx context.Context, args []string, in io.Reader, out, stderr io.Writer) int {
	if len(args) == 0 {
		return showUsage(stderr)
	}
	var err error
	switch command(args[0]) {
	case help:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = writeUsage(out)
	case dependencyAdvisories:
		request, ok := parseAdvisoryArguments(args[1:])
		if !ok {
			return showUsage(stderr)
		}
		err = usecase.Advisories(ctx, request, in, out)
	case discover:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = capabilities(out)
	case listRules:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = scan.WriteRuleCatalog(out)
	case listReviewPackages:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = reviewmeta.WriteCatalog(out)
	case caseEvidence:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = usecase.CaseEvidence(ctx, args[1], in, out)
	case azureStorageAccount:
		if len(args) != azureAccountArity {
			return showUsage(stderr)
		}
		err = azureconfig.WriteStorageAccount(ctx, args[1], args[2], args[3], out)
	case sapSubaccountBeta:
		if len(args) != commandAndTwoValuesArity {
			return showUsage(stderr)
		}
		err = sapsnapshot.WriteBetaFeatures(ctx, args[1], args[2], in, out)
	case salesforcePermissionSet:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = salesforcesnapshot.WriteModifyAllData(ctx, args[1], in, out)
	case kubernetesDeploymentHostNetwork:
		if len(args) != commandAndTwoValuesArity {
			return showUsage(stderr)
		}
		err = kubesnapshot.WriteDeploymentHostNetwork(ctx, args[1], args[2], in, out)
	case cloudflareZoneSSL:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = cloudflareconfig.WriteZoneSSL(ctx, args[1], out)
	case gcsBucket:
		if len(args) != commandAndTwoValuesArity {
			return showUsage(stderr)
		}
		err = gcsconfig.WriteBucket(ctx, args[1], args[2], out)
	case awsS3Bucket:
		if len(args) != awsBucketArity {
			return showUsage(stderr)
		}
		err = awsconfig.WriteS3Bucket(ctx, args[1], args[2], args[3], out)
	case githubBranchRule:
		if len(args) != commandAndTwoValuesArity {
			return showUsage(stderr)
		}
		err = githubconfig.WriteBranchRule(ctx, args[1], args[2], out)
	case planS3:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = plancheck.WriteS3(ctx, args[1], in, out)
	case planAzureKeyVault:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = plancheck.WriteAzureKeyVaultNetwork(ctx, args[1], in, out)
	case planAzureStorage:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = plancheck.WriteAzureStorageNetwork(ctx, args[1], in, out)
	case planRDSAccess:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = plancheck.WriteRDSAccess(ctx, args[1], in, out)
	case planCloudRunIngress:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = plancheck.WriteCloudRunIngress(ctx, args[1], in, out)
	case planPrivateALB:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = plancheck.WritePrivateALB(ctx, args[1], in, out)
	case projectInventory:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		switch args[1] {
		case composerInventoryFormat:
			err = projectmeta.WriteComposer(ctx, in, out)
		case dotnetInventoryFormat:
			err = projectmeta.WriteDotnet(ctx, in, out)
		case npmInventoryFormat:
			err = projectmeta.WriteNPM(ctx, in, out)
		case angularInventoryFormat:
			err = projectmeta.WriteAngular(ctx, in, out)
		case salesforceDXInventoryFormat:
			err = projectmeta.WriteSalesforceDX(ctx, in, out)
		case apackInventoryFormat:
			err = projectmeta.WriteAPACK(ctx, in, out)
		default:
			return showUsage(stderr)
		}
	case listCoverage:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = scan.WriteCoverageCatalog(out)
	case showBuildVersion:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = writeBuildVersion(out)
	case consultSchema:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = consult.WriteProposalSchema(out)
	case consultFinding:
		if len(args) != consultArity {
			return showUsage(stderr)
		}
		line, parseErr := strconv.ParseUint(args[3], decimalBase, lineBits)
		if parseErr != nil || line == 0 {
			return showUsage(stderr)
		}
		err = consult.Run(ctx, consult.Finding{Rule: args[1], Path: args[2], Line: uint32(line)}, in, out)
	case sarifIntake:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = ingest.SARIF(ctx, in, out)
	case workflowIntake:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = workflowintake.Ask(ctx, in, out)
	case checkWorkflow:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = workflowlogic.Check(ctx, in, out)
	case checkRetryEffects:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = workflowlogic.CheckRetryEffects(ctx, in, out)
	case checkWorkflowPolicy:
		selected, ok := parseWorkflowPolicySelection(args)
		if !ok {
			return showUsage(stderr)
		}
		err = workflowlogic.CheckPolicy(ctx, selected, in, out)
	case provePolicy:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		var passed bool
		passed, err = proof.Check(ctx, in, out)
		if err == nil && !passed {
			return mismatchExit
		}
	case doctor:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = operator.Doctor(ctx, args[1], out)
	case guide:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = operator.Guide(out)
	case setup:
		if (len(args) != setupArity && len(args) != setupClientArity) || args[1] != installAgents {
			return showUsage(stderr)
		}
		var client string
		if len(args) == setupClientArity {
			client = args[3]
		}
		err = operator.Setup(ctx, args[2], client, out)
	case reviewCheckout:
		if len(args) != commandAndTwoValuesArity {
			return showUsage(stderr)
		}
		err = usecase.ScanReview(ctx, args[1], args[2], out)
	case reviewScope:
		if len(args) != commandAndTwoValuesArity {
			return showUsage(stderr)
		}
		err = usecase.StrictReview(ctx, args[1], args[2], out)
	case scanScope:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = scan.ScopedCheckout(ctx, args[1], nil, out)
	case scanFiles:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = scan.ScopedFiles(ctx, args[1], in, out)
	case scanCheckout:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = scan.Checkout(ctx, args[1], out)
	case scanGo:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = scan.Go(ctx, args[1], in, out)
	case verify:
		if len(args) != commandAndTwoValuesArity {
			return showUsage(stderr)
		}
		err = usecase.Review(ctx, args[1], args[2], in, out)
	case replayCI:
		return runCIReplay(ctx, args, in, out, stderr)
	case reviewStatus:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = usecase.ReviewStatus(ctx, in, out)
	case gateReview:
		return runCandidateGate(ctx, args, in, stderr, usecase.ReviewCandidateCount, candidateBudgetDiagnostic)
	case gateReviewDelta:
		return runCandidateGate(ctx, args, in, stderr, usecase.ReviewDeltaCurrentOnlyCount, deltaBudgetDiagnostic)
	case replay:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = usecase.Replay(ctx, in, out)
	case exportCases:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = usecase.Export(ctx, in, out, report.Cases)
	case ssvcCISACoordinator:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = ssvc.Evaluate(ctx, in, out)
	case lintSLSAProvenance:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = slsaprovenance.Lint(ctx, in, out)
	case lintInTotoStatement:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = intotostatement.Lint(ctx, in, out)
	case reviewDelta:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = usecase.ReviewDelta(ctx, in, out)
	case inspectHAProxyStatsSockets:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = haproxysnapshot.Inspect(ctx, in, out)
	case inspectNginxAutoindex:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = nginxsnapshot.Inspect(ctx, in, out)
	case inspectCycloneDXVEX:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = cyclonedxvex.Inspect(ctx, in, out)
	case inspectCSAFVEX:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = csafvex.Inspect(ctx, in, out)
	case inspectOpenVEX:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = openvex.Inspect(ctx, in, out)
	case inspectCVERecord:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = cverecord.Inspect(ctx, args[1], in, out)
	case disclosureDraft:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = usecase.DisclosureDraft(ctx, args[1], in, out)
	case exportHTML:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = usecase.Export(ctx, in, out, reportview.HTML)
	case exportGitLabCodeQuality:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = usecase.Export(ctx, in, out, reportview.GitLabCodeQuality)
	case exportSonar:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = usecase.Export(ctx, in, out, reportview.Sonar)
	case exportSARIF:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = usecase.Export(ctx, in, out, reportview.SARIF)
	case exportMarkdown:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = usecase.Export(ctx, in, out, reportview.Markdown)
	default:
		return showUsage(stderr)
	}
	if err != nil {
		fmt.Fprintln(stderr, "tribunal:", err)
		return failure
	}
	return success
}

func showUsage(out io.Writer) int {
	_ = writeUsage(out)
	return usage
}

func writeUsage(out io.Writer) error {
	body := usageText + "\n"
	written, err := io.WriteString(out, body)
	if err == nil && written != len(body) {
		return io.ErrShortWrite
	}
	return err
}
