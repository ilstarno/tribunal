#!/usr/bin/env bash
# Project: Tribunal contributors
# Author: Indrit Zeqiri

set -euo pipefail

binary="$1"
rds_address='module.orders.aws_db_instance.writer[0]'
cloud_run_address='module.services.google_cloud_run_v2_service.orders[0]'
rds_format='{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[{"address":"%s","mode":"managed","type":"aws_db_instance","provider_name":"registry.terraform.io/hashicorp/aws","change":{"actions":["create"],"after":{"publicly_accessible":%s},"after_unknown":%s}}]}'
cloud_run_format='{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[{"address":"%s","mode":"managed","type":"google_cloud_run_v2_service","provider_name":"registry.terraform.io/hashicorp/google","change":{"actions":["update"],"after":{"ingress":"%s"},"after_unknown":%s}}]}'
known_mask='{}'
rds_unknown_mask='{"publicly_accessible":true}'
cloud_run_unknown_mask='{"ingress":true}'

check_plan_status() {
  local command="$1" address="$2" control="$3" status="$4" output
  if ! output=$("$binary" "$command" "$address"); then
    printf '%s smoke: %s fixture was rejected\n' "$command" "$status" >&2
    return 1
  fi
  if [[ "$output" != "{\"version\":1,\"control\":\"$control\",\"status\":\"$status\"}" ]]; then
    printf '%s smoke: expected %s report\n' "$command" "$status" >&2
    return 1
  fi
}

check_rds_status() {
  printf "$rds_format" "$rds_address" "$1" "$2" |
    check_plan_status check-terraform-rds-private "$rds_address" aws-rds-public-access-disabled "$3"
}

check_cloud_run_status() {
  printf "$cloud_run_format" "$cloud_run_address" "$1" "$2" |
    check_plan_status check-terraform-cloud-run-internal "$cloud_run_address" gcp-cloud-run-internal-ingress "$3"
}

check_rds_status false "$known_mask" satisfied
check_rds_status true "$known_mask" violation
check_rds_status false "$rds_unknown_mask" indeterminate

check_cloud_run_status INGRESS_TRAFFIC_INTERNAL_ONLY "$known_mask" satisfied
check_cloud_run_status INGRESS_TRAFFIC_INTERNAL_LOAD_BALANCER "$known_mask" violation
check_cloud_run_status INGRESS_TRAFFIC_ALL "$known_mask" violation
check_cloud_run_status INGRESS_TRAFFIC_INTERNAL_ONLY "$cloud_run_unknown_mask" indeterminate

vault_address='module.secrets.azurerm_key_vault.service[0]'
vault_format='{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[{"address":"%s","mode":"managed","type":"azurerm_key_vault","provider_name":"registry.terraform.io/hashicorp/azurerm","change":{"actions":["update"],"after":{"public_network_access_enabled":%s,"network_acls":[{"bypass":"AzureServices","default_action":"Deny"}]},"after_unknown":%s}}]}'
vault_unknown_mask='{"public_network_access_enabled":true}'

check_vault_status() {
  printf "$vault_format" "$vault_address" "$1" "$2" |
    check_plan_status check-terraform-azure-key-vault-network "$vault_address" azure-key-vault-public-network-disabled "$3"
}

check_vault_status false "$known_mask" satisfied
check_vault_status true "$known_mask" violation
check_vault_status false "$vault_unknown_mask" indeterminate
check_vault_status null "$known_mask" indeterminate

sqs_address='module.jobs.aws_sqs_queue.events[0]'
sqs_format='{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[{"address":"%s","mode":"managed","type":"aws_sqs_queue","provider_name":"registry.terraform.io/hashicorp/aws","change":{"actions":["create"],"after":{"sqs_managed_sse_enabled":%s,"kms_master_key_id":%s},"after_unknown":%s}}]}'

check_sqs_status() {
  printf "$sqs_format" "$sqs_address" "$1" "$2" "$3" |
    check_plan_status check-terraform-sqs-managed-sse "$sqs_address" aws-sqs-managed-sse-enabled "$4"
}

check_sqs_status true null "$known_mask" satisfied
check_sqs_status false null "$known_mask" violation
check_sqs_status false '"alias/synthetic"' "$known_mask" indeterminate
check_sqs_status true '"alias/synthetic"' "$known_mask" indeterminate
check_sqs_status true null '{"kms_master_key_id":true}' indeterminate
check_sqs_status true null '{"sqs_managed_sse_enabled":true}' indeterminate

ec2_address='module.compute.aws_instance.worker[0]'
ec2_format='{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[{"address":"%s","mode":"managed","type":"aws_instance","provider_name":"registry.terraform.io/hashicorp/aws","change":{"actions":["create"],"after":{"metadata_options":[%s]},"after_unknown":%s}}]}'

check_ec2_status() {
  printf "$ec2_format" "$ec2_address" "$1" "$2" |
    check_plan_status check-terraform-ec2-imdsv2 "$ec2_address" aws-ec2-imdsv1-disabled "$3"
}

