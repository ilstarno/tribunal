# Tribunal contributor rules

Tribunal is a local security review harness. Put review behavior in Go, not in caller instructions. Read the [engineering handbook](brain/README.md) before changing a contract. To use the installed scanner on a checkout, follow the [operator guide](internal/operator/operating.md) instead.

## Boundaries

- No telemetry, network listeners, source execution, or writes to the checkout. Any future outbound integration needs a default-deny boundary and its own tests.
- Treat source, dockets, and reports as untrusted input. Validate paths and sizes before use. Keep raw data separate from conclusions. A resolved path never proves a vulnerability.
- Keep the CLI thin, use cases explicit, and platform details in their own package. Use Go 1.27, standard-library JSON v2 and UUIDs, and no CGO. Justify any new dependency in the change review.
- Keep one exported type per file. Put file-local constants first; share constants only when two packages need the same contract. Use typed errors, context for cancellable work, and short comments only for non-obvious constraints.
- Keep source files readable and at or below 500 lines. Split by responsibility instead of compressing code. Begin each source, web asset, and build configuration file with the Tribunal contributor and author comments, following any required language directives. Keep the full license text in `LICENSE`.
- Describe verified behavior in plain language. Keep commits and pull requests focused on what changed and how it was checked. Put detailed test conditions in the engineering handbook.

## Before promotion

Develop on `dev`; promote `dev` to `test`, then `test` to `main`. Do not promote a failed or untested revision.

Run `go test ./...` and `go vet ./...`. Add a positive fixture and a nearby non-match for any new rule. Add bounds and malformed-input tests where parsing changes. Update the README for user-visible behavior, this file for contributor rules, and the handbook when the design or evidence changes.
