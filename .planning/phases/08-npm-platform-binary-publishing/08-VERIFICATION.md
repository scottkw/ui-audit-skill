---
phase: 08-npm-platform-binary-publishing
verified: 2026-03-27T06:00:00Z
status: human_needed
score: 5/5 must-haves verified
re_verification: false
human_verification:
  - test: "Push a v* tag and observe the full release pipeline"
    expected: "goreleaser builds binaries, npm-publish job downloads archives, extracts them, publishes 4 platform sub-packages, then publishes main @scottkw/ui-audit package"
    why_human: "CI pipeline only runs on tag push to GitHub — cannot be invoked or simulated locally"
  - test: "After a tagged release: run `npx @scottkw/ui-audit run --help` on macOS arm64, macOS x64, and Linux x64"
    expected: "Binary resolves via require.resolve to the installed platform sub-package and prints Go CLI help output without error"
    why_human: "Requires the CI pipeline to have published real packages to the npm registry — no local simulation is possible"
---

# Phase 08: npm Platform Binary Publishing Verification Report

**Phase Goal:** `npx @{owner}/ui-audit run` successfully forwards to the Go CLI binary on all supported platforms
**Verified:** 2026-03-27T06:00:00Z
**Status:** human_needed
**Re-verification:** No — initial verification

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | `release.yml` npm-publish job downloads GoReleaser archives from the same tag | VERIFIED | `gh release download "${{ github.ref_name }}"` with all 4 `--pattern` flags at lines 54–60 |
| 2 | `release.yml` extracts binaries into `npm/platforms/*/bin/` directories | VERIFIED | `tar -xzf` for 3 Unix platforms and `unzip -j` for Windows at lines 71–74; `mkdir -p` creates bin/ dirs first |
| 3 | `release.yml` syncs package.json versions across main and platform sub-packages to match the git tag | VERIFIED | "Sync package versions" step updates `.version` in all 5 package.json files and `.optionalDependencies` in main via `jq with_entries` at lines 43–50 |
| 4 | `release.yml` publishes all 4 platform sub-packages before the main package | VERIFIED | Step order confirmed: Publish darwin-arm64/darwin-amd64/linux-amd64/windows-amd64 at steps 6–9, Publish main package at step 11. Both validation scripts pass. |
| 5 | `release.yml` verifies binary presence before publishing | VERIFIED | `test -f ... \|\| { echo "ERROR: ..."; exit 1; }` assertions for all 4 binaries at lines 80–83 |

**Score:** 5/5 truths verified

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `.github/workflows/release.yml` | Complete npm binary publishing pipeline | VERIFIED | File exists, 129 lines, substantive; contains all 9 required named steps; YAML parses without error |

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `release.yml` (npm-publish job) | GitHub Releases (goreleaser archives) | `gh release download` with `--pattern` flags | WIRED | Lines 54–60: downloads `ui-audit_Darwin_arm64.tar.gz`, `ui-audit_Darwin_x86_64.tar.gz`, `ui-audit_Linux_x86_64.tar.gz`, `ui-audit_Windows_x86_64.zip` — all match `.goreleaser.yaml` naming template exactly |
| `release.yml` (platform publish steps) | npm registry | `npm publish --access public` per platform directory | WIRED | 4 separate steps at lines 85–107, each with correct `working-directory` and `NODE_AUTH_TOKEN` |
| `npm/bin/ui-audit` (JS shim) | platform sub-package binary | `require.resolve('@scottkw/ui-audit-{platform}/bin/ui-audit')` | WIRED | Shim correctly routes `run`/`diagnose`/`verify`/`config`/`--help` args to Go binary via `execFileSync`; `install`/`update`/`uninstall` are intercepted in JS |

### Data-Flow Trace (Level 4)

Not applicable — this phase produces a CI workflow file (infra artifact), not a component that renders dynamic data.

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| YAML parses without error | `python3 -c "import yaml; yaml.safe_load(open('.github/workflows/release.yml'))"` | Exit 0 | PASS |
| All 9 required steps present and platform publishes precede main | Python validation script from PLAN | `ALL CHECKS PASSED` | PASS |
| Structural validation (goreleaser unchanged, archive names, optionalDependencies, working-dirs) | Python validation script from PLAN (Task 2) | `ALL VALIDATION CHECKS PASSED` | PASS |
| `npx @scottkw/ui-audit run --help` resolves platform binary | Requires published npm packages from CI | Cannot simulate locally | SKIP |

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|------------|-------------|--------|----------|
| NPM-04 | 08-01-PLAN.md | npm `bin` entry wraps Go binary for standalone CLI usage via npx | SATISFIED | JS shim at `npm/bin/ui-audit` resolves platform binary via `require.resolve`; CI pipeline populates platform `bin/` dirs and publishes all packages; main `package.json` has correct `bin` entry and `optionalDependencies` |

No orphaned requirements — REQUIREMENTS.md traceability table maps only NPM-04 to Phase 8.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| None | — | — | — | — |

No TODO/FIXME/placeholder comments found in `.github/workflows/release.yml`. No empty implementations. No stub indicators.

### Human Verification Required

#### 1. End-to-end CI pipeline run

**Test:** Push a `v*` tag to the GitHub repository (e.g., `git tag v1.0.1 && git push origin v1.0.1`)
**Expected:** The release workflow completes successfully: goreleaser builds binaries and creates a GitHub Release, then npm-publish downloads the archives, extracts binaries into all 4 `npm/platforms/*/bin/` directories, publishes the 4 platform sub-packages, then publishes `@scottkw/ui-audit` — all with a matching version number stripped from the tag.
**Why human:** The CI pipeline only executes on a tag push event on GitHub. There is no way to invoke or dry-run it locally.

#### 2. `npx @scottkw/ui-audit run --help` end-to-end

**Test:** After a tagged release has been published: on macOS arm64, run `npx @scottkw/ui-audit run --help`
**Expected:** npm installs `@scottkw/ui-audit` (which pulls in `@scottkw/ui-audit-darwin-arm64` as an optional dependency), the JS shim resolves the binary via `require.resolve('@scottkw/ui-audit-darwin-arm64/bin/ui-audit')`, and the Go CLI prints its help output.
**Why human:** Requires live npm packages published from the CI pipeline. The platform `bin/` directories contain no binaries at rest in the repo (they are populated only at publish time).

### Gaps Summary

No gaps. All 5 must-have truths are verified against the actual codebase. The release.yml contains every required step in the correct order, the goreleaser job is untouched, archive filenames match the `.goreleaser.yaml` naming template exactly, version sync covers both individual package versions and `optionalDependencies`, and binary presence is gated by `test -f` assertions before publishing.

The phase goal — `npx @{owner}/ui-audit run` forwards to the Go CLI binary — is architecturally complete. The remaining human verification items confirm the live pipeline behavior and cannot be validated without executing a real release.

---

_Verified: 2026-03-27T06:00:00Z_
_Verifier: Claude (gsd-verifier)_
