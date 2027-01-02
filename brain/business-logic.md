# Business-logic reviews

A technical check asks whether a guard exists. A business-logic review asks whether the decision was correct. For example, a request can be authenticated and well formed, yet dispatch an order before the warehouse has reserved stock. The decision rules belong to the project, not to the implementation language.

## Ask before choosing rules

1. What does this system do, and what would a harmful or costly outcome look like?
2. Which actions change money, access, scarce resources, personal data, or other consequential state?
3. Who may perform, approve, cancel, and override each action? Which people or services must be independent?
4. Which states and transitions are allowed, what must already be true, and when can that fact expire or be revoked?
5. Where can the same action enter: UI, API, webhook, queue, cron, database, administrator console, or an outside integration?
6. Which components decide, and which sources can establish that a decision or side effect actually happened?
7. What should retries, concurrent requests, partial failure, and recovery do? Are there documented exceptions?

Record answers as scoped policy and keep unanswered questions open. Discovery from manifests can suggest stacks or entry points; it cannot answer policy questions or prove that a check ran.

### Run the intake

~~~sh
printf '%s' '{"version":1,"answers":[]}' | ./tribunal workflow-intake
./tribunal workflow-intake < examples/workflow-intake.json
~~~

For each action under review, keep one local JSON answer document. The [answer schema](../schemas/workflow/intake-v1.schema.json) defines its shape; the command also checks question uniqueness and the exact choice catalog. Tribunal returns the next unanswered question and its allowed choices in a fixed order. Add an answer using the question ID and one of these states:

- `selected`: supply one or more distinct values from the returned `options`.
- `unknown`: supply no choices. This advances the questions but remains in `unknown` until corrected.
- `not-applicable`: supply no choices, and use only when the question explicitly permits it.

The report stays `answering` while a question remains. If all seven were answered but any are unknown, it returns `needs-input` with no next question. `recorded` means all questions have a non-unknown declaration, not that the system was examined or any rule passed. The example leaves authority unknown and asks about the action lifecycle next. The tool reads at most 16 KiB, rejects unknown or duplicate fields and non-catalog choices, and does not write a file, contact a model, or select active rules. Exit 0 means the report was produced; malformed input exits 1 with no report.

## Defensive rule families

| ID | Rule | Evidence to request |
| --- | --- | --- |
| BL-01 | Protected actions identify a verified actor. | Server-side actor binding across all action entry points. |
| BL-02 | The actor is in scope for that object and tenant. | Effective permission decisions and isolation checks for the same action. |
| BL-03 | Delegation does not expand authority. | Identity and scope before and after each service hop. |
| BL-04 | Required events occur before a protected transition. | Ordered evidence from one explicitly identified case. |
| BL-05 | Roles that must be independent cannot collapse into one. | Initiator and approver identity, including delegation and overrides. |
| BL-06 | Consequential values come from the authoritative source. | Input lineage and rule for price, entitlement, quota, or equivalent. |
| BL-07 | Repeating the same intent does not repeat a side effect. | Operation identity and committed outcomes across retry boundaries. |
| BL-08 | Concurrent actors cannot allocate the same scarce resource past its limit. | State and accounting observations for competing operations. |
| BL-09 | Partial failure restores consistency or produces an accountable reconciliation. | Durable before/after state and recovery outcome. |
| BL-10 | Cancellation, expiry, and revocation stop the relevant authority or action. | Versioned state before and after the cutoff at each entry point. |
| BL-11 | Valid types also satisfy business constraints. | Approved ranges, combinations, and state-dependent rules. |
| BL-12 | Untrusted data is not treated as executable instructions. | Typed interpretation boundaries and allowed transformations. |
| BL-13 | Sensitive information reaches only approved destinations. | Data classification, output destinations, and retention boundaries. |
| BL-14 | Effective configuration matches intended access and routing. | Scoped configuration evidence plus independent evidence of effective behavior where required. |
| BL-15 | Limits hold under load, retries, and dependency failure. | Observed admission, queue, resource, and timeout limits. |
| BL-16 | A consequential operation has enough evidence to reconstruct the decision. | Correlation, policy version, actor or service class, decision, and state change; no unnecessary personal data. |
| BL-17 | Release decisions use evidence for the exact revision and artifact. | Independently established provenance and policy-required checks. |

The families apply across languages and environments. Each capability records the actual parser, framework or environment, entry point, evidence source, and test fixtures. An API check does not cover its background job. A language-agnostic trace check does not imply native extraction for that stack. A long-term target of 200 distinct, tested rules per supported language and environment is a coverage target, not a reason to duplicate rules or count inferred checks as implemented.

