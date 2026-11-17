# CLAUDE.md

This file provides Claude-compatible agent guidance for this repository.

## Source of truth

- The canonical repository instructions are in AGENTS.md.
- If there is ever a conflict, follow AGENTS.md.

## Required behavior

- Keep changes package-local and avoid broad refactors.
- Preserve existing public APIs unless a change is explicitly requested.
- Run relevant tests after changes (prefer `go test ./...`).

## Documentation enforcement

- Documentation updates are required with code changes when public API, behavior, usage, config, or examples change.
- Keep each package README.md in this order:
  1. `# <package-name>`
  2. `## Purpose`
  3. `## Main APIs`
  4. `## Links`
- In `## Main APIs`, use a markdown table with `Name` and `Description / Usage` columns.
- In `## Main APIs`, each `Name` entry must link to a unit test line that demonstrates usage (for example, `file_test.go#L10`).
- Update the root README package table when packages are added, removed, renamed, or package-level descriptions/links change.
- If no documentation update is needed for a code change, call that out explicitly in commit/PR notes.
