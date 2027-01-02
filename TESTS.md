# Verification

- Go 1.27.5 on Linux amd64; the distribution checksum matched Go's release manifest.
- Unit and integration tests passed under the race detector.
- Fixtures cover duplicate claims, malformed and oversized input, path traversal, symlink escape, pre-existing journals, and incomplete or inconsistent replay.
- Intake fuzz target: 67,650 executions, no failures.
- Go vet, go mod verify, and go fix -diff completed without findings.
- Built a CGO-disabled, statically linked Linux executable. Its verify and replay reports compared byte for byte.
- These checks do not establish cross-platform behavior, crash consistency under power loss, vulnerability detection accuracy, or the product performance targets.

## Initial Linux source check

- The CLI flagged one literal that disables TLS certificate verification. Passing its docket through review resolved the file reference without calling it a confirmed vulnerability.
- Removing the setting cleared the finding. Tests cover renamed imports, local shadowing, unrelated types, and physical line numbers despite a Go line directive.
- Invalid syntax, a traversal path, and oversized input failed without producing a docket.
- Cross-compiled static executables for Linux, macOS, and Windows on amd64 and arm64. This initial smoke ran on Linux amd64. The hosted matrix below covers six native targets.

## Website

- Static design lint: 0 failures, 0 reflex findings, 0 warnings.
- Desktop browser: homepage rendered; “Run the example” opened the guide with the scan command.
- Visually checked 320px and 375px homepage frames and a 375px guide frame. All scroll widths matched their usable layout widths.
- Two pages, 15 relative links and assets checked; no third-party scripts or remote assets.

## Journal portability

- Journal parent ancestry is checked by filesystem identity, not path spelling. This addresses case aliases on case-insensitive volumes.
- Linux passed symlink-alias rejection and nonportable-filename rejection. The case-alias fixture skips on case-sensitive volumes and is intended for native macOS and Windows CI.

## GitHub Actions verification