New proposals start disabled. A local model or another review client can suggest a rule or refine its scope, but cannot supply trusted evidence or change active policy. A candidate needs a stable identity, provenance, an applicability contract, a violation fixture, a nearby valid case, and an incomplete-evidence case. Review changes before enabling them, version the active policy, and preserve the policy revision used for old results. Judge proposals by measured false alarms, demonstrated missed cases, and the evidence that could actually be collected.

## Read the coverage catalog

~~~sh
./tribunal workflow-coverage
~~~

The versioned JSON lists each family once. `trace-check` rows name the executable check, its supplied-trace evidence, and a repository example. `not-implemented` rows have no command or example in this catalog. The counts describe implemented workflow families, not rules per language. Intake questions, alternative entry points to the same evaluator, draft rules, and internal release evaluation do not increase the count.

The catalog reads no input and does not open its example paths. It does not collect source evidence, choose rules for a project, inspect a deployment, or judge a case. The file paths identify examples shipped in the source repository.

## Check ordered prerequisites

~~~sh
./tribunal check-workflow < examples/workflow-trace.json
~~~

The [input schema](../schemas/workflow/trace-v1.schema.json) defines the document shape. Tribunal additionally validates sequence order, rule identity, and complete-history contiguity.

The example reports a dispatch at sequence 3 before required payment; payment at sequence 4 does not change that earlier result. Supply a JSON document with `version: 1`, `history`, a nonempty `rules` array and an `events` array. A rule has a unique `id`, a `target` event label, and one to eight distinct `requires` labels. Each event has a positive `sequence` and an `event` label. Use non-sensitive labels. The document describes one process instance selected by the operator; do not mix orders, actors, or workflow attempts.

- `complete-from-start` is a caller declaration. Events must start at 1 and be contiguous. A target that lacks a prerequisite is a `violation`.
- `partial` accepts gaps but requires strictly increasing sequences. A target without observable prerequisites is `inconclusive`, not a confirmed violation.
- Earlier observations of all prerequisites make that occurrence `satisfied-in-trace`. An absent target is `not-observed`. Repeated target occurrences are counted separately; later observations never erase an earlier violation.
- The combined result is a `violation` if any rule has one, `not-observed` if no rule target appears, and `satisfied-in-trace` only if every rule has at least one observed target and all its occurrences satisfy the rule. Mixed or incomplete evidence is `inconclusive`.

The report lists counts and the first violating or inconclusive sequence for each rule. It returns the supplied rule IDs but does not copy event fields into the report. Exit 0 means a report was produced; use the report outcome rather than the process status for case judgment. Invalid input exits 1 without a report. The command reads at most 256 KiB, up to 64 rules and 2,048 events. It never reads a checkout or contacts an application.

This profile checks earlier occurrence, not whether the prerequisite is still current, whether another actor approved, or whether all real actions were logged. It does not establish provenance, authorize release, or submit a receipt to the release evaluator.

## Select a policy revision

~~~sh
./tribunal check-workflow-policy order-dispatch 7 < examples/workflow-policy-request.json
~~~

Keep policies in a reviewed source under your control. Assemble a local [request](../schemas/workflow/policy-request-v1.schema.json) with the policy's `id`, positive integer `revision`, and `rules` under `policy`; place only `history` and `events` under `trace`. Select the expected ID and revision on the command line. A mismatch or rules embedded in the trace are rejected without a report. The same ordering evaluator returns the same assessment; the new report wraps it in `assessment` and records the selected ID and revision in `policy`. The inline command above is unchanged.

Matching labels does not authenticate policy content. Assemble the request independently of the application being reviewed, and do not give the application control of both the policy and the trace. The request is local, bounded to 256 KiB, and does not create release evidence.

## Check approval independence

~~~sh
./tribunal check-approval-independence < examples/approval-trace.json
~~~

Use the [v1 approval trace](../schemas/workflow/approval-v1.schema.json) for one selected request whose requester must not approve it. Include one `requested` observation if available and an `approved` observation for each recorded approval of that same request. Do not combine requests or include rejected decisions. Use one canonical, opaque, non-sensitive label per actor across both event kinds. Labels are compared exactly, without guessing aliases; omit `actor_id` or use null when the source does not identify an actor.

Sequences must be positive and increasing. A caller-declared `complete-from-start` trace must start at 1 without gaps; `partial` allows gaps. A second request observation is ambiguous and rejected, even if it repeats the same label.

- A known approval label matching the **earlier** request label is a `violation` even in partial history. Later distinct labels cannot erase it.
- With complete history, at least one approval, and an earlier known and different requester label for every approval, the report is `satisfied-in-trace`.
- Missing actor evidence, approval before the only observed request, or a partial trace with no observed match is `inconclusive` when an approval appears. No observed approvals is `not-observed`.

