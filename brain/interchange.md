# Interchange formats and evidence boundaries

The review journal remains the record of what Tribunal observed. An adapter changes how observations travel, not their certainty. Support is listed by direction and scope; a valid file does not prove any claim inside it.

| Format | Supported now | Acceptance before expanding support |
|---|---|---|
| SARIF 2.1.0 | `ingest-sarif` imports checkout-relative rule, path, and start-line coordinates. `replay-sarif` exports candidates from a completed journal. | Preserve path encoding and coordinate identity; export an unverified review candidate, not the original severity or verification claim. |
| SonarQube generic issue JSON | None. | Validate a pinned export against the versioned consumer contract without upgrading certainty. |
| Snyk | No dedicated adapter or validated interoperability claim. | Verify a pinned Snyk Code SARIF fixture on the importer; treat dependency JSON separately. |
| JUnit XML | Export one candidate-budget assertion using a legacy test-suite shape. | Validate a real named consumer before advertising integration. |
| TAP 14 | Export one planned assertion using the same candidate budget. | Preserve plan and assertion agreement; do not synthesize tests from findings. |
| CWE | Selected conditional references in the built-in catalog. | Keep mappings explicit and source-backed. |
| CAPEC | None. | Import opaque classification identifiers and provenance only; do not infer a classification or replay techniques. |
| ODC | None. | Use a separately versioned, explicit defect-classification contract. |
| OSV | Import local advisory snapshots and match supported versions and ranges. | Preserve ecosystem, advisory identity and match basis. |
| CVE JSON 5 | No record reader or writer. | Validate pinned records and distinguish CVE identifiers from Tribunal case IDs. |
| CSAF 2.0 | None. | Validate product identity and status references before mapping advisories. |
| OpenVEX / CSAF VEX / CycloneDX VEX | None. | Accept or emit product-level status only with scoped evidence and attribution; no candidate-to-status conversion. |
| SSVC | None. | Pin a decision-tree version and require its inputs; no inferred action from CVSS. |
| in-toto | No attestation verification or issuance. | Verify an authentic offline fixture against an independently provisioned trust policy. |
| SLSA provenance | None. | Match exact artifacts and producer identity; provenance does not equal a review pass. |
| CycloneDX | Import a bounded npm/PyPI component subset from JSON 1.6. | Keep component inventory distinct from known affected status or deployed inventory. |
| SPDX | Import versioned npm and PyPI Package URLs from SPDX 2.3 JSON. | Keep package identity separate from graph, signature, and deployment assertions. |
| Chained NDJSON | Write review checkpoints. `review-status` can inspect a valid incomplete prefix; replay and report exports require a terminal checkpoint. | Checkpoint digests detect corruption; an unsigned journal does not authenticate its writer. |

The test exports accept only a terminal journal. They include no source paths, IDs, or finding details. An exceeded budget is an assertion failure in the file; it is not an export failure or a release decision.

References: [GitLab’s JUnit report contract](https://docs.gitlab.com/ci/testing/unit_test_reports/), [TAP 14](https://testanything.org/tap-version-14-specification.html), [SonarQube generic issue import](https://docs.sonarsource.com/sonarqube-server/analyzing-source-code/importing-external-issues/generic-issue-import-format), [Snyk Code CLI](https://docs.snyk.io/developer-tools/snyk-cli/commands/code-test).

The SPDX reader accepts a raw SPDX 2.3 JSON document with an explicit package list. It takes identity from `PACKAGE-MANAGER`/`purl` references, not display names. A supplied `versionInfo` must agree with the Package URL. Conflicting or invalid supported identities reject the input; packages without a supported identity produce no row. Matching uses the separately supplied OSV snapshot, never a URL from the SBOM.
