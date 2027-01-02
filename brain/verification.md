# Verification

[TESTS.md](../TESTS.md) records executed checks. The [verification workflow](../.github/workflows/verify.yml) is the source for the current CI matrix.

| Claim | Evidence |
| --- | --- |
| A Go review finds the intended configuration | `TestGoReviewDocket` checks positive, corrected, and closely related non-matches. |
| Hostile data cannot be accepted as a valid docket | `TestRejectInvalidDockets` and `FuzzDocket` check strict parsing and bounds. |
| The journal is separate from the checkout | Journal path tests cover existing files, symlink aliases, and case aliases on applicable volumes. |
| A recorded review can be replayed | The process smoke test compares the original and replayed reports byte for byte. |
| Offline exports preserve the case identity | CLI tests compare repeated output and check the same coordinate ID in JSON and HTML. |
| Invalid journal coordinates never reach a report | Replay rejects invalid paths, rules, lines, and finding order before producing output. The HTML golden and escaping tests cover the rendered view. |
| Tools can discover the command contract | `TestCapabilitiesContract` checks command names, data formats, side effects, and exit codes. |
| Identical release inputs produce identical archives | `TestWriteDeterministicArchive` compares all six targets after varying input metadata; package rejection and cleanup tests protect the artifact path. The Linux amd64 archive verification script built identical actual archives twice, checked a SHA-256 manifest, extracted exact bytes and ran the packaged help, version and replay commands. This is independent of executable build reproducibility. |

For the next coverage increase, start with a small fixture set that includes both a defect and a plausible safe variant. Check precision, missed cases, and review time on the same corpus and revision. Cross-compiling a binary does not count as running its tests on that platform. A syntax match is not a verified vulnerability, and a passing unit test is not a blanket security claim.

The offline review corpus puts seeded examples and their corresponding controls in one checkout. Its test checks candidate counts by rule and relative path, fails on missed or unexpected candidates, and requires each registered rule to appear. The same checkout must produce identical docket bytes on consecutive scans. The corpus also runs through the completed CLI review: findings stay unverified, each source reference is recorded as present, and replay after removing the checkout reproduces the report byte for byte. Exporting the same review to SARIF and reimporting it reproduces the original mixed-stack docket. The corrected-only checkout goes through the same steps with zero candidates. These are regression measurements on known fixtures, not real-world detection rates or a comparison with another tool.

Dependency advisory tests cover the supported manifest formats, exact matches and advisory aliases, withdrawn and duplicate records, range-only uncertainty, and rejection without partial output. The pnpm v9 fixtures distinguish a locked package version from the importer’s request and check that unsupported source layouts do not produce partial results. Modern Yarn v8 fixtures check grouped descriptors, resolved versions, workspace exclusion, and rejection of explicit archive overrides; Yarn Classic remains a separate parser. The Maven tree fixtures exercise root exclusion, transitive dependencies, repeated coordinates, and rejection before output, without running Maven.

CycloneDX fixtures match scoped npm and normalized PyPI components, omit BOM subject details, and reject unsupported identities without emitting a partial report. `TestSPDXAdvisories` and `TestSPDXRejectsAmbiguityBeforeOutput` cover versioned npm/PyPI matches, skipped identities, and rejection without partial output.

The pip inspect fixtures exercise PEP 440 matching, distinct local builds, observed (not declared) evidence, and rejection of direct URLs without output. The report does not disclose the metadata paths or environment values from the fixture.

Project declaration fixtures compare exact aggregate output for Maven, MSBuild and Go modules. The reusable XML syntax tree has independent namespace, mixed-content, resource-bound and cancellation fixtures; the previous APACK/Maven/MSBuild fixture outputs still match. Linux amd64 loader fuzz completed 16,824 executions and projection fuzz 24,090, without failure. The compiled CLI exercised all three XML projections and refused an unbound prefix without output. They refuse oversized, over-deep, extra-document, foreign-namespace, duplicate-attribute and directive XML; Go module parsing refuses unsupported directives and duplicate metadata. The APACK regressions preserve its existing XML constraints. None of the inventory readers evaluates build scripts or emits private selectors. Linux amd64 Go 1.27.5: full shuffled tests, vet, module verification and the compiled CLI passed. The new XML fuzz target completed 49,127 executions without failure; synthetic manifest output contained only the declared counts and known indicators.

