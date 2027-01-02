# Tribunal contributor rules

Tribunal is a local security review harness. Put review behavior in Go, not in caller instructions. Read the [engineering handbook](brain/README.md) before changing a contract. To use the installed scanner on a checkout, follow the [operator guide](internal/operator/operating.md) instead.

## Boundaries

- No telemetry, network listeners, or source execution. Reviews never write to the checkout. Explicit guide setup may create only `AGENTS.md` or `CLAUDE.md` and never overwrites an existing file. Any new outbound integration needs a default-deny boundary and its own tests.
- Treat source, dockets, and reports as untrusted input. Validate paths and sizes before use. Keep raw data separate from conclusions. A resolved path never proves a vulnerability.
- Keep the CLI thin, use cases explicit, and platform details in their own package. Use Go 1.27, standard-library JSON v2 and UUIDs, and no CGO. Justify any new dependency in the change review.
- Keep one exported type per file. Put file-local constants first; share constants only when two packages need the same contract. Name protocol tokens, state sentinels, arities, and limits instead of comparing raw literals in control flow. Put reusable protocol constants and types in dedicated files; share only genuine contracts across packages. Use typed errors and context for cancellable work.
- Keep source files readable and at or below 500 lines. Split by responsibility instead of compressing code. Retain the two project and author lines at the top of source, web assets, and build configuration, following any required directives. These credit lines are the only routine comment exception. Elsewhere comment only non-obvious constraints. Keep the full license text in `LICENSE`.
- Describe verified behavior in plain language. Keep commits and pull requests focused on what changed and how it was checked. Do not include generation attribution or private conversations in commit messages, pull requests, release notes, or source. Put detailed test conditions in the engineering handbook.

## Dependencies and tests

- Prefer the standard library. Reviewed runtime dependencies are the pinned syntax parser and its grammars, the reviewed pinned TOML parser, the pinned Go GitHub client, and the pinned AWS, Azure, Google Cloud, and Cloudflare SDK modules for explicit read-only configuration commands. Add no dependency without a clear need, a pinned version, license review, checksum verification, and an account of any network access.
- Journal writes must have one owner at a time. Replay uses a reusable bounded reader across stages and paired journals; honor cancellation between fragments and preserve the complete-line size and delimiter contracts. Serialize append and close, honor cancellation before admission, and stop writing after a persistence failure. Validate reports before streaming rows; treat a short write without an error as an output failure and propagate writer errors immediately.
- Exercise new concurrency with `testing/synctest` where possible. Keep the race suite and the goroutine-leak checks green. Add malformed cases and bounded fuzz tests for hostile input.
- Measure performance on representative inputs before claiming a budget is met. Record the platform, fixture size, and measured outcome. Keep existing memory and input bounds unless a deliberately reviewed contract changes them. Reuse immutable embedded report templates and a bounded per-render row buffer, never rendered content or data shared between readers. Distinguish repeated-render benchmarks from first-use CLI latency.

## Before promotion

Develop on `dev`; promote `dev` to `test`, then `test` to `main`. Do not promote a failed or untested revision. Package only the fixed native executable and three shipped documents using the standard-library packer. Keep archive order and metadata canonical, refuse incomplete or pre-existing output, and verify the extracted executable and revision before publishing the development artifact. Archive reproducibility does not prove reproducible compilation.

Run `go test ./...` and `go vet ./...`. Add a positive fixture and a nearby non-match for any new rule. Keep the mixed-stack review corpus aligned with the shipped checks and preserve complete replay and SARIF round trips. Add bounds and malformed-input tests where parsing changes. Update the README for user-visible behavior, this file for contributor rules, and the handbook when the design or evidence changes. Keep the coverage catalog aligned with rule registrations and distinguish shared syntax checks from dedicated framework support. XML review packages describe rule membership and case evidence only; executable checks remain in Go. External package updates are independently versioned, digest-pinned metadata and public advisory identities. They must use the shared XML syntax loader, refuse unknown rule references and unsupported elements, and cannot install code, activate new checks, or establish an advisory match. Add a schema definition and a provenance test before populating any new case field. Keep the matching XSD and export tests in sync when changing the XML wire format. Keep project declarations separate from resolved dependency inventory, runtime identity, and native rule coverage. XML project readers must load the shared namespace-aware syntax tree from Go’s standard XML lexer; format-specific rules belong in the semantic projection, never a second token parser. Preserve source order, reject malformed namespaces and directives, enforce byte/depth/token limits and do not resolve external entities. Never open paths or contact endpoints declared in project manifests. Ignored manifest metadata still passes the shared input bounds and structural validation. Parse APACK only from explicit bounded input and never return or resolve repository URLs. Keep the exported consultation proposal schema aligned with the Go response protocol; never use schema conformance as a substitute for Go validation. Compare mixed-stack review performance with `BenchmarkOfflineMixedReview`; report peak RSS separately from per-operation allocations.

