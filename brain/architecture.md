# Architecture

## What runs today

~~~text
checkout -> review -> findings docket -> evidence -> journal and report
checkout -> review-scope -> strict walker -> same review pipeline
checkout -> scan -> findings docket
Go file on stdin -> scan-go -> findings docket
findings docket -> verify -> file-reference check -> journal -> JSON report
completed journal -> replay -> JSON report
SARIF 2.1.0 -> ingest-sarif -> findings docket
selected rule + file + line -> consult <-> caller -> proposed change for human review
~~~

The scanner checks supported syntax patterns across languages. See the [language coverage matrix](languages.md) and [rule catalog](rules.md) for inclusion and limits. The findings docket also accepts claims prepared by a separate reviewer. A file match is evidence that the reference resolved; it does not establish that a line exists, a configuration is active, or a vulnerability is exploitable. The report records an unverified verdict.

## Package boundaries

| Package | Owns |
| --- | --- |
| `cmd/tribunal`, `internal/cli` | Process entry point, command arguments, exit codes, and the versioned `capabilities` contract. |
| `internal/scan` | Bounded checkout traversal, language selection, syntax parsing, and source rules. |
| `internal/operator` | Checkout diagnostics and explicit, no-overwrite installation of the operating guide. |
| `internal/ingest`, `internal/consult` | Language-neutral intake and a bounded two-way proposal protocol. |
| `internal/usecase`, `internal/pipeline` | Review orchestration, strict docket intake, normalization, and evidence collection. |
| `internal/graph`, `internal/platform` | File-reference catalog, path validation, and checkout-relative metadata inspection. The catalog is not a call graph. |
| `internal/event`, `internal/store` | Typed checkpoints and bounded journal I/O. The journal is ordered and versioned, not signed. |
| `internal/report` | Machine-readable output, separate from journal storage. |

## Boundaries that matter

- Strict Windows scope uses single-component opens relative to a held NTFS directory handle. It does not apply Win32 path normalization to child lookups, follow reparse points, read multiply linked files, or reopen sources by path. Linux retains its procfs-backed regular-file read. Ordinary checkout commands keep their existing contract.
- Source text and imported findings are data. Checkout and snapshot review do not follow embedded instructions, start other processes, or contact remote services. Explicit provider-read commands make their separately scoped read requests.
- Use checkout-relative paths; reject traversal. Resolve the selected output parent and compare its ancestors by filesystem identity against the checkout before creating a new journal.
- A journal is an explicitly chosen local output. Keep it outside the checkout in a directory the operator controls. A successful command means it completed, not that the code passed a security assessment.
- Tool integrations invoke the same executable. The CLI reports input, output, side effects, and exit codes; a caller is responsible for what it forwards.

The top-level `--help` writes usage to stdout and succeeds without reading input. Invalid invocations keep the existing usage exit code and stderr output. The versioned capability contract lists the supported commands and their input and output.

Setup prints the installed filename only after the guide is written and closed. If that receipt fails, the completed guide stays in place and the error distinguishes installation from output failure.

## Case exports

The case JSON and static HTML views both read the existing completed journal. Case IDs bind a versioned rule, checkout-relative path, and line. They do not bind source bytes or revisions, so equal IDs across checkouts are not evidence of equal contents. Replay rejects invalid or noncanonical finding coordinates before any renderer writes output. It must reach a clean end of input before publishing a report. A read failure remains distinct from a malformed journal. It checks the serialized coordinate without applying the replay host’s filesystem naming rules. Checkout reads still require the host-specific local-path check. Replay tests cover exact Unicode coordinates, including decomposed characters, without creating a source file. The native test matrix replays the same frozen v2 journal and compares every Markdown byte against one LF-pinned report. The Windows jobs also exercise file redirection from PowerShell using .NET byte streams with the native binary and the same fixture. SARIF percent-encodes the recorded bytes and its importer recovers the same coordinate. This checks structure and, for version 2, consistency of the checksums. Neither establishes authenticity.