The advisory coverage fixture checks rows rather than unique names: two installed copies count twice, a match can coexist with an unevaluated range, and a withdrawn-only identity has no catalog entry. Tests exercise both flag orders and leave the original reports unchanged without the option.

SARIF export tests round-trip recorded coordinates through local intake, preserve literal percent characters and omit source text. An invalid journal yields no partial export. Native CI reimports the static report and compares its docket with the original scan.

Markdown replay tests keep recorded file references and case IDs stable after checkout removal, without interpreting path punctuation as formatting. Invalid journals produce no report. Markdown validates the complete report before writing and streams individual rows; a destination failure stops further writes, but already written bytes cannot be recalled. On Linux amd64 (AMD EPYC 7763, Go 1.27.5, GOMAXPROCS=4), three 200 ms maximum-findings benchmark runs through io.Discard allocated 524,584–524,611 B/op, down from 1,415,040–1,415,108 B/op. These are allocation totals, not peak resident memory.

Report rendering benchmark, Linux amd64 (AMD EPYC 7763, Go 1.27.5, GOMAXPROCS=4): five 300 ms runs per variant, median, synthetic inputs preconstructed, `io.Discard`. Markdown maximum-size (384 rows) fell from 1.667 ms to 1.036 ms, 524,518 to 287,128 B/op, and 12,292 to 3,077 allocations/op after reusing one row buffer. Repeated empty HTML fell from 79.885 µs to 1.962 µs, 27,494 to 352 B/op, and 239 to 10 allocations/op after parsing the embedded template once. Maximum-size HTML median was 8.829 ms before and 8.253 ms after, with overlapping run times; no verified full-report HTML latency gain is claimed. The first HTML render must still parse the template. The tests compare concurrent HTML output to a freshly parsed template, preserve Markdown golden bytes and bounded chunks, and reject invalid checkpoints and short writes. HTML summaries count present, unavailable and unchecked references from the validated record, including the empty state; unknown reference values retain the unchecked display. The summary does not alter rows or machine exports. Linux amd64 Go 1.27.5 full shuffled tests, vet, module checks, native build and report package race tests passed. The compiled CLI replayed empty and two-row synthetic records; HTML counts matched rows and JSON replay remained byte-identical. Invalid input produced no HTML. Browser layout verification was unavailable; these checks verify report structure and behavior, not visual presentation. Reproduce with `GOMAXPROCS=4 go test ./internal/reportview -run '^$' -bench '^(BenchmarkHTML|BenchmarkMarkdownMaximumFindings)' -benchmem -benchtime 300ms -count 5`. These measurements are not a scan benchmark, a cold-start benchmark, peak RSS, or a comparison against another language.

JSON record and case export tests require a short write to fail, preserve destination errors, and compare successful output byte for byte. The disclosure draft uses the same checked JSON-line writer. On Linux amd64 with Go 1.27.5, the short-write regression failed before the correction and passed afterward. The full shuffled test suite, module checksum verification, vet, and a CGO-disabled build passed; a local archive checksum and extraction preserved the executable, and an empty docket replay matched the original report byte for byte.

The strict Linux walker fixtures exercise equivalent walk/list policy, root ignore precedence, hard exclusions, duplicate selections, oversized files, symlink leaves and ancestors, unsafe ignore inputs, and deterministic output without partial results.

Native CLI verification checks scoped walk and list on Linux and Windows. The Windows fixture requires one expected source finding set and equivalent walk/list output; it also checks that a junction and a hard link to sources outside the checkout are skipped. macOS refuses scoped scans without output and does not consume a supplied selection. The ordinary checkout scan remains covered on all six targets. The strict review check verifies a finding is recorded and replayed and that a failed scan leaves no journal.

CI shuffles the test order and runs a bounded docket fuzz pass on Linux amd64. The consultation pipe exchange uses `testing/synctest`; the workflow tests also exercise Go's permanent-goroutine-leak profile. CI checks the Linux amd64 executable against the public Go vulnerability database with a pinned tool. Checkout reviews and verification fixtures run offline. The opt-in configuration commands use controlled HTTP fixtures in tests.