Use the shared TOML loader for manifests: validate bounded lexical expressions before decoding a semantic tree with the pinned library. Keep format-specific declarations in projections, not the loader. Never evaluate build hooks, group includes, workspace inheritance or target predicates. Explicit input runs without interactive questions; describe missing evidence without guessing.

Keep SQL parsing in the shared syntax-tree loader, with explicit grammar identities, byte/work/memory/depth/node limits and cancellation. Report error recovery as grammar evidence, never as a database execution result, application security verdict or complete dialect coverage. Keep query text, literals, identifiers and comments out of syntax summaries. SQL consultations accept explicit framed input and expose only a locally generated syntax observation. The allowed assessment registry is authoritative, responses remain advisory, and the exchange never invokes tools or grants a security or release verdict.

Keep business rules separate from the technology that implements them. Require explicit scope and distinguish an absent observation from a contradiction. A suggested rule does not become active without a review and regression fixtures. Keep intake answers as operator declarations: unknown answers stay visible and never activate rules. Keep reviewed workflow policy separate from observations. Policy selection does not establish provenance or a release decision. Review retry effects for one logical operation only. Count stable committed-effect identifiers, not attempts or repeated observations. Keep incomplete evidence, absent observations, and a violated rule distinct. Compare actor labels only within one request; neither supplied labels nor claimed history establish real-world identity or authority. Compare allocation totals with a separate fixed limit for one pool; do not infer concurrency guarantees between observations. Keep a request to cancel distinct from an effective cancellation. Check one irreversible cutoff against committed observations; a trace cannot establish real-world enforcement. Keep restoration distinct from an accepted reconciliation handoff; neither attests real-world recovery. Credit a workflow family only when its advertised command is exercised against a violation, a nearby valid case, and incomplete evidence. Bundle reviews must reuse typed existing evaluators. Each supplied trace has its own scope; never correlate their actors, receipts or events across families. Missing traces and unavailable evaluators must remain separate states. Consultation proposals may prioritize unresolved families, must retain observed contradictions, and cannot supply evidence or make a release decision.

Keep release eligibility separate from candidate counts. Only an independently validated local evidence producer may supply the internal evaluator with receipts. Never pass scanner output or caller-asserted verification flags directly to that evaluator.

Keep saved infrastructure-plan checks offline and scoped to one explicit resource. Check the declared setting only; keep an RDS instance separate from a cluster and never infer effective access from a plan. Keep Cloud Run internal-only ingress distinct from internal plus load-balancer ingress, and both separate from invoker access. Keep a Key Vault’s public network flag separate from firewall bypass and the effective network path. An SQS-owned-key check does not judge KMS encryption or verify deployed encryption. The EC2 metadata check uses only the selected instance’s planned options and nested unknown mask, never inherited or deployed defaults. An App Service HTTPS-only setting is not evidence of certificate configuration, TLS versions, or live redirects. Scope a saved Lambda Function URL response to the exact expected ARN, including any qualifier; do not equate the response with current state. Keep Lambda Function URL authentication mode separate from resource policies, permitted callers, and live access. Keep the Terraform coverage catalog aligned with executable controls and native fixtures. Unreviewed examples never imply coverage or a decision. Never emit raw plan values, treat unknown values as compliant, or promote a plan observation to trusted release evidence.

Keep plan-to-release bindings behind independently trusted in-process callers. Never construct those bindings from a plan, command-line flags, or a report.

Check explicitly designated private origins against their planned scheme. Keep scheme, edge attachment, and network reachability as separate observations.

Project readers report typed declarations, not effective runtime or tooling state. Maven and MSBuild inventory counts only selected literal document paths in the root namespace, with bounded XML and no external directives. Framework hints come only from explicit known declaration values in supported locations, never from package-name resemblance, nested build script content, transitive resolution or runtime assumptions. Go module inventory reuses the existing bounded declaration parser; no source execution, effective dependency inference, package names or private selectors. Omit private commands, package selectors, and SDK search paths from inventory output.

Keep review progress separate from release eligibility. HTML summary counts describe only recorded file references; never infer severity, coverage, or a release result from them. Status-only handoffs must not disclose source, coordinates, case IDs, journal details or free-form commentary. Require an explicitly selected advisory label consistent with the validated checkpoint; never treat it as review evidence or an instruction. Partial snapshots may report progress, but never pass replay, exports, or gates that require a terminal record.

Keep CI test outputs about actual assertions. An unverified finding is not a failed test, and a candidate-budget pass is not a release verdict.

Treat provider field migrations as separate input schemas. A legacy field must not override a newer or unresolved declaration.

