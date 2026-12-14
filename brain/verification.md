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

For the next coverage increase, start with a small fixture set that includes both a defect and a plausible safe variant. Check precision, missed cases, and review time on the same corpus and revision. Cross-compiling a binary does not count as running its tests on that platform. A syntax match is not a verified vulnerability, and a passing unit test is not a blanket security claim.

Dependency advisory tests exercise both manifest formats, exact version matching and advisory aliases, withdrawn and duplicate records, range-only uncertainty, and rejection without partial output.

The strict Linux walker fixtures exercise equivalent walk/list policy, root ignore precedence, hard exclusions, duplicate selections, oversized files, symlink leaves and ancestors, unsafe ignore inputs, and deterministic output without partial results.

CI shuffles the test order and runs a bounded docket fuzz pass on Linux amd64. The consultation pipe exchange uses `testing/synctest`; the workflow tests also exercise Go's permanent-goroutine-leak profile. CI checks the Linux amd64 executable against the public Go vulnerability database with a pinned tool. The shipped executable remains offline.
