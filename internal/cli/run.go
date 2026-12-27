// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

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
	"github.com/ilstarno/tribunal/internal/lambdaurl"
	"github.com/ilstarno/tribunal/internal/nginxsnapshot"
	"github.com/ilstarno/tribunal/internal/openvex"
	"github.com/ilstarno/tribunal/internal/operator"
	"github.com/ilstarno/tribunal/internal/plancheck"
	"github.com/ilstarno/tribunal/internal/projectmeta"
	"github.com/ilstarno/tribunal/internal/proof"
	"github.com/ilstarno/tribunal/internal/report"
	"github.com/ilstarno/tribunal/internal/reportview"
	"github.com/ilstarno/tribunal/internal/reviewmeta"
	"github.com/ilstarno/tribunal/internal/reviewpack"
	"github.com/ilstarno/tribunal/internal/salesforcesnapshot"
	"github.com/ilstarno/tribunal/internal/sapsnapshot"
	"github.com/ilstarno/tribunal/internal/scan"
	"github.com/ilstarno/tribunal/internal/slsaprovenance"
	"github.com/ilstarno/tribunal/internal/sqlsyntax"
	"github.com/ilstarno/tribunal/internal/ssvc"
	"github.com/ilstarno/tribunal/internal/usecase"
	"github.com/ilstarno/tribunal/internal/workflowintake"
	"github.com/ilstarno/tribunal/internal/workflowlogic"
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
	case inspectReviewPackage:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = reviewpack.Inspect(ctx, args[1], in, out)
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
	case planEC2Metadata:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = plancheck.WriteEC2Metadata(ctx, args[1], in, out)
	case planSQSEncryption:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = plancheck.WriteSQSEncryption(ctx, args[1], in, out)
	case checkLambdaURLSnapshot:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = lambdaurl.CheckSnapshot(ctx, args[1], in, out)
	case planLambdaURLIAM:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = plancheck.WriteLambdaURLIAM(ctx, args[1], in, out)
	case planAzureWebApp:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = plancheck.WriteAzureWebAppHTTPS(ctx, args[1], in, out)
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
		write, ok := projectmeta.Lookup(projectmeta.Format(args[1]))
		if !ok {
			return showUsage(stderr)
		}
		err = write(ctx, in, out)
	case inspectSQL:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = sqlsyntax.Write(ctx, in, out)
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
	case reviewLogic:
		switch len(args) {
		case commandOnlyArity:
			err = workflowlogic.WriteBundle(ctx, in, out)
		case commandAndValueArity:
			if args[1] != consultLogicFlag {
				return showUsage(stderr)
			}
			err = consult.RunLogic(ctx, in, out)
		default:
			return showUsage(stderr)
		}
	case consultSQL:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = consult.RunSQL(ctx, in, out)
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
	case terraformCoverage:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = writeTerraformCoverage(ctx, out)
	case workflowCoverage:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = workflowlogic.WriteCoverage(ctx, out)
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
	case checkFailureRecovery:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = workflowlogic.CheckFailureRecovery(ctx, in, out)
	case checkCancellationCutoff:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = workflowlogic.CheckCancellationCutoff(ctx, in, out)
	case checkAllocationCapacity:
		limit, ok := parseCapacityLimit(args)
		if !ok {
			return showUsage(stderr)
		}
		err = workflowlogic.CheckAllocationCapacity(ctx, limit, in, out)
	case checkApprovalIndependence:
		if len(args) != commandOnlyArity {
			return showUsage(stderr)
		}
		err = workflowlogic.CheckApprovalIndependence(ctx, in, out)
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
	case reviewStatusNote:
		if len(args) != commandAndValueArity {
			return showUsage(stderr)
		}
		err = usecase.ReviewStatusNote(ctx, args[1], in, out)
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
	body := usagePrefix + strings.Join(slices.Collect(projectmeta.Formats()), "|") + usageSuffix + "\n"
	written, err := io.WriteString(out, body)
	if err == nil && written != len(body) {
		return io.ErrShortWrite
	}
	return err
}