The report keeps counts and the first matching sequence, never actor labels. Input is limited to 2,048 observations and 256 KiB. Exit 0 means a report was written; invalid input exits 1 without one. Distinct labels are not proof of distinct people, authority, delegation, override policy, or complete logs. Tribunal does not inspect accounts or approve releases.

## Check retry effects

~~~sh
./tribunal check-retry-effects < examples/retry-effects-trace.json
~~~

Use this check when one logical operation must commit **at most one effect**, even if attempted several times. Supply one [v1 trace](../schemas/workflow/retry-effects-v1.schema.json) for that operation and use opaque, non-sensitive labels in `committed_receipts`. Each label must identify the committed effect itself, not the attempt, delivery message, or log entry. Preserve observation order; do not include attempts, rollbacks, or observations from different operations.

- Repeated observations with the exact same label count only once.
- The second distinct label is a `violation` of the rule within the supplied trace, even when history is `partial`. The example reports one repeat and the first violation at observation 3.
- One distinct label in `complete-from-start` history is `satisfied-in-trace`. One in `partial` history is `inconclusive`.
- An empty list is `not-observed` in either mode. This rule does not prove an operation completed.

The report contains aggregate counts and the one-based position of the first violation, never the labels. The command accepts at most 2,048 observations and 256 KiB. Exit 0 means a report was produced, not that the check passed; invalid input exits 1 with no report. Tribunal does not establish that the labels are stable, that the scope has one operation, or that history is complete. It does not contact the application or create release evidence.

## Check allocation capacity

~~~sh
./tribunal check-allocation-capacity 10 < examples/capacity-trace.json
~~~

Select one resource pool and a fixed maximum using the policy for that pool, not a limit declared in the trace. Supply the [v1 capacity trace](../schemas/workflow/capacity-v1.schema.json) with point-in-time `used_units` totals in the same units, ordered by positive sequence. Do not provide request sizes, deltas, or totals assembled from inconsistent snapshots. Each value is a nonnegative integer; omit it or use null when unknown. Supply the limit as canonical decimal, between 0 and 18446744073709551615 inclusive; the report preserves it as a decimal string so clients can read it without rounding.

- An observed total above the limit is a `violation` even in a partial trace. Recovery in a later observation does not erase an earlier excess.
- A nonempty, caller-declared `complete-from-start` trace with every total known and at or below the limit is `satisfied-in-trace`. Equality is allowed. The sequence starts at 1 and is contiguous.
- A `partial` trace can have sequence gaps. With no observed excess, a partial trace or a trace with an unknown total is `inconclusive`. An empty list is `not-observed`.

The report counts unknown and over-limit observations and gives the first violation sequence, not the raw totals. Input is limited to 2,048 observations and 256 KiB. Exit 0 means a report was written; invalid trace exits 1, and invalid command arguments exit 2. Tribunal does not verify the scope, units, policy, or completeness of a supplied trace. It says nothing about what happened between observations, whether allocations are atomic, or release eligibility.