Journal replay also exports [SARIF 2.1.0](https://docs.oasis-open.org/sarif/sarif/v2.1.0/sarif-v2.1.0.html) for tools that consume it. Results use `kind: review` and `level: none`. Each includes a recorded rule ID and a direct, encoded checkout-relative location with a line number. It does not consult the checkout, attach imported text, infer severity, or send the report.

The [SonarQube generic issue adapter](interchange.md) keeps the same completed-journal boundary and renders only the recorded rule IDs and literal paths with a one-based start line. It emits deterministic, deduplicated rule and issue arrays, and requires each line to fit the consumer’s signed integer before writing any bytes. The report contains fixed candidate wording, not source, an inferred severity, or an authenticated verdict.

The GitLab Code Quality adapter uses the same completed-journal boundary. It writes literal rule, path, and line coordinates and uses the existing case ID as a fingerprint. The fingerprint is independent of the review ID and cannot show that source contents match or that a candidate has been fixed.

Markdown replay includes the same review ID as HTML, even for empty reviews. It renders case IDs, rule IDs and paths in [CommonMark code spans](https://spec.commonmark.org/0.31.2/#code-spans), not links, and keeps the recorded file-reference status separate from the unverified verdict. The same validated journal drives both human-readable formats; neither reopens the checkout. HTML, Markdown, and SARIF share a terminal-checkpoint requirement and reject missing or oversized finding lists before writing. An explicitly empty terminal list is valid. Report writers treat a short write as an error even if the destination does not return one. A failed write may already have left a partial output file.

## Review comparison

`review-delta` consumes a baseline and current journal on standard input, separated by exactly one empty LF line. Both inputs use normal terminal replay validation before any report is written. It compares exact rule, path, and line coordinates, without using review IDs or file-reference states to determine identity. Each result group follows journal coordinate order. This comparison opens no checkout, establishes no equivalence of scope, policy, or coverage, and does not evaluate release eligibility.

`review-delta-gate` uses the same terminal validation and coordinate identity, counting only coordinates absent from the supplied baseline. It does not write a report, choose a baseline, or change either journal. Its exit code expresses a budget check, not a vulnerability or release judgment. A baseline must come from a known review of the intended revision; the pair format itself does not identify or attest a revision.

The [local PowerShell helper](../examples/tribunal-review-delta.ps1) opens two explicitly selected files and passes their bytes to the same commands. It adds only the LF separator and holds the report in memory until Tribunal and the input copy succeed. The operator chooses the executable and controls the directories; the wrapper is not a filesystem jail.

The manual CI example binds its two local checkouts to the full commit IDs supplied to the workflow and builds Tribunal from a separately pinned revision. It writes both journals outside the reviewed worktrees on an ephemeral Linux runner and gives the pair to the existing zero-budget gate. It cannot establish whether the selected baseline is the right policy baseline or whether the workflow definition is trusted. The operator picks both; no branch tip or empty journal is used as a fallback.

## Workflow logic

`workflow-intake` supplies fixed questions and accepts bounded, typed selections for one action. It reports open questions and explicit unknowns without collecting free-text answers or taking a security decision.

`check-workflow` validates one explicit, bounded trace before evaluating ordered, typed prerequisites. It indexes rules by target and records earlier observations without reordering them. The [contract](business-logic.md#check-ordered-prerequisites) keeps the declared trace and its judgment separate from independently authenticated release evidence.

## Dependency advisories

Inventory adapters label Go and Python declarations separately from npm, Cargo, NuGet, Gradle, Composer, Yarn, and pnpm versions recorded in lockfiles, and Maven versions recorded in a supplied resolved tree. They feed the same offline OSV listed-version matcher.

The Cargo adapter accepts the generated v3/v4 package-table form for crates.io. It validates the syntax of checksums but does not authenticate artifacts, resolve dependency edges, or match local packages against public identities. It rejects explicit sources outside crates.io. The NuGet adapter reads resolved package records across target frameworks; it deduplicates equivalent IDs and versions without treating requested ranges as installed versions. It applies [NuGet package version normalization](https://learn.microsoft.com/nuget/concepts/package-versioning) to matching keys, keeping the recorded spelling in output. Lockfiles alone do not identify a NuGet feed; a private package with the same ID and version can share a matching key.

The Python adapter accepts a plain UTF-8 requirements file containing simple exact pins, not a pip execution plan. It matches [normalized PyPI names](https://packaging.python.org/en/latest/specifications/name-normalization/) and [PEP 440 version identities](https://packaging.python.org/en/latest/specifications/version-specifiers/) on both sides. Local build labels remain distinct from public versions; an exact advisory list is not a pip version specifier. The adapter does not evaluate markers, includes, hashes, or dependency resolution.

The [pip inspect adapter](https://pip.pypa.io/en/stable/reference/inspect-report/) reads version 1 JSON supplied by the caller and labels package rows `observed`, distinct from pins and lockfiles. Metadata is projected to package identity only. Paths, URLs, environment values, and other package metadata are not written to the advisory report. A report containing direct-URL installs or duplicate normalized names is rejected rather than producing a partial inventory. The check covers only distributions in the supplied report, which may have been filtered when collected. Tribunal neither runs pip nor proves registry origin or current runtime use.

The [Gradle adapter](https://docs.gradle.org/current/userguide/dependency_locking.html) reads one generated unified lockfile and exports recorded Maven package IDs and versions. Distinct locked versions in disjoint configurations remain distinct. It rejects conflicting versions in one configuration and dynamic selectors. It does not infer repository or artifact identity, process Gradle scripts, or combine project lockfiles.

The Maven tree adapter reads a [Maven Dependency Plugin 3.9.0 JSON export](https://github.com/apache/maven-dependency-plugin/blob/maven-dependency-plugin-3.9.0/src/main/java/org/apache/maven/plugins/dependency/tree/JsonDependencyNodeVisitor.java). It excludes the root project, merges repeated exact coordinates, and rejects conflicting versions of the same dependency. It matches exact `groupId:artifactId` and numbered, non-snapshot versions for unclassified JARs in compile, runtime, provided, or test scope. Supply a single-module, non-verbose export: the JSON does not record whether omitted dependency conflicts were included. A filtered export covers only the dependencies it contains. Tribunal does not read a POM, resolve artifacts, or identify a repository, installed bytes, or runtime reachability.

The Composer reader uses the lockfile’s runtime and development package lists and matches stable numeric versions using [Composer’s four-part release identity](https://github.com/composer/semver/blob/main/src/VersionParser.php). It rejects unavailable development inventory, paths, aliases, and versions outside the stable subset. A name and version are not repository or artifact provenance.

The [Yarn Classic reader](https://classic.yarnpkg.com/en/docs/yarn-lock) treats grouped selectors as one lock entry and matches its recorded npm version, not the selector’s range. The tarball URL must use the canonical public npm or Yarn registry hostname and name the same package and version. This validates the lock text, not ownership, artifact integrity, or what a server would deliver. It does not follow the URL.

The [modern Yarn v8 reader](https://github.com/yarnpkg/berry/blob/%40yarnpkg/cli/4.6.0/packages/yarnpkg-core/sources/Project.ts) shares the bounded YAML reader with pnpm. It reads the resolved npm name and exact version, checks that the row’s version and link type agree, and treats the local workspace marker as non-registry data. A descriptor constrains a request, not a resolved version. Aliases, patches, explicit archive parameters, and other non-registry sources remain outside the reader’s scope, rather than being reclassified as public npm packages.

The [pnpm v9 reader](https://github.com/pnpm/spec/blob/master/lockfile/9.0.md) takes exact package identities from the package table, not importer names or version requests. It validates importer and snapshot references within a single document but counts peer variants of the same name and version once. The shared lockfile YAML reader enforces file, tree, depth, and scalar limits before the adapter checks package semantics. It does not follow YAML aliases or expand merge keys and is not a general YAML decoder. Integrity fields are recorded metadata, not evidence of registry origin, artifact verification, or installation. Unsupported layouts and ambiguous YAML fail before any report is written.

The [CycloneDX 1.6 JSON reader](https://cyclonedx.org/docs/1.6/json/) treats the supplied BOM as an inventory, not a verified build. The flat top-level library records require matching npm or PyPI Package URLs, names and versions. Each result is tagged `sbom`, distinct from installed snapshots and lockfiles. A simple metadata subject is not a dependency. Nested inventories, services, non-required component scopes and qualified or subpath Package URLs are outside this profile; unsupported records fail the whole input. This is not a full schema validator. Dependency edges, hashes, signatures and vulnerability assertions in the BOM are not evaluated. Tribunal checks the supplied coordinates against the separately supplied OSV snapshot.

The default version 1 report checks listed versions only. The opt-in version 2 report also checks ordered [OSV SEMVER intervals](https://ossf.github.io/osv-schema/#affectedranges-events-field) for npm and crates.io. Introductions are inclusive, fixes exclusive, and last-affected endpoints inclusive. An initial `introduced: "0"` starts below every version, including pre-releases of `0.0.0`. Only range ordering ignores build metadata. An exclusive `limit` caps a timeline; multiple limits use the highest bound, and `*` means uncapped. Matching ranges and listed versions are combined by advisory ID, with each source recorded in `basis`.

Unordered timelines, other package-scoped range types, and unsupported ecosystems remain unevaluated. This matcher requires affected scopes with package identities; it rejects package-less Git scopes. Invalid structures in a supported range fail before output. npm matching does not establish which registry supplied the package. Interval count and comparisons are bounded across the scan; hitting a bound fails without writing a partial report.

Both modes carry the input snapshot digest, count withdrawn records, and identify dependency entries for which ranges were not evaluated.

Opt-in `--coverage` summarizes rows already present in the result. `no_catalog_entry`, `catalog_no_match`, and `catalog_match` partition `inventory_rows`; an identity present only in withdrawn records has no catalog entry. The independent `ranges_not_evaluated`, `listed_version_match_rows`, and `semver_range_match_rows` counters may overlap. Multiple findings or bases on one row count at most once per counter. The default v1 and v2 JSON is unchanged. It does not read the module cache, run build tools, or infer runtime reachability.

## Scoped checkout walking

The scoped commands pin each Linux directory component and probe each child with a no-follow handle. A symbolic link is classified using the handle and never opened as source or descended into. A regular source file is read through its pinned procfs descriptor, not reopened by repository path. The root is supplied by the caller. This is not a filesystem snapshot: supported metadata changes during reading fail closed, but the scan does not certify concurrent edits, mounts, or file provenance.

The walker sorts sibling names, bounds entries, depth, opened files and input bytes, and writes findings only after a completed scan. Its counters describe entries or paths encountered; an excluded directory counts once, not once per descendant. Root ignore policies are bounded; global and nested files are out of scope.

## Journal integrity

`review` and `verify` append the terminal record and close the journal before writing the report. A close failure leaves stdout empty and preserves the journal file. If a stage fails, cleanup closes the journal and preserves both errors if closing also fails. Focused use-case tests inject these failures without a live filesystem fault.

New journals write a version 2 envelope around each checkpoint. Each SHA-256 digest covers a fixed format tag, the preceding digest, and the exact checkpoint bytes. The first link uses a zero digest. Replay rejects mixed formats, broken checksums, and incomplete stage sequences before writing a report. Version 1 journals are still read with their original structural checks.

The chain detects corruption; it does not identify the writer or prevent someone with write access from replacing a journal and recalculating the chain. Keep the journal in a directory you control.

## Local disclosure draft

`disclosure-draft CASE-ID` validates one lowercase case ID and replays and validates the complete journal before selecting a case. It emits a versioned JSON projection using the same identity, location, file-reference status and unverified verdict as case reporting. It never reopens the checkout or includes a review ID or other findings. Unknown assessment fields are explicit rather than inferred. Drafts may carry sensitive locations; the command does not redact identifiers, communicate externally, or declare an official disclosure.

### Durable review progress

Local runs and CI read the same journal with `review-status`. It validates the same ordered checkpoint sequence as replay but accepts a complete checkpoint prefix. An empty file or torn trailing checkpoint fails with no report. Progress does not reveal the review ID, sources, or findings. A recorded review can still contain unverified candidates. Replay, exports, and the candidate gate still require the terminal record.

Continuing a run is a separate contract: bind work to the same input snapshot and policy revision, checkpoint at stage boundaries, and repeat only unfinished work. A deadline or exhausted budget must hold the release when required evidence is missing. A local runner, CI job, or optional service subscription must not change the verdict for identical evidence and policy.


### GitHub configuration collection

`check-github-branch` uses [go-github v87](https://github.com/google/go-github/tree/v87.0.0) for [one branch ruleset read](https://docs.github.com/en/rest/repos/rules#get-rules-for-a-branch). Tribunal fixes the host, method, and escaped path independently of the SDK. It disables redirects, ignores proxy environment settings, and rejects incomplete pages, oversized responses, malformed JSON, and upstream errors before emitting a report. The only supported credential input is the explicit command's `TRIBUNAL_GITHUB_TOKEN`; analysis receives no token, response body, or ruleset identity.

The SDK supplies the API request and typed rule decode; its transitive query encoder avoids maintaining a second request codec. The collector does not report approval counts, bypass status, classic protection, branch existence, or release readiness. Test transport fixtures cover the named branch and unknown-evidence cases without calling GitHub.


### S3 configuration collection

`check-aws-s3-bucket` uses the [AWS SDK for Go v2](https://github.com/aws/aws-sdk-go-v2/tree/service/s3/v1.119.1) and the [bucket public-access-block read operation](https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetPublicAccessBlock.html). The SDK handles request serialization, AWS credential signing and response decoding. Tribunal constrains the signed GET to the selected regional S3 host, named bucket path, operation query and expected-owner header. It supplies credentials only from the three command-specific environment variables and rejects redirects, retries, oversized responses and ambiguous XML. The saved-plan and provider readers share the same tri-state decision for the four settings; neither emits a trusted release receipt. The SDK and Smithy modules are checksum-pinned, and their attribution is recorded in THIRD_PARTY_NOTICES.


### Azure Storage configuration collection

`check-azure-storage-account` uses [armstorage v4.1.0](https://github.com/Azure/azure-sdk-for-go/tree/sdk/resourcemanager/storage/armstorage/v4.1.0) to read [one public Azure Resource Manager storage account](https://learn.microsoft.com/en-us/rest/api/storagerp/storage-accounts/get-properties?view=rest-storagerp-2026-04-01). The client receives only a supplied, unexpired ARM token. No discovery, retry, redirection, claims exchange, or automatic provider registration is allowed. The transport independently binds the sole GET to the selected resource and the SDK's pinned API version. It bounds and validates returned JSON and requires the returned resource ID to agree with the requested account before SDK decoding.

The report concerns the account's public-network setting, not network paths, policy exceptions, perimeter rules, anonymous service access, or release eligibility. Keep this evidence separate from the offline Terraform reader, which evaluates a saved plan's legacy Boolean field.

The Cloud Storage configuration adapter binds one bounded SDK metadata response to its requested bucket name and expected project number. It rejects duplicate JSON fields, does not discover credentials or follow redirects, and reports inherited or unavailable public access prevention without inferring exposure.

### Cloudflare Zone Settings collection

`check-cloudflare-zone-ssl` uses the official [Cloudflare Go SDK](https://github.com/cloudflare/cloudflare-go/tree/v7.14.0) to [read one zone setting](https://developers.cloudflare.com/api/zones/settings/methods/get/). Tribunal pins the request to the specified zone and the SSL setting, disables retries and redirects, and requires a well-formed successful response before classification. Only the dedicated Zone Settings token is used.

The check evaluates configured certificate validation when HTTPS is used on the origin connection. The mode is not evidence of a successful TLS handshake, browser HTTPS enforcement, Authenticated Origin Pulls, host-specific rules, or live origin reachability.

### HAProxy stats socket fragments

`inspect-haproxy-stats-sockets` checks a selected `global` fragment against a narrow profile for [HAProxy 3.2 stats socket declarations](https://docs.haproxy.org/3.2/configuration.html#stats%20socket). Each supported line declares one literal absolute Unix path. The counter summarizes the explicit [level](https://docs.haproxy.org/3.2/configuration.html#level), with omission kept separate. It counts declarations, not distinct sockets. The profile limits input to 64 KiB, up to 256 declarations, and tokens no longer than 512 bytes. It accepts simple mode and ownership options as syntax, not as audited file permissions. Unsupported or conflicting syntax fails before publication. It does not read other configuration files, contact HAProxy, or identify the sockets in its report.

### NGINX location fragments

`inspect-nginx-autoindex` reads one isolated, literal prefix location from standard input. It recognizes one explicit [directory-listing directive](https://nginx.org/en/docs/http/ngx_http_autoindex_module.html#autoindex), keeps absence distinct, and ignores accepted simple neighboring directives. The reader rejects ambiguous or unsupported syntax rather than scanning arbitrary text for a keyword. It emits no path or operand and neither expands includes nor evaluates routing or inheritance. The accepted route token contains only ASCII letters, digits, dots, underscores, hyphens, and slashes. Other statements accept up to 16 bare operands. The reader does not check whether an unrelated directive is known to NGINX or valid in this context.

### Kubernetes Deployment snapshots

`check-k8s-deployment-host-network` accepts one saved [apps/v1 Deployment](https://kubernetes.io/docs/reference/kubernetes-api/apps/deployment-v1/) on standard input. Its namespace and name must match explicit arguments; only the bounded JSON object and the fields needed for a template check are inspected. A named Deployment can be exported with [kubectl get](https://kubernetes.io/docs/reference/kubectl/generated/kubectl_get/); credential loading and any network access remain with the operator, not Tribunal.

The report distinguishes an explicit Boolean from the Pod template’s [default false](https://kubernetes.io/docs/reference/kubernetes-api/core/pod-v1/). A misspelled, null, or malformed setting cannot be mistaken for omission. The parser is not a Kubernetes schema validator, does not assert admission success, and does not establish the state of Pods or the provenance of the export.

### Salesforce PermissionSet snapshots

`check-sf-permission-set-modify-all-data` reads one saved [Salesforce CLI query](https://developer.salesforce.com/docs/platform/salesforce-cli-reference/guide/cli_reference_data_query.html) on standard input. The CLI wraps the [query result](https://developer.salesforce.com/docs/platform/api-rest/guide/resources-query.html) in a status/result envelope. The reader requires a successful complete result with exactly one PermissionSet row and the caller’s exact canonical 18-character ID, including its case suffix. It accepts only an explicit Boolean for `PermissionsModifyAllData`. A continuation marker, case aliases of critical fields, duplicate JSON members, and incomplete inputs all invalidate the evidence. Non-semantic fields are bounded and never echoed or followed.

Only the grant on this record is evaluated. Group or user assignments, muting, other profiles and grants, and effective user permissions are outside this check. The snapshot does not authenticate its org or producer, and the result is not release evidence.

### SAP BTP subaccount snapshots

`check-sap-btp-subaccount-beta-features` reads the SAP BTP CLI [list accounts/subaccount JSON envelope](https://help.sap.com/docs/btp/sap-business-technology-platform/change-output-format-to-json): one top-level `value` array. The parser bounds input bytes, depth, and row count. All rows must have distinct, canonical subaccount UUIDs and match the supplied global account UUID. The unique selected row must report state `OK` and carry an explicit Boolean `betaEnabled`. Altered field spellings, duplicate members or rows, and unexpected top-level pagination metadata invalidate the snapshot.

Only the opted-in beta feature setting of the selected subaccount is evaluated. Display names, URLs and production markers are not evidence for this control; no account identifiers or values from unrelated rows are printed. The reader neither operates the BTP CLI nor verifies the provenance, live state or effectiveness of the supplied configuration.

## Shared XML document loader

`internal/document/xmltree` is independent of project schemas. The standard `encoding/xml.Decoder.RawToken` lexer supplies tokens; the loader checks matched lexical names, scopes namespace bindings, validates expanded attributes and produces a bounded ordered syntax tree. Consumers receive a complete tree only after the document and resource bounds validate. Maven, MSBuild and APACK projections own their names and relationships; they no longer own XML token loops. The tree preserves mixed content within elements but is not a lossless editor or XML Schema evaluator. No external entity, DTD, URI, import or processing instruction is resolved or executed. The XML and JSON project loaders share the document byte/depth limits. Keeping the parser independent of schema rules lets more document profiles reuse it without changing existing report semantics.

The same document boundary has a TOML implementation in `internal/document/tomltree`. The pinned Go TOML parser provides expression ASTs; the loader bounds keys, expression depth and node count before delegating TOML semantic validation (including duplicate keys) to the library. It then bounds the decoded table/array tree. Only complete validated trees reach Cargo and Python projections. Shared project format registration drives both CLI dispatch and the advertised usage list; consumers select a format once and receive its typed report without a questionnaire. This is not a lossless TOML editor, and no declaration is evaluated or resolved.

The reusable `internal/document/syntaxtree` loader accepts a pinned GoTreeSitter grammar and bounded input. It copies grammar node kinds, ordered parent and subtree links, grammar field names, byte spans and recovery markers into a compact owned tree, then releases parser resources. It refuses early or incomplete parses and enforces independent limits on parser work and the returned tree. `internal/sqlsyntax` reads the tree rather than recognizing SQL keywords in input text. Its JSON is deliberately structural: it has no source content or finding verdict.

The SQL consultation session composes the same typed syntax observation with a framed, caller-managed review exchange. It does not reconstruct a request from arbitrary reported data. The two consultation modes reuse bounded frame decoding and checked output. Their response types and accepted assessments are distinct; a model response never becomes a trusted finding, fix or release decision.

Workflow bundle reviews reuse typed evaluator results before serialization. The catalog provides a stable matrix across supplied and absent traces, and the consultation exchange retains the same matrix while validating only explicit review priorities. No raw trace identifiers or values are projected.

The Kubernetes snapshot client lives in `internal/kubeclient` and holds a typed immutable Deployment projection bound to one explicit namespace and name. The `internal/kubesnapshot` analysis package consumes only a narrow Deployment-reader port and maps the typed declaration to its existing report. No cluster discovery, credentials or live requests occur. A separately authorized online adapter can implement that port without moving decision logic into transport.

The external review package inspector consumes digest-pinned XML through the shared syntax loader. Schema and release revision are distinct. Metadata and advisory references stay separate from compiled evaluators and advisory matching. Invalid, unknown or unbound input never activates a rule.
