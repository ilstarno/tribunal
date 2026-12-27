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

## Go, Maven and MSBuild project declarations

The [Go module reference](https://go.dev/ref/mod) describes module directives. `project-inventory go-mod` reuses the dependency reader’s validated module, go, toolchain and require subset. It reports explicit Go/toolchain versions and direct/indirect requirement counts, omitting module paths and requirement selectors. Unsupported directives such as replace and exclude are refused; nothing resolves a toolchain or dependency.

The [Maven POM reference](https://maven.apache.org/pom.html) and [MSBuild project schema](https://learn.microsoft.com/en-us/visualstudio/msbuild/msbuild-project-file-schema-reference) define the source formats. `maven-pom` counts direct and managed dependency elements, direct modules and profiles, direct build and managed plugins, parent and packaging presence. `msbuild` counts explicit root SDK presence, direct SDK elements, property/item groups, framework-property declarations, package/project references in top-level item groups, direct and grouped imports, and direct targets. Conditions are not evaluated, nested profile and target entries do not become root declarations, and selectors/paths/values are not emitted. Maven, MSBuild and APACK use the reusable `internal/document/xmltree` loader. The shared loader accepts one UTF-8 XML 1.0 document, depth ≤32, size ≤512 KiB and at most 32,768 tokens. The standard Go XML lexer feeds a namespace-aware ordered tree, with direct text, children, comments and both lexical and expanded element/attribute names. It rejects duplicate expanded attributes, unbound prefixes, directives and extra documents. Maven and MSBuild then impose their single-root-namespace declaration policy; APACK retains its stricter prefixed envelope and field grammar. Mixed namespaces are representable in the shared tree itself. These counts are structural declarations, not schema validity, language coverage, effective builds or security findings. Maven reports exact literal `org.springframework.boot`, `io.quarkus` or `io.quarkus.platform` group identifiers in direct parent, dependency, managed dependency or build plugin declarations only; see [Spring Boot Maven](https://docs.spring.io/spring-boot/maven-plugin/using.html) and [Quarkus Maven](https://quarkus.io/guides/maven-tooling/). MSBuild recognizes the exact root `Microsoft.NET.Sdk.Web` attribute. Composer recognizes the exact requirement keys `laravel/framework` and `symfony/framework-bundle` separately in runtime and development declarations ([Laravel package](https://github.com/laravel/framework/blob/13.x/composer.json), [Symfony package](https://github.com/symfony/framework-bundle/blob/8.1/composer.json)). These optional indicators record literal presence, not effective dependency resolution.

The project inventory catalog comprises npm, Angular, Salesforce DX, APACK, Composer, .NET global.json, Go module, Maven POM and MSBuild project declarations. Python (Flask/Django), Rust (Axum), Gradle, Qt/CMake, and additional Salesforce/SAP project manifests need separate declaration profiles. Terraform and AWS/Azure/GCP saved configuration readers already have a separate [coverage catalog](terraform-plans.md); those controls are not equivalent to full project or service inventory. Dependency formats and native source rules do not establish manifest support.

## Python and Rust project declarations

The [Python packaging specification](https://packaging.python.org/en/latest/specifications/pyproject-toml/) and [Cargo manifest reference](https://doc.rust-lang.org/cargo/reference/manifest.html) define the formats. Python reports direct project and build requirements, optional and dependency group counts, include declarations, dynamic field counts, and explicit script, GUI script, entry point and tool table membership. Cargo reports direct runtime, development and build dependencies, target-section counts and corresponding dependency counts, workspace dependencies, workspace member/exclusion/default-member entries, features, package and library table presence. Counts reflect declared entries, not valid package requirements or resolved dependencies. Includes, globs, workspace inheritance, build hooks and target predicates are never evaluated. Neither projection echoes names, paths, URLs, selectors, scripts or dynamic values. Other valid TOML fields are structurally checked but are not projected.

## SQL syntax

`inspect-sql` accepts one UTF-8 SQL document of at most 512 KiB. It uses the existing pure-Go parser and the [pinned SQL grammar](https://github.com/m-novikov/tree-sitter-sql/tree/587f30d184b058450be2a2330878210c5f33b3f9). The parser has a 2-second requested timeout, 32 MiB parser memory budget, one million work iterations and 65,536 allocated-node budget; the copied tree adds a limit of 32,768 nodes and depth 256. The report identifies the grammar and its blob checksum, counts syntax, named, error and missing nodes, and gives a first recovery coordinate when available. `parsed` means the generic grammar reported no recovery; `recovered` means the tree contains recovery evidence. An early or incomplete parse refuses output. PostgreSQL, MySQL/MariaDB, SQLite, SQL Server, Oracle and other dialects require separately validated grammar profiles; the generic grammar is not a dialect validator. For example, the test fixture `SELECT 1::integer;` produces recovery in this grammar even though the form is PostgreSQL syntax. The command neither executes SQL nor exposes source, literals, identifiers or comments. It is a machine-readable syntax input for caller-controlled review, not an assertion of vulnerability, query semantics, idempotency, or browser behavior. Existing workflow trace checks address declared retry effects independently.
