#!/usr/bin/env bash
# Project: Tribunal contributors
# Author: Indrit Zeqiri

set -euo pipefail

binary="$1"
address='module.orders.aws_db_instance.writer[0]'
fixture='{"format_version":"1.2","complete":true,"errored":false,"resource_changes":[{"address":"module.orders.aws_db_instance.writer[0]","mode":"managed","type":"aws_db_instance","provider_name":"registry.terraform.io/hashicorp/aws","change":{"actions":["create"],"after":{"publicly_accessible":false},"after_unknown":{}}}]}'

check_status() {
  local plan="$1" status="$2" output
  output=$(printf '%s' "$plan" | "$binary" check-terraform-rds-private "$address")
  test "$output" = "{\"version\":1,\"control\":\"aws-rds-public-access-disabled\",\"status\":\"$status\"}"
}

check_status "$fixture" satisfied
check_status "${fixture/\"publicly_accessible\":false/\"publicly_accessible\":true}" violation
known_mask='"after_unknown":{}'
unknown_mask='"after_unknown":{"publicly_accessible":true}'
check_status "${fixture/"$known_mask"/"$unknown_mask"}" indeterminate
