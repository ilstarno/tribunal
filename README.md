# Tribunal

**Judge the code before it ships.**

Tribunal is a local security review harness. It takes findings from the command line, checks which files they point to, and saves a record you can replay. The review doesn't upload source, run code from your checkout, or edit it.

Tribunal is written in Go. In one checkout it can check Go, Python, Java, Kotlin, Rust, C, C++, C#, JavaScript, and TypeScript, including React JSX and TSX. Checkout review also includes Salesforce Apex and SAP ABAP checks. SARIF findings from other languages enter the same review. The [rule catalog](brain/rules.md) shows what each check looks for.

## Try it

Build from the `dev` branch with Go 1.27.5, the toolchain used in native CI. The build fetches pinned dependencies; the resulting executable runs checkout reviews offline.

~~~sh
git clone --branch dev https://github.com/ilstarno/tribunal.git
cd tribunal
CGO_ENABLED=0 go build -o tribunal ./cmd/tribunal

mkdir -p checkout/src
cat > checkout/src/client.go <<'END'
package client
import "crypto/tls"
var clientTLS = &tls.Config{InsecureSkipVerify: true}
END

./tribunal review checkout review.ndjson > report.json
./tribunal replay < review.ndjson > replayed.json
cmp report.json replayed.json
./tribunal cases < review.ndjson > cases.json
./tribunal replay-html < review.ndjson > report.html
./tribunal replay-sarif < review.ndjson > report.sarif
./tribunal replay-sonar < review.ndjson > sonar-issues.json
./tribunal replay-gitlab-codequality < review.ndjson > gl-code-quality-report.json
./tribunal replay-markdown < review.ndjson > report.md
~~~

The report points to `src/client.go:3` with rule `go.security.tls-verification-disabled`. It marks the file reference present and leaves the verdict **unverified**. Remove the setting and rerun `review` with a new journal filename; the finding clears. A successful command means the review ran, not that the checkout is secure.

On Windows, build in Command Prompt with `set "CGO_ENABLED=0"` followed by `go build -o tribunal.exe .\cmd\tribunal`. Use `tribunal.exe` with the same subcommands and compare reports with `fc /b report.json replayed.json`.

## Run a development build without Go

