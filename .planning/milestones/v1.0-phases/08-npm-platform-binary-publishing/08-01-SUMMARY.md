---
phase: 08-npm-platform-binary-publishing
plan: 01
subsystem: infra
tags: [github-actions, npm, goreleaser, binary-distribution, ci-cd]

# Dependency graph
requires:
  - phase: 06-distribution
    provides: goreleaser job, npm/platforms/ directory structure, npm-publish job skeleton
  - phase: 07-identity-consolidation
    provides: scottkw scope on all npm package names and repo references
provides:
  - Complete npm binary publishing pipeline in release.yml
  - Version sync across all 5 package.json files from git tag
  - Binary download from GitHub Release via gh CLI
  - Binary extraction into platform sub-package bin/ directories with verification
  - 4 platform sub-package publishes before main package publish
affects:
  - npm release workflow
  - npx @scottkw/ui-audit run (now populated with real binaries)

# Tech tracking
tech-stack:
  added: []
  patterns:
    - gh release download with --pattern flags for targeted archive retrieval
    - jq with_entries for bulk optionalDependencies version sync
    - Separate publish steps per platform for clear CI error attribution

key-files:
  created: []
  modified:
    - .github/workflows/release.yml

key-decisions:
  - "GH_TOKEN (not GITHUB_TOKEN) is the env var name read by gh CLI — distinct from the GitHub Actions GITHUB_TOKEN secret"
  - "No --strip-components on tar extraction — goreleaser archives extract to root (binary at top level, not wrapped)"
  - "unzip -j used for Windows zip to junk directory paths and extract ui-audit.exe flat into bin/"
  - "Each platform publish is a separate step (not a loop) for clear CI error reporting and per-step auth token"
  - "test -f assertions exit 1 on missing binary — prevents silent publish of empty platform packages"
  - "Version sync updates both .version in all 5 package.json files AND .optionalDependencies values in main package.json"

patterns-established:
  - "Platform publishes ordered before main package publish — ensures optionalDependencies resolve at install time"

requirements-completed: [NPM-04]

# Metrics
duration: 1min
completed: 2026-03-27
---

# Phase 08 Plan 01: npm Platform Binary Publishing Summary

**GitHub Actions npm-publish job now downloads GoReleaser archives, extracts platform binaries into npm/platforms/ sub-package directories, syncs versions from the git tag, and publishes all 4 platform sub-packages before the main @scottkw/ui-audit package**

## Performance

- **Duration:** 1 min
- **Started:** 2026-03-27T05:19:00Z
- **Completed:** 2026-03-27T05:20:00Z
- **Tasks:** 2
- **Files modified:** 1

## Accomplishments

- Added Sync package versions step: strips `v` prefix from git tag, updates `.version` in all 5 package.json files, then updates `.optionalDependencies` values in main package.json so the main package resolves the exact tagged version of each platform sub-package
- Added Download GoReleaser binaries step: uses `gh release download` with four `--pattern` flags to pull only the four needed archives into `/tmp/goreleaser-dist`
- Added Extract binaries into platform packages step: creates `bin/` dirs, extracts with `tar -xzf` (tar.gz) and `unzip -j` (zip), `chmod +x` on non-Windows binaries, and asserts all 4 binaries exist with `test -f` failing on first miss
- Added 4 separate platform publish steps (darwin-arm64, darwin-amd64, linux-amd64, windows-amd64) each using `npm publish --access public` with their own `NODE_AUTH_TOKEN`
- Renamed existing `Publish to npm` step to `Publish main package` for clarity; all 4 platform publishes precede it

## Task Commits

Each task was committed atomically:

1. **Task 1: Add version sync, binary download, extraction, and platform publish steps** - `8f2c971` (feat)
2. **Task 2: Validate release.yml structure and verify no regressions** - validation-only, no file changes (same as Task 1 commit)

## Files Created/Modified

- `.github/workflows/release.yml` - Complete npm binary publishing pipeline added to npm-publish job

## Decisions Made

- `GH_TOKEN` is the env var name that `gh` CLI reads — set from `secrets.GITHUB_TOKEN` but named `GH_TOKEN` in env block
- No `--strip-components` on tar: goreleaser archives extract binary to root level, not inside a subdirectory
- `unzip -j` for Windows zip: junks directory paths, extracting `ui-audit.exe` flat into `bin/` directory
- Separate publish step per platform (not a loop): provides clear CI failure attribution per platform
- `test -f` assertions with `exit 1`: prevents silent publish of platform packages with empty `bin/` directories
- Version sync covers both individual package `.version` fields and main package `.optionalDependencies` values

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

None.

## User Setup Required

None - no external service configuration required beyond the already-configured `NPM_TOKEN` and `GITHUB_TOKEN` secrets.

## Next Phase Readiness

- Phase 08 is the final phase — the npm binary publishing pipeline is now complete
- When a `v*` tag is pushed, the pipeline will: build binaries via goreleaser, publish 4 platform sub-packages with real binaries, publish the main `@scottkw/ui-audit` package with matching optionalDependencies versions
- `npx @scottkw/ui-audit run` will now resolve the correct platform binary instead of failing

---
*Phase: 08-npm-platform-binary-publishing*
*Completed: 2026-03-27*
