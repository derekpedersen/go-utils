# AGENTS.md

This repository is a small Go utility library organized as independent package folders such as `aws`, `bufio`, `csv`, `file`, `http`, `math`, `memory`, `retry`, and `time`.

## Source of truth

- This file is the canonical repo-wide instruction for automated agents and contributors.
- The project README and GitHub Copilot guidance are supporting documentation and should stay aligned with these rules.
- If there is ever a conflict, follow the instructions in this file.

## Project scope

- Keep changes small and focused on the relevant package.
- Prefer package-local edits over filesystem-wide refactors.
- Maintain compatibility with the library’s existing public APIs unless a change is explicitly requested.
- Preserve the small-library structure: each folder is intended to be a self-contained Go package.

## Go conventions

- Write idiomatic Go code that matches the surrounding package style.
- Prefer clear, minimal abstractions over broad generalization.
- Keep error handling explicit and operationally useful.
- Prefer package-level tests that validate the real behavior of the affected code.

## Validation

Before finalizing changes, run the relevant package or repo-level test command. The project’s standard verification command is:

```bash
go test ./...
```

The repo’s Makefile also exposes a test target:

```bash
make test
```

Use the narrowest command that checks the changed behavior; if the change is package-local, a focused package test is acceptable, but repo-level verification is preferred when practical.

## Change expectations

- Do not make unrelated cleanup changes in the same patch.
- If a fix requires behavior changes, document them clearly in the commit or PR description.
- Respect the existing package organization and naming patterns.
- When adding a new utility, keep it consistent with neighboring packages and their documentation style.

## Documentation requirements

- Treat documentation updates as part of code changes, not optional follow-up work.
- If a package's public API, behavior, usage, configuration, or examples change, update that package's `README.md` in the same change.
- Keep package README files in a uniform structure using these sections and order:
	1. `# <package-name>`
	2. `## Purpose`
	3. `## Main APIs`
	4. `## Links`
- In `## Main APIs`, use a markdown table with columns `Name` and `Description / Usage`.
- In `## Main APIs`, each `Name` cell must link to a unit test file line that demonstrates usage (for example, `some_test.go#L42`).
- Keep package descriptions concise and operational; avoid long narrative prose.
- If a package is added, removed, or renamed, update the root `README.md` package table and links in the same change.
- If a code change does not require README updates, explicitly state that in the PR/commit description.

## Notes

- This repo contains compatibility helpers and legacy functions that should not be removed casually.
- Prefer incremental, backwards-compatible improvements over breaking API changes.
- The repo is intentionally modular and should remain easy to navigate by package.