Choose a successful push to `dev` in [Verify](https://github.com/ilstarno/tribunal/actions/workflows/verify.yml). Download the artifact for your OS and architecture (Linux, macOS, or Windows; amd64 or arm64). Unzip the GitHub download to get the archive and its `.sha256` file. The temporary CI artifacts expire after 14 days. The native Go packer creates identical archive bytes from identical binary and document contents, independently of source timestamps and permissions.

From the directory containing both files, verify the archive before extracting it. For `tribunal-linux-amd64.tar.gz`, run `sha256sum -c tribunal-linux-amd64.tar.gz.sha256`. On macOS use `shasum -a 256 -c tribunal-macos-arm64.tar.gz.sha256` (pick your matching file). On Windows, compare the output of `(Get-FileHash -Algorithm SHA256 .\tribunal-windows-amd64.tar.gz).Hash` in PowerShell with the first field in the matching `.sha256` file, ignoring letter case. A mismatch means you should not extract or run it. A checksum from the same download checks integrity, not independent authenticity; use a Verify run you trust.

Create a fresh directory named `tribunal-bin`, then run `tar -xzf tribunal-linux-amd64.tar.gz -C tribunal-bin`, substituting your verified archive name. Enter `tribunal-bin` and run `./tribunal --help` (or `.\tribunal.exe --help` on Windows). Checkout reviews run offline and do not require Go on the target machine.

Run `./tribunal version` (or `.\tribunal.exe version` on Windows) to see the target, Go toolchain, and embedded source revision. Compare the revision with the commit shown in Verify. Locally built binaries can omit revision and dirty status when those details were not embedded. Build metadata is not a signature.

## Run it in GitHub Actions

For a repository you maintain, copy the [review workflow](examples/tribunal-review.yml) to `.github/workflows/tribunal-review.yml`. It builds a pinned Tribunal revision separately from the project, runs the strict Linux checkout review, and checks that the journal replays byte for byte. The review step does not build or run your project.

For Windows, copy the [Windows review workflow](examples/tribunal-review-windows.yml) instead. It runs on a hosted Windows x64 runner with a local NTFS checkout and PowerShell 7.4 or newer. Both examples use the same optional candidate budget.

To inspect a saved journal after an interruption, run `tribunal review-status < review.ndjson`. `incomplete` identifies the last checkpoint and the next expected one; `recorded` means report data was written. Neither status is a release decision. Inspect closed journals, not files that are still being written. Replay reads checkpoints through a small reusable buffer, growing only for longer records and retaining the 4 MiB per-checkpoint limit. This command does not resume work or upload the journal.

A successful job means the review completed. It reports a candidate count in the job summary, does not fail on candidates by default, and does not upload the journal, report, or source as artifacts. Build setup fetches Tribunal and its pinned dependencies; the review itself is offline.

For an explicit two-revision comparison, copy the [manual Linux comparison workflow](examples/tribunal-review-delta.yml) into `.github/workflows/` of a repository you maintain. Put the workflow on its trusted default branch, then [run it from Actions](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/manually-run-a-workflow) with the full baseline and current commit IDs from that repository. It verifies both checkouts and uses one pinned Tribunal build to review them. The job fails if the current review records any coordinate missing from the baseline, even when the totals are equal.

The workflow does not build or run either reviewed revision, upload journals or reports, or configure branch protection. A missing or mismatched revision stops the job. Choose a relevant baseline with comparable review scope: a passing budget check is not release approval.

### Set a candidate budget

Use `tribunal replay-ci junit 0 < review.ndjson > tribunal-tests.xml` for a JUnit XML summary, or replace `junit` with `tap` for TAP 14. The report contains one candidate-budget assertion, not one failed test per finding. Export exits successfully when the report was written, even if the assertion failed. Use `review-gate` to enforce the budget in CI. Both commands require a completed journal. See [format coverage](brain/interchange.md).

After a successful review, run `tribunal review-gate 0 < review.ndjson` to fail a job when the journal records any candidates. Substitute the maximum count your project accepts. Exit 0 means the completed journal is within budget, 4 means over budget, 1 means the journal could not be read or validated, and 2 means invalid arguments. The gate is silent on success and never reads project files. It counts all recorded candidates, including unverified or unresolved entries. Passing is not evidence that the code is secure. To enable it in the copyable GitHub workflow, set the Actions variable **TRIBUNAL_MAX_CANDIDATES** to a nonnegative integer, such as 0. An unset or empty value keeps the workflow advisory; an invalid value fails the step. The candidate count still appears in the job summary.

### Compare two completed reviews

Use two closed journals to see what changed, even if both recorded the same number of candidates. In Bash:

~~~bash
set -o pipefail
{ cat -- baseline.ndjson && printf '\n' && cat -- current.ndjson; } |
  ./tribunal review-delta > delta.json
~~~

Pass the baseline first, then one empty LF line, then the current journal. Preserve the journal bytes. The JSON report groups exact rule, path, and line coordinates in `current_only`, `baseline_only`, and `shared`. A moved line can appear in both of the first two groups. Tribunal does not reopen the checkout or establish that the reviews had equivalent scope or coverage. A new coordinate is not a verified vulnerability, and a missing one is not a verified fix. Review the paths before sharing the report. On Windows, use the [PowerShell example](internal/operator/operating.md#compare-journals-with-powershell) to pass both files without text conversion.

### Set a budget for added coordinates

A total budget can miss a replacement: one coordinate disappears while another appears. To fail a CI job when the current review records any coordinate absent from the baseline, use this opt-in step in Bash:

~~~bash
set -euo pipefail
{ cat -- baseline.ndjson && printf '\n' && cat -- current.ndjson; } |
  ./tribunal review-delta-gate 0
~~~

Keep a completed baseline from the intended revision and keep the scope and rule selection consistent across runs. If that baseline is missing, stop rather than substituting an empty review. Exit 0 means within budget, 4 means over budget, 1 means unreadable or invalid input, and 2 means invalid arguments. The gate prints no report; use `review-delta` to inspect the coordinates. Passing this budget does not approve a release. For PowerShell, add `-MaxCurrentOnly 0` to the local helper invocation and omit report redirection. The single-review workflows do not enable the added-coordinate gate; the separate manual Linux comparison workflow runs it with a zero budget.

## Bring your own tools

The first clients in the compatibility matrix are [Claude Code](https://claude.com/product/claude-code), [Codex](https://openai.com/codex/), [Google Antigravity](https://antigravity.google/press/), and [Grok Build](https://x.ai/build). Other tools, including Hermes and CI runners, can use the same command contract. No Tribunal skill, model endpoint, or local server is required. `tribunal capabilities` reports the command arguments, JSON formats, exit codes, and which command writes a journal. Checkout review stays offline; forwarding its results is a separate decision by the caller.

| Command | What it does |
| --- | --- |
| `review CHECKOUT JOURNAL` | Scans the checkout and records its review in one command. |
| `review-scope CHECKOUT JOURNAL` | Runs the strict walker and records its findings in an external journal. |
| `scan CHECKOUT` | Checks supported source files in a checkout and writes a findings docket. |
| `scan-scope CHECKOUT` | Runs the strict checkout walker and reports what it skipped. |
| `scan-files CHECKOUT` | Uses the same strict walker policy for a JSON list of paths. |
| `scan-go PATH` | Reads one Go file from standard input and writes a findings docket. |
| `ingest-sarif` | Converts SARIF 2.1.0 locations from any source language to a local docket. |
| `consult RULE PATH LINE` | Exchanges one bounded, interactive review proposal over standard I/O. |
| `verify CHECKOUT JOURNAL` | Checks file references in a docket and creates a new journal outside the checkout. |
| `review-status` / `review-status-note NOTE` | Reports the last validated checkpoint; optionally records an operator-selected advisory label. |
| `review-delta` | Compares exact candidate coordinates from two completed journals on standard input. |
| `review-delta-gate MAX_CURRENT_ONLY` | Enforces a budget on coordinates present only in the current completed review. |
| `replay` | Rebuilds the report from a completed journal without reopening the checkout. |
| `review-gate MAX_CANDIDATES` | Checks an existing journal against an explicit candidate budget without reopening the checkout. |
| `replay-ci FORMAT MAX_CANDIDATES` | Exports one candidate-budget assertion as JUnit XML or TAP from a completed journal. |
| `cases` | Exports stable finding coordinates and file-reference status as JSON. |
| [`lint-in-toto-statement`](#lint-a-local-in-toto-statement) | Checks the shape of one raw in-toto Statement v1. |
| [`lint-slsa-provenance`](#lint-a-local-slsa-build-provenance-statement) | Checks selected fields in a raw SLSA Build Provenance statement. |
| [`ssvc-cisa-coordinator`](#look-up-an-ssvc-triage-decision) | Looks up one decision for four operator-supplied options. |
| [`inspect-openvex`](#inspect-a-saved-openvex-document) | Counts the declared statuses in one local OpenVEX document. |
| [`inspect-csaf-vex`](#inspect-a-saved-csaf-vex-document) | Counts declared product statuses in one local CSAF 2.0 VEX advisory. |
| [`inspect-cyclonedx-vex`](#inspect-a-saved-cyclonedx-vex-document) | Counts declared analysis states in one local CycloneDX 1.6 BOM. |
| [`inspect-cve-record EXPECTED_CVE_ID`](#inspect-a-saved-cve-record) | Reports the identity and declared state of one local CVE JSON record. |
| `disclosure-draft CASE-ID` | Exports one unverified case from a journal for local human review. |
| `replay-html` | Renders a completed journal as a self-contained HTML report with recorded file-reference counts. |
| `replay-sarif` | Exports unverified findings from a completed journal as SARIF 2.1.0 review results. |
| `replay-sonar` | Exports unverified candidates from a completed journal as SonarQube generic issues. |
| `replay-gitlab-codequality` | Exports unverified candidates from a completed journal as GitLab Code Quality JSON. |
| `replay-markdown` | Writes a readable report with case IDs and recorded file-reference status. |
| `advisories [--semver] [--coverage] (go\|npm\|cargo\|nuget\|pypi\|pip-inspect\|gradle\|maven-tree\|composer\|yarn\|yarn-modern\|pnpm\|cyclonedx\|spdx) MANIFEST` | Matches listed versions and optionally supported ranges in a local OSV snapshot. |
| `--help` | Prints usage without running a review. |
| `version` | Prints build metadata as JSON without opening a checkout. |
| `capabilities` | Prints the versioned CLI contract. |
| `review-packages` | Exports the XML review packages and case-field definitions by concern. |
| `case-evidence CASE-ID` | Exports one recorded case as XML, with an explicit state for each evidence field. |
| `rules` | Lists built-in source checks and conditional CWE references as JSON. |
| `coverage` | Lists language and framework coverage, distinguishing built-in source checks, shared checks, and imported findings. |
| `project-inventory FORMAT` | Reads explicitly supplied project declarations from standard input. |
| [`check-github-branch OWNER/REPO BRANCH`](#check-github-branch-rules) | Reads active GitHub rulesets for one branch name. |
| [`check-k8s-deployment-host-network NAMESPACE NAME`](#check-a-kubernetes-deployment-snapshot) | Checks host networking in one Deployment exported with kubectl. |
| [`inspect-haproxy-stats-sockets`](#inspect-haproxy-stats-socket-levels) | Counts explicit privilege levels in selected HAProxy Unix stats socket declarations. |
| [`inspect-nginx-autoindex`](#inspect-an-nginx-location-fragment) | Reads the directory-listing setting in one saved NGINX location fragment. |
| [`check-sf-permission-set-modify-all-data EXPECTED_ID`](#check-a-salesforce-permissionset-snapshot) | Checks the Modify All Data flag on one supplied PermissionSet record. |
| [`check-sap-btp-subaccount-beta-features GLOBAL_ACCOUNT_ID SUBACCOUNT_ID`](#check-a-sap-btp-subaccount-snapshot) | Checks the beta-features setting on one supplied SAP BTP subaccount record. |
| [`check-cloudflare-zone-ssl ZONE_ID`](#check-a-cloudflare-zones-origin-ssl-mode) | Reads the origin SSL mode for one Cloudflare zone. |
| [`check-gcp-storage-bucket BUCKET EXPECTED_PROJECT_NUMBER`](#check-a-google-cloud-storage-bucket) | Reads public access prevention for one Cloud Storage bucket. |
| [`check-aws-s3-bucket REGION BUCKET EXPECTED_ACCOUNT`](#check-an-s3-buckets-public-access-block) | Reads public-access-block settings for one AWS S3 bucket. |
| [`check-azure-storage-account SUBSCRIPTION RESOURCE_GROUP ACCOUNT`](#check-an-azure-storage-account) | Reads one Azure Storage account’s public network setting. |
| [`check-terraform-s3 ADDRESS`](#check-a-saved-terraform-plan) | Reviews bucket public-access-block settings in a saved Terraform plan. |
| [`check-terraform-alb-private ADDRESS`](#check-a-saved-terraform-plan) | Checks whether an explicitly selected load balancer is planned as private. |
| [`check-terraform-rds-private ADDRESS`](#check-a-saved-terraform-plan) / [`check-terraform-sqs-managed-sse ADDRESS`](brain/terraform-plans.md#sqs-owned-key-encryption) | Checks planned public access for one RDS DB instance or SQS-owned encryption for one queue. |
| [`check-terraform-cloud-run-internal ADDRESS`](brain/terraform-plans.md#cloud-run-service-ingress) | Checks the planned internal-only ingress setting for one Cloud Run v2 service. |
| [`check-terraform-azure-storage-network ADDRESS`](#check-a-saved-terraform-plan) / [`check-terraform-azure-key-vault-network ADDRESS`](brain/terraform-plans.md#azure-key-vault-public-network-setting) | Checks the public network setting in a saved plan for one storage account or vault. |

The JSON case export and the HTML report share case IDs. An ID follows the rule, relative path, and line across repeated reviews. It changes if the finding moves and does not identify a checkout or prove a fix.

## Read a case as XML

`tribunal review-packages` prints the catalog. Its eight review packages organize the built-in checks by concern. The 120 case fields are defined in twelve separate XML groups, covering identity, scope, source, tools, observation, triage, remediation, verification, dependencies, provenance, continuity and product status. Independently published metadata packages can be inspected with `inspect-review-package EXPECTED_SHA256 < PACKAGE.xml`; they carry explicit revisions and advisory references without enabling new executable rules. [Package contract](brain/review-metadata.md#independently-versioned-review-packages).

Get a case ID from `tribunal cases < review.ndjson`, then run `tribunal case-evidence CASE-ID < review.ndjson`. Every field is present. Observed values identify their source; unavailable values are marked `not-collected` or `not-applicable`. The export uses the completed journal and does not reopen the checkout. It does not collect new evidence or change what Tribunal checks.

Consumers can validate both exports offline with the [version 1 XML schemas](schemas/review/v1/). Keep the three schema files together. Schema validation checks document structure, not the accuracy of a finding or its provenance.

The [offline test corpus](brain/verification.md) exercises a mixed checkout and a corrected-only checkout through review, replay, and SARIF export and reimport. That verifies the shipped checks on known fixtures, not the security of an arbitrary checkout.

## Limit a checkout scan

On amd64 and arm64, the strict walker supports Linux with procfs and Windows on local NTFS. `scan-scope` reports scanned files, exclusions, unsupported entries, symlinks, and oversized files. `scan-files` reads an array of checkout-relative slash paths and applies the same rules. An empty array scans nothing. Use `review-scope CHECKOUT JOURNAL` to review the whole checkout under this policy and write a replayable journal outside it. On Windows the walker skips junctions and other reparse points, and skips multiply linked files rather than reading them.

~~~sh
./tribunal scan-scope checkout
printf '%s\n' '["src/client.go"]' | ./tribunal scan-files checkout
~~~

Hidden entries and `vendor` are hard exclusions. The root `.gitignore` is read before the root `.contextgraphignore`; the last matching pattern wins unless a parent is excluded. The strict walker supports common Git-style patterns and rejects unsupported forms. On other platforms, `scan-files` returns the platform diagnostic without reading the file list. Use `scan` for an ordinary checkout review there; it does not provide the strict file-selection contract.

## Prepare a private disclosure draft

Use `tribunal cases < review.ndjson` to select a case ID, then run:

~~~sh
./tribunal disclosure-draft CASE-ID < review.ndjson > disclosure.json
~~~

The draft includes the selected case coordinates and recorded file-reference status. A present file only means the review found the reference; it does not prove a vulnerability. Affected product and versions, impact, remediation, and disclosure status are marked `not-established`. The command does not reopen the checkout or send the draft. It does not assign a CVE ID. Keep it private: rule IDs and relative paths can themselves contain sensitive information.

## Inspect a saved CVE record

```sh
./tribunal inspect-cve-record CVE-2026-900001 < record.json
```

Provide one [CVE JSON 5.2 record](https://github.com/CVEProject/cve-schema/releases/tag/v5.2.0). The record must declare version `5.2` or `5.2.0` and match the supplied CVE ID. The report includes its declared `PUBLISHED` or `REJECTED` state and a positive serial if present. Input is capped at 8 MiB and 64 nesting levels; output is marked `unverified`.

This command stays offline. It does not validate the entire CVE schema, verify publication or the producer, match affected products, or attach a CVE to a Tribunal case.

## Inspect a saved OpenVEX document

```sh
./tribunal inspect-openvex < vex.json
```

This command reads one [OpenVEX 0.2.0](https://github.com/openvex/spec/blob/7667061835da09300f913e26be10ee03c05e784d/OPENVEX-SPEC.md) JSON document. It counts each statement once as `not_affected`, `affected`, `fixed`, or `under_investigation`, regardless of how many products the statement names. Input is limited to 1 MiB, 48 nesting levels, 1,024 statements, and 256 products per statement.

Tribunal checks selected required fields and marks the result `unverified`. It does not fetch the JSON-LD context, emit product identifiers or free text, verify the producer, or use the report to suppress findings or make release decisions.

## Inspect a saved CSAF VEX document

```sh
./tribunal inspect-csaf-vex < advisory.json
```

This offline reader accepts a bounded subset of [CSAF 2.0 VEX](https://docs.oasis-open.org/csaf/csaf/v2.0/os/csaf-v2.0-os.html). It counts product IDs declared as `fixed`, `known_affected`, `known_not_affected`, or `under_investigation` across the supplied CVE rows. These are counts of status entries, not unique products across the document. Duplicate CVE rows, repeated product IDs within a CVE, and unsupported status keys are rejected. The limit is 2 MiB, 64 nesting levels, 1,024 CVE rows, and 256 product IDs per status list. Each product ID must be nonempty, at most 1,024 bytes, and free of surrounding whitespace and control or formatting characters.

The report is marked `unverified` and does not echo IDs or advisory text. Tribunal does not validate the entire VEX profile, resolve the product tree, match artifacts, authenticate the publisher, or apply declarations to findings.

## Inspect a saved CycloneDX VEX document

```sh
./tribunal inspect-cyclonedx-vex < bom.json
```

This reader counts the declared `analysis.state` of each vulnerability row in one local [CycloneDX 1.6 JSON BOM](https://cyclonedx.org/docs/1.6/json/). It recognizes `resolved`, `resolved_with_pedigree`, `exploitable`, `in_triage`, `false_positive`, and `not_affected`. A row without an analysis or state counts as `not_stated`; that is a report bucket, not a valid input state. Explicit nulls for either field are rejected. The `vulnerabilities` array is required and may be empty. Limits are 2 MiB, 64 nesting levels, and 1,024 rows.

The summary is `unverified`. It counts rows, not unique IDs, and does not echo IDs or advisory text. Unlike `advisories cyclonedx`, it does not read component inventory. It does not interpret `affects`, match products, verify remediation, suppress findings, or validate the entire schema.

## Lint a local in-toto statement

```sh
./tribunal lint-in-toto-statement < statement.json
```

This local check accepts a raw [in-toto Statement v1](https://github.com/in-toto/attestation/blob/v1.1.1/spec/v1/statement.md) under Tribunal’s SHA-256 profile: 1–256 subjects, exactly one lowercase 64-character hexadecimal `sha256` digest per subject, an absolute `predicateType` URI with lowercase scheme and authority, and an optional object-valued `predicate`. Input is limited to 1 MiB and 48 nesting levels. The report gives the subject count and marks the assessment `structure-only`; it does not echo the statement.

Tribunal does not accept a signed envelope, open artifacts, compare digests, resolve URIs, validate predicate semantics, authenticate provenance, or make a release decision.

## Lint a local SLSA Build Provenance statement

```sh
./tribunal lint-slsa-provenance < statement.json
```

This offline check uses the same bounded in-toto Statement v1 SHA-256 profile. It requires the [SLSA Build Provenance](https://slsa.dev/spec/v1.2/build-provenance) predicate URI `https://slsa.dev/provenance/v1`, an object-valued `buildDefinition` with a `buildType` URI and an `externalParameters` object, and a `runDetails.builder.id` URI. The URI identifies predicate major version 1; it does not declare a SLSA specification minor version. The build type and builder ID use the same absolute URI profile, including the 2,048-byte limit and lowercase scheme and authority. The required objects must be present and non-null in this profile.

The report gives the subject count and labels the result `structure-only`. Tribunal does not fetch URIs, interpret parameter values or optional fields, open artifacts, compare digests, authenticate a builder or signer, assign a SLSA level, or make a release decision.

## Look up an SSVC triage decision

```sh
./tribunal ssvc-cisa-coordinator < options.json
```

Supply a JSON object with exactly four string fields:

```json
{"exploitation":"none","automatable":"no","technical_impact":"total","mission_and_well_being_impact":"high"}
```

The pinned [CISA Coordinator 2.0.3 table](https://github.com/CERTCC/SSVC/blob/d65fa668eb51c63a090b2b2c4dfa975338b2475a/data/csv/cisa/cisa_coordinator_2_0_3.csv) maps those choices to `track*`. Allowed values are `none`, `public poc`, or `active` for exploitation; `no` or `yes` for automatable; `partial` or `total` for technical impact; and `low`, `medium`, or `high` for mission and well-being impact. All four outcomes, `track`, `track*`, `attend`, and `act`, stay distinct.

The offline lookup labels its basis `caller-declared`. It does not infer choices from a score, verify evidence, fetch advisories, take action, or make a release decision.

## Read project declarations

`tribunal project-inventory npm < package.json` reports direct React and Angular declarations by dependency section, plus an explicit JavaScript module-format hint. It does not execute scripts, resolve dependencies, or claim that a framework or Node.js runs in the application. This is separate from `tribunal coverage`, which describes shipped checks.

`tribunal project-inventory angular < angular.json` reports the applications and libraries declared in a version 1 workspace, with their roots and explicit source roots. It never runs builders or opens those paths. `tribunal project-inventory salesforce-dx < sfdx-project.json` reports declared package directories, explicit defaults, source API version, and basic named-package versions. It does not inspect those directories, connect to an org, or establish what is deployed. The [supported manifest subset](brain/languages.md#salesforce-dx-project-declarations) excludes dependency declarations and deployment hooks.

`tribunal project-inventory composer < composer.json` reports PHP and extension declarations, runtime and development dependency counts, and the presence of autoload, script, and plugin configuration. It never runs Composer. `tribunal project-inventory dotnet-global < global.json` reports explicit SDK selection settings and counts custom search paths and MSBuild SDK declarations. It accepts strict JSON and does not resolve an installed SDK. Composer also identifies exact Laravel framework and Symfony FrameworkBundle requirement keys. Neither reader echoes private selectors, script contents, or filesystem paths. See [supported project metadata](brain/languages.md#php-and-net-project-declarations).

`tribunal project-inventory go-mod < go.mod` reports declared Go and toolchain versions plus direct and indirect requirement counts. `tribunal project-inventory maven-pom < pom.xml` and `tribunal project-inventory msbuild < app.csproj` report literal build declaration counts and explicit Spring Boot, Quarkus or Web SDK indicators where present. None evaluates the build or resolves dependencies. XML project formats share one bounded namespace-aware document loader. `tribunal project-inventory apack < .apack-manifest.xml` reports the project and its direct APACK dependency declarations. It preserves an optional dependency version when specified and omits repository URLs and target packages. It does not fetch, resolve, install, or scan the declared packages.

`tribunal project-inventory pyproject < pyproject.toml` reads Python project, build requirements, optional and dependency groups, script and tool declarations. `tribunal project-inventory cargo < Cargo.toml` reads package, workspace, feature and target-specific dependency declarations. Both use a shared bounded TOML syntax and semantic loader. They produce counts without evaluating build hooks, group includes, platform conditions, workspace inheritance or dependency selectors. [Project declaration contracts](brain/languages.md#python-and-rust-project-declarations).

## Inspect SQL syntax

`tribunal inspect-sql < source.sql` parses one bounded SQL document with the pinned generic grammar and returns machine-readable syntax health and recovery counts. It does not execute SQL, determine a database dialect, or establish application security. See the [SQL syntax contract](brain/languages.md#sql-syntax). The paired `consult-sql` exchange supplies that observation to a caller-selected review client over standard input/output. It accepts a bounded, case-correlated advisory response without executing tools or sending query text. [Consultation protocol](brain/consultation.md#sql-syntax-consultation).

## Check dependencies offline

~~~sh
./tribunal advisories go go.mod < local-osv.json
./tribunal advisories npm package-lock.json < local-osv.json
./tribunal advisories cargo Cargo.lock < local-osv.json
./tribunal advisories nuget packages.lock.json < local-osv.json
./tribunal advisories pypi requirements.txt < local-osv.json
./tribunal advisories pip-inspect installed.json < local-osv.json
./tribunal advisories gradle gradle.lockfile < local-osv.json
./tribunal advisories maven-tree dependency-tree.json < local-osv.json
./tribunal advisories composer composer.lock < local-osv.json
./tribunal advisories yarn yarn.lock < local-osv.json
./tribunal advisories yarn-modern yarn.lock < local-osv.json
./tribunal advisories pnpm pnpm-lock.yaml < local-osv.json
./tribunal advisories cyclonedx bom.json < local-osv.json
./tribunal advisories spdx sbom.spdx.json < local-osv.json
~~~

Supply a JSON array of [OSV advisory records](https://ossf.github.io/osv-schema/) from a source you trust. Tribunal reports exact versions explicitly listed in the snapshot. Results include advisory IDs and aliases when provided, dependency versions, and the snapshot SHA-256.

| Input | What it checks |
| --- | --- |
| `go.mod` | Direct Go module declarations. |
| npm `package-lock.json` v2/v3 | Recorded package versions. |
| `Cargo.lock` v3/v4 | Recorded crates.io versions from generated package tables; local packages are excluded and other sources are rejected. |
| NuGet `packages.lock.json` v1/v2 | Resolved package IDs and versions across target frameworks; project references are excluded. The lockfile does not identify the feed. |
| Python `requirements.txt` | Simple `name==version` declarations; requirements options, includes, markers and ranges are rejected. |
| [pip inspect JSON](https://pip.pypa.io/en/stable/reference/inspect-report/) v1 | Exact Python versions in a saved environment inventory. Direct-URL installs and duplicate normalized names are rejected. No package files are opened. |
| Gradle `gradle.lockfile` | Recorded Maven coordinates across the locked configurations in the supplied file. It does not identify the repository. |
| Maven dependency-tree JSON | Exact dependency versions in a supported, single-module, non-verbose Maven Dependency Plugin 3.9.0 export. Checks numbered, non-snapshot JAR dependencies without classifiers. The project itself is excluded. Tribunal does not run Maven. |
| `composer.lock` | Recorded stable numeric releases in runtime and development packages. No repository proof. |
| Yarn Classic `yarn.lock` v1 | Registry packages whose tarball URLs name the recorded package and version. Use the separate command for modern Yarn. |
| Modern Yarn `yarn.lock` v8 | Exact npm package versions from supported `npm:` resolutions. Local workspaces do not count as released packages. Aliases and unsupported sources are rejected; checksums and locator labels do not establish registry origin. |
| pnpm `pnpm-lock.yaml` v9 | Exact npm package coordinates from supported single-document locks with integrity-only resolution. Aliases, workspace links, patches, and explicit source overrides are outside this reader’s scope. Integrity text does not verify a registry or a downloaded package. |
| [CycloneDX JSON](https://cyclonedx.org/docs/1.6/json/) v1.6 | Flat npm and PyPI library components with versioned Package URLs. Unsupported component identities, nested component lists, and services are rejected. A BOM is not proof of what is installed or running. |
| [SPDX JSON](https://spdx.github.io/spdx-spec/v2.3/external-repository-identifiers/#f35-purl) v2.3 | Offline npm and PyPI matching from versioned Package URLs. Packages without supported identifiers are not counted; this is not a complete SBOM validation. |

For Python, a requirements file checks what the project requests. A saved `pip inspect` report checks what that snapshot records as installed. It may describe only a filtered part of an environment. Neither input proves the source of the package or that the application uses it.

To include supported OSV semantic-version ranges for npm or crates.io, add `--semver` before the format:

~~~sh
./tribunal advisories --semver cargo Cargo.lock < local-osv.json
~~~

Without the flag, the JSON and exact-version behavior are unchanged. With it, the version 2 report distinguishes listed versions from range matches. A finite advisory `limit` is exclusive; several limits use the highest, and a `*` limit leaves the timeline uncapped. It marks unsupported package-scoped ranges as unevaluated. Matches use the package name and version; an npm lockfile match does not verify the registry that supplied the package. Neither mode establishes runtime use or guarantees the snapshot is complete or current.

Add `--coverage` to either mode for counts of inventory rows with no catalog entry, with an entry but no match, and with a match. Withdrawn records do not supply catalog entries. Counts for unevaluated ranges, listed-version matches, and SemVer range matches can overlap those groups; they are not safety scores. No entry or no match does not show that a dependency is safe. The original report is unchanged when the option is omitted.

## Set up a coding tool

`tribunal doctor CHECKOUT` checks local checkout access and identifies the executable by its SHA-256. Run `tribunal operator-guide` to read the operating instructions. If you want to install them in a checkout you control, use `tribunal setup --install-agents CHECKOUT` for `AGENTS.md`, or add `claude` for `CLAUDE.md`. Setup preserves any existing instruction file. If the final confirmation cannot be printed, Tribunal reports that the guide was installed and leaves it in place.

The [operator guide](internal/operator/operating.md) explains what to do when a scan fails and how to report it without changing the scanner.

## Export findings for review

`replay-sarif` reads a completed journal without reopening the checkout. It exports the recorded rule IDs, relative file paths, and line numbers as review results without assigning a severity. It does not include file contents or any text from imported reports. `replay-markdown` is the human-readable alternative. It keeps the journal’s review ID, stable case IDs, and recorded file-reference status, without rereading source. Markdown reuses a bounded row buffer rather than accumulating the entire report; it validates the complete checkpoint before rendering. A recorded path stays the same when you replay the journal on another operating system, even if that system cannot open the source path. Review the paths before sharing either report outside your project.

`replay-sonar` produces a local [SonarQube Server generic issue report](https://docs.sonarsource.com/sonarqube-server/2025.1/analyzing-source-code/importing-external-issues/generic-issue-import-format) with literal checkout-relative paths and one-based start lines. It does not reopen the checkout, send the report, or assign a vulnerability verdict. The informational code-smell and maintainability labels are transport classifications, not Tribunal severity ratings. If you separately import the report through `sonar.externalIssuesReportPaths`, SonarQube may include the issues in its analysis metrics or gates. Review the paths before sharing it.

`replay-gitlab-codequality` writes a local [GitLab Code Quality report](https://docs.gitlab.com/ci/testing/code_quality/#code-quality-report-format). It preserves literal checkout-relative paths and one-based lines, and uses `info` as a display label, not a severity judgment. Each fingerprint identifies the recorded rule, path, and line. GitLab uses fingerprints to compare against a baseline, so moving a finding to a different line can make it look new or resolved. The export does not verify fixes, reopen the checkout, include source or imported text, or upload anything. Review the paths before publishing it as an artifact.

## Bring findings from another language

~~~sh
./tribunal ingest-sarif < scanner.sarif > findings.json
./tribunal verify checkout review.ndjson < findings.json > report.json
~~~

Each result needs a rule ID, a direct checkout-relative file URI, and a line number. Tribunal does not follow artifact links or import source snippets. Import is not native analysis of the input language.

The [client guide](brain/clients.md) links to each tool and shows where to start.

## Review a finding interactively

`tribunal consult RULE PATH LINE` writes a case request, reads one proposal, and returns a record marked `needs-human-review`. The request includes finding coordinates; review it before sharing. For a provider-independent workflow with no API key in Tribunal, use the [status-only BYOA handoff](brain/consultation.md#bring-your-own-agent-byoa). Tribunal sends nothing itself and never applies proposals. The [integration protocol](brain/consultation.md) defines the exact payload.

`tribunal consult-schema` prints the offline JSON Schema for a consultation proposal. It does not read a checkout or submit a proposal. A person still reviews the result of `tribunal consult`.

## Check authorization and workflow logic

`tribunal prove-policy < examples/authorization.json` compares the required and modeled permission rules for every role, action, and tenant relationship in the file. It produces a model-bound result or names a mismatching decision. See [what the proof covers](brain/policy-proof.md). Run [`tribunal workflow-coverage`](brain/business-logic.md#read-the-coverage-catalog) to see which rules have trace checks. Start with the [workflow intake](brain/business-logic.md#run-the-intake). Then use [an explicitly selected workflow policy](brain/business-logic.md#select-a-policy-revision) to check whether recorded actions met their prerequisites. Use [retry effect review](brain/business-logic.md#check-retry-effects) to distinguish another committed effect from a repeated observation, or [check approval independence](brain/business-logic.md#check-approval-independence) when the requester must not approve. For a consolidated view, `tribunal review-logic < examples/logic-review-bundle.json` evaluates ten supplied-trace families, including fixed value ranges, reference-value comparisons, queue/wait limits and decision record completeness. `review-logic --consult` supports a caller-managed model advisory exchange. [Evidence bundle contract](brain/business-logic.md#review-a-workflow-evidence-bundle). Use the [capacity check](brain/business-logic.md#check-allocation-capacity) when a resource pool must stay within a fixed allocation limit. The [cancellation check](brain/business-logic.md#check-a-cancellation-cutoff) flags a recorded commit after effective cancellation. The [recovery check](brain/business-logic.md#check-recovery-before-closure) looks for restoration or an accepted handoff before a failed operation closes.

## Check GitHub branch rules

```sh
./tribunal check-github-branch owner/repository release/v1
```

This command reads active rulesets for an exact branch name. To read a private repository, provide a fine-grained credential with **Metadata: read** and access to that repository through `TRIBUNAL_GITHUB_TOKEN`. Public repositories can be queried without a token. The command makes one read request to `api.github.com`; it does not read the checkout, discover credentials, or change settings. Other reviews remain offline.

A true result means an active ruleset includes a pull-request rule, including rules inherited from an organization. A false result means none was present in the complete response. This doesn't establish whether the branch exists, whether classic branch protection applies, or what approvals and exceptions are in place. If Tribunal can't read a complete response within its limits, it returns an error and no report.

## Check an S3 bucket's public access block

```sh
./tribunal check-aws-s3-bucket us-west-2 my-bucket 123456789012
```

This command uses the AWS SDK to read one general-purpose bucket in a commercial AWS region. Supply temporary credentials through `TRIBUNAL_AWS_ACCESS_KEY_ID`, `TRIBUNAL_AWS_SECRET_ACCESS_KEY`, and `TRIBUNAL_AWS_SESSION_TOKEN`. Grant only `s3:GetBucketPublicAccessBlock` on the selected bucket. The expected account ID is sent to S3 to verify the owner. Tribunal doesn't consult profiles or instance metadata, follow redirects, or retry a failed read.

Four enabled settings satisfy the check. Any explicitly disabled setting violates this bucket-level policy; missing settings are indeterminate unless a known setting already violates it. A denied or unreadable response produces no report. This is not an exposure test: account or organization policy may also apply.

## Boundaries

The checkout scan skips symlinks, `.git`, `vendor`, and Go test files. It stops without a report on invalid source or when a scan limit is reached. A docket may contain claims that are wrong. `verify` checks that the path refers to a regular file within the selected checkout; it does not read the file contents or validate the line number. Keep journals in a directory you control. New journals use chained checksums to detect corruption; older journals still replay. The checksums are not signatures and do not prove who wrote the journal. The `review` and `verify` commands write their JSON report only after the journal closes successfully. A journal error can leave a file in place; Tribunal refuses to overwrite an existing journal. On Windows the journal inherits the directory's access rules.

See the [usage guide](web/guide.html), [verification notes](TESTS.md), and [Apache-2.0 license](LICENSE). Development lands on `dev`, then moves to `test` and `main` through reviewed pull requests.

[Contributing](CONTRIBUTING.md) · [Security reports](SECURITY.md)

For the code map, design decisions, and test coverage, see the
[engineering handbook](brain/README.md).

For the mixed-stack review benchmark and what it measures, see [verification](brain/verification.md#performance-baselines).

### Release eligibility

The internal release evaluator distinguishes a confirmed blocker from missing evidence. It is not a CLI command and does not change the candidate-budget gate or approve publication. See [release decisions](brain/release-decisions.md).

### Check a saved Terraform plan

```sh
tribunal check-terraform-s3 aws_s3_bucket_public_access_block.example < plan.json
tribunal check-terraform-alb-private aws_lb.origin < plan.json
tribunal check-terraform-rds-private aws_db_instance.orders < plan.json
tribunal check-terraform-azure-storage-network azurerm_storage_account.example < plan.json
```

Each command checks one explicit resource address in a complete Terraform JSON plan (format 1.2). Read the JSON status: `satisfied`, `violation`, or `indeterminate`. Exit 0 means the check returned a status, not that it passed. Terraform plan files can contain secrets; keep them local. Tribunal does not run Terraform, contact a provider, or confirm live reachability.

Use the load balancer check only for an Application Load Balancer that is meant to be private. It checks the planned scheme, not live reachability or whether an edge service is connected. Use [the RDS check](brain/terraform-plans.md#rds-instance-public-access) only for an instance meant to disable public access. The Azure check reports whether the plan disables public network access using the AzureRM boolean field. The newer enum is outside this check and yields `indeterminate`. The check does not establish private endpoints, network exceptions, or live reachability. The [EC2 metadata check](brain/terraform-plans.md#ec2-instance-metadata) tests whether one planned instance disables the endpoint or requires tokens when it is enabled. The [Linux App Service check](brain/terraform-plans.md#azure-linux-app-service-https-only) tests the planned HTTPS-only setting for one web app. The [Lambda Function URL check](brain/terraform-plans.md#lambda-function-url-iam) tests whether the planned endpoint requires IAM authentication. Run [`tribunal terraform-coverage`](brain/terraform-plans.md#list-supported-settings) to see exact checks and selected unreviewed types. To read the same Lambda setting from a [saved AWS response](brain/terraform-plans.md#read-a-saved-lambda-function-url-configuration), use `tribunal check-aws-lambda-url-config EXPECTED_ARN < config.json`.

The internal bridge can turn a saved plan into release evidence only with an independently trusted binding to its exact bytes and revision. The configuration command itself does not issue release receipts.

## Check an Azure Storage account

```sh
./tribunal check-azure-storage-account 00000000-0000-4000-8000-000000000123 example-rg examplestorage
```

Use an existing Azure Resource Manager bearer token with `Microsoft.Storage/storageAccounts/read` on the selected storage account. Pass it through `TRIBUNAL_AZURE_ARM_ACCESS_TOKEN` and pass its Unix expiry in seconds through `TRIBUNAL_AZURE_ARM_TOKEN_EXPIRES_ON`. This command doesn't sign in, call the Azure CLI, consult profiles, or discover credentials. It sends one read to public Azure Resource Manager. Resource-group names must be ASCII. The command refuses to run if Azure SDK debug logging is enabled.

`Disabled` satisfies the public-network policy. `Enabled` violates this policy, but doesn't prove that the account is reachable or anonymous access is possible. `SecuredByPerimeter`, an absent property, and unrecognized values are indeterminate. Failed reads produce no report. No account names, credentials, or raw settings are written to the report.

## Check a Google Cloud Storage bucket

```sh
./tribunal check-gcp-storage-bucket example-bucket 123456789
```

Supply a short-lived access token in `TRIBUNAL_GCP_ACCESS_TOKEN` with the `storage.buckets.get` permission. Provide the numerical Google Cloud project number, not the project ID. This opt-in command makes one read to the Google Cloud Storage API and accepts the response only when both the bucket name and project number match. It does not discover credentials, list buckets, read objects, or follow redirects. Neither credentials nor resource identifiers appear in the report.

`enforced` satisfies this control. `inherited`, missing, and unrecognized settings are indeterminate: the command does not fetch organization policy or infer public exposure. Public access prevention does not disable signed URLs.

## Check a Cloudflare zone’s origin SSL mode

```sh
./tribunal check-cloudflare-zone-ssl 0123456789abcdef0123456789abcdef
```

Supply a zone-scoped API token with **Zone Settings Read** in `TRIBUNAL_CLOUDFLARE_API_TOKEN`. Use the zone ID, not its domain name. The opt-in command reads only that zone’s SSL mode; it does not change settings or discover credentials.

`strict` and `origin_pull` specify certificate validation on HTTPS connections to the origin. `full`, `flexible`, and `off` do not meet that policy; unknown modes are indeterminate. The result does not prove an installed certificate is valid, that every origin connection is HTTPS, or that the origin cannot be reached directly.

## Check a Kubernetes Deployment snapshot

Run `kubectl` separately, with a reviewed kubeconfig and an identity allowed to get the one named Deployment. Run this example in a private directory where the snapshot file does not already exist:

```sh
umask 077
kubectl --kubeconfig "$KUBECONFIG_PATH" --context "$CLUSTER_CONTEXT" \
  --namespace "$NAMESPACE" --request-timeout=10s \
  get deployment.apps "$DEPLOYMENT_NAME" -o json > deployment.json &&
  ./tribunal check-k8s-deployment-host-network "$NAMESPACE" "$DEPLOYMENT_NAME" < deployment.json
```

Tribunal uses only that JSON input. It does not run kubectl, read kubeconfig, or contact the cluster. The declared namespace and name must match. `hostNetwork: true` violates the disabled-host-network policy; `false` or the Kubernetes default when omitted satisfies it. The report distinguishes explicit values from the default. It checks the supplied template, not running Pods, admission decisions, or whether the snapshot came from the expected cluster.

## Inspect HAProxy stats socket levels

Run `./tribunal inspect-haproxy-stats-sockets < global-fragment.cfg` with a saved fragment containing a single `global` header and the Unix `stats socket` lines you want to review. The report counts declarations at `user`, `operator`, and `admin`, leaving omitted levels under `not_stated`. An explicit `admin` entry is a reason to check whether the socket needs that privilege and who can open it.

Use literal absolute Unix paths and, where needed, simple `level`, `mode`, `user`, and `group` options. This command is not a full HAProxy config reader: TCP addresses, expressions, and other directives are refused. Tribunal prints no socket paths or ownership values, does not start or contact HAProxy, and does not infer defaults, filesystem permissions, or who can use a deployed socket.

## Inspect an NGINX location fragment

```sh
./tribunal inspect-nginx-autoindex < location.conf
```

Supply one isolated, unmodified prefix block such as `location /downloads/ { autoindex off; }`. Tribunal reports whether the saved fragment sets [`autoindex`](https://nginx.org/en/docs/http/ngx_http_autoindex_module.html#autoindex) to `on` or `off`. If the directive is absent, the report says `not-stated`. This is a configuration observation, not a finding about what users can reach.

The reader accepts simple bare directives and line comments. Includes, nested blocks, path modifiers, variables, quotes, and escapes are outside this profile. The input limit is 64 KiB, with at most 256 directives and 512 bytes per token. Other accepted directives are not interpreted. The command does not run NGINX, read referenced files, or infer settings inherited from the enclosing configuration.

## Check a Salesforce PermissionSet snapshot

Use the canonical 18-character PermissionSet ID and an explicitly selected, authorized Salesforce org. Run [Salesforce CLI](https://developer.salesforce.com/docs/platform/salesforce-cli-reference/guide/cli_reference_data_query.html) separately in a private directory where the snapshot file does not already exist. Set `PERMISSION_SET_ID` to the trusted record ID from the API, not a name or arbitrary query text.

```sh
umask 077
sf data query --target-org "$SF_ORG" --json \
  --query "SELECT Id, PermissionsModifyAllData FROM PermissionSet WHERE Id = '$PERMISSION_SET_ID'" \
  > permission-set.json &&
  ./tribunal check-sf-permission-set-modify-all-data "$PERMISSION_SET_ID" < permission-set.json
```

Tribunal does not sign in, run `sf`, or contact Salesforce. It requires a successful, complete single-record response with the exact ID and an explicit Boolean. A true value violates the disabled-grant policy; false satisfies it for that record only. An empty, incomplete, or mismatched response cannot produce a verdict. This does not establish who receives the permission, anyone’s effective access, or which org produced the export. The report does not include the record ID, snapshot URLs, or warnings.

## Check a SAP BTP subaccount snapshot

Use a reviewed SAP BTP CLI configuration whose signed-in global account you are authorized to inspect. Run this in a private directory where the snapshot file does not already exist:

```sh
umask 077
btp --config "$BTP_CONFIG_PATH" --format json list accounts/subaccount > subaccounts.json &&
  ./tribunal check-sap-btp-subaccount-beta-features "$GLOBAL_ACCOUNT_ID" "$SUBACCOUNT_ID" < subaccounts.json
```

The command accepts the [BTP CLI list JSON](https://help.sap.com/docs/btp/sap-business-technology-platform/change-output-format-to-json), not an individual get response. Both arguments must be distinct, canonical lower-case UUIDs. Tribunal reads no SAP credentials, starts no subprocess, and makes no network requests. The report requires exactly one matching subaccount within the supplied global account and a row in state `OK`. An explicit `betaEnabled: true` violates the disabled-beta policy; `false` satisfies it for that subaccount. An invalid snapshot or missing selected row produces no verdict. The check does not establish inventory completeness, production status, whether any beta service is in use, or who produced the export.