The journal integrity fixtures replay both formats and reject changed checkpoint bytes, reordered rows, truncated journals, and mixed-version input before writing output. Journal lifecycle tests exercise simultaneous appends to the same stage, cancellation while waiting for the writer, concurrent close and append, and refusal to continue after a failed write. An already admitted write and its file synchronization complete before close can proceed.

Journal replay now starts with a 16 KiB reader and retains at most one 4 MiB line buffer for fragmented records. Five 300 ms runs per variant on Linux amd64 (AMD EPYC 7763, Go 1.27.5, GOMAXPROCS=4) yielded these medians: sealed empty journal, 1.171 ms → 22.533 µs and 4,197,918 → 17,560 B/op; paired sealed empty journals, 1.015 ms → 33.696 µs and 4,198,860 → 18,590 B/op; three legacy checkpoints padded by 64 KiB each, 1.603 ms → 0.876 ms and 4,196,211 → 262,799 B/op. Fixtures are preconstructed; the benchmark checks record identities and terminal replay, not scanner throughput, cold startup, or peak RSS. Reproduce with `GOMAXPROCS=4 go test ./internal/store -run '^$' -bench '^BenchmarkReplay(SmallJournal|FragmentedJournal)' -benchmem -benchtime 300ms -count 5`. Boundary tests preserve exact 4 MiB complete lines, refuse oversized or unterminated inputs, exercise fragmented legacy and paired records, preserve read failures and honor cancellation between fragments. Full shuffled tests, vet, module checksum verification, native build, store race tests and 13,614 paired-reader fuzz executions passed. Compiled CLI replay, status and paired comparison output matched the prior executable byte for byte; incomplete input was rejected without output.

## Live configuration checks

`TestBranchRuleThroughSDK`, `TestBranchRuleIncompleteEvidence`, `TestOutboundTransportRejectsOtherRequests` and the GitHub page fuzz target exercise the exact scoped request and uncertain evidence handling. `TestS3BucketThroughSDK` and its negative fixtures exercise the signed bucket-scoped call, owner header, missing flags, XML ambiguity, denied reads, and credential isolation. `TestStorageAccountThroughSDK`, its negative fixtures, and the Azure response fuzz target exercise the exact ARM read, selected resource identity, settings classification, and failure without retries or registration. The SDK tests use fake transports. These tests do not call a live account, establish runtime exposure, or certify a release.

## Candidate budget

The gate reuses terminal journal replay and does not open a checkout. Tests cover counts below, equal to, and above the budget, distinguish usage errors from replay errors, and reject incomplete and trailing input. A passed budget does not establish the source or safety of the reviewed code.

## Consumer CI example

The [copyable workflow](../examples/tribunal-review.yml) builds a pinned Tribunal revision in a separate checkout and runs the strict review on a Linux runner. It compares replay bytes, writes only the candidate count to the job summary, and removes temporary outputs. Candidate counts are advisory unless a nonempty Actions variable enables the budget check. The example does not configure branch protection.

Linux amd64 CI runs the example’s exact review step against the current Tribunal checkout. It checks that the fixture is unchanged and unexecuted, requires a candidate-count summary on success, and checks cleanup on success and on a missing checkout. A one-candidate fixture checks that an empty budget stays advisory, a budget of one passes, zero fails, and malformed values are rejected. Each case preserves the candidate summary and removes the temporary review files. This tests the review step, not GitHub’s execution of the separate copyable workflow or its pinned build revision.

The example's exact shell step ran locally on Linux amd64 with Go 1.27.5. A clean fixture at a path containing a space produced zero candidates and byte-identical replay without changing the source. A missing checkout failed without a summary, and both paths removed their temporary outputs. The hosted workflow itself was not exercised.

The Windows x64 job exercises the exact PowerShell step in the [Windows example](../examples/tribunal-review-windows.yml). It checks the candidate summary, budget exit codes, paths containing spaces, an untouched and unexecuted checkout, cleanup, and failure without a summary for a missing checkout. The example compares the SHA-256 of the original and replayed report. The regression does not execute a downstream repository’s workflow or validate its Actions setting.

## Performance baselines

The Linux amd64 job records wall time, allocation counts, and input throughput for scanning 128 generated Go files and matching one npm dependency against 256 synthetic advisory records. The fixtures check expected coverage and result counts before the timed loop. This is a warm-workflow baseline, not a cold-start benchmark or a release speed claim. Compare changes on the same runner and toolchain before setting a wall-time budget.