- CI defines six native lanes: Linux, macOS and Windows on x64 and ARM64. Each lane tests, builds without CGO, and runs the executable through scan, verify and byte-identical replay.
- Executed the Linux workflow shell commands locally, including packaging. Seven promotion fixtures passed, including rejection of direct dev-to-main and fork promotions.
- The local workflow check is separate from the hosted result. All six native jobs passed on the [GitHub collector baseline](https://github.com/ilstarno/tribunal/actions/runs/50629799516). These checkout smoke tests do not validate live configuration. Linux x64 also scans the compiled executable with the pinned vulnerability checker; passing unit tests does not override that gate.
- On `844a0e4`, all six hosted native jobs passed, including the executable smokes. Linux x64 also passed the executable vulnerability check ([Verify run 50636230269](https://github.com/ilstarno/tribunal/actions/runs/50636230269)). The provider tests used fixtures, not live accounts. The Cloudflare check also passed all six hosted native jobs on [run 50638137176](https://github.com/ilstarno/tribunal/actions/runs/50638137176).

- The Kubernetes snapshot change passed all six hosted native jobs ([Verify run 50640351772](https://github.com/ilstarno/tribunal/actions/runs/50640351772)). The Salesforce snapshot fixtures verify both Boolean classifications and reject malformed, incomplete, and mismatched input without publishing a report. Neither check calls a live service.

- The Salesforce snapshot change at `560e308` passed all six native jobs ([Verify run 50642483877](https://github.com/ilstarno/tribunal/actions/runs/50642483877)).

- The SAP BTP snapshot change at `efb713a` passed all six native jobs ([Verify run 50644483570](https://github.com/ilstarno/tribunal/actions/runs/50644483570)). The snapshot tests use local input rather than a live SAP account.

- The SonarQube export at `36d713b` passed all six native jobs ([Verify run 50646751219](https://github.com/ilstarno/tribunal/actions/runs/50646751219)). It was tested as a local export, not as a SonarQube Server import.

- The CVE inspection at `b76eeb4` passed all six native jobs ([Verify run 50648721942](https://github.com/ilstarno/tribunal/actions/runs/50648721942)).

- The OpenVEX inspection at `c499bd7` passed all six native jobs ([Verify run 50651107857](https://github.com/ilstarno/tribunal/actions/runs/50651107857)).
- The in-toto lint change at `7bc0145` passed all six native jobs and promotion ([Verify run 50653110355](https://github.com/ilstarno/tribunal/actions/runs/50653110355)).
- The SSVC lookup at `b07ce5f` passed all six native jobs and promotion ([Verify run 50655443794](https://github.com/ilstarno/tribunal/actions/runs/50655443794)).
- The CSAF VEX inspection at `a0412dc` passed all six native jobs and promotion ([Verify run 50657259141](https://github.com/ilstarno/tribunal/actions/runs/50657259141)).

- The SLSA Build Provenance structure lint at `9cb7bea` passed all six native jobs and promotion ([Verify run 50659578986](https://github.com/ilstarno/tribunal/actions/runs/50659578986)).

- The CycloneDX VEX state summary at `abd32b3` passed all six native jobs and promotion ([Verify run 50661754902](https://github.com/ilstarno/tribunal/actions/runs/50661754902)).

- The GitLab Code Quality export at `0a57679` passed all six native jobs and promotion ([Verify run 50663720221](https://github.com/ilstarno/tribunal/actions/runs/50663720221)). This checked the local export, not import into a running GitLab instance.

- [NGINX fragment inspection on `b4729bd`](https://github.com/ilstarno/tribunal/actions/runs/50666006293) passed all six native jobs and the branch check.

- [Review comparison on `b065914`](https://github.com/ilstarno/tribunal/actions/runs/50668083018) passed all six native jobs and the branch check.

- [HAProxy stats socket inspection on `9621324`](https://github.com/ilstarno/tribunal/actions/runs/50670361271) passed all six native jobs and the branch check.

- [Added-coordinate budget on `7571d9b`](https://github.com/ilstarno/tribunal/actions/runs/50672438080) passed all six native jobs and the branch check.

## CLI integration

- Ran the compiled binary's `capabilities` command with empty stdin and parsed its output as JSON.
- Contract tests check command names, exit codes, file-write declarations, and extra-argument rejection.
- CVE inspection fixtures exercise both declared states and require zero report bytes for malformed or mismatched records. The native smoke uses a checked-in synthetic record validated separately against the pinned upstream schema.
- CycloneDX VEX inspection passed the Linux executable smoke on a [schema-validated 1.6 fixture](https://cyclonedx.org/schema/bom-1.6.schema.json). The compiled CLI accepted empty and 1,024-row arrays and exactly 2 MiB; 21 negative cases emitted no report. The full shuffled suite, vet, 100 bounded fuzz executions, and the pinned executable vulnerability check passed.
- GitLab Code Quality export passed the local Linux workflow smoke, full shuffled suite, vet, and the compiled vulnerability check. Independent CLI fixtures verified four coordinates, stable case fingerprints across review IDs, an empty array for a completed empty review, and six invalid invocations with no report. No hosted GitLab import was performed.
- The NGINX fragment inspector passed the Linux executable smoke, full shuffled suite, vet, 100 bounded fuzz executions, and the pinned executable vulnerability check. Independent compiled CLI tests passed seven positive inputs, including exact byte, directive and token limits, and 33 invalid invocations with no report.
- The compiled `review-delta` accepted eight comparison cases across both journal versions, including equal candidate totals with changed coordinates and two empty reviews. Thirteen invalid invocations returned the expected code without a report. The Linux workflow smoke required byte-exact Unicode output and refused a partial journal. The full shuffled suite, vet, 100 bounded fuzz executions, and the pinned executable vulnerability check also passed.
- The compiled HAProxy fragment inspector passed five positive inputs, including LF/CRLF and the exact byte, declaration, and token bounds. Thirty-one invalid invocations returned the expected code with no report. The local Linux workflow smoke matched exact counts for four synthetic declarations. The full shuffled suite, vet, 100 bounded fuzz executions, and the pinned executable vulnerability check passed.
- The compiled comparison budget passed 33 independent cases, including equal totals with a candidate replaced, an exact limit, malformed journals or arguments, and unchanged behavior for the total budget. All gate calls left stdout empty and did not emit recorded paths. The Linux workflow smoke accepted two identical journals at a zero budget. The full shuffled suite, vet, 100 pair-framing fuzz executions, and the pinned executable vulnerability check passed.
- The manual two-revision workflow passed actionlint and Bash syntax checks. Its exact local fetch, build and review steps passed with identical commits and returned exit 4 when a synthetic candidate moved but the total stayed the same. Seven malformed input or checkout identity cases were rejected, including an empty child directory inside a Git worktree. Temporary journals were removed in both outcomes. The example was not dispatched in a hosted consumer repository. The full shuffled suite, vet, and the pinned executable vulnerability check also passed.
- The local journal comparison helper ran on Linux with PowerShell 7.4.22 against compiled Tribunal. Its output matched the direct command byte for byte, including decomposed Unicode and non-ASCII paths. The documented file invocation preserved the bytes; over-budget, invalid arguments, incomplete journals and unsuitable paths had no report output. The Windows matrix calls its native binary with drive-qualified paths for the test checkout and journal. The full shuffled suite, vet, workflow lint, and the pinned executable vulnerability check passed.
- Workflow logic passed 29 compiled CLI assertions, including shipping, invoice and support workflows, a prerequisite arriving too late, incomplete evidence, a missing target, and the exact byte and record bounds. Malformed inputs returned no report, and the example passed its Draft 2020-12 schema. The full shuffled Go suite, vet, workflow lint, and 1,000 bounded fuzz executions passed.
- Workflow intake passed 21 independent compiled CLI checks, including finishing with an unknown answer, replacing it without losing other answers, preserving result order, and refusing malformed or over-limit input without output. The documented example passes its input schema. The full shuffled Go suite, vet, and 1,000 bounded fuzz executions passed.
- The RDS declaration check passed 29 independent compiled CLI cases, including explicit true/false, a conflicting unknown marker, exact indexed address, wrong provider and type, and refused malformed input without a report. It never echoed the synthetic secret. The native workflow smoke renders three synthetic plans from a fixed template and checks satisfied, violation, and indeterminate reports. It calls neither Terraform nor AWS. Under Bash 5.2 with `BASH_COMPAT=3.2`, the original fixture rendering produced invalid JSON and the fixed fixture passed all three assertions. The full shuffled suite, vet, and workflow lint passed.
- The selected workflow policy smoke checks exact identity, the late-prerequisite decision and sequence, revision mismatch, and rejection of trace-supplied rules. Package tests compare all four outcomes with the inline evaluator and ensure failed inputs emit no report. On Linux, 26 compiled CLI cases and command discovery passed, five inline results were byte-identical to the parent build, and the policy request fuzz target completed 1,000 inputs.
- Cloud Run v2 plan tests distinguish internal-only, internal plus load-balancer, all, and unknown ingress. They exercise exact resource and provider selection, reject malformed JSON without a report, and check that the CLI emits no raw plan values. On Linux, 41 compiled CLI cases and command discovery passed. Native smoke uses synthetic saved plans; it does not contact Google Cloud.
- The shared CLI contract is exercised directly through local command execution.

## Checkout scanning

The synthetic checkout test asserts all three rule IDs, checks their file references through a journal and exact replay, then requires an empty docket after the three changes. Other tests check skipped paths, missing data, scan bounds, and failure without partial output.

## Intake and consultation

- A synthetic SARIF log contains Python, Java, and JavaScript findings. It passes through the same file-reference and replay checks without importing report text.
- Malformed, duplicate, remote, and unsupported SARIF locations are rejected before any docket is written.
- A subprocess fixture exchanged a consultation request and proposal. Concurrent pipe tests cover mismatched cases, invalid states, unknown fields, and size limits. The consultation fixture uses a local test driver. The journal lifecycle fixtures cover cancellation, duplicate stage refusal and concurrent close. Journal reader tests cover the short/long buffer boundary, exact maximum, missing terminator, oversize, fragmented pair replay, cancellation and upstream read failure. Synthetic replay benchmarks measure small-record and fragmented-record allocation totals. The Markdown renderer fixtures enforce bounded individual writes and stop on output error. HTML summary fixtures cover empty and mixed reference states, displayed counts and escaped file names. Concurrent HTML rendering must match a freshly parsed template byte for byte; report-only benchmarks measure warm empty and maximum-size HTML and maximum-size Markdown with a synthetic checkpoint. JSON record and case regressions reject short writes and preserve destination errors while retaining exact success bytes. The status-note CLI fixture checks complete/interrupted journals, rejects invalid or inconsistent labels and corrupted journals, compares exact privacy-minimal output, and confirms that the original report and journal remain unchanged.

## Native language checks

A mixed checkout containing Python, JavaScript, TypeScript, and TSX produces findings in all four files using the built-in scanner. The corrected checkout, comments, and string-only lookalikes produce an empty docket. A malformed Python file aborts rather than yielding a clean result.

## Operator setup

A fixture exercises checkout diagnostics, guide export, and explicit setup
for AGENTS.md and CLAUDE.md. Existing instructions and an existing
symlink target remain unchanged.

## Expanded checkout review

The checkout fixtures exercise Java, Kotlin, Rust, C, C++, C# and React JSX/TSX
syntax. The one-command review runs the built-in scanner, records the journal,
and reproduces its report through replay. A failed scan leaves no new journal.

## Apex and ABAP

Apex fixtures cover explicit sharing modifiers and their source locations.
ABAP fixtures cover Native SQL statements, case and layout changes, comments,
and literal lookalikes. Both use the same checkout review and findings docket.

## Offline lockfile inventory

Fixtures cover Cargo.lock v3/v4 registry records and NuGet lock v1/v2 records,
including equivalent package IDs and versions across frameworks. CLI tests
check exact matches, nearby non-matches, stable output, and rejection without
a report when a lock format or registry is unsupported. Gradle fixtures keep
versions from disjoint configurations separate and reject overlap. Python
fixtures check name and version normalization, distinct local builds and
epochs, and unsupported requirement syntax. A separate comparison against
PyPA packaging 26.4 covered 3,252 generated valid and invalid version strings.
Linux amd64 runs bounded fuzzing
over the four inventory parsers.

## Opt-in advisory ranges

The CLI fixtures exercise inclusive introductions and last-affected endpoints,
exclusive fixes, reopened ranges, pre-release ordering, and a range below
`0.0.0`. They check that a listed and range match are reported once with both
reasons, that unsupported ranges remain visible, and that malformed ranges
are rejected without a report. Default listed-version output stays at version 1.

## Composer and Yarn Classic inventory

The Composer fixtures distinguish a stable short release spelling from a
different fourth component and reject missing development inventory and
unsupported package sources. Yarn Classic fixtures coalesce grouped selectors,
check package and version against canonical registry URL text, and reject
unsupported locks without producing a partial report.

## Retry effects

Table and compiled CLI tests distinguish repeated delivery of one committed-effect
identifier from two distinct effects. A second effect is reported even in partial
history; one effect in partial history stays inconclusive, and no observations
never pass. Fixtures exercise observation and label bounds, invalid and ambiguous
JSON, cancellation and absence of raw labels in reports. The focused fuzz test
checks that rejected inputs never emit output and report counts stay consistent.

## Azure Key Vault plans

A known false vault network flag satisfies the declared control even when the
fixture includes trusted-service bypass. A known true flag violates the policy
even with firewall default deny. Tests exercise omitted and masked values,
neighboring resources, exact provider and resource scope, replacement actions,
and malformed JSON. Compiled smoke tests preserve the three decision states
and do not return private plan fields.

## Workflow coverage

The v1 catalog is checked against all documented family IDs, its command
manifest, and the existing ordering and retry examples. Each credited family
must demonstrate a violation, a nearby valid result, and an incomplete case
through its command. Unimplemented families advertise no executable check.
The compiled native smoke verifies deterministic output and the evidence boundary.

## Approval independence

Tests cover matching and distinct actor labels, unknown actors, partial histories,
out-of-order and repeated observations, malformed inputs, and report privacy.
The compiled smoke uses the public example to check a violation, a nearby valid
trace, and an unresolved trace. No account, identity provider, or source system is contacted.

## SQS queue encryption plans

The saved-plan tests distinguish a known SQS-owned-key mode from an explicitly
disabled mode, a planned KMS mode, and missing or contradictory evidence.
Compiled smoke tests assert exact reports, including when an unknown mask
overrides a known-looking value. No tests contact a queue or disclose a key.

## EC2 instance metadata plans

Fixtures exercise disabled endpoints, enabled endpoints with required or optional
tokens, and nested unknown masks at the block, element, and field levels.
The compiled command checks one exact instance and returns only a fixed control
and status. No test contacts AWS or confirms deployed state.

## Allocation capacity

Tests cover equality, zero and maximum-width integers, incomplete histories,
unknown totals, and a later recovery after an observed excess. Native command
smoke checks exercise the violation, boundary, and unknown cases and confirm
that individual observed totals are not included in the report.

## Azure Linux App Service HTTPS-only plans

Tests exercise known true and false values, absent and malformed evidence, and
unknown masks on the selected top-level field. Nearby resource types and
before-only values cannot satisfy the check. Native smoke runs the compiled
command against satisfied, violation, and indeterminate plans without Azure access.

## Cancellation cutoff

Fixtures distinguish a committed action after effective cancellation from one
before it, test partial and absent observations, and reject invalid order or
lifecycle events. The compiled smoke runs the example, its corrected order,
and its incomplete counterpart and verifies the advertised coverage row.

## Lambda Function URL IAM plans

Native smoke runs one IAM-required fixture, one without URL authentication,
and one with an unknown auth setting. Unit tests exercise scope mismatch,
unknown modes, malformed inputs and strict report content. No test invokes a
Function URL or uses an AWS account.

## Failure recovery before closure

Tests distinguish restoration from accepted handoff, pre-failure evidence from
post-failure recovery, and complete closure from a trace with missing evidence.
The native command smoke checks a violation, one accepted handoff, and a
partial trace. Post-closure events and a second failure are rejected.

## Terraform coverage catalog

The catalog is checked against capabilities and a fixed table of exact resource
types and controls. The compiled Terraform smoke exercises every listed command
with a known setting and an indeterminate one. Unreviewed examples cannot
overlap implemented resource types or name executable checks.

## Lambda Function URL configuration snapshots

Fixtures verify mode parity with the saved-plan check and exact ARN scope,
including aliases. Invalid, oversized, or mismatched responses produce no
report. The compiled smoke checks both modes and indeterminate evidence without
running the AWS CLI or connecting to AWS.

## Native archive packaging

The Go packer tests all six target names, fixed entry order, executable and document modes, normalized metadata and byte-identical gzip output when file timestamps or modes differ. Missing, nonregular, empty, oversized and invalid-target inputs are rejected; writer failures and short writes propagate and the packaging command preserves an existing archive and removes incomplete output. Each hosted push builds the archive twice and compares bytes, verifies its checksum, extracts it, checks its files and embedded revision, and runs help and replay with the extracted program. The exact script passed locally on Linux amd64 with Go 1.27.5, as did the full shuffled suite, vet, module verification and targeted race tests.

## Build project declarations

Maven POM and MSBuild fixtures check exact root-level declaration counts with nested non-matches, old and modern XML namespaces, malformed and oversized input, and refusal without output. Go module fixtures distinguish direct and indirect requirements and reuse the existing parser without emitting module names or dependency selectors. Exact framework declarations and unrelated/nested controls are exercised for Spring Boot, Quarkus, the Web SDK, Laravel and Symfony. XML fuzz seeds cover both readers; cancellation must produce no report. These tests concern offline declarations only.

## Shared XML syntax tree

Tests preserve scoped namespaces, lexical and expanded names, unqualified attributes, child/text/comment order and leaf boundaries. Malformed and ambiguous documents, unbound prefixes, duplicate expanded attributes, directives, nested depth, token and byte limits are rejected before returning a tree. Existing APACK, Maven and MSBuild positive/negative fixtures exercise the unchanged projections. Both loader and projection fuzz targets run in Linux CI.

## Shared TOML document loader

Fixtures cover literal and dotted keys, inline tables, arrays of tables, and full Python and Cargo declaration reports. Malformed syntax, duplicate keys, wrong types, invalid UTF-8, byte/depth/node bounds and cancelled inputs must not produce partial output. Both TOML loader and projection fuzz targets run in Linux CI.

## SQL syntax loader

Tests cover multi-statement SQL, DDL, joins, selected PostgreSQL-style syntax, parser recovery, parent relationships, byte ranges, invalid UTF-8, input limits, tree depth and node bounds, cancellation and the command capability declaration. The generic grammar is tested separately from database-specific validity.

## SQL consultation exchange

Pipe tests exercise clean and recovered observations, large input frames, exact case and assessment consistency, rejection of unknown and duplicate members, oversized and bidi responses, incomplete and malformed initial inputs, and absence of query text in the request and final record. Existing consultation tests continue to exercise the shared frame reader.

## Workflow evidence bundle

The combined fixture exercises all six implemented families and the coverage states of the other eleven. Tests compare exact per-family outcomes, reverse input order, refuse duplicate families, malformed traces and invalid capacity limits, and ensure missing traces never create results. The consultation fixtures retain the exact matrix, reject omitted contradictions and conflicting priorities, and run as part of the core goroutine-leak test.

## External review packages and client separation

Package fixtures verify digest identity, independent revision changes, duplicate and malformed XML, unsupported elements, unknown rules, public advisory identities, cancellation, byte limits and no documentation prose in the report. Kubernetes fixtures retain the existing report contract while exercising scoped typed immutable projections. Consultation and workflow tests check typed protocol constants and shared text validation. An AST-based regression guard checks direct literal comparisons and switch cases in the five cleaned protocol/client packages. The labeled synthetic mixed-stack corpus reports precision and recall separately; it does not establish real-world detection rates.

The workflow quality corpus checks all four outcome classes across six implemented families via the existing review command. The local Linux amd64 Go 1.27.5 run matched all 24 labels (violation precision and recall 6/6 each). A deliberately changed capacity input failed with one missed contradiction and 5/6 recall before restoration. The matrix test also checks false positives, missed positives, undefined ratios, and invalid labels. These measurements are synthetic regressions.

The published review package digest is checked against the entire checksum manifest. Windows Git checkout newline conversion was reproduced locally with `core.autocrlf=true`; byte-preserving attributes prevent the mismatch, and the reader still rejects changed XML bytes. The fix does not normalize supplied package bytes before hashing.

The business-value and decision-record additions exercise inclusive signed integer bounds (including both int64 extremes), out-of-range values, explicit absence versus unknown record fields, absent observations, partial history, cancellation, sequence gaps, duplicate fields and invalid input. The eight-family quality gate matched all 32 labels on Linux amd64 (Go 1.27.5); the compiled executable independently matched all 32. Seven bundle fixtures validated against the local schema references. The shuffled suite, vet, module verification and compiled workflow smokes passed. Bundle fuzzing executed 75,060 inputs without failure. These checks use supplied traces, not observed application execution.

The value-comparison and load-limit checks share the bounded observation loader with the earlier range and decision families. Go 1.27.5 on Linux amd64 passed the shuffled suite, vet, targeted race tests, compiled workflow smoke, module checksums, and 105,573 bundle fuzz executions. The ten-family corpus and compiled CLI matched 40/40 labels; nine bundle fixtures validated against local schemas. Deliberately reducing a wait violation from 101 to the selected 100 millisecond bound (with queue depth unknown) made the gate fail with 39/40 matches and recall 9/10, then restoration returned all tests to passing. These are synthetic supplied observations, not live performance or verified source lineage.