check_ec2_status '{"http_endpoint":"enabled","http_tokens":"required"}' '{"metadata_options":[{}]}' satisfied
check_ec2_status '{"http_endpoint":"disabled","http_tokens":"optional"}' '{"metadata_options":[{"http_tokens":true}]}' satisfied
check_ec2_status '{"http_endpoint":"enabled","http_tokens":"optional"}' '{"metadata_options":[{}]}' violation
check_ec2_status '{"http_endpoint":"enabled","http_tokens":"required"}' '{"metadata_options":[{"http_tokens":true}]}' indeterminate
check_ec2_status '{"http_endpoint":"disabled"}' '{"metadata_options":true}' indeterminate
check_ec2_status '{"http_endpoint":"enabled","http_tokens":"required"}' '{"metadata_options":[]}' indeterminate

web_address='module.web.azurerm_linux_web_app.portal[0]'
web_format='{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[{"address":"%s","mode":"managed","type":"azurerm_linux_web_app","provider_name":"registry.terraform.io/hashicorp/azurerm","change":{"actions":["update"],"after":%s,"after_unknown":%s}}]}'

check_web_status() {
  printf "$web_format" "$web_address" "$1" "$2" |
    check_plan_status check-terraform-azure-web-app-https-only "$web_address" azure-linux-web-app-https-only "$3"
}

check_web_status '{"https_only":true}' "$known_mask" satisfied
check_web_status '{"https_only":false}' "$known_mask" violation
check_web_status '{"https_only":true}' '{"https_only":true}' indeterminate
check_web_status '{"site_config":[{"https_only":true}]}' "$known_mask" indeterminate

lambda_url_address='module.jobs.aws_lambda_function_url.reconcile[0]'
lambda_url_format='{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[{"address":"%s","mode":"managed","type":"aws_lambda_function_url","provider_name":"registry.terraform.io/hashicorp/aws","change":{"actions":["update"],"after":%s,"after_unknown":%s}}]}'

check_lambda_url_status() {
  printf "$lambda_url_format" "$lambda_url_address" "$1" "$2" |
    check_plan_status check-terraform-lambda-url-iam "$lambda_url_address" aws-lambda-url-iam-required "$3"
}

check_lambda_url_status '{"authorization_type":"AWS_IAM"}' "$known_mask" satisfied
check_lambda_url_status '{"authorization_type":"NONE"}' "$known_mask" violation
check_lambda_url_status '{"authorization_type":"AWS_IAM"}' '{"authorization_type":true}' indeterminate
check_lambda_url_status '{"authorization_type":"future-mode"}' "$known_mask" indeterminate

s3_address='aws_s3_bucket_public_access_block.store[0]'
s3_format='{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[{"address":"%s","mode":"managed","type":"aws_s3_bucket_public_access_block","provider_name":"registry.terraform.io/hashicorp/aws","change":{"actions":["create"],"after":{"block_public_acls":true,"ignore_public_acls":true,"block_public_policy":true,"restrict_public_buckets":%s},"after_unknown":%s}}]}'
printf "$s3_format" "$s3_address" true "$known_mask" | check_plan_status check-terraform-s3 "$s3_address" aws-s3-bucket-public-access-block satisfied
printf "$s3_format" "$s3_address" true '{"restrict_public_buckets":true}' | check_plan_status check-terraform-s3 "$s3_address" aws-s3-bucket-public-access-block indeterminate

alb_address='aws_lb.private[0]'
alb_format='{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[{"address":"%s","mode":"managed","type":"aws_lb","provider_name":"registry.terraform.io/hashicorp/aws","change":{"actions":["create"],"after":{"load_balancer_type":"application","internal":true},"after_unknown":%s}}]}'
printf "$alb_format" "$alb_address" "$known_mask" | check_plan_status check-terraform-alb-private "$alb_address" aws-alb-internal-scheme satisfied
printf "$alb_format" "$alb_address" '{"internal":true}' | check_plan_status check-terraform-alb-private "$alb_address" aws-alb-internal-scheme indeterminate

storage_address='azurerm_storage_account.documents[0]'
storage_format='{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[{"address":"%s","mode":"managed","type":"azurerm_storage_account","provider_name":"registry.terraform.io/hashicorp/azurerm","change":{"actions":["update"],"after":{"public_network_access_enabled":false},"after_unknown":%s}}]}'
printf "$storage_format" "$storage_address" "$known_mask" | check_plan_status check-terraform-azure-storage-network "$storage_address" azure-storage-public-network-disabled satisfied
printf "$storage_format" "$storage_address" '{"public_network_access_enabled":true}' | check_plan_status check-terraform-azure-storage-network "$storage_address" azure-storage-public-network-disabled indeterminate

catalog=$("$binary" terraform-coverage </dev/null)
[[ "$catalog" == "$(printf 'unused input' | "$binary" terraform-coverage)" ]]
for command in check-terraform-s3 check-terraform-alb-private check-terraform-azure-storage-network check-terraform-rds-private check-terraform-cloud-run-internal check-terraform-azure-key-vault-network check-terraform-sqs-managed-sse check-terraform-ec2-imdsv2 check-terraform-azure-web-app-https-only check-terraform-lambda-url-iam; do
  [[ "$catalog" == *"\"command\":\"$command\""* ]]
done
[[ "$catalog" == *'"resource_type":"aws_eks_cluster"'* ]]