The mixed-stack review benchmark reuses the 28 seeded and control files from the offline corpus. Before timing it checks the exact candidate set and the review's ordered coordinates and reference states. It measures the in-process `review` command including creation, synchronization and removal of each fresh journal; fixture setup and preflight are outside timing, and replay is not run by this benchmark. It reports input bytes and files per operation, not scan-only throughput. Allocated bytes per operation do not measure peak resident memory.

A local baseline on Linux amd64 (AMD EPYC 7763, Go 1.27.5, GOMAXPROCS=2) measured a median of 2.29 ms and 299,310 allocated bytes per review over three 20-operation runs on the 5,099-byte corpus. This is a synthetic baseline, not a production budget.

## Google Cloud Storage settings

Offline fixtures exercise the generated SDK through a bounded test transport. They require exactly one request, pin its decoded response to the expected bucket and project number, and check that the output contains no credentials or resource identifiers. Redirects, malformed JSON, oversized bodies and mismatched identities return no report. These fixtures do not call a live bucket.

## Cloudflare Zone Settings

`TestCollectZoneSSL` exercises the official SDK through a fake transport and asserts one read, exact destination and settings path, credential isolation, and report classification. Negative fixtures reject incomplete, ambiguous, and oversized responses without retrying. Linux x64 runs the bounded response fuzzers for GitHub, S3, Azure, Google Cloud Storage (`FuzzBucketIdentityResponse`), and Cloudflare (`FuzzZoneSSLResponse`). None uses live provider accounts.

## Kubernetes Deployment snapshot

`TestDeploymentHostNetworkEvidence`, `TestRejectDeploymentEvidenceAtomically`, and `FuzzDeploymentSnapshot` exercise explicit and defaulted values, selected identity, nonempty template structure, duplicate keys and names, byte and depth bounds, and data omitted from results. These tests use local JSON only and do not start kubectl or contact a cluster.

## Salesforce PermissionSet snapshot

The CLI integration fixtures exercise both Boolean decisions on an exact 18-character record ID, then reject invalid IDs, failed queries, incomplete results, unexpected continuation, aliases, duplicate keys, and values that are not Booleans. `FuzzPermissionSetSnapshot` exercises the bounded parser with local inputs. Tests assert no report on rejection and no identifiers, URLs, or warnings in emitted reports. They do not contact a Salesforce org.

## SAP BTP subaccount snapshot

The local CLI fixtures verify both beta-feature decisions for the selected row, without treating another row’s setting as evidence. They reject unknown envelope keys, duplicate IDs or members, scope mismatches, invalid row states, missing settings, and malformed values. `FuzzSubaccountSnapshot` exercises the bounded JSON input. The shared snapshot reader also runs through the existing Salesforce fixtures; neither command contacts a provider.

## SonarQube generic issue export

Fixtures assert deterministic rules and issues, repeated-rule consolidation, literal Unicode paths, exact line numbers, and empty arrays. The renderer refuses unsupported line numbers and incomplete or damaged journals before writing. The native executable replays a frozen journal twice and compares the reports. These tests validate the local output against the documented format, not a server-side import.

## Saved CVE record inspection

The native CLI checks one pinned-format synthetic record and rejects an ID mismatch without output. Unit tests cover both declared states, serial parsing, and malformed input. A bounded fuzz test exercises the reader. These checks do not establish the source or currency of a supplied CVE record.

## Saved OpenVEX status summaries

The native smoke checks statement counts independently of product counts and rejects invalid input without a partial report. The output carries no product, vulnerability, or producer identifiers. Fixture tests exercise each declared status, not the reported product’s real-world state. The shared parser tests also reject differently cased or separated aliases of known fields.

## Local in-toto Statement v1 lint

The native smoke exercises the packaged CLI with a synthetic raw statement and verifies that only the profile, subject count, and structure assessment are reported. Malformed input returns no report. The fixture digest is text; tests do not open an artifact, verify a signature, or attest to a release.

## Offline SSVC decision lookup

The native packaged executable is checked against a known `track*` row and refuses a missing-options request without producing a report. The decision test exercises all 36 combinations of the four input enums. These tests verify the versioned lookup, not the accuracy of anyone’s declared inputs.

## Saved CSAF VEX status summary

