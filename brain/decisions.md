# Decisions

## 001: Findings need evidence

Keep the imported claim and the observed file-reference status distinct. No code path upgrades a claim simply because a file exists. A future proof of a fix must record the tested revision and the regression check that supports the conclusion.

## 002: One executable and one contract

Keep review behavior in Go 1.27 and expose it through typed CLI commands. The same contract is used by a terminal, CI, and other local tools. Standard-library JSON and explicit output declarations make the contract inspectable without a vendor adapter.

## 003: Journal outside the checkout

Write a newly created, versioned journal to a directory selected by the operator. Replay reads only a complete record and never reopens the checkout. This supports reproducible reports without claiming crash recovery, authentication, or protection from a malicious owner of the output directory.

## 004: Promote verified revisions

Develop on `dev`, review the promotion into `test`, then review the promotion into `main`. Native tests on all supported runner platforms must pass for the revision being promoted. The workflow checks promotion direction; repository settings are responsible for enforcing direct-push restrictions.

## 005: Parse source without executing it

Native Go checks use the standard library. Additional source checks use
[GoTreeSitter](https://github.com/odvcencio/gotreesitter) at a pinned version.
Tribunal links standalone packages for structured source checks. The ABAP Native SQL check uses a bounded statement reader instead of a full grammar. The parser replaces separate language runtimes and a hand-written token
matcher. It builds without CGO and does not execute the inspected code.
Tribunal applies per-file size, parsing time and memory budgets, and a tree
walk depth limit. Dependency downloads happen during the build, with
checksums verified. Checkout review, replay, and dependency matching run
offline. Explicit provider configuration checks make read-only requests
scoped to the selected target.

## 006: Use a dedicated TOML parser

Go has no standard-library TOML decoder. [go-toml v2.4.3](https://github.com/pelletier/go-toml/releases/tag/v2.4.3) provides a pure-Go expression AST and semantic decoder without new transitive module requirements; the MIT notice is included. The pin includes the published [recursion fix](https://github.com/pelletier/go-toml/security/advisories/GHSA-frc4-6h9q-39fq). Tribunal applies its own input and structure limits, does not expose upstream parse diagnostics containing source text, and invokes no network or external commands in this reader. The pinned expression API is confined to the loader.

## 007: Separate Kubernetes collection and analysis

The current client accepts explicitly supplied Kubernetes Deployment snapshots only. The official [Deployment API](https://kubernetes.io/docs/reference/kubernetes-api/apps/deployment-v1/) documents the resource boundary. A live adapter is a separate integration decision: [client-go v0.36.0](https://github.com/kubernetes/client-go/tree/v0.36.0) is an Apache-2.0 candidate. Before adding it, pin and review dependency and transport behavior, define the explicit endpoint/resource scope, bind returned identity, refuse discovery, mutation, exec credential helpers and automatic kubeconfig loading, and test read-only authority and bounded input. No live client dependency is added by the snapshot refactor.