References: [OWASP Business Logic Security](https://cheatsheetseries.owasp.org/cheatsheets/Business_Logic_Security_Cheat_Sheet.html), [ASVS 5.0 validation and business logic](https://github.com/OWASP/ASVS/blob/v5.0.0/5.0/en/0x11-V2-Validation-and-Business-Logic.md), and [NIST SSDF](https://csrc.nist.gov/pubs/sp/800/218/final).

## Check a cancellation cutoff

~~~sh
./tribunal check-cancellation-cutoff < examples/cancellation-trace.json
~~~

Supply the [v1 cancellation trace](../schemas/workflow/cancellation-v1.schema.json) for one lifecycle where effective cancellation is irreversible. Record `cancellation-effective` only when the cutoff took effect, not when someone requested it. Record `action-committed` when the effect committed, not when it started. Do not mix reinstatements or later lifecycles into this trace.

- A commit after the first recorded effective cancellation is a `violation` even in partial history. Repeated cancellation records do not move the cutoff.
- A `complete-from-start` trace with both event kinds and all commits before cancellation is `satisfied-in-trace`. A complete trace missing either event kind, or an empty trace, is `not-observed`.
- A nonempty `partial` trace without an observed conflict is `inconclusive`.

Sequence numbers increase strictly; a complete trace starts at 1 without gaps. Input is limited to 2,048 events and 256 KiB. The report counts observations and names the first conflicting sequence, if found. It does not verify actual enforcement, expiry, revocation, clock times, or completeness of the supplied record. Like other trace commands, it does not decide release eligibility.

## Check recovery before closure

~~~sh
./tribunal check-failure-recovery < examples/recovery-trace.json
~~~

The [v1 recovery trace](../schemas/workflow/recovery-v1.schema.json) describes one operation with at most one failure. Once `closed` is recorded, no later observations belong in the trace. After `failed`, only `consistency-restored` or `reconciliation-handoff-accepted` can satisfy the rule before closure; a pre-failure event does not count. Record acceptance, not a request or an unassigned ticket. Where policy requires restoration rather than handoff, this profile is not a substitute.

- A complete trace with a failed operation closed after either qualifying observation is `satisfied-in-trace`; closure without either is a `violation`.
- A complete trace without failure or closure, or an empty trace, is `not-observed`. A nonempty partial trace is `inconclusive`, even when it records a handoff.
- The report preserves restoration and handoff as separate sequence fields. It does not verify consistency, that the receiving party was authorized, that reconciliation finished, or whether the operation is safe to release.

Input is limited to 2,048 ordered events and 256 KiB. Complete histories start at 1 without gaps. The checker does not authenticate the supplied observations or combine separate operation histories.

## Review a workflow evidence bundle

~~~sh
tribunal review-logic < examples/logic-review-bundle.json
~~~

The [bundle schema](../schemas/workflow/logic-bundle-v1.schema.json) accepts a versioned array of separate, caller-scoped traces for the ten implemented families. Supply at most one trace per family. The capacity family also requires an explicit decimal-string limit. The engine invokes typed evaluators directly, reusing existing standalone commands where available. BL-06, BL-11, BL-15 and BL-16 are available through the bundle entry point.

The result includes every family in the coverage catalog in fixed order. `evaluated` rows contain the evaluator's actual outcome and caller-declared history. `not-supplied` means an evaluator exists but its trace is absent; `not-implemented` means no evaluator is registered. Neither can be treated as a passing check. Each trace remains separate: combining the results does not establish that actors, operations, or clocks correspond or that the observations came from one execution. The report excludes business labels, actors, receipts, rules and raw values. These declarations are not release receipts.

For a review client, `review-logic --consult` uses the same evaluator and then exchanges the observation matrix over pipes. It never schedules a question for a person. [The protocol](consultation.md#workflow-logic-consultation) defines the advisory response and the evidence boundary.

### Business value range (BL-11)

Use [the example](../examples/business-value-review.json) with `review-logic`. Choose one business quantity in one consistent unit and one approved inclusive minimum and maximum, supplied as signed 64-bit integers in the [trace](../schemas/workflow/business-value-v1.schema.json). A recorded value outside the interval is a contradiction even in a partial history. An empty sequence is not observed; missing values or partial history cannot establish satisfaction. The report excludes the actual bounds and values. This checks a fixed selected range, not combinations, changing policy, provenance, or every possible application state.

### Decision record completeness (BL-16)

Use [the example](../examples/decision-evidence-review.json) with `review-logic`. Each ordered observation represents one decision record in the selected process and declares whether it contains correlation, policy version, actor or service class, outcome, and state-change evidence. The [trace](../schemas/workflow/decision-evidence-v1.schema.json) accepts true for present, false for confirmed absent, and null or omission for unknown. Explicit absence contradicts the requirement; unknowns and partial history cannot establish satisfaction. Empty observations remain not observed. No actual record identifiers or personal details are required or returned. Record presence does not prove record accuracy, authenticity, authorization, or complete reconstruction.

Both checks use the existing 256 KiB and 2,048 observation limits, positive increasing sequence numbers, and contiguous complete histories.

### Applied and reference values (BL-06)

Use [the bundle example](../examples/value-comparison-review.json) with `review-logic`. Each ordered observation compares one caller-selected signed integer reference with the applied value for the same quantity and unit. An unequal pair contradicts the selected requirement even in partial history. A missing or null side is unknown; no observations are not observed. Complete matching observations satisfy only the supplied comparison. This does not authenticate the reference, establish authoritative lineage, perform currency conversion, or evaluate arbitrary expressions. The report omits the actual values.

### Queue and wait limits (BL-15)

Use [the bundle example](../examples/load-limit-review.json) with `review-logic`. Choose one queue and fixed inclusive limits for queue depth and wait in milliseconds. Supply ordered observations of those metrics as nonnegative integers. Either observed metric above its limit contradicts the selected requirement, including when the other is missing. A missing or null metric remains unknown, and complete nonempty known observations are required for satisfaction. This does not generate load, measure service behavior, or infer admission enforcement between samples. The report omits actual metrics and bounds.

Both use the same bounded trace reader and sequence validation as the value range and decision record checks.
