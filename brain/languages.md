# Language coverage

| Built-in checkout checks | Parse and review evidence |
| --- | --- |
| Go | Standard-library syntax tree. Certificate verification, HTTP header timeouts, and literal RSA key sizes. |
| Python | Python syntax tree. Explicit shell execution in selected subprocess calls. |
| JavaScript, TypeScript, TSX | Language-specific syntax trees. Certificate verification in selected HTTPS calls. |

Any source language can enter the same review through a direct, checkout-relative SARIF finding. Native checks and imported findings are separate capabilities. A parser landing is not a claim that all weakness families are covered.

The native coverage queue includes Java, C#, C, C++, Rust, Ruby, PHP, Kotlin, Scala, Swift, Dart, and Solidity. Infrastructure and template coverage has its own track. For each entry, add positive, corrected, and unrelated syntax fixtures before listing a check as supported.
