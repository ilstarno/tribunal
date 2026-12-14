# Language coverage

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