The native smoke checks the counts from a synthetic saved advisory and verifies that no CVE, product, or publisher text appears in the result. Parser tests reject repeated products within one CVE, duplicate CVE rows, unsupported status keys, and malformed JSON without a partial report. These checks do not establish the applicability or authenticity of any declaration.

## Local SLSA Build Provenance lint

The native smoke runs the packaged CLI on a synthetic raw statement and checks that only the selected profile, subject count, and structural assessment are returned. Malformed input emits no report. The tests do not open an artifact or evaluate builder trust, signatures, or SLSA levels.

## Saved CycloneDX VEX state summary

A synthetic fixture validated against the official CycloneDX 1.6 JSON schema exercises six declared states and both ways a row can omit its state. The native executable smoke checks every counter, the unverified assessment, and omission of fixture identifiers and text; malformed input produces no report. This does not verify the declarations or use them to change a review.

## GitLab Code Quality export

The native executable smoke replays the same Unicode journal twice and compares the result bytes. It checks the candidate wording, rule, display label, and line, then checks that an incomplete journal produces no report. Local integration compares exported fingerprints with the existing case IDs across independently recorded journals and checks that moving a coordinate changes its fingerprint. These checks cover the local file format, not import or display on a running GitLab instance.

## Compare completed reviews

The native smoke compares two completed journals with identical coordinates, then checks that a pair with an incomplete second journal fails without writing a report. Unit tests exercise distinct coordinate groups and preserve a distinction between a change in recorded locations and a change in security posture.

The comparison budget tests hold when a candidate is replaced at the same total, pass at the exact limit, and refuse malformed journal pairs before evaluating the budget. The command does not print candidate coordinates. The native smoke also checks that comparing a saved journal with itself passes a zero budget.

The [manual comparison workflow](../examples/tribunal-review-delta.yml) has a separate evidence boundary. Local workflow-shell tests use two exact commits without executing their source. Hosted native CLI checks do not mean the example has been installed or run in another repository.

## HAProxy stats socket declarations

The native smoke compares aggregate counts for all four declared or omitted levels. The fixture uses synthetic Unix paths. Parser tests verify bounds and ensure unsupported or duplicate options produce no report, rather than a misleading partial count.

## NGINX directory-listing declarations

The native executable smoke reads the checked-in location fixture and two companion inputs to distinguish on, off, and not stated. It verifies the exact report, which contains no paths or directive operands. Inputs with includes or duplicate settings must fail without a report. This tests the local grammar and projection, not deployed NGINX behavior.

## TOML project declaration projections

On Linux amd64 with Go 1.27.5, the full shuffled suite, vet, module checksum verification, native build and targeted race tests passed. The loader fuzz ran 10,871 executions and the projection fuzz ran 15,766 without a failure. Both Python and Cargo reports were exercised through the compiled executable, including declaration counts and refusal without partial output. The registry test checks that all eleven advertised formats have handlers in the same order used by help. CI provides the separate native-platform verification.

## SQL syntax loader

Linux amd64 Go 1.27.5 passed the full shuffled suite, vet, module verification, native build and targeted race tests including independent parallel loads. The SQL loader fuzz ran 11,815 executions without failure. The compiled command returned a clean structural report for SELECT and CREATE TABLE, recovery for the pinned grammar’s PostgreSQL cast counterexample, and no output for invalid UTF-8. Its capability contract and grammar blob identity were verified. Native CI exercises the same clean and recovered report forms; these tests do not establish database-specific SQL validity, an application vulnerability or a release decision.

## SQL consultation exchange

Linux amd64 Go 1.27.5 passed the full shuffled suite, vet, module checksum verification, native build, targeted race tests and the core goroutine-leak profile test. The frame reader fuzz executed 52,606 inputs without a failure. A controlled pipe client exercised the compiled executable with a clean grammar observation, a recovered grammar observation and a contradictory assessment. The latter returned a failure without a final record. Integration tests verify the advertised assessment set, case binding, malformed and oversized frames, input privacy and unchanged existing consultation behavior. These tests use a deterministic client fixture, not a live model provider.

## Combined workflow evidence review

