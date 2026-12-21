#!/usr/bin/env bash
# Project: Tribunal contributors
# Author: Indrit Zeqiri

set -euo pipefail

binary="$1"
address='module.orders.aws_db_instance.writer[0]'
plan_format='{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[{"address":"%s","mode":"managed","type":"aws_db_instance","provider_name":"registry.terraform.io/hashicorp/aws","change":{"actions":["create"],"after":{"publicly_accessible":%s},"after_unknown":%s}}]}'
known_mask='{}'
unknown_mask='{"publicly_accessible":true}'

check_status() {
  local public_access="$1" unknown="$2" status="$3" output
  if ! output=$(printf "$plan_format" "$address" "$public_access" "$unknown" | "$binary" check-terraform-rds-private "$address"); then
    printf 'RDS plan smoke: %s fixture was rejected\n' "$status" >&2
    return 1
  fi
  if [[ "$output" != "{\"version\":1,\"control\":\"aws-rds-public-access-disabled\",\"status\":\"$status\"}" ]]; then
    printf 'RDS plan smoke: expected %s report\n' "$status" >&2
    return 1
  fi
}

check_status false "$known_mask" satisfied
check_status true "$known_mask" violation
check_status false "$unknown_mask" indeterminate
