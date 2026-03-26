---
phase: 06-distribution
plan: "01"
subsystem: distribution
tags: [goreleaser, github-actions, homebrew, version-injection, go-cli]
dependency_graph:
  requires: []
  provides: [cross-platform-builds, homebrew-cask-publishing, github-releases, version-flag]
  affects: [cmd/ui-audit/main.go, internal/cmd/root.go]
tech_stack:
  added: [goreleaser-v2, goreleaser-action-v7]
  patterns: [ldflags-version-injection, homebrew-casks-publishing, github-actions-release-workflow]
key_files:
  created:
    - .goreleaser.yaml
    - .github/workflows/release.yml
  modified:
    - cmd/ui-audit/main.go
    - internal/cmd/root.go
decisions:
  - "Version vars in main package (not internal/cmd) keeps ldflags target simple: -X main.version"
  - "SetVersion() function bridges main vars to Cobra rootCmd.Version without coupling packages"
  - "homebrew_casks used (not deprecated brews) per GoReleaser v2.10 change"
  - "linux/arm64 excluded with inline comment documenting DIST-01 scope rationale"
metrics:
  duration: 71s
  completed: "2026-03-26T20:26:33Z"
  tasks_completed: 2
  files_modified: 4
---

# Phase 06 Plan 01: GoReleaser Distribution Config Summary

GoReleaser v2 config and GitHub Actions release workflow wired with ldflags version injection into Cobra `--version` flag for cross-platform binary distribution.

## Tasks Completed

| Task | Description | Commit | Files |
|------|-------------|--------|-------|
| 1 | GoReleaser config and GitHub Actions release workflow | 17ca9a1 | .goreleaser.yaml, .github/workflows/release.yml |
| 2 | Wire version variables into main.go and Cobra root command | c018418 | cmd/ui-audit/main.go, internal/cmd/root.go |

## What Was Built

**Task 1: .goreleaser.yaml**

- Build matrix: darwin/arm64, darwin/amd64, linux/amd64, windows/amd64 (4 targets matching DIST-01)
- Explicit ignores for windows/arm64 and linux/arm64 with inline comment on linux/arm64 documenting DIST-01 scope
- ldflags inject `main.version`, `main.commit`, `main.date` at build time
- `homebrew_casks` section (not deprecated `brews`) publishes to `kenstott/homebrew-tap` repo
- `checksums.txt` generation configured
- Windows uses zip format, all others tar.gz with x86_64 naming for amd64

**Task 1: .github/workflows/release.yml**

- Triggers on `v*` tag push
- `permissions: contents: write` for GitHub Release creation
- `fetch-depth: 0` for GoReleaser changelog generation (pitfall #4 avoided)
- `HOMEBREW_TAP_TOKEN` passed as separate PAT for cross-repo push to homebrew-tap (pitfall #1 avoided)
- Uses `goreleaser-action@v7` with `version: "~> v2"`

**Task 2: Version injection**

- `cmd/ui-audit/main.go`: Added `var version = "dev"`, `var commit = "none"`, `var date = "unknown"` with GoReleaser ldflags comment
- `cmd/ui-audit/main.go`: Calls `cmd.SetVersion(version, commit, date)` before `cmd.Execute()`
- `internal/cmd/root.go`: Added `SetVersion(version, commit, date string)` function that sets `rootCmd.Version = version`
- `ui-audit --version` now outputs `ui-audit version dev` locally; production builds will show injected version

## Verification Results

All plan verification criteria passed:
1. `go build ./cmd/ui-audit` — PASS
2. `--version` outputs `ui-audit version dev` — PASS
3. `.goreleaser.yaml` exists with `version: 2` — PASS
4. `.goreleaser.yaml` has linux/arm64 ignore with DIST-01 comment — PASS
5. `.github/workflows/release.yml` exists with goreleaser-action@v7 — PASS
6. `go test ./...` — all 5 test packages pass — PASS

## Decisions Made

| Decision | Rationale |
|----------|-----------|
| Version vars in main package | Simplest ldflags target (`-X main.version`); no package import complications |
| SetVersion() bridge function | Keeps internal/cmd testable without version concerns; clean separation |
| homebrew_casks over brews | GoReleaser v2.10 deprecated brews; casks is correct for pre-compiled binaries |
| linux/arm64 excluded with comment | DIST-01 requires linux amd64 only; comment prevents future executors from removing the ignore entry |

## Deviations from Plan

None — plan executed exactly as written.

## Known Stubs

None — all configuration is fully wired. The `HOMEBREW_TAP_TOKEN` and `kenstott/homebrew-tap` repo are runtime requirements (user setup items documented in the plan frontmatter), not code stubs.

## Self-Check: PASSED

Files created:
- .goreleaser.yaml — FOUND
- .github/workflows/release.yml — FOUND

Files modified:
- cmd/ui-audit/main.go — FOUND
- internal/cmd/root.go — FOUND

Commits:
- 17ca9a1 — FOUND (feat(06-01): add GoReleaser config and GitHub Actions release workflow)
- c018418 — FOUND (feat(06-01): wire version variables for GoReleaser ldflags injection)
