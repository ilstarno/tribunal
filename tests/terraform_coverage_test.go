// Project: Tribunal contributors
// Author: Indrit Zeqiri

package tests

import (
	"bytes"
	"encoding/json/v2"
	"strings"
	"testing"

	"github.com/ilstarno/tribunal/internal/cli"
)

type listedTerraformControl struct {
	Provider string   `json:"provider"`
	Resource string   `json:"resource_type"`
	Variant  string   `json:"resource_variant"`
	Control  string   `json:"control"`
	Command  string   `json:"command"`
	Settings []string `json:"settings"`
}

type listedTerraformResource struct {
	Provider string `json:"provider"`
	Resource string `json:"resource_type"`
}

const (
	awsTerraformNamespace    = "registry.terraform.io/hashicorp/aws"
	azureTerraformNamespace  = "registry.terraform.io/hashicorp/azurerm"
	googleTerraformNamespace = "registry.terraform.io/hashicorp/google"
)

func expectedTerraformCoverage() []listedTerraformControl {
	return []listedTerraformControl{
		{Provider: awsTerraformNamespace, Resource: "aws_db_instance", Control: "aws-rds-public-access-disabled", Command: rdsPrivateCommand},
		{Provider: awsTerraformNamespace, Resource: "aws_instance", Control: "aws-ec2-imdsv1-disabled", Command: ec2MetadataPlanCommand},
		{Provider: awsTerraformNamespace, Resource: "aws_lambda_function_url", Control: "aws-lambda-url-iam-required", Command: lambdaURLPlanCommand},
		{Provider: awsTerraformNamespace, Resource: "aws_lb", Variant: "application", Control: "aws-alb-internal-scheme", Command: albCommand},
		{Provider: awsTerraformNamespace, Resource: "aws_s3_bucket_public_access_block", Control: "aws-s3-bucket-public-access-block", Command: s3Command},
		{Provider: awsTerraformNamespace, Resource: "aws_sqs_queue", Control: "aws-sqs-managed-sse-enabled", Command: sqsSSEPlanCommand},
		{Provider: azureTerraformNamespace, Resource: "azurerm_key_vault", Control: "azure-key-vault-public-network-disabled", Command: azureKeyVaultPlanCommand},
		{Provider: azureTerraformNamespace, Resource: "azurerm_linux_web_app", Control: "azure-linux-web-app-https-only", Command: azureWebAppPlanCommand},
		{Provider: azureTerraformNamespace, Resource: "azurerm_storage_account", Control: "azure-storage-public-network-disabled", Command: azStorageCommand},
		{Provider: googleTerraformNamespace, Resource: "google_cloud_run_v2_service", Control: "gcp-cloud-run-internal-ingress", Command: cloudRunPlanCommand},
	}
}

func TestTerraformCoverageMatchesCapabilities(t *testing.T) {
	var out, stderr bytes.Buffer
	args := []string{terraformCoverageCommand}
	if code := cli.Run(t.Context(), args, blockedInput{}, &out, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("catalog code=%d error=%q", code, stderr.String())
	}
	if got := runOK(t, args, "unused"); got != out.String() {
		t.Fatal("catalog output changed")
	}
	var got struct {
		Version      int                       `json:"version"`
		Evidence     string                    `json:"evidence"`
		Verification string                    `json:"verification_fixture"`
		Checks       []listedTerraformControl  `json:"checks"`
		Unreviewed   []listedTerraformResource `json:"unreviewed_examples"`
	}
	if err := json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)); err != nil ||
		got.Version != 1 || got.Evidence != "saved-terraform-plan-json" || got.Verification != ".github/scripts/verify-terraform-plans.sh" {
		t.Fatalf("catalog evidence unexpected: %q (%v)", out.Bytes(), err)
	}
	expected := expectedTerraformCoverage()
	if len(got.Checks) != len(expected) {
		t.Fatalf("catalog lists %d checks; want %d", len(got.Checks), len(expected))
	}
	registered := terraformCapabilityCommands(t)
	resources := make(map[listedTerraformResource]bool)
	for i, check := range got.Checks {
		want := expected[i]
		if check.Provider != want.Provider || check.Resource != want.Resource || check.Variant != want.Variant ||
			check.Control != want.Control || check.Command != want.Command || len(check.Settings) == 0 || !registered[check.Command] {
			t.Fatalf("unexpected catalog row: %+v", check)
		}
		delete(registered, check.Command)
		resources[listedTerraformResource{Provider: check.Provider, Resource: check.Resource}] = true
	}
	if len(registered) != 0 || len(got.Unreviewed) != 8 {
		t.Fatalf("unexpected catalog omissions: %v, examples %d", registered, len(got.Unreviewed))
	}
	for _, example := range got.Unreviewed {
		if resources[example] || example.Provider == "" || example.Resource == "" {
			t.Fatalf("invalid or repeated unreviewed example: %+v", example)
		}
		resources[example] = true
	}
}

func terraformCapabilityCommands(t *testing.T) map[string]bool {
	t.Helper()
	raw := runOK(t, []string{capabilityCommand}, "")
	var manifest struct {
		Commands []struct {
			Name  string `json:"name"`
			Input string `json:"stdin"`
		} `json:"commands"`
	}
	if err := json.Unmarshal([]byte(raw), &manifest); err != nil {
		t.Fatal(err)
	}
	checks := make(map[string]bool)
	for _, command := range manifest.Commands {
		if command.Input == "terraform_plan_json" {
			checks[command.Name] = true
		}
	}
	return checks
}

func TestTerraformCoverageRejectsArguments(t *testing.T) {
	var out, stderr bytes.Buffer
	if code := cli.Run(t.Context(), []string{terraformCoverageCommand, "extra"}, strings.NewReader("unused"), &out, &stderr); code != 2 || out.Len() != 0 {
		t.Fatalf("unexpected exit %d or output %q", code, out.Bytes())
	}
}
