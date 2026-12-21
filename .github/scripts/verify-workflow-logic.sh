#!/usr/bin/env bash
# Project: Tribunal contributors
# Author: Indrit Zeqiri

set -euo pipefail

binary="$1"
example='examples/workflow-trace.json'
smoke=$(mktemp -d)
trap 'rm -rf "$smoke"' EXIT

"$binary" check-workflow < "$example" > "$smoke/violation"
grep -Fq '"outcome":"violation"' "$smoke/violation"
grep -Fq '"first_violation_sequence":3' "$smoke/violation"

sed 's/complete-from-start/partial/' "$example" |
  "$binary" check-workflow > "$smoke/uncertain"
grep -Fq '"outcome":"inconclusive"' "$smoke/uncertain"

sed -e 's/"sequence": 3, "event": "order.dispatched"/"sequence": 3, "event": "payment.confirmed"/' \
    -e 's/"sequence": 4, "event": "payment.confirmed"/"sequence": 4, "event": "order.dispatched"/' "$example" |
  "$binary" check-workflow > "$smoke/satisfied"
grep -Fq '"outcome":"satisfied-in-trace"' "$smoke/satisfied"

if sed 's/"sequence": 2/"sequence": 1/' "$example" |
    "$binary" check-workflow > "$smoke/rejected"; then
  exit 1
fi
test ! -s "$smoke/rejected"

printf '%s' '{"version":1,"answers":[]}' |
  "$binary" workflow-intake > "$smoke/first-question"
grep -Fq '"id":"consequences"' "$smoke/first-question"

"$binary" workflow-intake < examples/workflow-intake.json > "$smoke/next-question"
grep -Fq '"unknown":["authority"]' "$smoke/next-question"
grep -Fq '"id":"lifecycle"' "$smoke/next-question"

if printf '%s' '{"version":1,"answers":[{"question":"authority","state":"unknown","choices":["owner-only"]}]}' |
    "$binary" workflow-intake > "$smoke/invalid-intake"; then
  exit 1
fi
test ! -s "$smoke/invalid-intake"

policy_example='examples/workflow-policy-request.json'
"$binary" check-workflow-policy order-dispatch 7 < "$policy_example" > "$smoke/selected-policy"
grep -Fq '"policy":{"id":"order-dispatch","revision":7}' "$smoke/selected-policy"
grep -Fq '"outcome":"violation"' "$smoke/selected-policy"
grep -Fq '"first_violation_sequence":3' "$smoke/selected-policy"

if "$binary" check-workflow-policy order-dispatch 8 < "$policy_example" > "$smoke/wrong-policy"; then
  exit 1
fi
test ! -s "$smoke/wrong-policy"

if sed 's/"trace": {/"trace": {"rules": [],/' "$policy_example" |
    "$binary" check-workflow-policy order-dispatch 7 > "$smoke/inline-rules"; then
  exit 1
fi
test ! -s "$smoke/inline-rules"

retry_example='examples/retry-effects-trace.json'
"$binary" check-retry-effects < "$retry_example" > "$smoke/second-effect"
grep -Fq '"outcome":"violation"' "$smoke/second-effect"
grep -Fq '"distinct_effects":2' "$smoke/second-effect"
grep -Fq '"repeated_observations":1' "$smoke/second-effect"
grep -Fq '"first_violation_observation":3' "$smoke/second-effect"
if grep -Fq 'reservation-' "$smoke/second-effect"; then
  exit 1
fi

sed -e 's/, "reservation-b"//' -e 's/partial/complete-from-start/' "$retry_example" |
  "$binary" check-retry-effects > "$smoke/one-effect"
grep -Fq '"outcome":"satisfied-in-trace"' "$smoke/one-effect"

sed 's/, "reservation-b"//' "$retry_example" |
  "$binary" check-retry-effects > "$smoke/partial-effect"
grep -Fq '"outcome":"inconclusive"' "$smoke/partial-effect"

if sed 's/"reservation-b"/null/' "$retry_example" |
    "$binary" check-retry-effects > "$smoke/invalid-effect"; then
  exit 1
fi
test ! -s "$smoke/invalid-effect"

approval_example='examples/approval-trace.json'
"$binary" check-approval-independence < "$approval_example" > "$smoke/shared-actor"
grep -Fq '"outcome":"violation"' "$smoke/shared-actor"
grep -Fq '"first_violation_sequence":2' "$smoke/shared-actor"
if grep -Fq 'staff-a' "$smoke/shared-actor"; then
  exit 1
fi

sed 's/"event": "approved", "actor_id": "staff-a"/"event": "approved", "actor_id": "staff-b"/' "$approval_example" |
  "$binary" check-approval-independence > "$smoke/distinct-actors"
grep -Fq '"outcome":"satisfied-in-trace"' "$smoke/distinct-actors"

sed 's/"event": "approved", "actor_id": "staff-a"/"event": "approved", "actor_id": null/' "$approval_example" |
  "$binary" check-approval-independence > "$smoke/missing-actor"
grep -Fq '"outcome":"inconclusive"' "$smoke/missing-actor"

if sed 's/"event": "approved"/"event": "requested"/' "$approval_example" |
    "$binary" check-approval-independence > "$smoke/duplicate-request"; then
  exit 1
fi
test ! -s "$smoke/duplicate-request"

"$binary" workflow-coverage </dev/null > "$smoke/coverage"
printf 'unread standard input' | "$binary" workflow-coverage > "$smoke/coverage-again"
cmp "$smoke/coverage" "$smoke/coverage-again"
grep -Fq '"trace_check_families":3,"not_implemented_families":14,"native_evidence_extraction":false' "$smoke/coverage"
grep -Fq '"status":"trace-check","command":"check-workflow","evidence":"supplied-trace","example":"examples/workflow-trace.json"' "$smoke/coverage"
grep -Fq '"status":"trace-check","command":"check-retry-effects","evidence":"supplied-trace","example":"examples/retry-effects-trace.json"' "$smoke/coverage"
grep -Fq '"status":"trace-check","command":"check-approval-independence","evidence":"supplied-trace","example":"examples/approval-trace.json"' "$smoke/coverage"
