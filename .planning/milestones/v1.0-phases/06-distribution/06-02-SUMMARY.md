---
phase: 06-distribution
plan: 02
subsystem: npm-distribution
tags: [npm, distribution, js-shim, ci, release]
dependency_graph:
  requires: []
  provides: [npm-package-structure, js-shim, install-logic, npm-publish-ci]
  affects: [.github/workflows/release.yml]
tech_stack:
  added: []
  patterns: [optionalDependencies-binary-wrapper, subcommand-routing, manifest-based-uninstall]
key_files:
  created:
    - npm/package.json
    - npm/bin/ui-audit
    - npm/install.js
    - npm/platforms/darwin-arm64/package.json
    - npm/platforms/darwin-amd64/package.json
    - npm/platforms/linux-amd64/package.json
    - npm/platforms/windows-amd64/package.json
  modified:
    - .github/workflows/release.yml
decisions:
  - "Scoped as @kenstott/ui-audit because unscoped ui-audit is taken on npm by an unrelated package"
  - "install.js exports named functions {install, update, uninstall} rather than a dispatcher function for cleaner shim routing"
  - "Assets populated at CI publish time (not committed to git) to avoid file duplication and ensure skill files always match the tagged version"
  - "npm-publish job depends on goreleaser to prevent publishing a version whose binaries failed to build"
metrics:
  duration: 151s
  completed: "2026-03-26"
  tasks: 3
  files: 8
---

# Phase 06 Plan 02: npm Package Structure and Publish CI Summary

npm package structure for `@kenstott/ui-audit` with JS shim routing `install`/`update`/`uninstall` to JS logic and all other commands to the platform Go binary, plus npm-publish CI job that populates assets and publishes on v* tag.

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 | npm package manifests and platform sub-packages | 01d3c51 | npm/package.json, npm/platforms/*/package.json (4 files) |
| 2 | JS shim and install/update/uninstall logic | 9bb8520 | npm/bin/ui-audit, npm/install.js |
| 3 | npm publish job in release workflow | d4b03e9 | .github/workflows/release.yml |

## What Was Built

### npm/package.json
Main package manifest for `@kenstott/ui-audit`:
- `bin.ui-audit` points to `bin/ui-audit` shim
- `files` includes `bin/`, `install.js`, `assets/` (populated at publish time)
- `optionalDependencies` lists all 4 platform sub-packages at `1.0.0`
- No `postinstall` script (per requirements)
- `engines.node >= 14`

### npm/bin/ui-audit (JS shim)
- `PLATFORMS` map: `darwin-arm64`, `darwin-x64`, `linux-x64`, `win32-x64`
- `getBinaryPath()` resolves platform sub-package binary via `require.resolve`, falls back to bundled binary
- `install`/`update`/`uninstall` subcommands routed to `install.js` named exports
- All other args forwarded to Go binary via `execFileSync`
- Executable (`chmod +x`)

### npm/install.js
- `SKILL_FILES`: 5 entries mapping `assets/` source paths to CWD destination paths
- `doInstall()`: copies each file from `assets/`, writes `.ui-audit/.version` and `.ui-audit/.manifest`
- `doUpdate()`: reads `.ui-audit/.version`, fetches npm registry for latest, reports comparison
- `doUninstall()`: reads `.ui-audit/.manifest`, deletes each listed file, cleans up `.ui-audit/` metadata
- Zero external dependencies (fs, path, https built-ins only)
- Exports `{ install, update, uninstall }`

### Platform sub-packages (4 files)
Each in `npm/platforms/{platform}/package.json` with correct `os`/`cpu` fields:
- `darwin-arm64`: `os: ["darwin"]`, `cpu: ["arm64"]`
- `darwin-amd64`: `os: ["darwin"]`, `cpu: ["x64"]`
- `linux-amd64`: `os: ["linux"]`, `cpu: ["x64"]`
- `windows-amd64`: `os: ["win32"]`, `cpu: ["x64"]`, `files: ["bin/ui-audit.exe"]`

### .github/workflows/release.yml (npm-publish job)
- `needs: goreleaser` — only runs after successful GoReleaser build
- Populates `npm/assets/` with `cp` commands for all 5 skill/rule files
- Runs `npm publish --access public` from `npm/` working directory
- Uses `NODE_AUTH_TOKEN: ${{ secrets.NPM_TOKEN }}`

## Decisions Made

| Decision | Rationale |
|----------|-----------|
| Scoped as `@kenstott/ui-audit` | Unscoped `ui-audit` name taken on npm by tommygeoco (v1.0.2) |
| Named exports in install.js | `require('../install.js').install()` is cleaner than `require('../install.js')('install')` |
| Assets populated at CI publish time | Avoids git duplication; ensures published assets match the exact tagged version |
| `needs: goreleaser` dependency | Prevents publishing npm package version whose platform binaries failed to build |

## Deviations from Plan

None — plan executed exactly as written. The only adaptation was that `release.yml` was created by the parallel 06-01 agent with the goreleaser job already present; this plan appended the npm-publish job as specified.

## Known Stubs

- `npm/assets/` directory is not populated in the source tree — it is populated at CI publish time by the npm-publish job. Running `npx @kenstott/ui-audit install` locally before publish will skip files with "Source file not found" warnings. This is intentional by design (documented in Task 2 action note and plan 06-03 smoke test).

## Self-Check: PASSED

Files exist:
- npm/package.json: FOUND
- npm/bin/ui-audit: FOUND (executable)
- npm/install.js: FOUND
- npm/platforms/darwin-arm64/package.json: FOUND
- npm/platforms/darwin-amd64/package.json: FOUND
- npm/platforms/linux-amd64/package.json: FOUND
- npm/platforms/windows-amd64/package.json: FOUND
- .github/workflows/release.yml: FOUND (contains npm-publish job)

Commits exist:
- 01d3c51: FOUND
- 9bb8520: FOUND
- d4b03e9: FOUND
