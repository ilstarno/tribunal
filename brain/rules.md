# Rule catalog

These checks describe literal source syntax. Findings remain unverified until a reviewer can establish where the setting is used and which other controls apply.

| Rule | Matches | Does not establish |
| --- | --- | --- |
| `go.security.tls-verification-disabled` | A `crypto/tls.Config` literal with `InsecureSkipVerify: true`. | Whether that configuration reaches a live connection, or whether a custom verifier is in place. |
| `go.security.http-header-timeout-implicit` | A `net/http.Server` literal with neither `ReadHeaderTimeout` nor `ReadTimeout` set. See [Go HTTP server settings](https://pkg.go.dev/net/http#Server). | Whether code sets a deadline later or a proxy imposes one. |
| `go.security.rsa-key-below-2048` | A `crypto/rsa.GenerateKey` call requesting fewer than 2,048 bits as a literal. | Whether the call is reachable or the key is used in production. |
| `python.security.subprocess-shell-enabled` | A literal `shell=True` argument on a call written as `subprocess.run` or `subprocess.Popen`. | Whether any part of the command comes from outside the application. |
| `javascript.security.https-certificate-verification-disabled` | A literal `rejectUnauthorized: false` option on a call written as `https.get` or `https.request` in JavaScript, TypeScript, or TSX. | Whether the identifier resolves to Node's HTTPS module or the code runs in production. |
| `java.security.weak-message-digest`, `kotlin.security.weak-message-digest` | Fully qualified message-digest selection using a literal MD5 or SHA-1 name. | Whether the digest is used for a security-sensitive purpose. |
| `rust.security.reqwest-certificate-verification-disabled` | A selected reqwest builder call explicitly enabling invalid certificates. | Which connections use the builder. |
| `c.security.unbounded-gets`, `cpp.security.unbounded-gets` | A direct call written as `gets`, or one of its standard qualified C++ forms. | The declaration that a particular identifier resolves to. |
| `csharp.security.certificate-verification-disabled` | Explicit selection of the accept-any-certificate callback on an HTTP handler. | Which connections use the callback. |
| `react.security.raw-html-review` | An explicit JSX raw HTML prop. | Whether the content was sanitized or comes from a trusted source. |
| `apex.security.explicit-without-sharing` | An Apex class declaration explicitly opting out of record sharing. [Apex sharing rules](https://developer.salesforce.com/docs/platform/apex-dev/references/apex-dev/apex-security-sharing-rules.html) | Whether a given caller can access records it should not see. |
| `abap.security.native-sql-review` | An ABAP Native SQL block beginning with the standalone `EXEC SQL.` statement. [SAP Native SQL notes](https://help.sap.com/docs/abap-cloud/abap-keywords-standard-abap/rules-for-accessing-abap-managed-database-objects?locale=en-US) | Whether client handling or data boundaries are already enforced in the block. |

Run `tribunal rules` for the versioned built-in catalog, without a checkout or stdin. Optional `review_category` entries point to [MITRE CWE](https://cwe.mitre.org/) and state the condition a reviewer needs to verify. These entries classify the kind of weakness a check can lead to, not any finding, result severity, or claim of reachability. Unmapped checks are still listed. The catalog does not inspect or reinterpret an imported SARIF rule identifier.

The [language matrix](languages.md) lists the supported source formats. The scanner skips symlinks, `.git`, `vendor`, and `_test.go`. Files, recursion depth, directory entries, total source bytes, and findings are bounded. Invalid source or a reached limit makes the scan fail rather than emit a partial docket.