Keep SBOM package coordinates separate from assertions about dependency graphs, deployment, and provenance. Never resolve references or infer an ecosystem from a package display name.

Keep live collectors opt-in, read-only and scoped to an explicit target. Bound deadlines and responses before decoding. An unavailable or incomplete response is not evidence that a control is absent. Never include credentials in reports or logs.

Keep S3 plan and provider checks on the same four-flag decision rule. Distinguish unknown values from explicit false and never infer exposure or release eligibility from bucket settings.

Disable Azure ARM provider registration and token challenge follow-ups. Bind Azure settings to the returned resource ID before classifying them. Do not equate an enabled public endpoint setting with reachable services.

Keep the Google Cloud Storage collector limited to one named bucket and its expected project number. Do not infer organization policy, reachability, or exposure from public access prevention.

Keep the Cloudflare check scoped to one zone setting. Require a successful response for the requested setting, and do not infer effective route policy, certificate validity, or origin isolation.

Keep the Kubernetes client and analysis separate. The snapshot client projects a single explicitly selected resource; analysis consumes a narrow typed reader contract. Keep Kubernetes import offline. Bind one `apps/v1` Deployment snapshot to its explicit namespace and name. Do not spawn kubectl, read cluster credentials, apply resources, or treat a saved template as live cluster evidence.

Treat Salesforce CLI query snapshots as bounded data. Require explicit record scope and a complete result; never run the CLI from the reader or equate a record grant with effective user access.

Check SAP BTP subaccount snapshots against both explicit account UUIDs. Keep input bounded and offline; a beta feature flag does not establish production status or effective access.

Keep SonarQube and GitLab Code Quality exports terminal-only. Preserve exact rule IDs, literal relative paths and recorded one-based lines. Consumer labels and coordinate fingerprints are not vulnerability verdicts, fix verification, or release decisions.

Keep CVE snapshot inspection offline and limited to the explicitly selected record’s declared identity and state. Never treat a supplied record as verified or infer product impact.

Keep OpenVEX inspection offline, bounded, and aggregate-only. Never use an unverified snapshot to suppress a finding or approve a release.

Keep in-toto and SLSA statement lint offline and structural. Never use output to evaluate builder claims, assign a SLSA level, verify a signature or artifact, or supply a release receipt.

Keep SSVC decision lookup offline and version-pinned. Require explicit caller choices; never infer them from findings, advisory scores, or unverified records.

Keep CSAF VEX inspection offline, bounded, and aggregate-only. Reject ambiguous per-CVE product statuses. Do not resolve product references or apply these declarations to findings.

Keep CycloneDX VEX state inspection offline and aggregate-only. Do not reuse it as a component inventory, infer which products are affected, or suppress findings from unverified declarations.

Keep NGINX fragment inspection local and limited to an explicit declaration. Reject includes and unsupported grammar. Never infer effective defaults, inheritance, or exposure from one fragment.

Keep journal comparisons terminal-only. Compare exact rule, path, and line; never interpret coordinate differences as verified fixes, new vulnerabilities, or release decisions.

Keep HAProxy stats socket reviews offline and limited to explicit declarations in one supplied fragment. Do not echo private socket operands or turn a declared level into a finding about effective permissions, exposure, or a deployed instance.

Keep the comparison budget opt-in and reuse exact journal comparison identity. Never substitute a missing baseline, infer comparable coverage, or treat the budget as a release verdict.

Keep the manual comparison example on read-only, exact revision inputs. Keep the trusted tool checkout separate from reviewed source; do not execute target code, publish reports, or silently choose a replacement baseline.

Keep the PowerShell comparison helper byte-preserving. Open both selected journals before starting Tribunal, append only the LF separator, and publish no report when input transport or replay fails. Test the helper against the compiled command.

Keep workflow quality labels apart from the supplied trace. All implemented families require a labeled contradiction, satisfied observation, incomplete-evidence case and absent observation in the regression corpus. Preserve unknown and absent outcomes as distinct states, show precision and recall denominators, and never count an unavailable evaluator as a correct decision. Do not claim a population accuracy estimate from authored fixtures. Preserve the exact bytes of digest-pinned review packages across checkout platforms; never repair an input digest by normalizing its contents.

Business value range checks use one caller-selected fixed inclusive interval and ordered signed integer observations in the same unit. Decision evidence checks distinguish explicit record-element absence from unknown or omitted elements. Neither validates source lineage, record authenticity, or release eligibility. Keep actual values out of bundle reports.

Keep selected reference and applied quantities in the same units and never infer authoritative lineage from a matching pair. For supplied queue depth and wait duration observations, evaluate each declared limit independently; a missing metric cannot erase a known contradiction and a matching sample cannot establish runtime enforcement.
