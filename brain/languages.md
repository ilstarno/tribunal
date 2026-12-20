# Language coverage

Run `tribunal coverage` to read the versioned coverage catalog without a checkout.
Each target has a stable `id`, a `status`, and `rule_ids` linking to the output of
`tribunal rules`. The catalog describes shipped checks, not which rules fired
in a particular project. The status values are:

- `built_in_checks`: the target has one or more dedicated source checks. The
  list can also include shared rules that apply to that source.
- `shared_source_checks`: the listed checks run on the underlying source
  language, without resolving the framework or runtime.
- `import_only`: there are no built-in checks for this target; use
  `ingest-sarif` with findings from an external tool.

The JavaScript and TypeScript entries describe plain source; JSX and TSX are
represented by the React entry, which includes a dedicated JSX check and the
shared JavaScript check. Angular and Node.js are listed separately:
existing JavaScript and TypeScript checks can apply to their source, but
Tribunal does not inspect Angular templates or resolve Node module bindings.
Ruby is import-only.

| Built-in checkout checks | Parse and review evidence |
| --- | --- |
| Go | Standard-library syntax tree. Certificate verification, HTTP header timeouts, and literal RSA key sizes. |
| Python | Python syntax tree. Explicit shell execution in selected subprocess calls. |
| JavaScript (including ES modules), TypeScript | HTTPS certificate verification in selected calls. |
| React JSX and TSX | Raw HTML props for review; JSX/TSX also use the applicable HTTPS check. |
| Java, Kotlin | Weak digest literals in fully qualified message-digest calls. |
| Rust | Selected reqwest builders explicitly accepting invalid certificates. |
| C, C++ | Direct calls to the unbounded `gets` API, with C++ qualified forms. |
| C# | Explicit selection of the accept-any-certificate callback. |
| Salesforce Apex | Explicit `without sharing` class declarations. |
| SAP ABAP | A bounded statement check for Native SQL blocks marked by `EXEC SQL`; not a full ABAP parser. |

Any source language can enter the same review through a direct, checkout-relative SARIF finding. Native checks and imported findings are separate capabilities. A parser landing is not a claim that all weakness families are covered.

The native coverage queue includes Ruby, PHP, Scala, Swift, Dart, and Solidity. Infrastructure and template coverage has its own track. For each entry, add positive, corrected, and unrelated syntax fixtures before listing a check as supported.

## npm project declarations

The offline `project-inventory npm` command takes one explicit package.json document from stdin (up to 512 KiB and 32 levels) and does not read checkouts, files, environment variables, or lockfiles. Exact `react` and `@angular/core` keys count only in dependencies, devDependencies, optionalDependencies, or peerDependencies. It omits empty selectors and apparent replacements (such as aliases, paths, workspace selectors and URLs) without trying to parse npm ranges, and never echoes selectors, which can contain private locations or credentials. An explicit top-level `type` of `module` or `commonjs` describes the package's declared JavaScript mode; all other values that are strings, or an absent field, yield `unspecified`. These are declarations, not proof of installation, execution, effective module resolution, or rules coverage.
