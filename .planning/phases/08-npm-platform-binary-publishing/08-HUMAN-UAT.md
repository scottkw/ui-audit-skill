---
status: partial
phase: 08-npm-platform-binary-publishing
source: [08-VERIFICATION.md]
started: 2026-03-27T06:00:00Z
updated: 2026-03-27T06:00:00Z
---

## Current Test

[awaiting human testing]

## Tests

### 1. End-to-end CI pipeline run
expected: Push a `v*` tag (e.g., `git tag v1.0.1 && git push origin v1.0.1`). The release workflow completes: goreleaser builds binaries, npm-publish downloads archives, extracts into platform dirs, publishes 4 platform sub-packages, then publishes main @scottkw/ui-audit — all with matching version.
result: [pending]

### 2. `npx @scottkw/ui-audit run --help` end-to-end
expected: After tagged release, `npx @scottkw/ui-audit run --help` installs main package, pulls platform optional dep, JS shim resolves binary via require.resolve, Go CLI prints help output.
result: [pending]

## Summary

total: 2
passed: 0
issues: 0
pending: 2
skipped: 0
blocked: 0

## Gaps
