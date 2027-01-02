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

capacity_example='examples/capacity-trace.json'
"$binary" check-allocation-capacity 10 < "$capacity_example" > "$smoke/over-capacity"
grep -Fq '"outcome":"violation"' "$smoke/over-capacity"
grep -Fq '"first_violation_sequence":2' "$smoke/over-capacity"
grep -Fq '"max_units":"10"' "$smoke/over-capacity"
if grep -Fq '"used_units"' "$smoke/over-capacity"; then
  exit 1
fi

sed 's/"used_units": 11/"used_units": 10/' "$capacity_example" |
  "$binary" check-allocation-capacity 10 > "$smoke/at-capacity"
grep -Fq '"outcome":"satisfied-in-trace"' "$smoke/at-capacity"

sed 's/"used_units": 11/"used_units": null/' "$capacity_example" |
  "$binary" check-allocation-capacity 10 > "$smoke/unknown-capacity"
grep -Fq '"outcome":"inconclusive"' "$smoke/unknown-capacity"

if "$binary" check-allocation-capacity 010 < "$capacity_example" > "$smoke/invalid-capacity"; then
  exit 1
fi
test ! -s "$smoke/invalid-capacity"

"$binary" workflow-coverage </dev/null > "$smoke/coverage"
printf 'unread standard input' | "$binary" workflow-coverage > "$smoke/coverage-again"
cmp "$smoke/coverage" "$smoke/coverage-again"
grep -Fq '"trace_check_families":10,"not_implemented_families":7,"native_evidence_extraction":false' "$smoke/coverage"
grep -Fq '"status":"trace-check","command":"check-workflow","evidence":"supplied-trace","example":"examples/workflow-trace.json"' "$smoke/coverage"
grep -Fq '"status":"trace-check","command":"check-retry-effects","evidence":"supplied-trace","example":"examples/retry-effects-trace.json"' "$smoke/coverage"
grep -Fq '"status":"trace-check","command":"check-approval-independence","evidence":"supplied-trace","example":"examples/approval-trace.json"' "$smoke/coverage"
grep -Fq '"status":"trace-check","command":"check-allocation-capacity","evidence":"supplied-trace","example":"examples/capacity-trace.json"' "$smoke/coverage"

cancellation_example='examples/cancellation-trace.json'
"$binary" check-cancellation-cutoff < "$cancellation_example" > "$smoke/cancellation-violation"
grep -Fq '"first_violation_sequence":2,"outcome":"violation"' "$smoke/cancellation-violation"
sed -e 's/"sequence": 1, "event": "cancellation-effective"/"sequence": 1, "event": "action-committed"/' \
    -e 's/"sequence": 2, "event": "action-committed"/"sequence": 2, "event": "cancellation-effective"/' \
    "$cancellation_example" > "$smoke/cancellation-corrected-input"
"$binary" check-cancellation-cutoff < "$smoke/cancellation-corrected-input" > "$smoke/cancellation-corrected"
grep -Fq '"outcome":"satisfied-in-trace"' "$smoke/cancellation-corrected"
sed 's/complete-from-start/partial/' "$smoke/cancellation-corrected-input" |
  "$binary" check-cancellation-cutoff > "$smoke/cancellation-partial"
grep -Fq '"outcome":"inconclusive"' "$smoke/cancellation-partial"
grep -Fq '"status":"trace-check","command":"check-cancellation-cutoff","evidence":"supplied-trace","example":"examples/cancellation-trace.json"' "$smoke/coverage"

recovery_example='examples/recovery-trace.json'
"$binary" check-failure-recovery < "$recovery_example" > "$smoke/recovery-violation"
grep -Fq '"outcome":"violation"' "$smoke/recovery-violation"
sed -e 's/"sequence": 1, "event": "reconciliation-handoff-accepted"/"sequence": 1, "event": "failed"/' \
    -e 's/"sequence": 2, "event": "failed"/"sequence": 2, "event": "reconciliation-handoff-accepted"/' \
    "$recovery_example" |
  "$binary" check-failure-recovery > "$smoke/recovery-corrected"
grep -Fq '"first_handoff_sequence":2,"outcome":"satisfied-in-trace"' "$smoke/recovery-corrected"
sed 's/complete-from-start/partial/' "$recovery_example" |
  "$binary" check-failure-recovery > "$smoke/recovery-partial"
grep -Fq '"outcome":"inconclusive"' "$smoke/recovery-partial"
grep -Fq '"status":"trace-check","command":"check-failure-recovery","evidence":"supplied-trace","example":"examples/recovery-trace.json"' "$smoke/coverage"

"$binary" review-logic < examples/business-value-review.json > "$smoke/business-value"
grep -Fq '"family":"BL-11","name":"Business value constraints","state":"evaluated","history":"complete-from-start","outcome":"violation"' "$smoke/business-value"
sed 's/"value": -11/"value": -10/' examples/business-value-review.json |
  "$binary" review-logic > "$smoke/business-value-corrected"
grep -Fq '"family":"BL-11","name":"Business value constraints","state":"evaluated","history":"complete-from-start","outcome":"satisfied-in-trace"' "$smoke/business-value-corrected"

"$binary" review-logic < examples/decision-evidence-review.json > "$smoke/decision-evidence"
grep -Fq '"family":"BL-16","name":"Decision evidence completeness","state":"evaluated","history":"complete-from-start","outcome":"violation"' "$smoke/decision-evidence"
sed 's/"policy_recorded": false/"policy_recorded": null/' examples/decision-evidence-review.json |
  "$binary" review-logic > "$smoke/decision-evidence-unknown"
grep -Fq '"family":"BL-16","name":"Decision evidence completeness","state":"evaluated","history":"complete-from-start","outcome":"inconclusive"' "$smoke/decision-evidence-unknown"

"$binary" review-logic < examples/value-comparison-review.json > "$smoke/value-comparison"
grep -Fq '"family":"BL-06","name":"Authoritative business values","state":"evaluated","history":"complete-from-start","outcome":"violation"' "$smoke/value-comparison"
sed 's/"applied_value": 121/"applied_value": 120/' examples/value-comparison-review.json |
  "$binary" review-logic > "$smoke/value-comparison-corrected"
grep -Fq '"family":"BL-06","name":"Authoritative business values","state":"evaluated","history":"complete-from-start","outcome":"satisfied-in-trace"' "$smoke/value-comparison-corrected"

"$binary" review-logic < examples/load-limit-review.json > "$smoke/load-limit"
grep -Fq '"family":"BL-15","name":"Limits under load and failure","state":"evaluated","history":"complete-from-start","outcome":"violation"' "$smoke/load-limit"
sed 's/"wait_millis": 101/"wait_millis": 100/' examples/load-limit-review.json |
  "$binary" review-logic > "$smoke/load-limit-unknown"
grep -Fq '"family":"BL-15","name":"Limits under load and failure","state":"evaluated","history":"complete-from-start","outcome":"inconclusive"' "$smoke/load-limit-unknown"
