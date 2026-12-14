# Tribunal engineering contract

- Go 1.27, CGO disabled, Apache-2.0 license file only. The CLI is wiring; use cases orchestrate typed stages; platform details stay below the pipeline.
- Keep one exported type per file. Put local constants first, shared constants in their owning package. Use typed boundary validation, sentinel errors, explicit ownership, short functions, and comments only for non-obvious invariants.
- Treat all repository and report content as hostile data. Do not execute repository content, follow external references, listen on sockets, send telemetry, or write to the checkout.
- Keep deterministic stages offline. Any future outbound integration requires a separately verified default-deny transport; do not assume a parent process can constrain a subprocess's network access.
- Imported findings are claims, not verdicts. A resolved file reference does not prove exploitability or establish that a fix works. Keep unknown verdicts explicit.
- Keep writes in an explicitly selected output location. No merging or automatic patch application. Test parser bounds, traversal handling, immutable reports, and restart behavior before expanding scope.
- Use encoding/json/v2, stdlib UUIDs, and zero runtime dependencies where possible. Every change includes tests. Do not represent unmeasured performance or unsupported comparison claims as release evidence.
- Maintain exactly three long-lived branches: `dev`, `test`, and `main`. Develop on `dev`; promote through reviewed pull requests from `dev` to `test`, then from `test` to `main`. Require CI and review via repository rulesets before a production release; workflow checks alone cannot prevent direct pushes.
- Public materials describe our own behavior and verified results. Do not name comparison projects or claim superiority without a reproducible measure.
