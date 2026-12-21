// Project: Tribunal contributors
// Author: Indrit Zeqiri

package cli

import (
	"context"
	"encoding/json/v2"
	"io"
)

const (
	terraformCoverageVersion = 1
	terraformCoverageSource  = "saved-terraform-plan-json"
	terraformVerification    = ".github/scripts/verify-terraform-plans.sh"
)

type terraformCoverageReport struct {
	Version      int                 `json:"version"`
	Evidence     string              `json:"evidence"`
	Verification string              `json:"verification_fixture"`
	Checks       []terraformControl  `json:"checks"`
	Unreviewed   []terraformResource `json:"unreviewed_examples"`
}

func writeTerraformCoverage(ctx context.Context, out io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return json.MarshalWrite(out, terraformCoverageReport{
		Version: terraformCoverageVersion, Evidence: terraformCoverageSource,
		Verification: terraformVerification,
		Checks:       terraformChecks(), Unreviewed: unreviewedTerraformExamples(),
	})
}

func terraformChecks() []terraformControl {
	return []terraformControl{
		{Provider: awsTerraform, Resource: "aws_db_instance", Control: "aws-rds-public-access-disabled",
			Command: planRDSAccess, Settings: []string{"publicly_accessible"}},
		{Provider: awsTerraform, Resource: "aws_instance", Control: "aws-ec2-imdsv1-disabled",
			Command: planEC2Metadata, Settings: []string{"metadata_options[0].http_endpoint", "metadata_options[0].http_tokens"}},
		{Provider: awsTerraform, Resource: "aws_lambda_function_url", Control: "aws-lambda-url-iam-required",
			Command: planLambdaURLIAM, Settings: []string{"authorization_type"}},
		{Provider: awsTerraform, Resource: "aws_lb", Variant: "application", Control: "aws-alb-internal-scheme",
			Command: planPrivateALB, Settings: []string{"load_balancer_type", "internal"}},
		{Provider: awsTerraform, Resource: "aws_s3_bucket_public_access_block", Control: "aws-s3-bucket-public-access-block",
			Command: planS3, Settings: []string{"block_public_acls", "ignore_public_acls", "block_public_policy", "restrict_public_buckets"}},
		{Provider: awsTerraform, Resource: "aws_sqs_queue", Control: "aws-sqs-managed-sse-enabled",
			Command: planSQSEncryption, Settings: []string{"sqs_managed_sse_enabled", "kms_master_key_id"}},
		{Provider: azureTerraform, Resource: "azurerm_key_vault", Control: "azure-key-vault-public-network-disabled",
			Command: planAzureKeyVault, Settings: []string{"public_network_access_enabled"}},
		{Provider: azureTerraform, Resource: "azurerm_linux_web_app", Control: "azure-linux-web-app-https-only",
			Command: planAzureWebApp, Settings: []string{"https_only"}},
		{Provider: azureTerraform, Resource: "azurerm_storage_account", Control: "azure-storage-public-network-disabled",
			Command: planAzureStorage, Settings: []string{"public_network_access_enabled"}},
		{Provider: googleTerraform, Resource: "google_cloud_run_v2_service", Control: "gcp-cloud-run-internal-ingress",
			Command: planCloudRunIngress, Settings: []string{"ingress"}},
	}
}

func unreviewedTerraformExamples() []terraformResource {
	return []terraformResource{
		{Provider: awsTerraform, Resource: "aws_cloudfront_distribution"},
		{Provider: awsTerraform, Resource: "aws_cognito_user_pool"},
		{Provider: awsTerraform, Resource: "aws_ecs_service"},
		{Provider: awsTerraform, Resource: "aws_eks_cluster"},
		{Provider: awsTerraform, Resource: "aws_iam_role"},
		{Provider: awsTerraform, Resource: "aws_route53_zone"},
		{Provider: azureTerraform, Resource: "azurerm_kubernetes_cluster"},
		{Provider: googleTerraform, Resource: "google_container_cluster"},
	}
}
