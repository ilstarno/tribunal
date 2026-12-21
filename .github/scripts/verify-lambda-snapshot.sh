#!/usr/bin/env bash
# Project: Tribunal contributors
# Author: Indrit Zeqiri

set -euo pipefail

binary="$1"
arn='arn:aws:lambda:us-east-1:123456789012:function:reconcile:production'
snapshot_format='{"FunctionArn":"%s","AuthType":"%s","FunctionUrl":"https://service.example.invalid/"}'
report_prefix='{"version":1,"evidence":"saved-aws-lambda-function-url-config","control":"aws-lambda-url-iam-required","status":'

check_status() {
  local result
  result=$(printf "$snapshot_format" "$arn" "$1" | "$binary" check-aws-lambda-url-config "$arn")
  [[ "$result" == "$report_prefix\"$2\"}" ]]
}

check_status AWS_IAM satisfied
check_status NONE violation
check_status new-mode indeterminate

bad_arn='arn:aws:lambda:us-east-1:123456789012:function:reconcile:staging'
if rejected=$(printf "$snapshot_format" "$bad_arn" AWS_IAM | "$binary" check-aws-lambda-url-config "$arn" 2>/dev/null); then
  exit 1
fi
[[ -z "$rejected" ]]