Linux amd64 Go 1.27.5 passed the full shuffled suite, vet, module verification, native build, targeted race tests and the core goroutine-leak profile. The bundle fuzz ran 91,580 executions without failure. The example validated against its local JSON Schema references, and the compiled default command returned six evaluated families and eleven unevaluated catalog families. A controlled pipe client completed the advisory exchange on that same fixture; the record preserved the observation and retained the two contradictory trace outcomes while distinguishing inconclusive and absent observations. No live application, automated source analysis or provider integration was exercised.

## Package distribution and collector boundaries

On Linux amd64 with Go 1.27.5, the integrated changes passed full shuffled tests, vet, module verification, native build, and race tests for review packages, Kubernetes collection/analysis, consultation and workflow. Package fuzz ran 31,150 executions before the embedded XML shape reader was migrated and 36,172 after; both passed. The compiled embedded catalog remained byte-identical. The standalone XML package passed its local XSD and checksum; the same compiled executable accepted an independently revised package with a new digest and rejected a mismatched digest. The native Kubernetes command preserved its explicit declaration output and rejected a mismatched resource identity. No cluster or provider credentials were used. The consultation and workflow protocol constants were centralized without changing existing JSON formats. An AST-based source guard now rejects direct string-literal equality comparisons and switch cases in the consultation, workflow, external package, Kubernetes client and Kubernetes analysis packages. It is scoped to these packages, not a repository-wide style claim.

The synthetic mixed-stack corpus exercised 14 registered source rule IDs, with 28 seeded/control files, 21 matched expected candidates, zero misses and zero unexpected candidates. Its measured fixture precision and recall were both 1.0000. These are regression results, not a 99.9% real-project accuracy claim. A release-quality estimate needs representative, independently labeled cases by ecosystem and defect family, including missed cases and negative controls; report precision and recall separately, with sample sizes. Even zero observed errors in a small corpus cannot establish a one-per-thousand error rate.

The workflow quality corpus separates input traces from the expected labels and their reasons in `tests/testdata/quality/workflow-labels.json`. Four cohorts exercise the real `review-logic` entry point: a contradiction, a satisfied observation, incomplete evidence, and no observation. Each implemented family must appear exactly once in each cohort. Unimplemented families must report no outcome; they are never counted as correct observations. The test records the four-by-four matrix (rows expected, columns observed; order: violation, satisfied, inconclusive, not observed), reports exact agreement, violation precision and recall with denominators, and fails on any disagreement or missing evaluation. An undefined denominator is reported as unavailable. The labels are deliberately authored synthetic regressions, not an independently adjudicated population sample. They cannot support a statistical claim about arbitrary projects.

Reproduce with `go test -v ./tests -run '^TestWorkflowQualityCorpus$' -count=1`. All native verification jobs include the gate in the normal shuffled suite. On Linux amd64, Go 1.27.5, the 24 observations matched: six of each outcome, precision 6/6, recall 6/6, eleven unavailable families excluded. Changing the capacity contradiction fixture from 11 to 10 against a limit of 10 while retaining its original label deliberately failed the gate (23/24 labels matched, one missed contradiction, recall 5/6); restoring the original fixture restored the result. This is a test of measurement sensitivity, not evidence of a discovered application defect.

The external review package checksum failed on both native Windows runners because Git converted the published XML's line endings at checkout. The Git attributes now retain the exact XML bytes and LF checksum manifest. A local checkout-index reproduction with `core.autocrlf=true` produced a different checksum before the fix and the published checksum afterward. The package contract still rejects changed bytes, including CRLF normalization; the digest has not changed. Native Windows confirmation belongs to the next CI run.

The expanded workflow corpus gives BL-11 (fixed value interval) and BL-16 (decision-record presence) the same four labeled outcomes as the prior families. The local compiled CLI and test corpus both matched 32/32 expectations, with nine families still unavailable. All seven bundle fixtures passed local schema validation; native Linux workflow smoke and 75,060 bundle fuzz executions passed. No population accuracy or actual source-level evidence extraction is implied.

BL-06 and BL-15 extended the executable corpus to ten families. A common bounded JSON reader serves the four observation-based evaluators. The Linux amd64 native CLI matched all 40 outcomes, including the distinct unknown and absent states. A mutated wait record produced one missed contradiction and failed the gate. The actual compiled workflow smoke and 105,573 fuzz executions passed. This measures fixed comparison behavior, not real-world accuracy, provenance, or load enforcement.
