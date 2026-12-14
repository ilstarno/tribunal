# Rule catalog

These checks describe literal source syntax. Findings remain unverified until a reviewer can establish where the setting is used and which other controls apply.

| Rule | Matches | Does not establish |
| --- | --- | --- |
| `go.security.tls-verification-disabled` | A `crypto/tls.Config` literal with `InsecureSkipVerify: true`. | Whether that configuration reaches a live connection, or whether a custom verifier is in place. |
| `go.security.http-header-timeout-implicit` | A `net/http.Server` literal with neither `ReadHeaderTimeout` nor `ReadTimeout` set. See [Go HTTP server settings](https://pkg.go.dev/net/http#Server). | Whether code sets a deadline later or a proxy imposes one. |
| `go.security.rsa-key-below-2048` | A `crypto/rsa.GenerateKey` call requesting fewer than 2,048 bits as a literal. | Whether the call is reachable or the key is used in production. |

| `python.security.subprocess-shell-enabled` | A literal `shell=True` argument on a call written as `subprocess.run` or `subprocess.Popen`. | Whether any part of the command comes from outside the application. |
| `javascript.security.https-certificate-verification-disabled` | A literal `rejectUnauthorized: false` option on a call written as `https.get` or `https.request` in JavaScript, TypeScript, or TSX. | Whether the identifier resolves to Node's HTTPS module or the code runs in production. |

The checkout scan walks supported Go, Python, JavaScript, TypeScript, and TSX files. It skips symlinks, `.git`, `vendor`, and `_test.go`. Files, recursion depth, directory entries, total source bytes, and findings are bounded. Invalid source or a reached limit makes the scan fail rather than emit a partial docket.
