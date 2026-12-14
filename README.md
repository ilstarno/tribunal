# Tribunal

**Judge the code before it ships.**

Tribunal is a local security review harness. It takes findings from the command line, checks which files they point to, and saves a record you can replay. The review doesn't upload source, run code from your checkout, or edit it.

The Go scanner checks a checkout for certificate verification deliberately disabled, HTTP server literals with no explicit header-read deadline, and literal RSA key sizes below 2,048 bits. These are source observations, not proof of what runs in production.

## Try it

Build from the `dev` branch with Go 1.27. No third-party Go modules are required.

~~~sh
git clone --branch dev https://github.com/ilstarno/tribunal.git
cd tribunal
CGO_ENABLED=0 go build -o tribunal ./cmd/tribunal

mkdir -p checkout/src
cat > checkout/src/client.go <<'END'
package client
import "crypto/tls"
var clientTLS = &tls.Config{InsecureSkipVerify: true}
END

./tribunal scan checkout > findings.json
./tribunal verify checkout review.ndjson < findings.json > report.json
./tribunal replay < review.ndjson > replayed.json
cmp report.json replayed.json
~~~

The report points to `src/client.go:3` with rule `go.security.tls-verification-disabled`. It marks the file reference present and leaves the verdict **unverified**. Remove the setting and rerun `scan`; the finding clears. A successful command means the review ran, not that the checkout is secure.

On Windows, build in Command Prompt with `set "CGO_ENABLED=0"` followed by `go build -o tribunal.exe .\cmd\tribunal`. Use `tribunal.exe` with the same subcommands and compare reports with `fc /b report.json replayed.json`.

## Bring your own tools

Claude Code, Codex, Hermes, a CI job, or a plain shell can invoke the same executable. No Tribunal skill, model endpoint, or local server is required. `tribunal capabilities` reports the command arguments, JSON formats, exit codes, and which command writes a journal. Tribunal stays offline; forwarding its results is a separate decision by the caller.

| Command | What it does |
| --- | --- |
| `scan CHECKOUT` | Inspects Go source in a checkout and writes a findings docket. |
| `scan-go PATH` | Reads one Go file from standard input and writes a findings docket. |
| `verify CHECKOUT JOURNAL` | Checks file references in a docket and creates a new journal outside the checkout. |
| `replay` | Rebuilds the report from a completed journal without reopening the checkout. |
| `capabilities` | Prints the versioned CLI contract. |

## Boundaries

The checkout scan skips symlinks, `.git`, `vendor`, and Go test files. It stops without a report on invalid source or when a scan limit is reached. A docket may contain claims that are wrong. `verify` checks that the path refers to a regular file within the selected checkout; it does not read the file contents or validate the line number. Keep journals in a directory you control. They are not signed or tamper-evident, and Tribunal refuses to overwrite one. On Windows the journal inherits the directory's access rules.

See the [usage guide](web/guide.html), [verification notes](TESTS.md), and [Apache-2.0 license](LICENSE). Development lands on `dev`, then moves to `test` and `main` through reviewed pull requests.

[Contributing](CONTRIBUTING.md) · [Security reports](SECURITY.md)

For the code map, design decisions, and test coverage, see the
[engineering handbook](brain/README.md).
