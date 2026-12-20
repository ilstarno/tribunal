# Interchange formats and evidence boundaries

The review journal remains the record of what Tribunal observed. An adapter changes how observations travel, not their certainty. Support is listed by direction and scope; a valid file does not prove any claim inside it.

| Format | Supported now | Acceptance before expanding support |
|---|---|---|
| SARIF 2.1.0 | `ingest-sarif` imports checkout-relative rule, path, and start-line coordinates. `replay-sarif` exports candidates from a completed journal. | Preserve path encoding and coordinate identity; export an unverified review candidate, not the original severity or verification claim. |
| SonarQube generic issue JSON | `replay-sonar` exports unverified coordinates from a completed journal using the modern `rules` and `issues` arrays. | Test against a pinned running consumer before making a hosted-compatibility claim; preserve candidate certainty. |
| GitLab Code Quality JSON | `replay-gitlab-codequality` exports unverified coordinates from a completed journal. | Fingerprints track recorded coordinates, not fixes. Test a running consumer before claiming hosted compatibility. |
| Snyk | No dedicated adapter or validated interoperability claim. | Verify a pinned Snyk Code SARIF fixture on the importer; treat dependency JSON separately. |
| Tribunal case-evidence XML v1 | `review-packages` exports the catalog; `case-evidence CASE-ID` exports one recorded case from a completed journal. | Preserve observed, not-collected, and not-applicable states without implying verification. |
| JUnit XML | Export one candidate-budget assertion using a legacy test-suite shape. | Validate a real named consumer before advertising integration. |
| TAP 14 | Export one planned assertion using the same candidate budget. | Preserve plan and assertion agreement; do not synthesize tests from findings. |
| CWE | Selected conditional references in the built-in catalog. | Keep mappings explicit and source-backed. |
| CAPEC | None. | Import opaque classification identifiers and provenance only; do not infer a classification or replay techniques. |
| ODC | None. | Use a separately versioned, explicit defect-classification contract. |
| OSV | Import local advisory snapshots and match supported versions and ranges. | Preserve ecosystem, advisory identity and match basis. |
| [CVE JSON 5.2](https://github.com/CVEProject/cve-schema/blob/v5.2.0/schema/CVE_Record_Format.json) | `inspect-cve-record` reports one local record’s identity and declared state. | No full-schema, authenticity, product-impact, or publication verification; keep CVE IDs separate from Tribunal case IDs. |
| General CSAF 2.0 advisories | None. | Validate product identity and status references before mapping advisories. |
| OpenVEX 0.2.0 | `inspect-openvex` counts declared statement statuses from one local document. | No trust, product applicability, suppression, or OpenVEX output. |
| CSAF 2.0 VEX | `inspect-csaf-vex` counts four declared product statuses across local CVE rows. | No product matching, issuer trust, finding suppression, or full profile validation. |
| CycloneDX 1.6 VEX | `inspect-cyclonedx-vex` counts one declared analysis state per local row; omitted states stay distinct. | No product matching, remediation verification, finding suppression, or full schema validation. |
| SSVC | `ssvc-cisa-coordinator` maps four explicit choices using the pinned [CISA Coordinator 2.0.3 table](https://github.com/CERTCC/SSVC/blob/d65fa668eb51c63a090b2b2c4dfa975338b2475a/data/csv/cisa/cisa_coordinator_2_0_3.csv). | No inferred choices, dispatch, release decision, or verification of the input claims. |
| in-toto Statement v1 | `lint-in-toto-statement` checks a bounded local SHA-256 profile and reports the subject count. | No signed-envelope handling, artifact matching, issuance, signature verification, or trust assertion. |
| SLSA Build Provenance v1 | `lint-slsa-provenance` checks selected [predicate fields](https://slsa.dev/spec/v1.2/build-provenance) within the bounded in-toto SHA-256 statement profile. | No artifact matching, builder trust, level assignment, or release approval. |
| CycloneDX SBOM inventory | Import a bounded npm/PyPI component subset from JSON 1.6. | Keep component inventory distinct from known affected status or deployed inventory. |
| SPDX | Import versioned npm and PyPI Package URLs from SPDX 2.3 JSON. | Keep package identity separate from graph, signature, and deployment assertions. |
| Chained NDJSON | Write review checkpoints. `review-status` can inspect a valid incomplete prefix; replay, report exports, and both sides of a comparison require a terminal checkpoint. | Checkpoint digests detect corruption; an unsigned journal does not authenticate its writer. |

The JUnit and TAP assertion exports accept only a terminal journal. They include no source paths, IDs, or finding details. An exceeded budget is an assertion failure in the file; it is not an export failure or a release decision.

References: [GitLab’s JUnit report contract](https://docs.gitlab.com/ci/testing/unit_test_reports/), [TAP 14](https://testanything.org/tap-version-14-specification.html), [SonarQube generic issue import](https://docs.sonarsource.com/sonarqube-server/analyzing-source-code/importing-external-issues/generic-issue-import-format), [Snyk Code CLI](https://docs.snyk.io/developer-tools/snyk-cli/commands/code-test).

The SPDX reader accepts a raw SPDX 2.3 JSON document with an explicit package list. It takes identity from `PACKAGE-MANAGER`/`purl` references, not display names. A supplied `versionInfo` must agree with the Package URL. Conflicting or invalid supported identities reject the input; packages without a supported identity produce no row. Matching uses the separately supplied OSV snapshot, never a URL from the SBOM.

The SonarQube adapter targets the [Server 2025.1 format](https://docs.sonarsource.com/sonarqube-server/2025.1/analyzing-source-code/importing-external-issues/generic-issue-import-format). The [scanner’s wire type](https://github.com/SonarSource/sonarqube/blob/25.1.0.102122/sonar-scanner-engine/src/main/java/org/sonar/scanner/externalissue/ExternalIssueReport.java) uses `ruleId` and signed 32-bit line numbers. The adapter refuses a recorded line that cannot fit instead of clipping it. It emits no columns, source, imported finding text, or candidate verdict upgrades. Standard Experience receives `CODE_SMELL`/`INFO`; MQR receives `MAINTAINABILITY`/`INFO`. SonarQube controls the effect on its metrics and gates; this export itself is not a gate.

The [GitLab Code Quality adapter](https://docs.gitlab.com/ci/testing/code_quality/#code-quality-report-format) writes one JSON array without a byte order mark. It reuses Tribunal's case ID as the fingerprint; changes to the rule, path, or line change that identity. It uses fixed candidate wording and the consumer's informational label only. GitLab's baseline comparison and duplicate display are presentation behavior, not evidence about a fix.

The CVE reader requires the selected identifier, a syntactically valid assigner UUID, and a CNA object. It does not include the assigner or CNA contents in its output. A declared `REJECTED` state does not establish that a product is unaffected.

The OpenVEX reader accepts a narrow subset of the [v0.2.0 specification](https://github.com/openvex/spec/blob/7667061835da09300f913e26be10ee03c05e784d/OPENVEX-SPEC.md): it requires a vulnerability name and an absolute identifier in each listed product. It does not resolve identifiers, merge statements, pick a latest statement, or relate statuses to a checkout. A count of declared `fixed` statements is not a count of verified fixes.

The in-toto reader checks a subset of the [Statement v1](https://github.com/in-toto/attestation/blob/v1.1.1/spec/v1/statement.md) and [DigestSet](https://github.com/in-toto/attestation/blob/v1.1.1/spec/v1/digest_set.md) shapes. DigestSet permits other identifiers; this profile requires exactly one lowercase SHA-256 digest. Predicate contents are not interpreted.
