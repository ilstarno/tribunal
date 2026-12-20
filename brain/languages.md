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


### Salesforce DX project declarations

`project-inventory salesforce-dx` reads one explicit `sfdx-project.json` from stdin using the same input limits as npm. It preserves directory order and spelling. It accepts project-relative slash paths, recognizes one leading `./` when rejecting duplicate paths, and reports an explicit default only when present. Multiple directories require exactly one declared default, as described in the [Salesforce DX project guide](https://developer.salesforce.com/docs/platform/sfdx-dev/guide/sfdx-dev-ws-config.html).

Source-only directories and simple named packages are supported; the latter require both a package name and a four-part version, including the `NEXT` build placeholder used in the [Salesforce package guide](https://developer.salesforce.com/docs/platform/sfdx-dev/guide/sfdx-dev-unlocked-pkg-config-file.html). The optional source API version is separate metadata. The report records named-package presence without emitting the name. Namespaces, login URLs, aliases, and human-facing version names are not emitted or resolved. All `project-inventory` formats use the `project_manifest` input type in `tribunal capabilities` and take one explicit manifest from standard input. Unsupported fields such as package dependencies, deployment hooks, and plugins are rejected without inventory output. No source files, manifests referenced by the input, Salesforce tooling, or orgs are opened. This is a declaration report, not a Salesforce validity check, a dependency graph, or evidence of installed packages.

## SAP ABAP package declarations

The APACK reader accepts one UTF-8 SAP ABAP XML export from stdin, optionally with a BOM, up to 512 KiB. It recognizes version 1.0 of the prefixed SAP ABAP XML envelope and at most 256 distinct direct dependency coordinates. Dependency rows are sorted by group and artifact. Versions are retained as declared tokens, not matched against advisory ranges or expanded to SemVer. Only the project version is required. If a repository type is declared, the reader accepts the documented abapGit value. The reader rejects unknown elements and attributes, duplicate declarations, extra documents, and XML directives. It does not follow repository URLs, disclose them in the report, or change hidden-file handling for checkout scans.

References: [abapGit APACK](https://docs.abapgit.org/user-guide/reference/apack.html), [SAP sample with a dependency](https://github.com/SAP-samples/abap-platform-jak/blob/main/.apack-manifest.xml), [SAP sample without dependencies](https://github.com/SAP-samples/abap-platform-yy/blob/main/.apack-manifest.xml).

## Angular workspace declarations

`project-inventory angular` reads one explicit version 1 `angular.json` from stdin. It reports projects in name order, with declared application/library type, required root, and optional explicit source root. Roots are workspace-relative coordinates, not paths to be opened or joined; the empty string denotes the workspace root. An omitted source root stays absent. The supported subset allows at most 128 projects and bounds the full manifest using the shared 512 KiB and 32-level limits.

The reader validates only the fields it reports against the documented shapes in [Angular's workspace schema](https://github.com/angular/angular-cli/blob/main/packages/angular/cli/lib/config/workspace-schema.json), and ignores other structurally valid JSON. It never resolves `$schema`, opens configs, runs builders or scripts, or emits their settings. This is a declaration report, not full Angular workspace validation, a dependency inventory, or evidence of execution. [Angular's workspace guide](https://angular.dev/reference/configs/workspace-config) explains how the CLI uses these coordinates.

## PHP and .NET project declarations

The Composer and .NET readers take one explicit manifest on stdin using the shared 512 KiB and 32-level strict-JSON limits. Unknown fields are ignored after structural validation. Neither command runs package managers, opens declared paths, or establishes installed versions.

- [Composer schema](https://getcomposer.org/doc/04-schema.md): package type is reported for the four standard types. Runtime and development requirements report declaration counts, an explicit PHP key, and extension counts. Scripts and autoload expose top-level entry counts only. Plugin policy and platform overrides are declaration-presence signals, not security verdicts. Requirements, repositories, names, autoload values, and commands are never echoed.
- [.NET global.json](https://learn.microsoft.com/en-us/dotnet/core/tools/global-json): report an explicit SDK version, roll-forward selection, prerelease flag, SDK search path count, and MSBuild SDK count. Absent settings stay absent. An explicit false flag or zero count is retained. Comments in `global.json` are outside the supported strict-JSON subset. Installed SDK selection is not evaluated.
